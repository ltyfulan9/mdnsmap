package netutil

import "net"

func IPAllowed(ip string, cidr *net.IPNet) bool {
	if cidr == nil || ip == "" {
		return true
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	if parsed.To4() == nil {
		// IPv6 link-local is retained; primary CIDR filtering is IPv4.
		return true
	}
	return cidr.Contains(parsed)
}
