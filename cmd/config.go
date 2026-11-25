package cmd

import (
	"encoding/json"
	"os"

	"github.com/randr79/go-easysmarter/pkg"
)

func LoadConfig(filename string) (*pkg.Config, error) {
	var cfg pkg.Config
	if c, err := os.ReadFile(filename); err != nil {
		return nil, err
	} else if err := json.Unmarshal(c, &cfg); err != nil {
		return nil, err
	} else {
		return &cfg, nil
	}
}
