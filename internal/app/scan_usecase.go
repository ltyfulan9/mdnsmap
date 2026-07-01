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
	cidr, err := netutil.ParseCIDR(cfg.CIDR)
	if err != nil {
		return model.ScanResult{}, err
	}
	if !cfg.AllowPublic && !netutil.IsPrivateOrLinkLocalCIDR(cidr) {
		return model.ScanResult{}, fmt.Errorf("active scan is limited to private/link-local CIDR by default; use --allow-public only for explicitly authorized networks")
	}
	timeout, err := time.ParseDuration(cfg.Timeout)
	if err != nil {
		return model.ScanResult{}, err
	}
	res, err := mdns.DiscoverWithOptions(mdns.DiscoverOptions{Timeout: timeout, Interface: cfg.Iface})
	if err != nil {
		return res, err
	}
	return scanner.ApplyFiltersWithOptions(res, scanner.FilterOptions{CIDR: cfg.CIDR, Ports: cfg.Ports, MaxResults: cfg.MaxResults})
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
