package mdns

import (
	"time"

	"mdnsmap/internal/model"
)

type DiscoverOptions struct {
	Timeout   time.Duration
	Interface string
	// Address is optional and intended for integration tests or lab responders.
	// Empty means the standard mDNS multicast address 224.0.0.251:5353.
	Address string
}

type queryFunc func(name string, qtype uint16, timeout time.Duration) []model.MDNSRecord

func Discover(timeout time.Duration) (model.ScanResult, error) {
	return DiscoverWithOptions(DiscoverOptions{Timeout: timeout})
}

func DiscoverWithOptions(opt DiscoverOptions) (model.ScanResult, error) {
	if opt.Timeout <= 0 {
		opt.Timeout = 5 * time.Second
	}
	query := func(name string, qtype uint16, timeout time.Duration) []model.MDNSRecord {
		recs, err := QueryWithOptions(QueryOptions{Name: name, QType: qtype, Timeout: timeout, Interface: opt.Interface, Address: opt.Address})
		if err != nil {
			return nil
		}
		return recs
	}
	return discoverWithQuery(opt.Timeout, query), nil
}

func discoverWithQuery(timeout time.Duration, query queryFunc) model.ScanResult {
	recs := query("_services._dns-sd._udp.local", TypePTR, timeout)
	serviceTypes := map[string]bool{}
	instances := map[string]bool{}
	targets := map[string]bool{}
	for _, r := range recs {
		if r.Type == "PTR" && r.Value != "" {
			serviceTypes[r.Value] = true
		}
	}
	stepTimeout := timeout / 3
	if stepTimeout < 500*time.Millisecond {
		stepTimeout = 500 * time.Millisecond
	}
	for st := range serviceTypes {
		more := query(st, TypePTR, stepTimeout)
		recs = append(recs, more...)
		for _, r := range more {
			if r.Type == "PTR" && r.Value != "" {
				instances[r.Value] = true
			}
			if r.Type == "SRV" && r.Target != "" {
				targets[r.Target] = true
			}
		}
	}
	for inst := range instances {
		more := query(inst, TypeSRV, stepTimeout)
		recs = append(recs, more...)
		for _, r := range more {
			if r.Type == "SRV" && r.Target != "" {
				targets[r.Target] = true
			}
		}
		recs = append(recs, query(inst, TypeTXT, stepTimeout)...)
	}
	for target := range targets {
		recs = append(recs, query(target, TypeA, stepTimeout)...)
		recs = append(recs, query(target, TypeAAAA, stepTimeout)...)
	}
	res := AssembleFromRecords(recs, "active")
	if len(recs) == 0 {
		res.Errors = append(res.Errors, "no mDNS response received before timeout")
		res.Summary.ErrorCount = len(res.Errors)
	}
	return res
}
