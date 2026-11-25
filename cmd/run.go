package cmd

import (
	"flag"
	"os"

	"github.com/randr79/go-easysmarter/pkg"
)

func Run(run func(cfg pkg.Config, separator string) error) {
	filename := flag.String("config", "", "the config file to use")
	sep := flag.String("sep", "\x0d\x0c", "seperator between json dumps (CR FF by default)")
	example := flag.Bool("example", false, "print an example config")
	flag.Parse()

	if *example {
		print(ConfigExample())
		os.Exit(0)
	}
	if *filename == "" {
		flag.Usage()
		os.Exit(0)
	}

	if cfg, err := LoadConfig(*filename); err != nil {
		os.Stderr.Write([]byte(err.Error()))
		os.Exit(1)
	} else if err := run(*cfg, *sep); err != nil {
		os.Stderr.Write([]byte(err.Error()))
		os.Exit(2)
	}
	os.Exit(0)
}

func ConfigExample() string {
	return `
//credentials are not needed for observer
//RC4 and RSA64 secrets must be obtained separately, see keydump
{
"Network":{
	"InterfaceName":"eth0"
},
"Credentials":{
	"Default":{
		"Password":"admin",
		"Username":"admin"
	},
	"D8:07:B6:12:34:56":{
		"Password":"admin",
		"Username":"admin"
	}
},
"RC4": "Ei2HNryt........................................................................................................................................................................................................................................................",
"RSA":{
	"Modulus": 10000000000000000001,
	"PublicExponent": 65537,
	"PrivateExponent": 10000000000000000007
}
}`
}
