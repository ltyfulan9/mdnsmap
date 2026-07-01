package fofa

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"mdnsmap/internal/mdns"
	"mdnsmap/internal/model"
	"mdnsmap/internal/scanner"
)

func ParseSample(r io.Reader) (model.ScanResult, error) {
	var sf SampleFile
	dec := json.NewDecoder(r)
	if err := dec.Decode(&sf); err != nil {
		return model.ScanResult{}, err
	}
	if len(sf.Results) == 0 {
		return model.ScanResult{}, fmt.Errorf("fofa sample has no results")
	}
	var results []model.ScanResult
	for _, item := range sf.Results {
		res, err := mdns.DecodeSample(strings.NewReader(item.Banner), "fofa")
		if err != nil {
			return model.ScanResult{}, err
		}
		for i := range res.Services {
			if res.Services[i].IPv4 == "" {
				res.Services[i].IPv4 = item.IP
			}
			if res.Services[i].Source == "" {
				res.Services[i].Source = "fofa"
			}
		}
		results = append(results, res)
	}
	return scanner.Merge(results...), nil
}
