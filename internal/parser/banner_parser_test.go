package parser

import (
	"testing"

	"mdnsmap/internal/model"
)

func TestHTTPAndWorkstationParser(t *testing.T) {
	httpSvc := model.Service{ServiceType: "http", TXT: map[string]string{"path": "/"}}
	EnrichService(&httpSvc)
	if httpSvc.Banner.Path != "/" {
		t.Fatalf("http path not parsed: %#v", httpSvc.Banner)
	}
	ws := model.Service{ServiceType: "workstation", Name: "slw-nas [24:5e:be:69:a3:13]", TXT: map[string]string{"Name": "slw-nas [24:5e:be:69:a3:13]"}}
	EnrichService(&ws)
	if ws.Banner.MAC != "24:5e:be:69:a3:13" {
		t.Fatalf("mac not parsed: %#v", ws.Banner)
	}
}
