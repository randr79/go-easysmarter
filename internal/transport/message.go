package transport

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/randr79/go-easysmarter/internal/crypt/rc4"
)

var ErrIncorrectKey = errors.New("transport: incorrect key used")
var ErrNoKeyFound = errors.New("transport: no matching key used")

type InvalidWireHeaderSizeError struct {
	Got  int
	Want int
}

func (e InvalidWireHeaderSizeError) Error() string {
	return fmt.Sprintf("failed to decode header, used %d bytes while %d bytes was expected", e.Got, e.Want)
}

type ContentLengthExceededError int

func (c ContentLengthExceededError) Error() string {
	return fmt.Sprintf("maximum content length exceeded, got %d while max is %d", c, maxContentLength)
}

const wireHeaderSize = 32
const maxContentLength int = int(^uint16(0)) - 32

type Message struct {
	Header
	Body []byte
}

// drop length, crc and flags and version
type Header struct {
	Method    Method
	SwitchMac MACAddress
	ClientMac MACAddress
	RequestId uint16
	Status    StatusCode
	Fragment  uint16
	TokenId   uint16
}

type wireHeader struct {
	Version   byte    // [0:1] 1 bytes      1
	Method    byte    // [1:2] 1 bytes      2
	SwitchMac [6]byte // [2:8] 6 bytes      3
	ClientMac [6]byte // [8:14] 6 bytes     9
	RequestId uint16  // [14:16] 2 bytes    15,16
	Status    uint32  // [16:20] 4 bytes    17,18,19,20
	Length    uint16  // [20:22] 2 bytes;   21,22 total message length
	Fragment  uint16  // [22:24] 2 bytes    23,24
	Flags     uint16  // [24:26] 2 bytes;   25,26 reserved; always zero
	TokenId   uint16  // [26:28] 2 bytes    27,28
	CRC       uint32  // [28:32] 4 bytes;   29 reserved; always zero
} //                    32 bytes

func (m *Message) decode(key rc4.RC4Key, data []byte) error {
	decoded := key.XORKey(data)
	wh := wireHeader{}
	if used, err := binary.Decode(decoded, binary.BigEndian, &wh); err != nil {
		return err
	} else if used != wireHeaderSize {
		return InvalidWireHeaderSizeError{Got: used, Want: wireHeaderSize}
	} else if wh.Version != 1 || int(wh.Length) > len(data) || wh.Method > 4 || wh.CRC != 0 || wh.Flags != 0 {
		return ErrIncorrectKey
	} else {
		m.Header = Header{
			Method:    Method(wh.Method),
			SwitchMac: wh.SwitchMac,
			ClientMac: wh.ClientMac,
			RequestId: wh.RequestId,
			Status:    StatusCode(wh.Status),
			Fragment:  wh.Fragment,
			TokenId:   wh.TokenId,
		}

		m.Body = decoded[wireHeaderSize:]
		return nil
	}
}

func (msg *Message) encode(key rc4.RC4Key) ([]byte, error) {

	wh := &wireHeader{
		Version:   1,
		Method:    byte(msg.Method),
		SwitchMac: msg.SwitchMac,
		ClientMac: msg.ClientMac,
		RequestId: msg.RequestId,
		Status:    uint32(msg.Status),
		Fragment:  msg.Fragment,
		Flags:     0,
		TokenId:   msg.TokenId,
		CRC:       0,
	}

	if cl := len(msg.Body); cl > maxContentLength {
		return nil, ContentLengthExceededError(cl)
	} else {
		wh.Length = uint16(cl + 32)
	}

	if data, err := binary.Append(nil, binary.BigEndian, wh); err != nil {
		return nil, err
	} else {
		return key.XORKey(append(data, msg.Body...)), nil
	}
}
