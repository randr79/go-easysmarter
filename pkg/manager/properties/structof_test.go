package properties

import (
	"testing"

	"github.com/randr79/go-easysmarter/internal/tlv"
)

func TestStructOfRejectsUnassignedTLV(t *testing.T) {
	type value struct {
		Number uint16 `tlv:"10"`
	}
	if _, err := StructOf[value]([]tlv.TLV{{Type: 10, Value: []byte{0, 4}}, {Type: 11}}); err == nil {
		t.Fatal("StructOf() succeeded, want unassigned TLV error")
	}
}

func TestStructOfDecodesEmbeddedAndSliceFields(t *testing.T) {
	type record struct {
		Port uint8
	}
	type Nested struct {
		Count uint8 `tlv:"10"`
	}
	type value struct {
		Nested
		Records []record `tlv:"11"`
	}

	got, err := StructOf[value]([]tlv.TLV{
		{Type: 10, Value: []byte{2}},
		{Type: 11, Value: []byte{1}},
		{Type: 11, Value: []byte{2}},
	})
	if err != nil {
		t.Fatalf("StructOf() error = %v", err)
	}
	if got.Count != 2 {
		t.Errorf("Count = %d, want 2", got.Count)
	}
	if len(got.Records) != 2 || got.Records[0].Port != 1 || got.Records[1].Port != 2 {
		t.Errorf("Records = %#v, want ports 1 and 2", got.Records)
	}
}
