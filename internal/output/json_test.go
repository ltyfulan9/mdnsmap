package output

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"mdnsmap/internal/mdns"
)

func TestJSONOutput(t *testing.T) {
	f, err := os.Open("../../testdata/mdns_qnap_sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := mdns.DecodeSample(f, "parse")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := WriteJSON(&b, res); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"\"assets\"", "\"services\"", "\"answers\"", "qdiscover", "TS-X64"} {
		if !strings.Contains(out, want) {
			t.Fatalf("json missing %s: %s", want, out)
		}
	}
}
