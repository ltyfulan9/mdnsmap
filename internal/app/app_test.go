package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunParseEndToEndText(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"parse", "--input", "../../testdata/mdns_qnap_sample.txt", "--output", "text"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d stderr=%s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"5000/tcp qdiscover", "accessType=https", "accessPort=86", "model=TS-X64", "device-info", "answers:", "_qdiscover._tcp.local"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q\n%s", want, out)
		}
	}
}

func TestRunParseEndToEndPortFilter(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"parse", "--input", "../../testdata/mdns_qnap_sample.txt", "--ports", "5000-5000", "--output", "text"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d stderr=%s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "5000/tcp http") || !strings.Contains(out, "5000/tcp qdiscover") {
		t.Fatalf("expected 5000 services, got\n%s", out)
	}
	for _, filtered := range []string{"9/tcp workstation", "445/tcp smb", "548/tcp afpovertcp"} {
		if strings.Contains(out, filtered) {
			t.Fatalf("expected %s to be filtered, got\n%s", filtered, out)
		}
	}
}

func TestRunWritesOutputFile(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "result.json")
	var stdout, stderr bytes.Buffer
	code := Run([]string{"parse", "--input", "../../testdata/mdns_qnap_sample.txt", "--output", "json", "--output-file", outFile}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d stderr=%s", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected stdout to be empty when output-file is used, got %q", stdout.String())
	}
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if !strings.Contains(string(data), "\"errors\": []") || !strings.Contains(string(data), "\"services\"") {
		t.Fatalf("unexpected output file content: %s", data)
	}
}

func TestRunRejectsPublicCIDRByDefault(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"scan", "--cidr", "8.8.8.0/24", "--timeout", "1ms", "--output", "json"}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("expected public CIDR active scan to be rejected")
	}
	if !strings.Contains(stderr.String(), "--allow-public") {
		t.Fatalf("expected safety hint, got %s", stderr.String())
	}
}
