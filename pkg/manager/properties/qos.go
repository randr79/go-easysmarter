package properties

type PortPriority byte

const (
	PortPriorityLowest  PortPriority = 0
	PortPriorityNormal  PortPriority = 1
	PortPriorityMedium  PortPriority = 2
	PortPriorityHighest PortPriority = 3
)

type QosType byte

const (
	QosTypePort  QosType = 0
	QosType8021P QosType = 1
	QosTypeDscp  QosType = 2
)

const maxUint32 = uint64(1<<32 - 1)

type BandwidthRate uint32

func (m BandwidthRate) Kbps() uint64 { return uint64(m) * 64 }
func (m BandwidthRate) Aprox(kbps uint64) {
	multiples := kbps >> 6
	if multiples > maxUint32 {
		m = BandwidthRate(maxUint32)
	} else {
		m = BandwidthRate(multiples)
	}

}

type Qos struct {
	QosMode QosType `tlv:"12288"`
}

func (Qos) RequestCode() uint16 { return 12288 }

type QosPortPriority struct {
	Port     uint8
	Priority PortPriority
}

type QosPortPrioritySettings struct {
	Ports []QosPortPriority `tlv:"12289"`
}

func (QosPortPrioritySettings) RequestCode() uint16 { return 12289 }

type StormControl struct {
	Port             uint8
	Enabled          bool
	UplinkEnabled    bool
	MulticastEnabled bool
	BroadcastEnabled bool
	Rate             BandwidthRate
}
type StormControlSettings struct {
	Ports []StormControl `tlv:"12800"`
}

func (StormControlSettings) RequestCode() uint16 { return 12800 }

type BandwidthLimit struct {
	Port    uint8
	Enabled bool
	Rate    BandwidthRate
}

type BandwidthLimitIngress struct {
	Ports []BandwidthLimit `tlv:"12544"`
}

func (BandwidthLimitIngress) RequestCode() uint16 { return 12544 }

type BandwidthLimitEgress struct {
	Ports []BandwidthLimit `tlv:"12545"`
}

func (BandwidthLimitEgress) RequestCode() uint16 { return 12545 }
