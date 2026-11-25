package observer

import (
	"net/netip"
	"testing"

	"github.com/randr79/go-easysmarter/internal/tlv"
	"github.com/randr79/go-easysmarter/internal/transport"
	"github.com/randr79/go-easysmarter/pkg"
)

func TestHandleRejectsMalformedRSAChallenge(t *testing.T) {
	obs := NewObserver(pkg.Config{}, nil).(*observer)
	body, err := tlv.Encode([]tlv.TLV{{Type: 528, Value: []byte{1}}})
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	err = obs.handle(&transport.Message{Body: body}, testAddr(), 29808)
	if err == nil {
		t.Fatal("handle() succeeded, want malformed RSA error")
	}
}

func testAddr() netip.AddrPort {
	return netip.AddrPortFrom(netip.AddrFrom4([4]byte{192, 0, 2, 1}), 29808)
}
