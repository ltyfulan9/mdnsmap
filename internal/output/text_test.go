package output

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"mdnsmap/internal/mdns"
)

func TestTextOutput(t *testing.T) {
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
	if err := WriteText(&b, res); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"services:", "5000/tcp qdiscover", "accessType=https", "answers:", "PTR:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("text missing %s: %s", want, out)
		}
	}
}
