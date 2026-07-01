package mdns

import (
	"testing"
	"time"

	"mdnsmap/internal/model"
)

func TestDiscoverWithQueryWalksDNSServiceChain(t *testing.T) {
	queryLog := []string{}
	query := func(name string, qtype uint16, timeout time.Duration) []model.MDNSRecord {
		queryLog = append(queryLog, name)
		switch name {
		case "_services._dns-sd._udp.local":
			return []model.MDNSRecord{{Type: "PTR", Name: name, Value: "_qdiscover._tcp.local", TTL: 10}}
		case "_qdiscover._tcp.local":
			return []model.MDNSRecord{{Type: "PTR", Name: name, Value: "slw-nas._qdiscover._tcp.local", TTL: 10}}
		case "slw-nas._qdiscover._tcp.local":
			if qtype == TypeSRV {
				return []model.MDNSRecord{{Type: "SRV", Name: name, Target: "slw-nas.local", Port: 5000, TTL: 10}}
			}
			if qtype == TypeTXT {
				return []model.MDNSRecord{{Type: "TXT", Name: name, TXT: map[string]string{"accessType": "https", "accessPort": "86", "model": "TS-X64"}, TTL: 10}}
			}
		case "slw-nas.local":
			if qtype == TypeA {
				return []model.MDNSRecord{{Type: "A", Name: name, IP: "192.168.1.20", TTL: 10}}
			}
			if qtype == TypeAAAA {
				return []model.MDNSRecord{{Type: "AAAA", Name: name, IP: "fe80::265e:beff:fe69:a313", TTL: 10}}
			}
		}
		return nil
	}
	res := discoverWithQuery(3*time.Second, query)
	if len(queryLog) < 5 {
		t.Fatalf("expected discovery chain queries, got %v", queryLog)
	}
	if len(res.Services) != 1 {
		t.Fatalf("expected one service, got %d: %+v", len(res.Services), res.Services)
	}
	svc := res.Services[0]
	if svc.Port != 5000 || svc.IPv4 != "192.168.1.20" || svc.Banner.Model != "TS-X64" || svc.Banner.AccessPort != 86 {
		t.Fatalf("bad assembled service: %+v", svc)
	}
}
