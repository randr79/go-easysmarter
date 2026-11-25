package transport

import (
	"encoding/json"
	"fmt"
)

//go:generate stringer -type=StatusCode -trimprefix=StatusCode
type StatusCode uint32

func (s StatusCode) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *StatusCode) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	for i := 0; i <= 65535; i++ {
		sc := StatusCode(i)
		if sc.String() == str {
			*s = sc
		}
	}
	return fmt.Errorf("invalid status `%s`", str)
}

const (
	StatusCodeSuccess StatusCode = 0

	StatusCodeUnsupported StatusCode = 65535 - 2

	StatusCodeRsaSuccess           StatusCode = 4098 //0x1002
	StatusCodeInvalidRequest       StatusCode = 3
	StatusCodeIncorrectOldPassword StatusCode = 5
	StatusCodeInvalidCredentials   StatusCode = 7
)
