package properties

import "testing"

func TestPortMaskRejectsZeroPort(t *testing.T) {
	var mask PortMask
	if err := mask.Set(0, true); err == nil {
		t.Fatal("Set(0) succeeded, want error")
	}
	if _, err := mask.Get(0); err == nil {
		t.Fatal("Get(0) succeeded, want error")
	}
}
