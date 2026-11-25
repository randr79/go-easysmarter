package rsa

import (
	"math/big"
	"testing"
)

func TestNewKey8ReturnsPrintableKey(t *testing.T) {
	key, err := NewKey8()
	if err != nil {
		t.Fatalf("NewKey8() error = %v", err)
	}
	for _, b := range key {
		alphanumeric := b >= '0' && b <= '9' ||
			b >= 'A' && b <= 'Z' ||
			b >= 'a' && b <= 'z'
		if !alphanumeric {
			t.Fatalf("NewKey8() returned non-alphanumeric byte %x", b)
		}
	}
}

func TestEncodeTLV528ValueRejectsValuesOutsideUint64(t *testing.T) {
	oversized := new(big.Int).Lsh(big.NewInt(1), 64)
	for _, value := range []*big.Int{nil, big.NewInt(-1), oversized} {
		if _, err := EncodeTLV528Value(value); err == nil {
			t.Fatalf("EncodeTLV528Value(%v) succeeded", value)
		}
	}
}
