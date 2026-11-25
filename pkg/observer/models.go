package observer

import (
	"encoding/json"
	"net"
)

type Port uint8
type LagGroup uint8
type PortSpeed uint8

const (
	SpeedLinkDown PortSpeed = 0
	SpeedAuto     PortSpeed = 1
	Speed10MH     PortSpeed = 2
	Speed10MF     PortSpeed = 3
	Speed100MH    PortSpeed = 4
	Speed100MF    PortSpeed = 5
	Speed1000MF   PortSpeed = 6
)

type Ports uint32

func (p Ports) MarshalJSON() ([]byte, error) {
	ports := make([]uint16, 0)
	for port := uint8(1); port <= 32; port++ {
		if p&(1<<(port-1)) != 0 {
			ports = append(ports, uint16(port))
		}
	}
	return json.Marshal(ports)
}

type PortCount uint8
type ManagementVlan uint16
type VlanID uint16

type ConfigData []byte

type ReadConfig struct {
	ConfigData
}

type WriteConfig struct {
	ConfigData
}

type PortMirroring struct {
	Enabled         bool
	MirrorPort      Port
	IngressPortMask Ports
	EgressPortMask  Ports
}

type PortStatistics struct {
	PortNo    Port
	Enabled   bool
	CurSpeed  PortSpeed
	TxGoodPkt uint32
	TxBadPkt  uint32
	RxGoodPkt uint32
	RxBadPkt  uint32
}

type PortSettings struct {
	PortNo             Port
	Enabled            bool
	LagID              LagGroup
	SetSpeed           PortSpeed
	CurSpeed           PortSpeed
	FlowControlEnabled bool
	FlowControlActive  bool
}

type LagConfig struct {
	Group    LagGroup
	PortMask Ports
}

type IgmpMulticastIP struct {
	MulticastIP net.IP
	VlanID      uint16
	Ports       Ports
}

type Ieee8021QVlanMembers struct {
	VlanID  VlanID
	Members Ports
	Tagged  Ports
	Name    string
}

type Ieee8021QPortNativeVlan struct {
	PortNo     Port
	NativeVlan VlanID
}

type PortVlanMembers struct {
	GroupID byte
	Ports   Ports
}

type QosMode byte

const (
	QosModePort  QosMode = 0
	QosMode8021P QosMode = 1
	QosModeDscp  QosMode = 2
)

type QosPortPriority struct {
	PortNo   Port
	Priority byte
}

type BandwidthRate uint32

type BandwidthLimit struct {
	PortNo  Port
	Enabled bool
	Rate    BandwidthRate
}

type BandwidthLimitIngress struct {
	BandwidthLimit
}

type BandwidthLimitEgress struct {
	BandwidthLimit
}

type StormControl struct {
	PortNo           Port
	Enabled          bool
	UplinkEnabled    bool
	MulticastEnabled bool
	BroadcastEnabled bool
	Rate             BandwidthRate
}

type CableTest struct {
	PortNo   Port
	Result   byte
	Distance uint32
}

type MultiTenantUplink struct {
	Enabled bool
	Uplink  Port
}

type Reboot struct {
	PersistConfig bool
}

type RsaChallenge struct {
	Limbs []uint16
}
