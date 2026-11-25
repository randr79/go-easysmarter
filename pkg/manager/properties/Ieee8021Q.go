package properties

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type VlanId uint16

func (v VlanId) Get() uint16 {
	return uint16(v)
}

func NewVlanId(vlan uint16) (VlanId, error) {
	if vlan == 0 || vlan > 4094 {
		return 0, fmt.Errorf("Invalid vlan value, vlans must be in the range 1-4096, not %d", vlan)
	}
	return VlanId(vlan), nil
}

type Ieee8021QVlanMembers struct {
	VlanID  VlanId
	Members PortMask
	Tagged  PortMask
	Name    string
}

func (i *Ieee8021QVlanMembers) UnmarshalBinary(data []byte) error {
	if dl := len(data); dl < 11 {
		return fmt.Errorf("need at least 11 bytes, got %d", dl)
	}
	i.VlanID = VlanId(binary.BigEndian.Uint16(data[0:2]))
	i.Members = PortMask(binary.BigEndian.Uint32(data[2:6]))
	i.Tagged = PortMask(binary.BigEndian.Uint32(data[6:10]))
	i.Name = string(bytes.SplitN(data[10:], []byte{0}, 2)[0])
	return nil
}

type Ieee8021QVlan struct {
	Enabled  bool                   `tlv:"8704"`
	Members  []Ieee8021QVlanMembers `tlv:"8705"`
	MaxVlans uint8                  `tlv:"8707" schema:"readonly"`
}

func (Ieee8021QVlan) RequestCode() uint16 { return 8704 }

type Ieee8021QNativeVlan struct {
	Port       uint8
	NativeVlan VlanId
}

type Ieee8021QPortNativeVlans struct {
	Ports    []Ieee8021QNativeVlan `tlv:"8706"`
	MaxVlans uint8                 `tlv:"8707" schema:"readonly"`
}

func (Ieee8021QPortNativeVlans) RequestCode() uint16 { return 8706 }
