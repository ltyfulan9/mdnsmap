package output

import (
	"encoding/json"
	"io"

	"mdnsmap/internal/model"
)

func WriteJSON(w io.Writer, result model.ScanResult) error {
	result = NormalizeResult(result)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

func NormalizeResult(result model.ScanResult) model.ScanResult {
	if result.Assets == nil {
		result.Assets = []model.Asset{}
	}
	if result.Services == nil {
		result.Services = []model.Service{}
	}
	if result.RawRecords == nil {
		result.RawRecords = []model.MDNSRecord{}
	}
	if result.Errors == nil {
		result.Errors = []string{}
	}
	if result.Answers.PTR == nil {
		result.Answers.PTR = []string{}
	}
	if result.Answers.SRV == nil {
		result.Answers.SRV = []string{}
	}
	if result.Answers.TXT == nil {
		result.Answers.TXT = []string{}
	}
	if result.Answers.A == nil {
		result.Answers.A = []string{}
	}
	if result.Answers.AAAA == nil {
		result.Answers.AAAA = []string{}
	}
	for i := range result.Assets {
		if result.Assets[i].Services == nil {
			result.Assets[i].Services = []model.Service{}
		}
		if result.Assets[i].RawRecords == nil {
			result.Assets[i].RawRecords = []model.MDNSRecord{}
		}
	}
	return result
}
