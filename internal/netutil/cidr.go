package netutil

import (
	"fmt"
	"net"
)

func ParseCIDR(cidr string) (*net.IPNet, error) {
	if cidr == "" {
		return nil, nil
	}
	ip, n, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid cidr %q: %w", cidr, err)
	}
	if ip == nil || n == nil {
		return nil, fmt.Errorf("invalid cidr %q", cidr)
	}
	return n, nil
}
