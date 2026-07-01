package app

import (
	"fmt"
	"os"

	"mdnsmap/internal/mdns"
	"mdnsmap/internal/model"
	"mdnsmap/internal/scanner"
)

func RunParse(cfg model.ScanConfig) (model.ScanResult, error) {
	if cfg.Input == "" {
		return model.ScanResult{}, fmt.Errorf("parse mode requires --input")
	}
	f, err := os.Open(cfg.Input)
	if err != nil {
		return model.ScanResult{}, err
	}
	defer f.Close()
	res, err := mdns.DecodeSample(f, "parse")
	if err != nil {
		return res, err
	}
	return scanner.ApplyFilters(res, cfg.CIDR, cfg.Ports)
}
