package parser

import (
	"testing"

	"mdnsmap/internal/model"
)

func TestQDiscoverParser(t *testing.T) {
	s := model.Service{ServiceType: "qdiscover", TXT: map[string]string{"accessType": "https", "accessPort": "86", "model": "TS-X64", "displayModel": "TS-464C", "fwVer": "5.2.9", "fwBuildNum": "20260214"}}
	EnrichService(&s)
	if s.Banner.AccessType != "https" || s.Banner.AccessPort != 86 || s.Banner.Model != "TS-X64" || s.Banner.DisplayModel != "TS-464C" || s.Banner.FirmwareVersion != "5.2.9" || s.Banner.FirmwareBuild != "20260214" {
		t.Fatalf("unexpected qdiscover banner: %#v", s.Banner)
	}
}
