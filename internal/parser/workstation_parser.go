package parser

import (
	"regexp"

	"mdnsmap/internal/model"
)

var macRe = regexp.MustCompile(`(?i)([0-9a-f]{2}:[0-9a-f]{2}:[0-9a-f]{2}:[0-9a-f]{2}:[0-9a-f]{2}:[0-9a-f]{2})`)

func parseWorkstation(s *model.Service, b *model.Banner) {
	b.Product = "workstation"
	name := first(s.TXT, "Name", "name")
	if name == "" {
		name = s.Name
	}
	if m := macRe.FindStringSubmatch(name); len(m) > 1 {
		b.MAC = m[1]
	}
	b.Confidence = 0.88
}
