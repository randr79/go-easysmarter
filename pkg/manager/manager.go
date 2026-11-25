package manager

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/netip"
	"sync"
	"time"

	"github.com/randr79/go-easysmarter/internal/connection"
	"github.com/randr79/go-easysmarter/internal/crypt/rc4"
	"github.com/randr79/go-easysmarter/internal/crypt/rsa"
	"github.com/randr79/go-easysmarter/internal/misc"
	"github.com/randr79/go-easysmarter/internal/tlv"
	"github.com/randr79/go-easysmarter/internal/transport"
	"github.com/randr79/go-easysmarter/pkg"
	"github.com/randr79/go-easysmarter/pkg/manager/properties"
)

const (
	defaultTimeout     = 5 * time.Second
	defaultPostTimeout = 25 * time.Second
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrTimeout = errors.New("request timeout")

type StatusError struct {
	Status transport.StatusCode
}

func (e StatusError) Error() string {
	return fmt.Sprintf("request failed with status %d (%s)", e.Status, e.Status.String())
}

type msgAddr struct {
	msg  transport.Message
	addr netip.AddrPort
}

type reqHandler func(msg transport.Message, address netip.AddrPort) error

type Manager interface {
	Credentials(sw *SwitchDevice) (*properties.UserPassword, error)
	Discover(ctx context.Context, duration time.Duration) ([]DiscoveredSwitch, error)
	Get(ctx context.Context, content []tlv.TLV, sw *SwitchDevice) ([]tlv.TLV, *netip.AddrPort, error)
	MAC() transport.MACAddress
	Post(ctx context.Context, content []tlv.TLV, sw *SwitchDevice, awaitResponse bool, timeout time.Duration, responseType uint16) ([]tlv.TLV, *netip.AddrPort, error)
	Run(ctx context.Context) error
	Send(msg transport.Message, to netip.AddrPort) error
}

type manager struct {
	mu             sync.Mutex
	cfg            pkg.Config
	myMac          transport.MACAddress
	reqSeq         Sequencer
	sender         reqHandler
	handlers       *misc.SyncMap[uint16, reqHandler]
	keyMap         *misc.SyncMap[transport.MACAddress, rc4.RC4Key]
	switches       *misc.SyncMap[transport.MACAddress, *SwitchDevice]
	requestTimeout time.Duration
	sendInterval   time.Duration
	listenErr      error
}

func NewManager(cfg pkg.Config, requestTimeout time.Duration) (Manager, error) {
	if len(cfg.Network.Interface.HardwareAddr) != 6 {
		return nil, fmt.Errorf("invalid hardware address, hardware addres needs to be a 6 byte mac")
	}

	if requestTimeout == 0 {
		requestTimeout = defaultTimeout
	}

	c := &manager{
		cfg:            cfg,
		myMac:          transport.MACAddress(cfg.Network.Interface.HardwareAddr),
		keyMap:         misc.NewSyncMap(map[transport.MACAddress]rc4.RC4Key{}),
		handlers:       misc.NewSyncMap(make(map[uint16]reqHandler)),
		switches:       misc.NewSyncMap(make(map[transport.MACAddress]*SwitchDevice)),
		requestTimeout: requestTimeout,
		sendInterval:   time.Second,
	}
	//start at a random number
	c.reqSeq.index = uint16(rand.Uint32())
	return c, nil
}

func (m *manager) device(mac transport.MACAddress) *SwitchDevice {
	return m.switches.GetFunc(mac, func() *SwitchDevice {
		return newSwitchDevice(mac)
	})
}

func (m *manager) setSender(sendFunc reqHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sender = sendFunc
}

func (m *manager) getSender() (reqHandler, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sender, m.listenErr
}

func (m *manager) Run(ctx context.Context) error {
	if conn, err := connection.NewUDPConn(m.cfg.Network.Interface, connection.PortManager); err != nil {
		return err
	} else {
		work := transport.NewWorkflow(m.cfg.RC4, m.keyMap, m.dispatch)
		m.setSender(work.Send)
		m.setListenerError(nil)
		go func() {
			if err := connection.Listen(ctx, conn, work); err != nil {
				m.setListenerError(err)
			}
		}()
	}
	return nil
}

func (m *manager) setListenerError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listenErr = err
	if err != nil {
		m.sender = nil
	}
}

func (m *manager) dispatch(msg *transport.Message, address netip.AddrPort) error {
	if msg == nil {
		return fmt.Errorf("no message?")
	} else if handler, ok := m.handlers.Get(msg.RequestId); !ok {
		return fmt.Errorf("unknown request id")
	} else {
		sw := m.device(msg.SwitchMac)
		sw.setAddress(&address)
		sw.setSessionToken(msg.TokenId)
		return handler(*msg, address)
	}
}

func (m *manager) Credentials(sw *SwitchDevice) (*properties.UserPassword, error) {
	if creds := m.cfg.Credentials.Get(sw.mac.String()); creds == nil {
		return nil, fmt.Errorf("no credentials for %s", sw.mac.String())
	} else {
		return &properties.UserPassword{
			Username: creds.Username,
			Password: creds.Password,
		}, nil
	}
}

func (m *manager) MAC() transport.MACAddress {
	return m.myMac
}

func (m *manager) requestHeader(method transport.Method, sw *SwitchDevice, token uint16) transport.Header {
	return transport.Header{
		Method:    method,
		SwitchMac: sw.mac,
		ClientMac: m.MAC(),
		RequestId: m.reqSeq.Next(),
		TokenId:   token,
	}
}

func broadcastAddress() netip.AddrPort {
	return netip.AddrPortFrom(
		netip.AddrFrom4([4]byte{255, 255, 255, 255}),
		connection.PortSwitch,
	)
}

func (m *manager) Send(msg transport.Message, to netip.AddrPort) error {
	if msg.SwitchMac != (transport.MACAddress{}) {
		sw := m.device(msg.SwitchMac)
		sw.sendMu.Lock()
		defer sw.sendMu.Unlock()
		last := sw.lastSent()
		if wait := m.sendInterval - time.Since(last); !last.IsZero() && wait > 0 {
			time.Sleep(wait)
		}
		sw.setLastSent(time.Now())
	}

	send, listenErr := m.getSender()
	if listenErr != nil {
		return fmt.Errorf("listener stopped: %w", listenErr)
	}
	if send == nil {
		return fmt.Errorf("not connected")
	}
	return send(msg, to)
}

type DiscoveredSwitch struct {
	Switch *SwitchDevice
	Info   *properties.SystemInfo
	Error  error
}

func (m *manager) Discover(ctx context.Context, duration time.Duration) ([]DiscoveredSwitch, error) {
	reqId := m.reqSeq.Next()
	cctx, can := context.WithTimeout(ctx, duration)
	stop := func() {
		can()
		m.handlers.Del(reqId)
	}
	defer stop()

	switches := misc.NewSyncMap(map[transport.MACAddress]msgAddr{})

	m.handlers.Set(reqId, func(msg transport.Message, srcAddress netip.AddrPort) error {
		switches.Set(msg.SwitchMac, msgAddr{msg: msg, addr: srcAddress})
		return nil
	})

	toAddr := broadcastAddress()
	content, _ := tlv.Encode(nil)
	req := transport.Message{
		Header: transport.Header{
			Method:    0,
			ClientMac: m.myMac,
			RequestId: reqId,
			Status:    0,
			TokenId:   0,
		},
		Body: content,
	}
	for _, sw := range m.switches.Items() {
		sw.resetDiscoveryState()
	}
	m.keyMap.ReplaceAll(map[transport.MACAddress]rc4.RC4Key{})
	if err := m.Send(req, toAddr); err != nil {
		return nil, err
	}
	<-cctx.Done()
	items := switches.Items()
	out := make([]DiscoveredSwitch, len(items))
	i := 0
	for mac, item := range items {
		swDevice := m.device(mac)
		swDevice.setAddress(&item.addr)
		sw := DiscoveredSwitch{
			Switch: swDevice,
		}
		if tlvs, err := tlv.Decode(item.msg.Body); err != nil {
			//might just be noise, wait for more
			sw.Error = err
		} else if si, err := properties.StructOf[properties.SystemInfo](tlvs); err != nil {
			//might just be noise, wait for more
			sw.Error = err
		} else {
			sw.Info = si
		}
		out[i] = sw
		i += 1
	}

	return out, nil
}

func (m *manager) Get(ctx context.Context, content []tlv.TLV, sw *SwitchDevice) ([]tlv.TLV, *netip.AddrPort, error) {
	if err := m.ensureRSAKey(ctx, sw, defaultPostTimeout); err != nil {
		return nil, nil, err
	}
	sw = m.device(sw.mac)
	_, c, a, e := m.roundtrip(
		ctx,
		m.requestHeader(transport.MethodGetRequest, sw, sw.sessionToken()),
		content,
		nil,
		sw.address(),
		true,
		m.requestTimeout,
	)
	return c, a, e
}

func (m *manager) Post(ctx context.Context, content []tlv.TLV, sw *SwitchDevice, awaitResponse bool, timeout time.Duration, responseType uint16) ([]tlv.TLV, *netip.AddrPort, error) {
	sw = m.device(sw.mac)
	sw.sessionMu.Lock()
	defer sw.sessionMu.Unlock()

	if timeout == 0 {
		timeout = defaultPostTimeout
	}

	creds, err := m.Credentials(sw)
	if err != nil {
		return nil, nil, err
	}

	tok, err := m.ensureSession(ctx, sw, creds, timeout)
	if err != nil {
		return nil, nil, err
	}
	_, c, a, e := m.roundtrip(
		ctx,
		m.requestHeader(transport.MethodPostRequest, sw, tok),
		content,
		creds,
		sw.address(),
		awaitResponse,
		timeout,
		responseType,
	)
	if e != nil {
		return c, a, fmt.Errorf("post operation: %w", e)
	}
	return c, a, nil
}

func (m *manager) ensureSession(ctx context.Context, sw *SwitchDevice, creds *properties.UserPassword, timeout time.Duration) (uint16, error) {
	if token := sw.sessionToken(); token != 0 {
		return token, nil
	}
	if err := m.ensureRSAKey(ctx, sw, timeout); err != nil {
		return 0, err
	}
	token, err := m.startSession(ctx, sw)
	if err != nil {
		return 0, fmt.Errorf("start session: %w", err)
	}
	_, _, _, err = m.roundtrip(
		ctx,
		m.requestHeader(transport.MethodPostRequest, sw, token),
		nil,
		creds,
		sw.address(),
		true,
		timeout,
	)
	if err != nil {
		return 0, fmt.Errorf("login: %w", err)
	}
	if token = sw.sessionToken(); token == 0 {
		return 0, fmt.Errorf("login did not provide a token for switchdevice at mac %s", sw.mac.String())
	}
	return token, nil
}

func (m *manager) invalidateSession(mac transport.MACAddress) {
	m.device(mac).setSessionToken(0)
}

func (m *manager) startSession(ctx context.Context, sw *SwitchDevice) (uint16, error) {
	reqses := []tlv.TLV{{Type: properties.StartSession{}.RequestCode()}}
	if _, _, err := m.Get(ctx, reqses, sw); err != nil {
		return 0, err
	}
	tok := m.device(sw.mac).sessionToken()
	if tok == 0 {
		return 0, fmt.Errorf("response did not provide a token for switchdevice at mac %s", sw.mac.String())
	}
	return tok, nil
}

func (m *manager) ensureRSAKey(ctx context.Context, sw *SwitchDevice, timeout time.Duration) error {
	sw = m.device(sw.mac)
	sw.rsaMu.Lock()
	defer sw.rsaMu.Unlock()

	if sw.attemptedRSA() {
		return nil
	}
	sw.setAttemptedRSA(true)
	if err := m.negotiateRSA8Key(ctx, sw, timeout); err != nil {
		sw.setAttemptedRSA(false)
		return err
	}
	return nil
}

func (m *manager) negotiateRSA8Key(ctx context.Context, sw *SwitchDevice, timeout time.Duration) error {
	key8, err := rsa.NewKey8()
	if err != nil {
		return err
	}
	rc4Key, err := rc4.NewRC4Key(key8[:])
	if err != nil {
		return fmt.Errorf("create session key: %w", err)
	}
	encryptedKey, err := m.cfg.RSA.Encrypt(key8[:])
	if err != nil {
		return fmt.Errorf("encrypt session key: %w", err)
	}
	encodedKey, err := rsa.EncodeTLV528Value(encryptedKey)
	if err != nil {
		return fmt.Errorf("encode RSA challenge: %w", err)
	}
	body, err := tlv.Encode([]tlv.TLV{{
		Type:  528,
		Value: encodedKey,
	}})
	if err != nil {
		return fmt.Errorf("encode RSA challenge: %w", err)
	}

	requestHeader := m.requestHeader(transport.MethodPostRequest, sw, 0)
	requestID := requestHeader.RequestId
	responses := make(chan transport.Message, 1)
	m.handlers.Set(requestID, func(msg transport.Message, _ netip.AddrPort) error {
		select {
		case responses <- msg:
		default:
		}
		return nil
	})
	defer m.handlers.Del(requestID)

	dest := m.device(sw.mac).address()
	if dest == nil {
		address := broadcastAddress()
		dest = &address
	}
	request := transport.Message{
		Header: requestHeader,
		Body:   body,
	}
	if err := m.Send(request, *dest); err != nil {
		return fmt.Errorf("send RSA challenge: %w", err)
	}
	m.keyMap.Set(sw.mac, *rc4Key)

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case response := <-responses:
		if response.Status == transport.StatusCodeUnsupported ||
			response.Status == transport.StatusCode(0xfffffffe) {
			m.keyMap.Del(sw.mac)
			return nil
		}
		if response.Status != transport.StatusCodeRsaSuccess {
			m.keyMap.Del(sw.mac)
			return fmt.Errorf("RSA key negotiation failed with status %d (%s)", response.Status, response.Status.String())
		}
		return nil
	case <-ctx.Done():
		m.keyMap.Del(sw.mac)
		return ctx.Err()
	case <-timer.C:
		m.keyMap.Del(sw.mac)
		return nil
	}
}

func (m *manager) roundtrip(ctx context.Context, head transport.Header, content []tlv.TLV, auth *properties.UserPassword, dest *netip.AddrPort, expectResponse bool, timeout time.Duration, responseType ...uint16) (*transport.Header, []tlv.TLV, *netip.AddrPort, error) {
	if dest == nil {
		address := broadcastAddress()
		dest = &address
	}

	completed := make(chan struct{})
	var completeOnce sync.Once
	done := func() {
		completeOnce.Do(func() {
			close(completed)
		})
	}
	defer m.handlers.Del(head.RequestId)

	received := misc.NewSyncMap(make(map[uint16]msgAddr))
	if expectResponse {
		m.handlers.Set(head.RequestId, func(msg transport.Message, srcAddress netip.AddrPort) error {
			received.Set(msg.Fragment, msgAddr{msg: msg, addr: srcAddress})
			complete := msg.Fragment == 0
			if complete && msg.Status == transport.StatusCodeSuccess &&
				len(responseType) > 0 && responseType[0] != 0 {
				complete = false
				if content, err := tlv.Decode(msg.Body); err == nil {
					for _, item := range content {
						if item.Type == responseType[0] {
							complete = true
							break
						}
					}
				}
			}
			if complete {
				done()
			}
			return nil
		})
	}

	//fragment if needed
	fragments, err := tlv.Fragment(content)
	if err != nil {
		return nil, nil, nil, err
	}

	for i := len(fragments) - 1; i >= 0; i-- {
		payload := append(auth.RequestContent(), fragments[i]...)
		chunkHead := head
		chunkHead.Fragment = uint16(i)
		if body, err := tlv.Encode(payload); err != nil {
			return nil, nil, nil, err
		} else if err := m.Send(transport.Message{Header: chunkHead, Body: body}, *dest); err != nil {
			return nil, nil, nil, err
		}

	}

	if !expectResponse {
		return &head, nil, dest, nil
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var waitErr error
	select {
	case <-completed:
	case <-ctx.Done():
		waitErr = ctx.Err()
	case <-timer.C:
		waitErr = ErrTimeout
	}
	ri := received.Items()

	if first, ok := ri[0]; !ok {
		return nil, nil, nil, waitErr
	} else if first.msg.Status != transport.StatusCodeSuccess {
		if first.msg.Status == transport.StatusCodeInvalidCredentials {
			m.invalidateSession(first.msg.SwitchMac)
			return &first.msg.Header, nil, &first.addr, fmt.Errorf("%w: status %d", ErrInvalidCredentials, first.msg.Status)
		}
		return &first.msg.Header, nil, &first.addr, StatusError{Status: first.msg.Status}
	} else if len(ri) > 1 {
		return m.defragment(ri)
	} else if con, err := tlv.Decode(first.msg.Body); err != nil {
		return &first.msg.Header, nil, &first.addr, fmt.Errorf("invalid content: %w", err)
	} else {
		return &first.msg.Header, con, &first.addr, nil
	}
}

func (m *manager) defragment(responses map[uint16]msgAddr) (*transport.Header, []tlv.TLV, *netip.AddrPort, error) {
	joinedHeader := responses[0].msg.Header
	joinedBody := tlv.NewFragmentList()
	anyAddress := responses[0].addr
	for _, response := range responses {
		if joinedHeader.ClientMac != response.msg.ClientMac ||
			joinedHeader.SwitchMac != response.msg.SwitchMac ||
			joinedHeader.Method != response.msg.Method ||
			joinedHeader.RequestId != response.msg.RequestId ||
			joinedHeader.TokenId != response.msg.TokenId {
			return nil, nil, &response.addr, fmt.Errorf("mix & match fragments %#v vs %#v", joinedHeader, response.msg.Header)
		}
		joinedHeader.Status = max(joinedHeader.Status, response.msg.Status)
		joinedHeader.Fragment = max(joinedHeader.Fragment, response.msg.Fragment)

		if con, err := tlv.Decode(response.msg.Body); err != nil {
			return &response.msg.Header, nil, &response.addr, fmt.Errorf("mix & match fragments %#v vs %#v", joinedHeader, response.msg.Header)
		} else if cl := len(con); cl != 1 {
			return &response.msg.Header, nil, &response.addr, fmt.Errorf("fragmented responses must contain 1 tlv got %d", cl)
		} else {
			joinedBody.Assign(response.msg.Fragment, con[0])
		}
	}
	if content, err := joinedBody.Join(); err != nil {
		return &joinedHeader, nil, &anyAddress, err
	} else {
		return &joinedHeader, []tlv.TLV{content}, &anyAddress, nil
	}
}
