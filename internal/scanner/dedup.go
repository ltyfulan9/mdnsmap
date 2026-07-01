package scanner

import (
	"fmt"
	"sort"

	"mdnsmap/internal/model"
)

func Dedup(result model.ScanResult) model.ScanResult {
	seenServices := map[string]bool{}
	services := make([]model.Service, 0, len(result.Services))
	for _, s := range result.Services {
		key := fmt.Sprintf("%s|%s|%s|%d", s.IPv4, s.Hostname, s.ServiceType, s.Port)
		if seenServices[key] {
			continue
		}
		seenServices[key] = true
		services = append(services, s)
	}
	result.Services = services
	seen := map[string]bool{}
	sortUnique := func(in []string) []string {
		seen = map[string]bool{}
		out := []string{}
		for _, v := range in {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
		sort.Strings(out)
		return out
	}
	result.Answers.PTR = sortUnique(result.Answers.PTR)
	result.Answers.SRV = sortUnique(result.Answers.SRV)
	result.Answers.TXT = sortUnique(result.Answers.TXT)
	result.Answers.A = sortUnique(result.Answers.A)
	result.Answers.AAAA = sortUnique(result.Answers.AAAA)
	result.Summary.ServiceCount = len(result.Services)
	result.Summary.ErrorCount = len(result.Errors)
	return result
}
