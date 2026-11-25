package properties

import "github.com/randr79/go-easysmarter/internal/tlv"

type StartSession struct{}

func (StartSession) RequestCode() uint16 { return 2305 }

type EndSession struct{}

func (*EndSession) RequestCode() uint16 { return 2304 }

type UserPassword struct {
	Username string `tlv:"512"`
	Password string `tlv:"514"`
}

func (up *UserPassword) RequestContent() []tlv.TLV {
	if up == nil {
		return []tlv.TLV{}
	}
	return []tlv.TLV{
		{Type: 512, Value: append([]byte(up.Username), 0)},
		{Type: 514, Value: append([]byte(up.Password), 0)},
	}
}
