# Forwarder example

`forwarder` listens for UDP datagrams and forwards an unchanged copy to one IPv4
address. It is useful for sending a capture stream to another local analyzer or
for experimenting with packet handling.

The original use case is development on a Wi-Fi-connected laptop. UDP limited
broadcasts are not reliably delivered through every Wi-Fi/network setup, so the
forwarder can run on a wired host that can receive the switch traffic and send a
unicast copy of each packet to the development laptop.

This also helps the official Easy Smart client when it runs on a laptop: its
outbound limited-broadcast requests work, but switch responses may otherwise
be missed. The wired forwarder receives those responses and forwards a unicast
copy back to the laptop.

## Run

```sh
go run ./cmd/forwarder -ip 192.0.2.10
go run ./cmd/forwarder -ip 192.0.2.10 -port 29808
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-ip` | none | Required destination IPv4 address. |
| `-port` | `29809` | UDP port on which to listen and to which to forward. |

The program opens a listener on every available network interface. Each listener
forwards packets one way to `ip:port`; it does not relay replies or rewrite
addresses and payloads. Avoid choosing this host as the destination on a port
that it is already forwarding to prevent routing loops.

For the Wi-Fi workflow, point `-ip` at the development laptop's reachable IPv4
address and ensure the forwarded port is allowed by host firewalls. The
destination application or analyzer is therefore receiving a copy of the
original traffic, not participating in the same broadcast domain.

This command uses the Linux-specific interface-bound networking implementation.
