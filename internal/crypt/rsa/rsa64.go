package rsa

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
)

var (
	ErrInvalidKey   = errors.New("invalid RSA key")
	ErrInvalidValue = errors.New("RSA integer must be smaller than the modulus")
)

var (
	bigint0 big.Int = *(new(big.Int).SetUint64(0))
	bigint1 big.Int = *(new(big.Int).SetUint64(1))
)

type RSA64Key struct {
	Modulus         *big.Int
	PublicExponent  *big.Int
	PrivateExponent *big.Int
}

type InvalidDataSizeError [3]int

func (k InvalidDataSizeError) Error() string {
	return fmt.Sprintf("invalid input, length must be  %d <= `%d` <= %d", k[0], k[1], k[2])
}

func validRSA64Modulus(modulus *big.Int) bool {
	return modulus != nil && modulus.Cmp(&bigint1) > 0 && modulus.BitLen() <= 64
}

func (key RSA64Key) Encrypt(value []byte) (*big.Int, error) {
	if vl := len(value); vl != 8 {
		return nil, InvalidDataSizeError{vl, 8, 8}
	}
	if !validRSA64Modulus(key.Modulus) ||
		key.PublicExponent == nil || key.PublicExponent.Sign() <= 0 {
		return nil, ErrInvalidKey
	}
	bi := new(big.Int).SetUint64(binary.LittleEndian.Uint64(value[:]))
	if bi.Cmp(key.Modulus) >= 0 {
		return nil, ErrInvalidValue
	}

	return new(big.Int).Exp(bi, key.PublicExponent, key.Modulus), nil
}

func (key RSA64Key) Decrypt(value *big.Int) ([]byte, error) {
	if !validRSA64Modulus(key.Modulus) {
		return nil, ErrInvalidKey
	}
	if key.PrivateExponent == nil || key.PrivateExponent.Cmp(&bigint0) <= 0 {
		return nil, ErrInvalidKey
	}
	if value == nil || value.Sign() < 0 || value.Cmp(key.Modulus) >= 0 {
		return nil, ErrInvalidValue
	}
	res := new(big.Int).Exp(value, key.PrivateExponent, key.Modulus)
	return binary.LittleEndian.AppendUint64(nil, res.Uint64()), nil
}
