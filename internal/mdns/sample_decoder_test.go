package mdns

import (
	"os"
	"testing"
)

func TestDecodeQNAPSample(t *testing.T) {
	f, err := os.Open("../../testdata/mdns_qnap_sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := DecodeSample(f, "parse")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Answers.PTR) < 6 {
		t.Fatalf("expected at least 6 PTR answers, got %d", len(res.Answers.PTR))
	}
	var q, device, http bool
	for _, s := range res.Services {
		switch s.ServiceType {
		case "qdiscover":
			q = true
			if s.Port != 5000 || s.Banner.AccessType != "https" || s.Banner.AccessPort != 86 || s.Banner.Model != "TS-X64" || s.Banner.DisplayModel != "TS-464C" || s.Banner.FirmwareVersion != "5.2.9" || s.Banner.FirmwareBuild != "20260214" {
				t.Fatalf("bad qdiscover: %#v", s)
			}
		case "device-info":
			device = true
			if !s.NoPort || s.Banner.Model != "Xserve" {
				t.Fatalf("bad device-info: %#v", s)
			}
		case "http":
			http = true
			if s.Port != 5000 || s.Banner.Path != "/" {
				t.Fatalf("bad http: %#v", s)
			}
		}
	}
	if !q || !device || !http {
		t.Fatalf("missing service q=%v device=%v http=%v", q, device, http)
	}
}
