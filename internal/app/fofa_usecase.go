package app

import (
	"os"

	fofapkg "mdnsmap/internal/fofa"
	"mdnsmap/internal/model"
	"mdnsmap/internal/scanner"
)

func RunFOFA(cfg model.ScanConfig) (model.ScanResult, error) {
	if cfg.Input != "" {
		f, err := os.Open(cfg.Input)
		if err != nil {
			return model.ScanResult{}, err
		}
		defer f.Close()
		res, err := fofapkg.ParseSample(f)
		if err != nil {
			return res, err
		}
		return scanner.ApplyFilters(res, cfg.CIDR, cfg.Ports)
	}
	client := fofapkg.NewClient()
	items, err := client.Search(fofapkg.Query{Query: cfg.FOFAQuery, Size: cfg.FOFASize, Fields: cfg.FOFAFields})
	if err != nil {
		return model.ScanResult{}, err
	}
	res := fofapkg.ResultsToScanResult(items)
	return scanner.ApplyFilters(res, cfg.CIDR, cfg.Ports)
}
