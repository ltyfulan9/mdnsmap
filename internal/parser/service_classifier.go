package parser

import "strings"

func ClassifyServiceType(raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	s = strings.TrimSuffix(s, ":")
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, "_")
	if idx := strings.Index(s, "."); idx >= 0 {
		s = s[:idx]
	}
	s = strings.ReplaceAll(s, "_", "")
	aliases := map[string]string{
		"http":        "http",
		"https":       "http",
		"smb":         "smb",
		"qdiscover":   "qdiscover",
		"device-info": "device-info",
		"deviceinfo":  "device-info",
		"workstation": "workstation",
		"afpovertcp":  "afpovertcp",
	}
	if v, ok := aliases[s]; ok {
		return v
	}
	return s
}
