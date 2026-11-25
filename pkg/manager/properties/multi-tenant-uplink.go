package properties

type MultiTenantConfig struct {
	Enabled bool
	Port    uint8
}
type MultiTenantSettings struct {
	MultiTenantConfig `tlv:"8192"`
}

func (MultiTenantSettings) RequestCode() uint16 { return 8192 }
