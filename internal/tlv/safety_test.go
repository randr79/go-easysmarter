package tlv

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestDecodeRejectsOversizedFragmentLength(t *testing.T) {
	data := make([]byte, 4)
	binary.BigEndian.PutUint16(data[0:2], 1)
	binary.BigEndian.PutUint16(data[2:4], 1401)
	_, err := Decode(data)
	if err == nil {
		t.Fatal("Decode() succeeded, want error")
	}
	var payloadErr InvalidPayloadError
	if !errors.As(err, &payloadErr) {
		t.Fatalf("Decode() error = %T, want InvalidPayloadError", err)
	}
}

func TestFragmentListIncompleteJoinIsReusable(t *testing.T) {
	fragments := NewFragmentList()
	fragments.Assign(1, TLV{Type: 1, Value: []byte{1}})

	var incomplete IncompleteListError
	if _, err := fragments.Join(); !errors.As(err, &incomplete) {
		t.Fatalf("first Join() error = %v, want IncompleteListError", err)
	}
	fragments.Assign(0, TLV{Type: 1, Value: []byte{2}})
	joined, err := fragments.Join()
	if err != nil {
		t.Fatalf("second Join() error = %v", err)
	}
	if got := string(joined.Value); got != "\x01\x02" {
		t.Fatalf("Join() value = %v, want [1 2]", joined.Value)
	}
}

func TestFragmentListCopiesValues(t *testing.T) {
	fragments := NewFragmentList()
	fragment := TLV{Type: 1, Value: []byte("value")}
	fragments.Assign(0, fragment)
	fragment.Value[0] = 'X'

	stored, err := fragments.Join()
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	if string(stored.Value) != "value" {
		t.Fatalf("stored value = %q, want value", stored.Value)
	}
}

func TestFragmentPreservesValueAcrossChunkOffsets(t *testing.T) {
	original := bytes.Repeat([]byte{1, 2, 3}, 500)
	original = append(original, 4)
	fragments, err := Fragment([]TLV{{Type: 7, Value: original}})
	if err != nil {
		t.Fatalf("Fragment() error = %v", err)
	}
	joined := NewFragmentList()
	for offset, group := range fragments {
		joined.Assign(uint16(offset), group[0])
	}
	value, err := joined.Join()
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	if !bytes.Equal(value.Value, original) {
		t.Fatal("fragment round trip changed value")
	}
}

func TestFragmentWireOrderCompletesOnFragmentZero(t *testing.T) {
	original := bytes.Repeat([]byte{1}, 2000)
	fragments, err := Fragment([]TLV{{Type: 7, Value: original}})
	if err != nil {
		t.Fatalf("Fragment() error = %v", err)
	}
	if len(fragments) != 2 {
		t.Fatalf("Fragment() returned %d fragments, want 2", len(fragments))
	}

	type wireFragment struct {
		offset uint16
		value  []byte
	}
	var wire []wireFragment
	for offset := len(fragments) - 1; offset >= 0; offset-- {
		wire = append(wire, wireFragment{
			offset: uint16(offset),
			value:  fragments[offset][0].Value,
		})
	}

	if wire[0].offset != 1 || !bytes.Equal(wire[0].value, original[:1000]) {
		t.Fatalf("first wire fragment = offset %d value[0] %d, want offset 1 and data[0:1000]", wire[0].offset, wire[0].value[0])
	}
	if wire[1].offset != 0 || !bytes.Equal(wire[1].value, original[1000:]) {
		t.Fatalf("final wire fragment = offset %d, want offset 0 and data[1000:2000]", wire[1].offset)
	}

	received := NewFragmentList()
	received.Assign(wire[0].offset, fragments[wire[0].offset][0])
	var incomplete IncompleteListError
	if _, err := received.Join(); !errors.As(err, &incomplete) {
		t.Fatalf("Join() with fragment 1 error = %v, want IncompleteListError", err)
	}
	received.Assign(wire[1].offset, fragments[wire[1].offset][0])
	joined, err := received.Join()
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	if !bytes.Equal(joined.Value, original) {
		t.Fatal("reassembled value differs from original")
	}
}
