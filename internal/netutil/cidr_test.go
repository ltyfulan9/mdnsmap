package netutil

import "testing"

func TestParseCIDR(t *testing.T) {
	cidr, err := ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if !IPAllowed("192.168.1.100", cidr) {
		t.Fatal("expected IP in CIDR")
	}
	if IPAllowed("10.0.0.1", cidr) {
		t.Fatal("expected IP outside CIDR")
	}
}
