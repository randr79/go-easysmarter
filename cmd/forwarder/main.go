package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"

	"github.com/randr79/go-easysmarter/internal/connection"
)

func must[T any](v T, err error) T {
	if err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	return v
}

func main() {
	target := flag.String("ip", "", "the IPv4 to forward the trafic to")
	port := flag.Uint("port", uint(connection.PortManager), "the trafic port to proxy (1-65535)")
	flag.Parse()

	if *target == "" {
		os.Stdout.WriteString("ip needs to be given\n")
		flag.Usage()
		os.Exit(0)
	}
	if *port > 65535 || *port == 0 {
		os.Stdout.WriteString("port needs to be between 1 and 65535 (both inclusive)\n")
		flag.Usage()
		os.Exit(0)
	}

	targetIp := must(netip.ParseAddr(*target))
	if !targetIp.Is4() {
		fmt.Fprintln(os.Stderr, "ip must be an IPv4 address")
		os.Exit(1)
	}
	targetAddress := netip.AddrPortFrom(targetIp, uint16(*port))

	interfaces := must(net.Interfaces())
	errs := make(chan error, len(interfaces))
	active := 0
	for _, iface := range interfaces {
		con, err := connection.NewUDPConn(iface, uint16(*port))
		if err != nil {
			fmt.Fprintf(os.Stderr, "listen on %s: %v\n", iface.Name, err)
			continue
		}
		active++
		go func(con connection.UDPConn) {
			errs <- forwardPackets(con, targetAddress)
		}(con)
	}
	if active == 0 {
		os.Exit(1)
	}
	if err := <-errs; err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func forwardPackets(con connection.UDPConn, target netip.AddrPort) error {
	buffer := make([]byte, 65535)
	for {
		read, _, err := con.ReadFromUDPAddrPort(buffer)
		if err != nil {
			return fmt.Errorf("read forwarded packet: %w", err)
		}
		written, err := con.WriteToUDPAddrPort(buffer[:read], target)
		if err != nil {
			return fmt.Errorf("forward packet to %s: %w", target, err)
		}
		if written != read {
			return fmt.Errorf(
				"forward packet to %s: %w",
				target,
				io.ErrShortWrite,
			)
		}
	}
}
