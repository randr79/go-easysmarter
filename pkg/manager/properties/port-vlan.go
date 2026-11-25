package properties

type PortVlanMembers struct {
	Group   uint8
	Members PortMask
}

type PortVlan struct {
	Enabled  bool              `tlv:"8448"`
	Groups   []PortVlanMembers `tlv:"8449"`
	MaxVlans uint8             `tlv:"8450" schema:"readonly"`
}

func (PortVlan) RequestCode() uint16 { return 8448 }

type PortMirroring struct {
	Enabled      bool
	MirrorPort   uint8
	IngressPorts PortMask
	EgressPorts  PortMask
}

type PortMirroringSettings struct {
	Ports []PortMirroring `tlv:"16640"`
}

func (PortMirroringSettings) RequestCode() uint16 { return 16640 }

type PortStatistics struct {
	Port      uint8     // Byte 0: Poortnummer (Hex 01 t/m 10)
	Enabled   bool      // Byte 1: Admin status (0=Disabled, 1=Enabled)
	CurSpeed  PortSpeed // Byte 2: Actuele linksnelheid (0=Down, 6=1000MF, etc.)
	TxGoodPkt uint32    // Bytes 3-6: Goede verzonden pakketten
	TxBadPkt  uint32    // Bytes 7-10: Foutieve verzonden pakketten
	RxGoodPkt uint32    // Bytes 11-14: Goede ontvangen pakketten
	RxBadPkt  uint32    // Bytes 15-18: Foutieve ontvangen pakketten
}
type PortState struct {
	Port []PortStatistics `tlv:"16384"`
}

func (PortState) RequestCode() uint16 { return 16384 }
