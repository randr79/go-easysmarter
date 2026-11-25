package manager

import (
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/randr79/go-easysmarter/internal/misc"
	"github.com/randr79/go-easysmarter/internal/transport"
)

func TestSendPacesEachSwitch(t *testing.T) {
	m := &manager{
		switches:     misc.NewSyncMap(make(map[transport.MACAddress]*SwitchDevice)),
		sendInterval: 50 * time.Millisecond,
	}
	var calls []time.Time
	var callsMu sync.Mutex
	m.setSender(func(transport.Message, netip.AddrPort) error {
		callsMu.Lock()
		defer callsMu.Unlock()
		calls = append(calls, time.Now())
		return nil
	})

	mac := transport.MACAddress{1, 2, 3, 4, 5, 6}
	start := make(chan struct{})
	var workers sync.WaitGroup
	for i := 0; i < 3; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			_ = m.Send(transport.Message{Header: transport.Header{SwitchMac: mac}}, netip.AddrPort{})
		}()
	}
	close(start)
	workers.Wait()

	callsMu.Lock()
	defer callsMu.Unlock()
	if len(calls) != 3 {
		t.Fatalf("Send() calls = %d, want 3", len(calls))
	}
	for i := 1; i < len(calls); i++ {
		if elapsed := calls[i].Sub(calls[i-1]); elapsed < m.sendInterval {
			t.Errorf("calls %d and %d separated by %s, want at least %s", i, i+1, elapsed, m.sendInterval)
		}
	}
}

func TestSwitchCopiesShareResponseState(t *testing.T) {
	m := &manager{
		handlers: misc.NewSyncMap(make(map[uint16]reqHandler)),
		switches: misc.NewSyncMap(make(map[transport.MACAddress]*SwitchDevice)),
	}
	mac := transport.MACAddress{1, 2, 3, 4, 5, 6}
	original := m.device(mac)
	copied := original

	const requestID = 42
	m.handlers.Set(requestID, func(transport.Message, netip.AddrPort) error {
		return nil
	})
	address := netip.MustParseAddrPort("192.0.2.10:29808")
	err := m.dispatch(&transport.Message{
		Header: transport.Header{
			RequestId: requestID,
			SwitchMac: mac,
			TokenId:   7,
		},
	}, address)
	if err != nil {
		t.Fatalf("dispatch() error = %v", err)
	}

	if got := copied.address(); got == nil || *got != address {
		t.Fatalf("copied switch address = %v, want %s", got, address)
	}
	if got := copied.sessionToken(); got != 7 {
		t.Errorf("copied switch token = %d, want 7", got)
	}
}
