package fofa

import (
	"os"
	"testing"
)

func TestFOFASampleParse(t *testing.T) {
	f, err := os.Open("../../testdata/fofa_mdns_sample.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := ParseSample(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Services) == 0 {
		t.Fatal("expected services from fofa sample")
	}
	found := false
	for _, s := range res.Services {
		if s.ServiceType == "qdiscover" && s.Banner.Model == "TS-X64" {
			found = true
		}
	}
	if !found {
		t.Fatalf("qdiscover not found in fofa result: %#v", res.Services)
	}
}
