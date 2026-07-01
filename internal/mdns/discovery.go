package mdns

import (
	"time"

	"mdnsmap/internal/model"
)

func Discover(timeout time.Duration) (model.ScanResult, error) {
	recs, err := Query("_services._dns-sd._udp.local", timeout)
	if err != nil {
		return model.ScanResult{}, err
	}
	serviceTypes := map[string]bool{}
	for _, r := range recs {
		if r.Type == "PTR" && r.Value != "" {
			serviceTypes[r.Value] = true
		}
	}
	for st := range serviceTypes {
		more, err := Query(st, timeout/2)
		if err == nil {
			recs = append(recs, more...)
		}
	}
	return AssembleFromRecords(recs, "active"), nil
}
