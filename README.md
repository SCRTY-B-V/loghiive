logHiive - multicast (r)syslog forwarder

Overview
- A tiny UDP syslog daemon that listens for incoming messages and multicasts every message to a specified multicast group.
- Useful for fan‑out of logs to multiple consumers on a LAN.

Build
- Requires Go 1.20+.
- From repository root:
  go build -o loghiive

Usage
  ./loghiive -listen ":5140" -mcast 239.255.0.1:5514 [options]

Options
- -listen string
  UDP listen address for incoming syslog messages. Examples:
  ":5140" or "0.0.0.0:5514". Ports <1024 may require elevated privileges.
- -mcast string
  Multicast destination "IP:PORT". IP must be in 224.0.0.0/4. Default: 239.255.0.1:5514
- -recv-buf int
  UDP receive buffer size in bytes. Default: 65535
- -quiet
  Reduce log verbosity.

Notes
- The program simply forwards UDP datagrams as received; it does not parse or modify syslog payloads.
- Ensure your network allows multicast traffic and that receivers have joined the specified group and port.
- Example receiver command on another host:
  nc -ul 5514 & while true; do cat <&3; done 3< <(socat - UDP-RECV:5514,ip-add-membership=239.255.0.1:0.0.0.0)
  Or use tools like "socat" or any application capable of joining the multicast group.

Example
- Start the daemon:
  ./loghiive -listen ":5514" -mcast 239.255.0.1:5514
- Send a test syslog packet:
  echo "<14>Jan  1 00:00:00 testhost app[123]: hello world" | nc -u -w1 127.0.0.1 5514
- Verify receivers subscribed to 239.255.0.1:5514 receive the message.

Graceful shutdown
- Press Ctrl+C to stop. The daemon handles SIGINT/SIGTERM and exits cleanly.
