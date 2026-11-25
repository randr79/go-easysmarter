package rsa

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"fmt"
	"math/big"
)

func NewKey8() ([8]byte, error) {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	res := [8]byte{}
	limit := big.NewInt(int64(len(chars)))
	for i := range res {
		index, err := cryptorand.Int(cryptorand.Reader, limit)
		if err != nil {
			return res, fmt.Errorf("generate session key: %w", err)
		}
		res[i] = chars[index.Int64()]
	}
	return res, nil
}

func EncodeTLV528Value(value *big.Int) ([]byte, error) {
	if value == nil || value.Sign() < 0 || value.BitLen() > 64 {
		return nil, fmt.Errorf("encode TLV 528: invalid uint64 value")
	}
	return binary.LittleEndian.AppendUint64([]byte{0, 4}, value.Uint64()), nil
}

func DecodeTLV528Value(encoded []byte) (*big.Int, error) {
	if len(encoded) != 10 || binary.BigEndian.Uint16(encoded[0:2]) != 4 {
		return nil, fmt.Errorf("invalid input, input should be 10 bytes starting with `00 04` got `% 02x`", encoded)
	}
	return new(big.Int).SetUint64(
		binary.LittleEndian.Uint64(encoded[2:10]),
	), nil
}
