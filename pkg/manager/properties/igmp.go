package properties

import (
	"encoding/binary"
	"fmt"
	"net"
	"slices"
)

type IgmpSettings struct {
	SnoopingEnabled          bool `tlv:"4352"`
	ReportSuppressionEnabled bool `tlv:"4354"`
}

func (IgmpSettings) RequestCode() uint16 { return 4352 }

type IgmpMulticastIp struct {
	MulticastIP net.IP
	LanID       uint16
	Ports       PortMask
}
type IgmpMulticastIps []IgmpMulticastIp

func (i *IgmpMulticastIps) UnmarshalBinary(data []byte) error {
	dl := len(data)
	if dl%10 != 0 {
		return fmt.Errorf("igmpmulticast ip info needs to be a multiple of 10, got %d", dl)
	}
	res := make([]IgmpMulticastIp, 0, dl/10)
	for v := range slices.Chunk(data, 10) {
		res = append(res, IgmpMulticastIp{
			MulticastIP: v[0:4],
			LanID:       binary.BigEndian.Uint16(v[4:6]),
			Ports:       PortMask(binary.BigEndian.Uint32(v[6:10])),
		})
	}
	*i = res
	return nil
}

type IgmpMulticastIpTable struct {
	IPs IgmpMulticastIps `tlv:"4353" schema:"readonly"`
}

func (IgmpMulticastIpTable) RequestCode() uint16 { return 4353 }
