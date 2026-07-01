package scanner

import (
	"mdnsmap/internal/mdns"
	"mdnsmap/internal/model"
	"mdnsmap/internal/netutil"
)

type FilterOptions struct {
	CIDR       string
	Ports      string
	MaxResults int
}

func ApplyFilters(result model.ScanResult, cidrRaw, portsRaw string) (model.ScanResult, error) {
	return ApplyFiltersWithOptions(result, FilterOptions{CIDR: cidrRaw, Ports: portsRaw})
}

func ApplyFiltersWithOptions(result model.ScanResult, opt FilterOptions) (model.ScanResult, error) {
	cidr, err := netutil.ParseCIDR(opt.CIDR)
	if err != nil {
		return result, err
	}
	ports, err := netutil.ParsePortRange(opt.Ports)
	if err != nil {
		return result, err
	}
	services := []model.Service{}
	filteredByCIDR := 0
	filteredByPort := 0
	for _, svc := range result.Services {
		if !netutil.IPAllowed(svc.IPv4, cidr) {
			filteredByCIDR++
			continue
		}
		if !netutil.PortAllowed(ports, svc.Port, svc.NoPort) {
			filteredByPort++
			continue
		}
		services = append(services, svc)
		if opt.MaxResults > 0 && len(services) >= opt.MaxResults {
			break
		}
	}
	result.Services = services
	result.Assets = mdns.AssembleAssets(services, result.Answers, result.RawRecords, firstSource(services, result.Summary.Source))
	result.Summary.FilteredByCIDR += filteredByCIDR
	result.Summary.FilteredByPort += filteredByPort
	result.Summary.AssetCount = len(result.Assets)
	result.Summary.ServiceCount = len(result.Services)
	return Dedup(result), nil
}

func firstSource(services []model.Service, fallback string) string {
	for _, s := range services {
		if s.Source != "" {
			return s.Source
		}
	}
	if fallback != "" {
		return fallback
	}
	return "parse"
}
