package pkg

import (
	"encoding/json"
	"net"

	"github.com/randr79/go-easysmarter/internal/crypt/rc4"
	"github.com/randr79/go-easysmarter/internal/crypt/rsa"
)

type UserPass struct {
	Username string
	Password string
}

func (u *UserPass) UnmarshalJSON(data []byte) error {
	var credentials struct {
		Username string
		Password string
		User     string
		Pass     string
	}
	if err := json.Unmarshal(data, &credentials); err != nil {
		return err
	}
	u.Username = credentials.Username
	if u.Username == "" {
		u.Username = credentials.User
	}
	u.Password = credentials.Password
	if u.Password == "" {
		u.Password = credentials.Pass
	}
	return nil
}

type Network struct {
	Interface net.Interface
}

func (n *Network) UnmarshalJSON(data []byte) error {
	name := make(map[string]string)
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	} else if iface, err := net.InterfaceByName(name["InterfaceName"]); err != nil {
		return err
	} else {
		n.Interface = *iface
		return nil
	}
}
func (n *Network) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"InterfaceName": n.Interface.Name})
}

type Credentials map[string]UserPass

func (c Credentials) Default() *UserPass {
	if up, ok := c["Default"]; ok {
		return &up
	}
	return nil
}
func (c Credentials) Get(key string) *UserPass {
	if up, ok := c[key]; ok {
		return &up
	} else {
		return c.Default()
	}
}

type Config struct {
	Network     Network
	Credentials Credentials
	RC4         rc4.RC4Key
	RSA         rsa.RSA64Key
}
