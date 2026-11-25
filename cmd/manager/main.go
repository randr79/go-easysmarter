package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/randr79/go-easysmarter/cmd"
	"github.com/randr79/go-easysmarter/pkg"
	"github.com/randr79/go-easysmarter/pkg/manager"
	"github.com/randr79/go-easysmarter/pkg/manager/properties"
)

func main() {
	cmd.Run(run)
}

func run(cfg pkg.Config, seperator string) error {
	ctx := context.Background()

	mgr, err := manager.NewManager(cfg, 0)
	if err != nil {
		return err
	} else if err = mgr.Run(ctx); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)
	m := json.NewEncoder(os.Stdout)
	m.SetIndent("", "    ")
	m.SetEscapeHTML(false)

	switches, err := mgr.Discover(ctx, time.Second*5)
	if err != nil {
		return err
	}

	fmt.Printf("found %d switches\n", len(switches))

	if err := m.Encode(switches); err != nil {
		return err
	}

	for _, s := range switches {
		errs := make([]error, 22)
		sw := &Switch{}
		sw.PortCount, errs[0] = manager.Read[properties.PortCount](ctx, s.Switch, mgr)
		sw.SystemInfo, errs[1] = manager.Read[properties.SystemInfo](ctx, s.Switch, mgr)
		sw.LedStatus, errs[2] = manager.Read[properties.LedStatus](ctx, s.Switch, mgr)
		sw.Autosaving, errs[3] = manager.Read[properties.Autosaving](ctx, s.Switch, mgr)
		sw.LoopProtection, errs[4] = manager.Read[properties.LoopProtection](ctx, s.Switch, mgr)
		sw.PortSettings, errs[5] = manager.Read[properties.PortSettings](ctx, s.Switch, mgr)
		sw.IgmpSettings, errs[6] = manager.Read[properties.IgmpSettings](ctx, s.Switch, mgr)
		sw.IgmpMulticastIpTable, errs[7] = manager.Read[properties.IgmpMulticastIpTable](ctx, s.Switch, mgr)
		sw.Lag, errs[8] = manager.Read[properties.Lag](ctx, s.Switch, mgr)
		sw.MultiTenantSettings, errs[9] = manager.Read[properties.MultiTenantSettings](ctx, s.Switch, mgr)
		sw.PortVlan, errs[10] = manager.Read[properties.PortVlan](ctx, s.Switch, mgr)
		sw.Ieee8021QVlan, errs[11] = manager.Read[properties.Ieee8021QVlan](ctx, s.Switch, mgr)
		sw.Ieee8021QPortNativeVlans, errs[12] = manager.Read[properties.Ieee8021QPortNativeVlans](ctx, s.Switch, mgr)
		sw.Qos, errs[13] = manager.Read[properties.Qos](ctx, s.Switch, mgr)
		sw.QosPortPrioritySettings, errs[14] = manager.Read[properties.QosPortPrioritySettings](ctx, s.Switch, mgr)
		sw.BandwidthLimitIngress, errs[15] = manager.Read[properties.BandwidthLimitIngress](ctx, s.Switch, mgr)
		sw.BandwidthLimitEgress, errs[16] = manager.Read[properties.BandwidthLimitEgress](ctx, s.Switch, mgr)
		sw.StormControlSettings, errs[17] = manager.Read[properties.StormControlSettings](ctx, s.Switch, mgr)
		sw.PortState, errs[18] = manager.Read[properties.PortState](ctx, s.Switch, mgr)
		sw.PortMirroringSettings, errs[19] = manager.Read[properties.PortMirroringSettings](ctx, s.Switch, mgr)
		sw.Config, errs[20] = manager.Write[[]byte](ctx, s.Switch, mgr, properties.ReadConfig{})
		if errs[0] == nil {
			var cableErrs []error
			for i := uint16(0); i < uint16(sw.PortCount.NumberOfPorts); i++ {
				port := uint8(i + 1)
				result, err := manager.Write[properties.CableTest](ctx, s.Switch, mgr, properties.CableTest{Port: port})
				if err != nil {
					cableErrs = append(cableErrs, fmt.Errorf("cable test port %d: %w", port, err))
					sw.CableTests = append(sw.CableTests, &properties.CableTest{Port: port})
					continue
				}
				sw.CableTests = append(sw.CableTests, result)
			}
			errs[21] = errors.Join(cableErrs...)
		}
		if err := errors.Join(errs...); err != nil {
			fmt.Printf("%s: %s\n", s.Info.Model, err)
		}
		if err := m.Encode(sw); err != nil {
			return err
		}
	}

	return nil
}

type Switch struct {
	SystemInfo               *properties.SystemInfo
	PortCount                *properties.PortCount
	ManagementVlan           *properties.ManagementVlan
	LedStatus                *properties.LedStatus
	Autosaving               *properties.Autosaving
	PortSettings             *properties.PortSettings
	IgmpSettings             *properties.IgmpSettings
	IgmpMulticastIpTable     *properties.IgmpMulticastIpTable
	Lag                      *properties.Lag
	MultiTenantSettings      *properties.MultiTenantSettings
	PortVlan                 *properties.PortVlan
	Ieee8021QVlan            *properties.Ieee8021QVlan
	Ieee8021QPortNativeVlans *properties.Ieee8021QPortNativeVlans
	Qos                      *properties.Qos
	QosPortPrioritySettings  *properties.QosPortPrioritySettings
	BandwidthLimitIngress    *properties.BandwidthLimitIngress
	BandwidthLimitEgress     *properties.BandwidthLimitEgress
	StormControlSettings     *properties.StormControlSettings
	PortState                *properties.PortState
	PortMirroringSettings    *properties.PortMirroringSettings
	LoopProtection           *properties.LoopProtection
	CableTests               []*properties.CableTest
	Config                   *[]byte
}
