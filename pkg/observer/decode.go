package observer

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"

	"github.com/randr79/go-easysmarter/internal/tlv"
)

// DecodedTLV is a TLV with a stable type name and JSON-friendly value.
type DecodedTLV struct {
	Type  string
	Value any
}

// DecodedTLVs contains protocol values suitable for display or serialization.
type DecodedTLVs []DecodedTLV

type decoder func([]byte) (any, error)

var decoders = map[Type]decoder{
	TypeModel:                        decodeString,
	TypeDescription:                  decodeString,
	TypeMacAddress:                   decodeMAC,
	TypeIpAddress:                    decodeIP,
	TypeSubnetMask:                   decodeIP,
	TypeGatewayAddress:               decodeIP,
	TypeFirmwareVersion:              decodeString,
	TypeHardwareRevision:             decodeString,
	TypeDhcpEnabled:                  decodeBinary[bool],
	TypePortCount:                    decodeBinary[PortCount],
	TypeManagementVlan:               decodeBinary[ManagementVlan],
	TypeLedEnabled:                   decodeBinary[bool],
	TypeAutosaving:                   decodeBinary[bool],
	TypeFactoryDefault:               decodeBinary[bool],
	TypeFlashTypeId:                  decodeBinary[uint32],
	TypePortOrderReversed:            decodeBinary[bool],
	TypeUserName:                     decodeString,
	TypeNewUserName:                  decodeString,
	TypePassword:                     decodeString,
	TypeNewPassword:                  decodeString,
	TypeRsaChallenge:                 decodeRSAChallenge,
	TypeReadConfig:                   decodeReadConfig,
	TypeWriteConfig:                  decodeWriteConfig,
	TypeReboot:                       decodeBinary[Reboot],
	TypeFactoryReset:                 decodeEmpty,
	TypeRebootToFirmwareUpgradeMode:  decodeEmpty,
	TypePersistConfig:                decodeEmpty,
	TypeGetToken:                     decodeEmpty,
	TypePortSettings:                 decodeBinary[PortSettings],
	TypeIgmpSnoopingEnabled:          decodeBinary[bool],
	TypeIgmpMulticastIps:             decodeIGMPMulticastIPs,
	TypeIgmpReportSuppressionEnabled: decodeBinary[bool],
	TypeLagConfig:                    decodeBinary[LagConfig],
	TypeMultiTenantUplink:            decodeBinary[MultiTenantUplink],
	TypePortVlanEnabled:              decodeBinary[bool],
	TypePortVlanMembers:              decodeBinary[PortVlanMembers],
	TypePortVlanCount:                decodeBinary[uint8],
	TypeIeee8021QVlanEnabled:         decodeBinary[bool],
	TypeIeee8021QVlanMembers:         decodeVLANMembers,
	TypeIeee8021QPortNativeVlan:      decodeBinary[Ieee8021QPortNativeVlan],
	TypeIeee8021QMaxVlans:            decodeBinary[uint8],
	TypeQosType:                      decodeBinary[QosMode],
	TypeQosPortPriority:              decodeBinary[QosPortPriority],
	TypeBandwidthLimitIngress:        decodeBandwidthLimitIngress,
	TypeBandwidthLimitEgress:         decodeBandwidthLimitEgress,
	TypeStormControl:                 decodeBinary[StormControl],
	TypePortStatistics:               decodeBinary[PortStatistics],
	TypePortMirroring:                decodeBinary[PortMirroring],
	TypeCableTest:                    decodeBinary[CableTest],
	TypeLoopPreventionEnabled:        decodeBinary[bool],
}

// DecodeTLVs converts wire TLVs into named, JSON-friendly values.
func DecodeTLVs(items []tlv.TLV) (DecodedTLVs, error) {
	result := make(DecodedTLVs, len(items))
	var errs []error
	for i, item := range items {
		kind := Type(item.Type)
		decode, ok := decoders[kind]
		if !ok {
			errs = append(errs, fmt.Errorf("unknown TLV type %d", item.Type))
			continue
		}
		var value any
		var err error
		if len(item.Value) == 0 && item.Type != uint16(TypeFactoryReset) &&
			item.Type != uint16(TypeRebootToFirmwareUpgradeMode) &&
			item.Type != uint16(TypePersistConfig) &&
			item.Type != uint16(TypeGetToken) {
			value = emptyValue(kind)
		} else {
			value, err = decode(item.Value)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("decode %s: %w", kind, err))
			continue
		}
		result[i] = DecodedTLV{
			Type:  kind.String(),
			Value: value,
		}
	}
	return result, errors.Join(errs...)
}

func emptyValue(kind Type) any {
	switch kind {
	case TypeModel, TypeDescription, TypeFirmwareVersion, TypeHardwareRevision,
		TypeUserName, TypeNewUserName, TypePassword, TypeNewPassword, TypeMacAddress:
		return ""
	case TypeIpAddress, TypeSubnetMask, TypeGatewayAddress:
		return "<nil>"
	case TypeDhcpEnabled, TypeLedEnabled, TypeAutosaving, TypeFactoryDefault,
		TypePortOrderReversed, TypeIgmpSnoopingEnabled,
		TypeIgmpReportSuppressionEnabled, TypePortVlanEnabled,
		TypeIeee8021QVlanEnabled, TypeLoopPreventionEnabled:
		return false
	case TypePortCount:
		return PortCount(0)
	case TypeManagementVlan:
		return ManagementVlan(0)
	case TypeFlashTypeId:
		return uint32(0)
	case TypeRsaChallenge:
		return RsaChallenge{}
	case TypeReadConfig:
		return ReadConfig{}
	case TypeWriteConfig:
		return WriteConfig{}
	case TypeReboot:
		return Reboot{}
	case TypePortSettings:
		return PortSettings{}
	case TypeIgmpMulticastIps:
		return []IgmpMulticastIP(nil)
	case TypeLagConfig:
		return LagConfig{}
	case TypeMultiTenantUplink:
		return MultiTenantUplink{}
	case TypePortVlanMembers:
		return PortVlanMembers{}
	case TypePortVlanCount, TypeIeee8021QMaxVlans:
		return uint8(0)
	case TypeIeee8021QVlanMembers:
		return Ieee8021QVlanMembers{}
	case TypeIeee8021QPortNativeVlan:
		return Ieee8021QPortNativeVlan{}
	case TypeQosType:
		return QosMode(0)
	case TypeQosPortPriority:
		return QosPortPriority{}
	case TypeBandwidthLimitIngress:
		return BandwidthLimitIngress{}
	case TypeBandwidthLimitEgress:
		return BandwidthLimitEgress{}
	case TypeStormControl:
		return StormControl{}
	case TypePortStatistics:
		return PortStatistics{}
	case TypePortMirroring:
		return PortMirroring{}
	case TypeCableTest:
		return CableTest{}
	default:
		return struct{}{}
	}
}

func decodeBinary[T any](value []byte) (any, error) {
	var result T
	used, err := binary.Decode(value, binary.BigEndian, &result)
	if err != nil {
		return nil, err
	}
	if used != len(value) {
		return nil, fmt.Errorf("decoded %d of %d bytes", used, len(value))
	}
	return result, nil
}

func decodeBandwidthLimitIngress(value []byte) (any, error) {
	limit, err := decodeBandwidthLimit(value)
	if err != nil {
		return nil, err
	}
	return BandwidthLimitIngress{BandwidthLimit: limit}, nil
}

func decodeBandwidthLimitEgress(value []byte) (any, error) {
	limit, err := decodeBandwidthLimit(value)
	if err != nil {
		return nil, err
	}
	return BandwidthLimitEgress{BandwidthLimit: limit}, nil
}

func decodeBandwidthLimit(value []byte) (BandwidthLimit, error) {
	decoded, err := decodeBinary[BandwidthLimit](value)
	if err != nil {
		return BandwidthLimit{}, err
	}
	return decoded.(BandwidthLimit), nil
}

func decodeString(value []byte) (any, error) {
	return string(bytes.TrimRight(value, "\x00")), nil
}

func decodeBytes(value []byte) (any, error) {
	return append([]byte(nil), value...), nil
}

func decodeReadConfig(value []byte) (any, error) {
	data, err := decodeBytes(value)
	if err != nil {
		return nil, err
	}
	return ReadConfig{ConfigData: data.([]byte)}, nil
}

func decodeWriteConfig(value []byte) (any, error) {
	data, err := decodeBytes(value)
	if err != nil {
		return nil, err
	}
	return WriteConfig{ConfigData: data.([]byte)}, nil
}

func decodeEmpty(value []byte) (any, error) {
	if len(value) != 0 {
		return nil, fmt.Errorf("expected an empty value, got %d bytes", len(value))
	}
	return struct{}{}, nil
}

func decodeMAC(value []byte) (any, error) {
	if len(value) != 6 {
		return nil, fmt.Errorf("expected 6 bytes, got %d", len(value))
	}
	return net.HardwareAddr(value).String(), nil
}

func decodeIP(value []byte) (any, error) {
	if len(value) != net.IPv4len {
		return nil, fmt.Errorf("expected 4 bytes, got %d", len(value))
	}
	return net.IP(value).String(), nil
}

func decodeRSAChallenge(value []byte) (any, error) {
	if len(value) < 2 || (len(value)-2)%2 != 0 ||
		binary.BigEndian.Uint16(value[:2]) != uint16((len(value)-2)/2) {
		return nil, fmt.Errorf("invalid limb count in %d-byte challenge", len(value))
	}
	limbs := make([]uint16, 0, (len(value)-2)/2)
	for offset := 2; offset < len(value); offset += 2 {
		limbs = append(limbs, binary.LittleEndian.Uint16(value[offset:offset+2]))
	}
	return RsaChallenge{Limbs: limbs}, nil
}

func decodeIGMPMulticastIPs(value []byte) (any, error) {
	const itemSize = 10
	if len(value)%itemSize != 0 {
		return nil, fmt.Errorf("expected a multiple of %d bytes, got %d", itemSize, len(value))
	}
	result := make([]IgmpMulticastIP, 0, len(value)/itemSize)
	for len(value) > 0 {
		result = append(result, IgmpMulticastIP{
			MulticastIP: append(net.IP(nil), value[:4]...),
			VlanID:      binary.BigEndian.Uint16(value[4:6]),
			Ports:       Ports(binary.BigEndian.Uint32(value[6:10])),
		})
		value = value[itemSize:]
	}
	return result, nil
}

func decodeVLANMembers(value []byte) (any, error) {
	if len(value) < 10 {
		return nil, fmt.Errorf("expected at least 10 bytes, got %d", len(value))
	}
	return Ieee8021QVlanMembers{
		VlanID:  VlanID(binary.BigEndian.Uint16(value[:2])),
		Members: Ports(binary.BigEndian.Uint32(value[2:6])),
		Tagged:  Ports(binary.BigEndian.Uint32(value[6:10])),
		Name:    string(bytes.TrimRight(value[10:], "\x00")),
	}, nil
}

var _ json.Marshaler = Ports(0)
