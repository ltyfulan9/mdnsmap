package netutil

import (
	"fmt"
	"strconv"
	"strings"

	"mdnsmap/internal/model"
)

func ParsePortRange(raw string) (model.PortRange, error) {
	pr := model.PortRange{Raw: raw}
	if strings.TrimSpace(raw) == "" || raw == "1-65535" || raw == "*" {
		pr.Any = true
		return pr, nil
	}
	parts := strings.Split(raw, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return pr, fmt.Errorf("empty port segment")
		}
		if strings.Contains(p, "-") {
			bounds := strings.SplitN(p, "-", 2)
			lo, err := parsePort(bounds[0])
			if err != nil {
				return pr, err
			}
			hi, err := parsePort(bounds[1])
			if err != nil {
				return pr, err
			}
			if lo > hi {
				return pr, fmt.Errorf("invalid port range %q", p)
			}
			pr.Ranges = append(pr.Ranges, [2]int{lo, hi})
			continue
		}
		port, err := parsePort(p)
		if err != nil {
			return pr, err
		}
		pr.Ranges = append(pr.Ranges, [2]int{port, port})
	}
	return pr, nil
}

func parsePort(s string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || port < 0 || port > 65535 {
		return 0, fmt.Errorf("invalid port %q", s)
	}
	return port, nil
}

func PortAllowed(pr model.PortRange, port int, noPort bool) bool {
	if noPort || port == 0 {
		return true
	}
	if pr.Any || pr.Raw == "" {
		return true
	}
	for _, r := range pr.Ranges {
		if port >= r[0] && port <= r[1] {
			return true
		}
	}
	return false
}
