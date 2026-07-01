package parser

import "strings"

func FriendlyInstanceName(instance, serviceType string) string {
	name := strings.TrimSpace(instance)
	if name == "" {
		return ""
	}
	if idx := strings.Index(name, "._"); idx > 0 {
		return name[:idx]
	}
	name = strings.TrimSuffix(name, ".local")
	return strings.TrimSpace(name)
}
