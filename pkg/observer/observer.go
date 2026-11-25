package observer

import (
	"context"
	"errors"
	"fmt"
	"net/netip"

	"github.com/randr79/go-easysmarter/internal/connection"
	"github.com/randr79/go-easysmarter/internal/crypt/rc4"
	"github.com/randr79/go-easysmarter/internal/crypt/rsa"
	"github.com/randr79/go-easysmarter/internal/misc"
	"github.com/randr79/go-easysmarter/internal/tlv"
	"github.com/randr79/go-easysmarter/internal/transport"
	"github.com/randr79/go-easysmarter/pkg"
)

type Header = transport.Header

type TlvMessage struct {
	Header
	Content []tlv.TLV
}

// Decode converts the message's wire TLVs into JSON-friendly values.
func (msg TlvMessage) Decode() (DecodedTLVs, error) {
	return DecodeTLVs(msg.Content)
}

type MsgHandler func(msg TlvMessage, address netip.AddrPort, port uint16) error

type observer struct {
	config    pkg.Config
	keyMap    *misc.SyncMap[transport.MACAddress, rc4.RC4Key]
	onmessage MsgHandler
}

type Observer interface {
	Observe(context.Context) error
}

func NewObserver(
	config pkg.Config,
	onmessage MsgHandler,
) Observer {
	return &observer{
		config:    config,
		keyMap:    misc.NewSyncMap(map[transport.MACAddress]rc4.RC4Key{}),
		onmessage: onmessage,
	}
}

func (obs *observer) handle(msg *transport.Message, address netip.AddrPort, port uint16) error {
	tlvs, err := tlv.Decode(msg.Body)
	if err != nil {
		return err
	} else {
		for _, v := range tlvs {
			if v.Type == 528 {
				k, err := rsa.DecodeTLV528Value(v.Value)
				if err != nil {
					return fmt.Errorf("decode RSA challenge: %w", err)
				}
				m, err := obs.config.RSA.Decrypt(k)
				if err != nil {
					return fmt.Errorf("decrypt RSA challenge: %w", err)
				}
				r, err := rc4.NewRC4Key(m)
				if err != nil {
					return fmt.Errorf("create negotiated RC4 key: %w", err)
				}
				obs.keyMap.Set(msg.SwitchMac, *r)
			}
		}
	}
	if obs.onmessage == nil {
		return nil
	}
	return obs.onmessage(TlvMessage{Header: msg.Header, Content: tlvs}, address, port)
}

func (obs *observer) Observe(ctx context.Context) error {
	cctx, can := context.WithCancel(ctx)
	defer can()

	errs := make(chan error, 2)
	for _, port := range []uint16{connection.PortSwitch, connection.PortManager} {
		if c, err := connection.NewUDPConn(obs.config.Network.Interface, port); err != nil {
			return err
		} else {
			go func(c connection.UDPConn, port uint16) {
				workflow := transport.NewWorkflow(obs.config.RC4, obs.keyMap, func(msg *transport.Message, address netip.AddrPort) error {
					err := obs.handle(msg, address, port)
					if err != nil {
						select {
						case errs <- err:
						default:
						}
					}
					return err
				})
				if err := connection.Listen(cctx, c, workflow); err != nil && cctx.Err() == nil {
					select {
					case errs <- err:
					default:
					}
				}
			}(c, port)
		}
	}

	select {
	case <-cctx.Done():
		if errors.Is(cctx.Err(), context.Canceled) {
			return nil
		}
		return cctx.Err()
	case err := <-errs:
		return err
	}
}
