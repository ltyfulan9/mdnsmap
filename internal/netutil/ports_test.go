package netutil

import "testing"

func TestParsePortRange(t *testing.T) {
	pr, err := ParsePortRange("80,443,5000-6000")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[int]bool{80: true, 443: true, 5000: true, 5500: true, 6001: false}
	for port, want := range cases {
		if got := PortAllowed(pr, port, false); got != want {
			t.Fatalf("port %d got %v want %v", port, got, want)
		}
	}
}

func TestNoPortAllowed(t *testing.T) {
	pr, _ := ParsePortRange("5000-5000")
	if !PortAllowed(pr, 0, true) {
		t.Fatal("no-port services should be retained")
	}
}
