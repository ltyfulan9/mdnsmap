package parser

import "strings"

func ParseTXT(raw string) map[string]string {
	fields := map[string]string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fields
	}
	splitter := func(r rune) bool { return r == ',' || r == ';' || r == '\n' || r == '\t' }
	for _, part := range strings.FieldsFunc(raw, splitter) {
		part = strings.TrimSpace(strings.Trim(part, "\""))
		if part == "" {
			continue
		}
		if strings.Contains(part, "=") {
			kv := strings.SplitN(part, "=", 2)
			fields[strings.TrimSpace(kv[0])] = strings.TrimSpace(strings.Trim(kv[1], "\""))
		} else {
			fields[part] = "true"
		}
	}
	return fields
}
