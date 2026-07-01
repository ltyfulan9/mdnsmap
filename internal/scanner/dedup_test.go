package scanner

import (
	"os"
	"testing"

	"mdnsmap/internal/mdns"
)

func TestPortFilterAndDedup(t *testing.T) {
	f, err := os.Open("../../testdata/mdns_qnap_sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := mdns.DecodeSample(f, "parse")
	if err != nil {
		t.Fatal(err)
	}
	filtered, err := ApplyFilters(res, "192.168.1.0/24", "5000-5000")
	if err != nil {
		t.Fatal(err)
	}
	seenHTTP, seenQ := false, false
	for _, s := range filtered.Services {
		if s.Port == 5000 && s.ServiceType == "http" {
			seenHTTP = true
		}
		if s.Port == 5000 && s.ServiceType == "qdiscover" {
			seenQ = true
		}
		if s.Port != 0 && s.Port != 5000 {
			t.Fatalf("unexpected port after filter: %#v", s)
		}
	}
	if !seenHTTP || !seenQ {
		t.Fatalf("expected http and qdiscover on 5000, got %#v", filtered.Services)
	}
}
