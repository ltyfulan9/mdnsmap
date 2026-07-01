package fofa

import (
	"strings"

	"mdnsmap/internal/mdns"
	"mdnsmap/internal/model"
	"mdnsmap/internal/scanner"
)

func ResultsToScanResult(items []model.FOFAResult) model.ScanResult {
	parts := []model.ScanResult{}
	for _, item := range items {
		if strings.TrimSpace(item.Banner) == "" {
			continue
		}
		res, err := mdns.DecodeSample(strings.NewReader(item.Banner), "fofa")
		if err != nil {
			parts = append(parts, model.ScanResult{Errors: []string{err.Error()}})
			continue
		}
		parts = append(parts, res)
	}
	return scanner.Merge(parts...)
}
