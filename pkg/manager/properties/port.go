package properties

import "fmt"

type PortSpeed uint8

const (
	SpeedLinkDown PortSpeed = 0
	SpeedAuto     PortSpeed = 1
	Speed10MH     PortSpeed = 2 // 10Mbps Half Duplex
	Speed10MF     PortSpeed = 3 // 10Mbps Full Duplex
	Speed100MH    PortSpeed = 4 // 100Mbps Half Duplex
	Speed100MF    PortSpeed = 5 // 100Mbps Full Duplex
	Speed1000MF   PortSpeed = 6 // 1000Mbps Full Duplex
)

type PortMask uint32

func (PortMask) max() uint8 { return 32 }
func (p *PortMask) Set(number uint8, on bool) error {
	if number < 1 || number > 32 {
		return fmt.Errorf("port must be in the range 1-32, %d is not valid", number)
	}
	mask := PortMask(1) << (number - 1)
	if on {
		*p |= mask
	} else {
		*p &= ^mask
	}
	return nil
}
func (p *PortMask) Get(number uint8) (bool, error) {
	if number < 1 || number > 32 {
		return false, fmt.Errorf("port must be in the range 1-32, %d is not valid", number)
	}

	mask := PortMask(1) << (number - 1)
	return *p&mask == mask, nil
}

func (p *PortMask) GetAll() []uint8 {
	all := make([]uint8, 0)
	pm := p.max()
	for i := uint8(0); i < pm; i++ {
		mask := PortMask(1) << i
		if *p&mask == mask {
			all = append(all, uint8(i+1))
		}
	}
	return all
}

type PortCount struct {
	NumberOfPorts uint8 `tlv:"10"`
}

func (PortCount) RequestCode() uint16 { return 10 }

type PortConfig struct {
	Port               uint8
	Enabled            bool
	LagGroup           uint8
	SetSpeed           PortSpeed
	CurSpeed           PortSpeed
	FlowControlEnabled bool
	FlowControlActive  bool
}
type PortSettings struct {
	Ports []PortConfig `tlv:"4096"`
}

func (PortSettings) RequestCode() uint16 { return 4096 }

type LagConfig struct {
	Group uint8
	Ports PortMask
}

type Lag struct {
	Groups []LagConfig `tlv:"4608"`
}

func (Lag) RequestCode() uint16 { return 4608 }

type LoopProtection struct {
	Enabled bool `tlv:"17152"`
}

func (LoopProtection) RequestCode() uint16 { return 17152 }
