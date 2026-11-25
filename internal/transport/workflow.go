package transport

import (
	"errors"
	"fmt"
	"net/netip"
	"sync"

	"github.com/randr79/go-easysmarter/internal/crypt/rc4"
	"github.com/randr79/go-easysmarter/internal/misc"
)

var ErrNotConnected = errors.New("not connected")

type MessageHandler func(msg *Message, address netip.AddrPort) error

type Workflow struct {
	mu         sync.RWMutex
	defaultKey rc4.RC4Key
	keys       *misc.SyncMap[MACAddress, rc4.RC4Key]

	send     func([]byte, netip.AddrPort) error
	received MessageHandler
}

func (wf *Workflow) encode(msg Message, _ netip.AddrPort) ([]byte, error) {

	if key, ok := wf.keys.Get(MACAddress(msg.SwitchMac)); ok {
		return msg.encode(key)
	} else {
		return msg.encode(wf.defaultKey)
	}
}

func (wf *Workflow) decode(data []byte) (*Message, error) {
	var msg Message
	if err := msg.decode(wf.defaultKey, data); err == nil {
		//default key used for the device delete any custom key from before
		wf.keys.Del(msg.SwitchMac)
		return &msg, nil
	} else if !errors.Is(err, ErrIncorrectKey) {
		return nil, err
	}

	//default key, didn't work
	for mac, key := range wf.keys.Items() {
		if err := msg.decode(key, data); err == nil && msg.SwitchMac == mac {
			//mac match after dycrypting the payload; correct!
			return &msg, nil
		} else if err != nil && !errors.Is(err, ErrIncorrectKey) {
			return nil, err
		}
	}
	return nil, ErrNoKeyFound
}

func (s *Workflow) Disconnect() {
	s.Connect(nil)
}

func (s *Workflow) Handle(data []byte, addr netip.AddrPort) error {
	if s.received == nil {
		return fmt.Errorf("invalid receiver (nil)")
	} else if msg, err := s.decode(data); err != nil {
		return err
	} else if msg == nil {
		return fmt.Errorf("unreadable msg from %v (no such encryption key)", addr)
	} else {
		return s.received(msg, addr)
	}
}

func (s *Workflow) Connect(sender func([]byte, netip.AddrPort) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send = sender
}

func (s *Workflow) getSender() func([]byte, netip.AddrPort) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.send
}

func (s *Workflow) Send(msg Message, address netip.AddrPort) error {
	if sender := s.getSender(); sender == nil {
		return ErrNotConnected
	} else if data, err := s.encode(msg, address); err != nil {
		return err
	} else {
		return sender(data, address)
	}

}

func NewWorkflow(defaultKey rc4.RC4Key, deviceKeys *misc.SyncMap[MACAddress, rc4.RC4Key], receiver MessageHandler) *Workflow {
	return &Workflow{
		defaultKey: defaultKey,
		keys:       deviceKeys,
		received:   receiver,
	}

}
