package scanner

import "mdnsmap/internal/model"

func Merge(results ...model.ScanResult) model.ScanResult {
	var out model.ScanResult
	for _, r := range results {
		out.Assets = append(out.Assets, r.Assets...)
		out.Services = append(out.Services, r.Services...)
		out.RawRecords = append(out.RawRecords, r.RawRecords...)
		out.Errors = append(out.Errors, r.Errors...)
		out.Answers.PTR = append(out.Answers.PTR, r.Answers.PTR...)
		out.Answers.SRV = append(out.Answers.SRV, r.Answers.SRV...)
		out.Answers.TXT = append(out.Answers.TXT, r.Answers.TXT...)
		out.Answers.A = append(out.Answers.A, r.Answers.A...)
		out.Answers.AAAA = append(out.Answers.AAAA, r.Answers.AAAA...)
	}
	out.Summary.AssetCount = len(out.Assets)
	out.Summary.ServiceCount = len(out.Services)
	out.Summary.ErrorCount = len(out.Errors)
	return Dedup(out)
}
