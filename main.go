package main

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	listen := flag.String("listen", ":5140", "UDP listen address for incoming (r)syslog messages, e.g. :514 or 0.0.0.0:5514")
	mcast := flag.String("mcast", "239.255.0.1:5514", "Multicast destination in the form ip:port, e.g. 239.255.0.1:5514")
	recvBuf := flag.Int("recv-buf", 65535, "Receive buffer size in bytes for UDP socket")
	quiet := flag.Bool("quiet", false, "Reduce log verbosity")
	flag.Parse()

	logger := log.New(os.Stderr, "", log.LstdFlags|log.Lmicroseconds)
	if *quiet {
		logger.SetOutput(logWriterDiscard{})
	}

	// Validate multicast address
	mHost, mPort, err := net.SplitHostPort(*mcast)
	if err != nil {
		logger.Fatalf("invalid -mcast value %q: %v", *mcast, err)
	}
	ip := net.ParseIP(mHost)
	if ip == nil || !ip.IsMulticast() {
		logger.Fatalf("-mcast host must be a valid multicast IP, got %q", mHost)
	}
	port, err := parsePort(mPort)
	if err != nil {
		logger.Fatalf("invalid multicast port: %v", err)
	}
	maddr := &net.UDPAddr{IP: ip, Port: port}

	// Prepare UDP listener
	lc, err := net.ListenPacket("udp", *listen)
	if err != nil {
		logger.Fatalf("failed to bind UDP listener at %s: %v", *listen, err)
	}
	defer lc.Close()
	if pconn, ok := lc.(*net.UDPConn); ok {
		_ = pconn.SetReadBuffer(*recvBuf)
	}
	logger.Printf("listening for syslog on %s", *listen)
	logger.Printf("forwarding all messages to multicast %s", maddr.String())

	// We will create a UDP socket for sending to multicast. Using WriteToUDP for each packet keeps it simple.
	sock, err := net.ListenPacket("udp", "0.0.0.0:0")
	if err != nil {
		logger.Fatalf("failed to open UDP socket for multicast send: %v", err)
	}
	defer sock.Close()
	usock := sock.(*net.UDPConn)

	// Handle shutdown signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	shutdown := make(chan struct{})
	go func() {
		<-stop
		logger.Printf("shutdown signal received, exiting...")
		close(shutdown)
		_ = lc.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	}()

	buf := make([]byte, *recvBuf)
	var total uint64
	for {
		_ = lc.SetReadDeadline(time.Time{})
		n, raddr, err := lc.ReadFrom(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				select {
				case <-shutdown:
					return
				default:
					continue
				}
			}
			logger.Printf("read error: %v", err)
			continue
		}
		total++
		if !*quiet {
			preview := string(buf[:n])
			preview = strings.TrimSpace(preview)
			if len(preview) > 160 {
				preview = preview[:160] + "…"
			}
			logger.Printf("%s -> %s | %d bytes | %q", raddr.String(), maddr.String(), n, preview)
		}
		_, werr := usock.WriteToUDP(buf[:n], maddr)
		if werr != nil {
			logger.Printf("multicast write error: %v", werr)
		}
	}
}

type logWriterDiscard struct{}

func (logWriterDiscard) Write(p []byte) (int, error) { return len(p), nil }

func parsePort(s string) (int, error) {
	return net.LookupPort("udp", s)
}
