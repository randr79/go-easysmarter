package main

import (
	"errors"
	"net/netip"
	"testing"
)

type packetConn struct {
	readData []byte
	readDone bool
	written  []byte
	target   netip.AddrPort
	writeErr error
	partial  bool
}

func (c *packetConn) ReadFromUDPAddrPort(buffer []byte) (int, netip.AddrPort, error) {
	if c.readDone {
		return 0, netip.AddrPort{}, errors.New("read done")
	}
	c.readDone = true
	return copy(buffer, c.readData), netip.AddrPort{}, nil
}

func (c *packetConn) WriteToUDPAddrPort(data []byte, target netip.AddrPort) (int, error) {
	c.written = append([]byte(nil), data...)
	c.target = target
	if c.partial {
		return len(data) - 1, nil
	}
	return len(data), c.writeErr
}

func (c *packetConn) Close() error { return nil }

func TestForwardPacketsUsesProvidedTarget(t *testing.T) {
	target := netip.MustParseAddrPort("192.0.2.10:29809")
	con := &packetConn{readData: []byte("packet")}

	err := forwardPackets(con, target)
	if err == nil {
		t.Fatal("forwardPackets() succeeded, want read termination error")
	}
	if got := string(con.written); got != "packet" {
		t.Errorf("forwarded data = %q, want packet", got)
	}
	if con.target != target {
		t.Errorf("forward target = %s, want %s", con.target, target)
	}
}

func TestForwardPacketsRejectsPartialWrite(t *testing.T) {
	con := &packetConn{
		readData: []byte("packet"),
		partial:  true,
	}

	err := forwardPackets(con, netip.MustParseAddrPort("192.0.2.10:29809"))
	if err == nil {
		t.Fatal("forwardPackets() succeeded, want partial-write error")
	}
}
