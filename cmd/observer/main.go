package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"

	"github.com/randr79/go-easysmarter/cmd"
	"github.com/randr79/go-easysmarter/cmd/observer/typed"
	"github.com/randr79/go-easysmarter/pkg"
	"github.com/randr79/go-easysmarter/pkg/observer"
)

func main() {
	cmd.Run(run)
}

func run(cfg pkg.Config, seperator string) error {

	type tmp struct {
		FromIp   string
		FromPort uint16
		ToPort   uint16
		Content  typed.TLVs
	}

	enc := *json.NewEncoder(os.Stdout)
	enc.SetIndent("", "    ")

	dump := func(msg observer.TlvMessage, from netip.AddrPort, toPort uint16) error {
		if t, err := typed.NewTLVs(msg.Content); err != nil {
			return err
		} else if err := enc.Encode(msg.Header); err != nil {
			return err
		} else if err := enc.Encode(tmp{
			FromIp:   from.Addr().Unmap().String(),
			FromPort: from.Port(),
			ToPort:   toPort,
			Content:  t,
		}); err != nil {
			return err
		} else {
			fmt.Fprint(os.Stdout, seperator)
			return nil
		}
	}
	ctx := context.Background()
	return observer.NewObserver(cfg, dump).Observe(ctx)
}
