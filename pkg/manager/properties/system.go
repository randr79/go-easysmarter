package properties

import (
	"net"
)

type SystemInfo struct {
	Model             string           `tlv:"1"`
	Description       string           `tlv:"2"`
	MacAddress        net.HardwareAddr `tlv:"3"`
	FirmwareVersion   string           `tlv:"7"`
	HardwareRevision  string           `tlv:"8"`
	NetworkSettings                    //embeded
	Autosaving        bool             `tlv:"13"`
	FactoryDefault    bool             `tlv:"14"`
	FlashTypeId       uint32           `tlv:"15"`
	PortOrderReversed bool             `tlv:"16"`
}

func (s SystemInfo) RequestCode() uint16 { return 2 }

type NetworkSettings struct {
	DhcpEnabled    bool   `tlv:"9"`
	IpAddress      net.IP `tlv:"4"`
	SubnetMask     net.IP `tlv:"5"`
	GatewayAddress net.IP `tlv:"6"`
}

func (NetworkSettings) RequestCode() uint16 { return 9 }

type ManagementVlan struct {
	ManagementVlan uint8 `tlv:"10"`
}

func (ManagementVlan) RequestCode() uint16 { return 11 }

type LedStatus struct {
	Enabled bool `tlv:"12"`
}

func (LedStatus) RequestCode() uint16 { return 12 }

type Autosaving struct {
	Enabled bool `tlv:"13" schema:"readonly"`
}

func (Autosaving) RequestCode() uint16 { return 13 }
