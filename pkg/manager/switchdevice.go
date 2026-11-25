package manager

import (
	"context"
	"net/netip"
	"sync"
	"time"

	"github.com/randr79/go-easysmarter/internal/tlv"
	"github.com/randr79/go-easysmarter/internal/transport"
	"github.com/randr79/go-easysmarter/pkg/manager/properties"
)

type SwitchDevice struct {
	mu           sync.RWMutex
	sendMu       sync.Mutex
	rsaMu        sync.Mutex
	sessionMu    sync.Mutex
	mac          transport.MACAddress
	lastAddress  *netip.AddrPort
	token        uint16
	lastSend     time.Time
	rsaAttempted bool
}

func newSwitchDevice(mac transport.MACAddress) *SwitchDevice {
	return &SwitchDevice{mac: mac}
}

func (s *SwitchDevice) address() *netip.AddrPort {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.lastAddress == nil {
		return nil
	}
	address := *s.lastAddress
	return &address
}

func (s *SwitchDevice) setAddress(address *netip.AddrPort) {
	if s == nil || address == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value := *address
	s.lastAddress = &value
}

func (s *SwitchDevice) sessionToken() uint16 {
	if s == nil {
		return 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.token
}

func (s *SwitchDevice) setSessionToken(token uint16) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
}

func (s *SwitchDevice) lastSent() time.Time {
	if s == nil {
		return time.Time{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastSend
}

func (s *SwitchDevice) setLastSent(sent time.Time) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastSend = sent
}

func (s *SwitchDevice) attemptedRSA() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rsaAttempted
}

func (s *SwitchDevice) setAttemptedRSA(attempted bool) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rsaAttempted = attempted
}

func (s *SwitchDevice) resetDiscoveryState() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = 0
	s.lastSend = time.Time{}
	s.rsaAttempted = false
}

type RequestCodeProvider interface {
	RequestCode() uint16
}
type RRContentProvider[R any] interface {
	RequestContent() []tlv.TLV
	ResponseContent([]tlv.TLV) (R, error)
}

type responseExpectation interface {
	ExpectsResponse() bool
}

type responseTypeProvider interface {
	ResponseType() uint16
}

func Read[T RequestCodeProvider](ctx context.Context, sw *SwitchDevice, mgr Manager) (*T, error) {
	var z T

	if res, ip, err := mgr.Get(ctx, []tlv.TLV{{Type: z.RequestCode()}}, sw); err != nil {
		return nil, err
	} else if result, err := properties.StructOf[T](res); err != nil {
		return nil, err
	} else {
		sw.setAddress(ip)
		return result, nil
	}
}

func Write[R any, T RRContentProvider[R]](ctx context.Context, sw *SwitchDevice, mgr Manager, content T) (*R, error) {
	var result R
	expectation, hasExpectation := any(result).(responseExpectation)
	awaitResponse := !hasExpectation || expectation.ExpectsResponse()
	var responseType uint16
	if provider, ok := any(content).(responseTypeProvider); ok {
		responseType = provider.ResponseType()
	}
	res, ip, err := mgr.Post(ctx, content.RequestContent(), sw, awaitResponse, 0, responseType)
	if err != nil {
		return nil, err
	}
	if !awaitResponse {
		return &result, nil
	}
	if result, err = content.ResponseContent(res); err != nil {
		return nil, err
	}
	sw.setAddress(ip)
	return &result, nil
}
