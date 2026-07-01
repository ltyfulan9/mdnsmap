package parser

import (
	"fmt"
	"sort"
	"strings"

	"mdnsmap/internal/model"
)

func EnrichService(s *model.Service) {
	if s.TXT == nil {
		s.TXT = map[string]string{}
	}
	b := model.Banner{Fields: map[string]string{}, Confidence: 0.70}
	for k, v := range s.TXT {
		b.Fields[k] = v
	}
	if name := first(s.TXT, "Name", "name"); name != "" {
		s.Name = name
	}
	if host := first(s.TXT, "Hostname", "hostname", "host"); host != "" {
		s.Hostname = host
	}
	if ip := first(s.TXT, "IPv4", "ipv4"); ip != "" {
		s.IPv4 = ip
	}
	if ip := first(s.TXT, "IPv6", "ipv6"); ip != "" {
		s.IPv6 = ip
	}
	if s.ServiceType == "" {
		s.ServiceType = ClassifyServiceType(s.Raw)
	}
	s.ServiceType = ClassifyServiceType(s.ServiceType)
	s.Protocol = strings.TrimPrefix(strings.ToLower(s.Protocol), "/")
	if s.Protocol == "" {
		s.Protocol = "tcp"
	}
	switch s.ServiceType {
	case "qdiscover":
		parseQDiscover(s, &b)
	case "device-info":
		parseDeviceInfo(s, &b)
	case "http":
		parseHTTP(s, &b)
	case "workstation":
		parseWorkstation(s, &b)
	case "smb", "afpovertcp":
		b.Product = s.ServiceType
		b.Confidence = 0.82
	default:
		parseGeneric(s, &b)
	}
	b.Summary = buildSummary(s, b)
	if s.Confidence == 0 {
		s.Confidence = b.Confidence
	}
	s.Banner = b
}

func buildSummary(s *model.Service, b model.Banner) string {
	parts := []string{}
	if s.ServiceType != "" {
		parts = append(parts, s.ServiceType)
	}
	if s.Name != "" {
		parts = append(parts, "Name="+s.Name)
	}
	if b.Model != "" {
		parts = append(parts, "model="+b.Model)
	}
	if b.DisplayModel != "" {
		parts = append(parts, "displayModel="+b.DisplayModel)
	}
	if b.FirmwareVersion != "" {
		parts = append(parts, "fwVer="+b.FirmwareVersion)
	}
	if b.AccessType != "" {
		parts = append(parts, fmt.Sprintf("accessType=%s", b.AccessType))
	}
	if b.AccessPort > 0 {
		parts = append(parts, fmt.Sprintf("accessPort=%d", b.AccessPort))
	}
	if b.Path != "" && s.ServiceType == "http" {
		parts = append(parts, "path="+b.Path)
	}
	if len(parts) == 0 {
		keys := make([]string, 0, len(b.Fields))
		for k := range b.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			parts = append(parts, k+"="+b.Fields[k])
		}
	}
	return strings.Join(parts, ",")
}

func first(m map[string]string, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
