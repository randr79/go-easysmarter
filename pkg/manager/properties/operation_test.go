package properties

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/randr79/go-easysmarter/internal/tlv"
)

func TestCableTestResponseContent(t *testing.T) {
	value := []byte{3, byte(CableTestResultNormal)}
	value = binary.BigEndian.AppendUint32(value, 42)

	got, err := (CableTest{Port: 3}).ResponseContent([]tlv.TLV{{
		Type:  16896,
		Value: value,
	}})
	if err != nil {
		t.Fatalf("ResponseContent() error = %v", err)
	}
	if got.Port != 3 {
		t.Errorf("Port = %d, want 3", got.Port)
	}
	if got.Result == nil {
		t.Fatal("Result = nil, want decoded result")
	}
	if got.Result.State != CableTestResultNormal {
		t.Errorf("Result.State = %d, want %d", got.Result.State, CableTestResultNormal)
	}
	if got.Result.Distance != 42 {
		t.Errorf("Result.Distance = %d, want 42", got.Result.Distance)
	}
}

func TestCableTestRequestContent(t *testing.T) {
	content := (CableTest{Port: 3}).RequestContent()
	if len(content) != 1 {
		t.Fatalf("RequestContent() returned %d TLVs, want 1", len(content))
	}
	want := []byte{3, byte(CableTestResultNormal), 0, 0, 0, 0}
	if got := content[0].Value; string(got) != string(want) {
		t.Errorf("RequestContent() value = %v, want %v", got, want)
	}
}

func TestCableTestResponseContentRejectsUnexpectedPort(t *testing.T) {
	value := []byte{2, byte(CableTestResultNormal)}
	value = binary.BigEndian.AppendUint32(value, 42)

	_, err := (CableTest{Port: 3}).ResponseContent([]tlv.TLV{{
		Type:  16896,
		Value: value,
	}})
	if err == nil {
		t.Fatal("ResponseContent() succeeded, want error")
	}
	if !strings.Contains(err.Error(), "does not match requested port") {
		t.Fatalf("ResponseContent() error = %q, want port mismatch", err)
	}
}

func TestCableTestResponseContentRejectsInvalidPayload(t *testing.T) {
	_, err := (CableTest{Port: 3}).ResponseContent([]tlv.TLV{{
		Type:  16896,
		Value: []byte{3, byte(CableTestResultNormal)},
	}})
	if err == nil {
		t.Fatal("ResponseContent() succeeded, want error")
	}
}

func TestReadConfigResponseContentRejectsAmbiguousResponse(t *testing.T) {
	data := []tlv.TLV{
		{Type: 768, Value: []byte{1}},
		{Type: 768, Value: []byte{2}},
	}
	if _, err := (ReadConfig{}).ResponseContent(data); err == nil {
		t.Fatal("ResponseContent() succeeded, want error")
	}

	if _, err := (ReadConfig{}).ResponseContent(nil); err == nil {
		t.Fatal("ResponseContent() succeeded for missing TLV, want error")
	}
}

func TestNeverDoesNotExpectResponse(t *testing.T) {
	if (Never{}).ExpectsResponse() {
		t.Fatal("Never.ExpectsResponse() = true, want false")
	}
}
