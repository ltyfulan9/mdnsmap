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
	sortUnique := func(in []string) []string {
		seen := map[string]bool{}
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
	fillSummary(&result)
	return result
}

func fillSummary(result *model.ScanResult) {
	result.Summary.AssetCount = len(result.Assets)
	result.Summary.ServiceCount = len(result.Services)
	result.Summary.RecordCount = len(result.RawRecords)
	result.Summary.PTRCount = len(result.Answers.PTR)
	result.Summary.SRVCount = len(result.Answers.SRV)
	result.Summary.TXTCount = len(result.Answers.TXT)
	result.Summary.ACount = len(result.Answers.A)
	result.Summary.AAAACount = len(result.Answers.AAAA)
	parseErrors := 0
	for _, svc := range result.Services {
		parseErrors += len(svc.Banner.ParseErrors)
	}
	result.Summary.ParseErrorCount = parseErrors
	result.Summary.ErrorCount = len(result.Errors)
}
