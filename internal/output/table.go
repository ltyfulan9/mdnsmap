package output

import (
	"fmt"
	"io"
	"strings"

	"mdnsmap/internal/model"
)

func WriteTable(w io.Writer, result model.ScanResult) error {
	fmt.Fprintf(w, "%-16s %-8s %-14s %-24s %s\n", "IP", "PORT", "SERVICE", "HOST", "BANNER")
	fmt.Fprintf(w, "%s\n", strings.Repeat("-", 90))
	for _, s := range result.Services {
		port := s.PortText
		if port == "" && s.NoPort {
			port = "no_port"
		}
		fmt.Fprintf(w, "%-16s %-8s %-14s %-24s %s\n", firstNonEmpty(s.IPv4, s.IPv6), port, s.ServiceType, s.Hostname, s.Banner.Summary)
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
