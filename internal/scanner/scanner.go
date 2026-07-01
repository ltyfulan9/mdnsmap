package scanner

import (
	"mdnsmap/internal/mdns"
	"mdnsmap/internal/model"
	"mdnsmap/internal/netutil"
)

func ApplyFilters(result model.ScanResult, cidrRaw, portsRaw string) (model.ScanResult, error) {
	cidr, err := netutil.ParseCIDR(cidrRaw)
	if err != nil {
		return result, err
	}
	ports, err := netutil.ParsePortRange(portsRaw)
	if err != nil {
		return result, err
	}
	services := []model.Service{}
	for _, svc := range result.Services {
		if !netutil.IPAllowed(svc.IPv4, cidr) {
			continue
		}
		if !netutil.PortAllowed(ports, svc.Port, svc.NoPort) {
			continue
		}
		services = append(services, svc)
	}
	result.Services = services
	result.Assets = mdns.AssembleAssets(services, result.Answers, result.RawRecords, firstSource(services))
	result.Summary.AssetCount = len(result.Assets)
	result.Summary.ServiceCount = len(result.Services)
	return Dedup(result), nil
}

func firstSource(services []model.Service) string {
	for _, s := range services {
		if s.Source != "" {
			return s.Source
		}
	}
	return "parse"
}
