package parser

import "mdnsmap/internal/model"

func parseDeviceInfo(s *model.Service, b *model.Banner) {
	b.Product = "device-info"
	b.Model = first(s.TXT, "model")
	if b.Model == "" && s.TXT["Model"] != "" {
		b.Model = s.TXT["Model"]
	}
	b.Confidence = 0.92
}
