package parser

import "testing"

func TestParseTXT(t *testing.T) {
	m := ParseTXT("accessType=https,accessPort=86,model=TS-X64,flag")
	if m["accessType"] != "https" || m["accessPort"] != "86" || m["model"] != "TS-X64" || m["flag"] != "true" {
		t.Fatalf("unexpected txt map: %#v", m)
	}
}
