package connection

import (
	"context"
	"errors"
	"log"
	"net"
	"net/netip"
)

type Workflow interface {
	Disconnect()
	Connect(func(data []byte, addr netip.AddrPort) error)
	Handle(data []byte, addr netip.AddrPort) error
}

func Listen(
	ctx context.Context,
	udpconn UDPConn,
	workflow Workflow,
) error {
	cctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		//stop when context is done
		<-cctx.Done()
		workflow.Disconnect()
		_ = udpconn.Close()
	}()

	workflow.Connect(
		func(data []byte, addr netip.AddrPort) error {
			if _, err := udpconn.WriteToUDPAddrPort(data, addr); err != nil {
				return err
			}
			return nil
		},
	)

	msgBuffer := make([]byte, 65535)

	for {
		dataCount, addr, err := udpconn.ReadFromUDPAddrPort(msgBuffer)

		if err == nil {
			// packet received
		} else if errors.Is(err, ErrDeadlineExceeded) {
			log.Print(err)
			continue
		} else if errors.Is(err, net.ErrClosed) {
			return err
		} else if ConnectionBroken(err) {
			return err
		} else {
			log.Print(err)
			continue
		}

		packetAddr := netip.AddrPortFrom(addr.Addr().Unmap(), addr.Port())
		if err := workflow.Handle(append([]byte(nil), msgBuffer[:dataCount]...), packetAddr); err != nil {
			log.Printf("handling packet from %s: %v", packetAddr, err)
		}
	}
}
