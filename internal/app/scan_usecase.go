package app

import (
	"fmt"
	"time"

	"mdnsmap/internal/mdns"
	"mdnsmap/internal/model"
	"mdnsmap/internal/netutil"
	"mdnsmap/internal/scanner"
)

func RunScan(cfg model.ScanConfig) (model.ScanResult, error) {
	if cfg.CIDR == "" {
		return model.ScanResult{}, fmt.Errorf("scan mode requires --cidr")
	}
	if _, err := netutil.ParseCIDR(cfg.CIDR); err != nil {
		return model.ScanResult{}, err
	}
	timeout, err := time.ParseDuration(cfg.Timeout)
	if err != nil {
		return model.ScanResult{}, err
	}
	res, err := mdns.Discover(timeout)
	if err != nil {
		return res, err
	}
	return scanner.ApplyFilters(res, cfg.CIDR, cfg.Ports)
}

func Execute(cfg model.ScanConfig) (model.ScanResult, error) {
	switch cfg.Mode {
	case "parse":
		return RunParse(cfg)
	case "fofa", "parse-fofa":
		return RunFOFA(cfg)
	case "scan":
		return RunScan(cfg)
	default:
		return model.ScanResult{}, fmt.Errorf("unknown mode %q", cfg.Mode)
	}
}
