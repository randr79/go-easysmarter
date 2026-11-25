package connection

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"

	"github.com/randr79/go-easysmarter/internal/connection/goos"
)

var ErrDeadlineExceeded = os.ErrDeadlineExceeded
var ConnectionBroken = goos.ConnectionBroken

type UnexpectedPacketConnTypeError struct {
	Got string
}

func (e UnexpectedPacketConnTypeError) Error() string {
	return fmt.Sprintf("*net.UDPConn cast failed for %s", e.Got)
}

// UDPConn is the subset of *net.UDPConn used by the transport, allowing test fakes.
type UDPConn interface {
	ReadFromUDPAddrPort([]byte) (int, netip.AddrPort, error)
	WriteToUDPAddrPort([]byte, netip.AddrPort) (int, error)
	Close() error
}

func NewUDPConn(iface net.Interface, port uint16) (UDPConn, error) {
	lc := net.ListenConfig{Control: goos.NewConnectionControl(iface)}
	conn, err := lc.ListenPacket(context.Background(), "udp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return nil, err
	}
	udpconn, ok := conn.(*net.UDPConn)
	if !ok {
		_ = conn.Close()
		return nil, UnexpectedPacketConnTypeError{Got: fmt.Sprintf("%T", conn)}
	}
	return udpconn, nil
}
