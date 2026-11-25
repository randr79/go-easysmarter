package observer

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/randr79/go-easysmarter/internal/tlv"
)

func TestDecodeTLVsPreservesJSONShape(t *testing.T) {
	values, err := DecodeTLVs([]tlv.TLV{
		{Type: uint16(TypeModel), Value: []byte("TL-SG108E\x00")},
		{Type: uint16(TypeMacAddress), Value: []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
		{Type: uint16(TypePortMirroring), Value: []byte{
			1, 2, 0, 0, 0, 5, 0, 0, 0, 10,
		}},
		{Type: uint16(TypeReadConfig), Value: []byte{1, 2}},
	})
	if err != nil {
		t.Fatalf("DecodeTLVs() error = %v", err)
	}

	data, err := json.Marshal(values)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	const want = `[{"Type":"Model","Value":"TL-SG108E"},{"Type":"MacAddress","Value":"00:11:22:33:44:55"},{"Type":"PortMirroring","Value":{"Enabled":true,"MirrorPort":2,"IngressPortMask":[1,3],"EgressPortMask":[2,4]}},{"Type":"ReadConfig","Value":{"ConfigData":"AQI="}}]`
	if string(data) != want {
		t.Errorf("Marshal() = %s, want %s", data, want)
	}
}

func TestDecodeTLVsDecodesRSALimbsLittleEndian(t *testing.T) {
	values, err := DecodeTLVs([]tlv.TLV{{
		Type:  uint16(TypeRsaChallenge),
		Value: []byte{0x00, 0x04, 0x34, 0x12, 0x78, 0x56, 0xbc, 0x9a, 0xf0, 0xde},
	}})
	if err != nil {
		t.Fatalf("DecodeTLVs() error = %v", err)
	}
	challenge, ok := values[0].Value.(RsaChallenge)
	if !ok {
		t.Fatalf("Value type = %T, want RsaChallenge", values[0].Value)
	}
	want := []uint16{0x1234, 0x5678, 0x9abc, 0xdef0}
	for i := range want {
		if challenge.Limbs[i] != want[i] {
			t.Errorf("Limbs[%d] = %#04x, want %#04x", i, challenge.Limbs[i], want[i])
		}
	}
}

func TestDecodeTLVsRejectsMalformedRSAChallenge(t *testing.T) {
	_, err := DecodeTLVs([]tlv.TLV{{
		Type:  uint16(TypeRsaChallenge),
		Value: []byte{0x00, 0x04, 0x34},
	}})
	if err == nil {
		t.Fatal("DecodeTLVs() succeeded, want malformed limb count error")
	}
	if !strings.Contains(err.Error(), "invalid limb count") {
		t.Errorf("DecodeTLVs() error = %v, want invalid limb count", err)
	}
}

func TestDecodeTLVsRejectsUnknownType(t *testing.T) {
	_, err := DecodeTLVs([]tlv.TLV{{Type: 0xffff}})
	if err == nil {
		t.Fatal("DecodeTLVs() succeeded, want unknown TLV error")
	}
	if !strings.Contains(err.Error(), "unknown TLV type 65535") {
		t.Errorf("DecodeTLVs() error = %v, want unknown TLV type", err)
	}
}

func TestDecodeTLVsPreservesEmptyRequestValues(t *testing.T) {
	values, err := DecodeTLVs([]tlv.TLV{
		{Type: uint16(TypeLedEnabled)},
		{Type: uint16(TypePortSettings)},
		{Type: uint16(TypeGetToken)},
	})
	if err != nil {
		t.Fatalf("DecodeTLVs() error = %v", err)
	}
	if values[0].Value != false {
		t.Errorf("LedEnabled = %#v, want false", values[0].Value)
	}
	if _, ok := values[1].Value.(PortSettings); !ok {
		t.Errorf("PortSettings type = %T, want PortSettings", values[1].Value)
	}
	if _, ok := values[2].Value.(struct{}); !ok {
		t.Errorf("GetToken type = %T, want struct{}", values[2].Value)
	}
}

func TestTlvMessageDecode(t *testing.T) {
	msg := TlvMessage{Content: []tlv.TLV{{
		Type:  uint16(TypeModel),
		Value: []byte("TL-SG105E\x00"),
	}}}
	decoded, err := msg.Decode()
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got := decoded[0].Value; got != "TL-SG105E" {
		t.Errorf("Value = %#v, want TL-SG105E", got)
	}
}
