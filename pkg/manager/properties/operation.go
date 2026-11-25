package properties

import (
	"encoding/binary"
	"fmt"

	"github.com/randr79/go-easysmarter/internal/tlv"
)

type Never struct{}

func (Never) ExpectsResponse() bool { return false }

type Reboot struct {
	SaveConfig bool
}

func (Reboot) ResponseContent([]tlv.TLV) (Never, error) { return Never{}, nil }
func (r Reboot) RequestContent() []tlv.TLV {
	var b byte
	if r.SaveConfig {
		b = 1
	}
	return []tlv.TLV{{
		Type:  773,
		Value: []byte{b},
	}}
}

type FactoryReset struct {
	Parameters struct{}
	Response   Never
}

func (FactoryReset) ResponseContent([]tlv.TLV) (Never, error) { return Never{}, nil }
func (FactoryReset) RequestContent() []tlv.TLV {
	return []tlv.TLV{{
		Type: 1280,
	}}
}

type ReadConfig struct {
	Parameters struct{}
	Response   []byte `tlv:"768"`
}

func (ReadConfig) ResponseContent(data []tlv.TLV) ([]byte, error) {
	return responseValue(data, 768)
}

func (ReadConfig) RequestContent() []tlv.TLV {
	return []tlv.TLV{{
		Type: 768,
	}}
}

func (ReadConfig) ResponseType() uint16 { return 768 }

type WriteConfig struct {
	Data []byte
}

func (WriteConfig) ResponseContent([]tlv.TLV) (Never, error) { return Never{}, nil }
func (w WriteConfig) RequestContent() []tlv.TLV {
	return []tlv.TLV{{
		Type:  769,
		Value: w.Data,
	}}
}

type RebootToFirmwareUpgradeMode struct{}

func (RebootToFirmwareUpgradeMode) ResponseContent([]tlv.TLV) (Never, error) {
	return Never{}, nil
}

func (w RebootToFirmwareUpgradeMode) RequestContent() []tlv.TLV {
	return []tlv.TLV{{
		Type: 1536,
	}}
}

type CableTestResult byte

const (
	CableTestResultNoCable   CableTestResult = 0
	CableTestResultNormal    CableTestResult = 1
	CableTestResultOpen      CableTestResult = 2
	CableTestResultShort     CableTestResult = 3
	CableTestResultOpenShort CableTestResult = 4
	CableTestResultCrossTalk CableTestResult = 5
)

type CableTestResultData struct {
	State    CableTestResult
	Distance uint32
}

type CableTest struct {
	Port   uint8
	Result *CableTestResultData
}

func (c CableTest) ResponseContent(data []tlv.TLV) (CableTest, error) {
	value, err := responseValue(data, 16896)
	if err != nil {
		return CableTest{}, err
	}

	var response struct {
		Port     uint8
		State    CableTestResult
		Distance uint32
	}
	used, err := binary.Decode(value, binary.BigEndian, &response)
	if err != nil {
		return CableTest{}, fmt.Errorf("decode cable test response: %w", err)
	}
	if used != len(value) {
		return CableTest{}, fmt.Errorf("decode cable test response: used %d of %d bytes", used, len(value))
	}
	if response.Port != c.Port {
		return CableTest{}, fmt.Errorf(
			"cable test response port %d does not match requested port %d",
			response.Port,
			c.Port,
		)
	}

	c.Result = &CableTestResultData{
		State:    response.State,
		Distance: response.Distance,
	}
	return c, nil
}

func (w CableTest) RequestContent() []tlv.TLV {
	return []tlv.TLV{{
		Type:  16896,
		Value: []byte{w.Port, byte(CableTestResultNormal), 0, 0, 0, 0},
	}}
}

func (CableTest) ResponseType() uint16 { return 16896 }

type UpdateCredentials struct {
	CurrentPassword string `tlv:"514"`
	NewUserName     string `tlv:"513"`
	NewPassword     string `tlv:"515"`
}

func (UpdateCredentials) ResponseContent([]tlv.TLV) (Never, error) {
	return Never{}, nil
}

func (w UpdateCredentials) RequestContent() []tlv.TLV {
	return []tlv.TLV{
		{Type: 514, Value: append([]byte(w.CurrentPassword), 0)},
		{Type: 513, Value: append([]byte(w.NewUserName), 0)},
		{Type: 515, Value: append([]byte(w.NewPassword), 0)},
	}
}

func responseValue(data []tlv.TLV, typeID uint16) ([]byte, error) {
	var value []byte
	found := false
	types := make([]uint16, 0, len(data))
	for _, item := range data {
		types = append(types, item.Type)
		if item.Type != typeID {
			continue
		}
		if found {
			return nil, fmt.Errorf("multiple response TLVs for type %d", typeID)
		}
		value = item.Value
		found = true
	}
	if !found {
		return nil, fmt.Errorf("response is missing TLV type %d (got %v)", typeID, types)
	}
	return value, nil
}
