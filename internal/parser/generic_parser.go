package parser

import "mdnsmap/internal/model"

func parseGeneric(s *model.Service, b *model.Banner) {
	if b.Product == "" {
		b.Product = s.ServiceType
	}
	if b.Confidence == 0 {
		b.Confidence = 0.70
	}
}
