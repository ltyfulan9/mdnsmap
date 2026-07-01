package mdns

import (
	"fmt"
	"strings"
	"time"

	"mdnsmap/internal/model"
	"mdnsmap/internal/parser"
)

func AssembleAssets(services []model.Service, answers model.Answers, records []model.MDNSRecord, source string) []model.Asset {
	assets := map[string]*model.Asset{}
	for _, svc := range services {
		if svc.ServiceType == "" {
			svc.ServiceType = parser.ClassifyServiceType(svc.Raw)
		}
		key := svc.IPv4
		if key == "" {
			key = svc.Hostname
		}
		if key == "" {
			key = "unknown"
		}
		asset, ok := assets[key]
		if !ok {
			asset = &model.Asset{IP: svc.IPv4, IPv4: svc.IPv4, IPv6: svc.IPv6, Hostname: svc.Hostname, Answers: answers, Source: source, RawRecords: records, FirstSeen: time.Now()}
			if asset.IP == "" {
				asset.IP = key
			}
			assets[key] = asset
		}
		if asset.IPv4 == "" {
			asset.IPv4 = svc.IPv4
		}
		if asset.IPv6 == "" {
			asset.IPv6 = svc.IPv6
		}
		if asset.Hostname == "" {
			asset.Hostname = svc.Hostname
		}
		asset.Services = append(asset.Services, svc)
	}
	out := make([]model.Asset, 0, len(assets))
	for _, a := range assets {
		out = append(out, *a)
	}
	return out
}

func AssembleFromRecords(records []model.MDNSRecord, source string) model.ScanResult {
	answers := model.Answers{}
	hostIPv4 := map[string]string{}
	hostIPv6 := map[string]string{}
	txtByInstance := map[string]map[string]string{}
	srvByInstance := map[string]model.MDNSRecord{}
	serviceTypeByInstance := map[string]string{}
	for _, r := range records {
		name := strings.TrimSuffix(r.Name, ".")
		switch strings.ToUpper(r.Type) {
		case "PTR":
			answers.PTR = append(answers.PTR, r.Value)
			serviceTypeByInstance[r.Value] = parser.ClassifyServiceType(name)
		case "SRV":
			answers.SRV = append(answers.SRV, fmt.Sprintf("%s %s:%d", name, r.Target, r.Port))
			srvByInstance[name] = r
		case "TXT":
			answers.TXT = append(answers.TXT, name)
			txtByInstance[name] = r.TXT
		case "A":
			answers.A = append(answers.A, r.IP)
			hostIPv4[name] = r.IP
		case "AAAA":
			answers.AAAA = append(answers.AAAA, r.IP)
			hostIPv6[name] = r.IP
		}
	}
	var services []model.Service
	usedTXT := map[string]bool{}
	for instance, srv := range srvByInstance {
		host := strings.TrimSuffix(srv.Target, ".")
		txt := txtByInstance[instance]
		if txt == nil {
			txt = map[string]string{}
		}
		serviceType := serviceTypeByInstance[instance]
		if serviceType == "" {
			serviceType = parser.ClassifyServiceType(instance)
		}
		svc := model.Service{Name: parser.FriendlyInstanceName(instance, serviceType), ServiceType: serviceType, Protocol: "tcp", Port: srv.Port, PortText: fmt.Sprintf("%d/tcp", srv.Port), Host: host, Hostname: host, IPv4: hostIPv4[host], IPv6: hostIPv6[host], TTL: srv.TTL, TXT: txt, Raw: instance, Source: source}
		parser.EnrichService(&svc)
		services = append(services, svc)
		usedTXT[instance] = true
	}
	// Some DNS-SD records, especially _device-info._tcp.local, can carry useful
	// TXT banner data without a meaningful service port. Preserve them as no-port
	// services instead of dropping the asset from the measurement output.
	for instance, txt := range txtByInstance {
		if usedTXT[instance] {
			continue
		}
		serviceType := serviceTypeByInstance[instance]
		if serviceType == "" {
			serviceType = parser.ClassifyServiceType(instance)
		}
		if serviceType == "unknown" && !strings.Contains(instance, "device-info") {
			continue
		}
		hostname := txt["Hostname"]
		if hostname == "" {
			hostname = txt["host"]
		}
		svc := model.Service{Name: parser.FriendlyInstanceName(instance, serviceType), ServiceType: serviceType, Protocol: "tcp", NoPort: true, Hostname: hostname, Host: hostname, IPv4: hostIPv4[hostname], IPv6: hostIPv6[hostname], TXT: txt, Raw: instance, Source: source}
		parser.EnrichService(&svc)
		services = append(services, svc)
	}
	res := model.ScanResult{Services: services, Answers: answers, RawRecords: records}
	res.Summary.Source = source
	res.Assets = AssembleAssets(services, answers, records, source)
	res.Summary.AssetCount = len(res.Assets)
	res.Summary.ServiceCount = len(services)
	res.Summary.RecordCount = len(records)
	res.Summary.PTRCount = len(answers.PTR)
	res.Summary.SRVCount = len(answers.SRV)
	res.Summary.TXTCount = len(answers.TXT)
	res.Summary.ACount = len(answers.A)
	res.Summary.AAAACount = len(answers.AAAA)
	return res
}
