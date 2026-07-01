package parser

import "mdnsmap/internal/model"

func parseHTTP(s *model.Service, b *model.Banner) {
	b.Product = "http"
	b.Path = first(s.TXT, "path", "Path")
	if b.Path == "" {
		b.Path = "/"
	}
	b.Confidence = 0.85
}
