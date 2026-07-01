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

func IsPrivateOrLinkLocalCIDR(cidr *net.IPNet) bool {
	if cidr == nil || cidr.IP == nil {
		return false
	}
	ip := cidr.IP
	if ip4 := ip.To4(); ip4 != nil {
		return ip4[0] == 10 ||
			(ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) ||
			(ip4[0] == 192 && ip4[1] == 168) ||
			(ip4[0] == 169 && ip4[1] == 254) ||
			ip4[0] == 127
	}
	return ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLoopback()
}
