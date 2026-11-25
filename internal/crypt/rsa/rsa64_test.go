package rsa

import (
	"encoding/binary"
	"encoding/json"
	"math/big"
	"slices"
	"testing"
)

func TestJson(t *testing.T) {
	txt := `{
		"Modulus":16400000136700000189,
		"PublicExponent":  65537,
		"PrivateExponent": 13455672473792676021
	}`

	valuesA := RSA64Key{}
	if err := json.Unmarshal([]byte(txt), &valuesA); err != nil {
		t.Fatal(err)
	}
	valuesB := RSA64Key{
		Modulus:         (new(big.Int).SetUint64(16400000136700000189)),
		PublicExponent:  (new(big.Int).SetUint64(65537)),
		PrivateExponent: (new(big.Int).SetUint64(13455672473792676021)),
	}

	if valuesA.Modulus.Cmp(valuesB.Modulus) != 0 {
		t.Fatal("Modulus <> Modulus")
	}
	if valuesA.PublicExponent.Cmp(valuesB.PublicExponent) != 0 {
		t.Fatal("Modulus <> Modulus")
	}
	if valuesA.PrivateExponent.Cmp(valuesB.PrivateExponent) != 0 {
		t.Fatal("Modulus <> Modulus")
	}
}

func testRSA64Key() RSA64Key {
	return RSA64Key{
		Modulus:         (new(big.Int).SetUint64(16400000136700000189)),
		PublicExponent:  (new(big.Int).SetUint64(65537)),
		PrivateExponent: (new(big.Int).SetUint64(13455672473792676021)),
	}
}

func TestAsciiString(t *testing.T) {
	data := []byte{0x00, 0x04, 0xf0, 0xf6, 0x3c, 0xc2, 0x90, 0xc8, 0x1a, 0x9b}
	v, err := DecodeTLV528Value(data)
	if err != nil {
		t.Error(err)
	}
	if bi, err := testRSA64Key().Decrypt(v); err != nil {
		t.Error(err)
	} else if string(bi[:]) != "Wzxre7rc" {
		t.Errorf("bytes should have decoded to `Wzxre7rc` got `%s`", string(bi[:]))
	}
}
func TestBytesString(t *testing.T) {
	bi, err := testRSA64Key().Encrypt([]byte("Wzxre7rc"))
	if err != nil {
		t.Error(err)
	} else {
		enc, err := EncodeTLV528Value(bi)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Compare(enc, []byte{0x00, 0x04, 0xf0, 0xf6, 0x3c, 0xc2, 0x90, 0xc8, 0x1a, 0x9b}) != 0 {
			t.Errorf("bytes should have encoded to [00 04 f0 f6 3c c2 90 c8 1a 9b] got `% 02x`", enc)
		}
	}

}

func TestEncryptRejectsValueEqualToModulus(t *testing.T) {
	key := testRSA64Key()
	_, err := key.Encrypt(binary.LittleEndian.AppendUint64(nil, key.Modulus.Uint64()))
	if err != ErrInvalidValue {
		t.Fatalf("Encrypt() error = %v, want %v", err, ErrInvalidValue)
	}
}

func TestDecryptRejectsInvalidKeysAndValues(t *testing.T) {
	tests := []struct {
		name  string
		key   RSA64Key
		value *big.Int
		want  error
	}{
		{"missing modulus", RSA64Key{}, big.NewInt(1), ErrInvalidKey},
		{"oversized modulus", RSA64Key{Modulus: new(big.Int).Lsh(big.NewInt(1), 64), PrivateExponent: big.NewInt(1)}, big.NewInt(1), ErrInvalidKey},
		{"missing private exponent", RSA64Key{Modulus: big.NewInt(3)}, big.NewInt(1), ErrInvalidKey},
		{"nil value", testRSA64Key(), nil, ErrInvalidValue},
		{"negative value", testRSA64Key(), big.NewInt(-1), ErrInvalidValue},
		{"value equal to modulus", testRSA64Key(), testRSA64Key().Modulus, ErrInvalidValue},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := test.key.Decrypt(test.value)
			if err != test.want {
				t.Fatalf("Decrypt() error = %v, want %v", err, test.want)
			}
		})
	}
}
