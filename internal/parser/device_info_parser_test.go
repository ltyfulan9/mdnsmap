package parser

import (
	"testing"

	"mdnsmap/internal/model"
)

func TestDeviceInfoParser(t *testing.T) {
	s := model.Service{ServiceType: "device-info", TXT: map[string]string{"model": "Xserve", "Name": "slw-nas"}}
	EnrichService(&s)
	if s.Banner.Model != "Xserve" || s.Name != "slw-nas" {
		t.Fatalf("unexpected device-info banner: %#v", s.Banner)
	}
}
