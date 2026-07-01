package fofa

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestClientSearchBuildsFOFAQueryAndParsesRows(t *testing.T) {
	oldEmail, oldKey, oldToken := os.Getenv("FOFA_EMAIL"), os.Getenv("FOFA_KEY"), os.Getenv("FOFA_TOKEN")
	t.Cleanup(func() {
		os.Setenv("FOFA_EMAIL", oldEmail)
		os.Setenv("FOFA_KEY", oldKey)
		os.Setenv("FOFA_TOKEN", oldToken)
	})
	os.Setenv("FOFA_EMAIL", "user@example.com")
	os.Setenv("FOFA_KEY", "secret-key")
	os.Unsetenv("FOFA_TOKEN")

	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query().Get("qbase64")
		if r.URL.Query().Get("email") != "user@example.com" || r.URL.Query().Get("key") != "secret-key" {
			t.Fatalf("credentials not sent as expected: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":false,"size":1,"results":[["192.168.1.100:5353","192.168.1.100","5353","mdns","services:\n  5000/tcp qdiscover:\n    Name=slw-nas\n    IPv4=192.168.1.100\n    Hostname=slw-nas.local\n    TTL=10\n    accessType=https\n    accessPort=86\n    model=TS-X64\nanswers:\n  PTR:\n    _qdiscover._tcp.local\n"]]}`))
	}))
	defer srv.Close()

	c := Client{HTTPClient: srv.Client(), BaseURL: srv.URL}
	items, err := c.Search(Query{Query: `protocol="mdns"`, Size: 1, Fields: "host,ip,port,protocol,banner"})
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	decoded, _ := base64.StdEncoding.DecodeString(gotQuery)
	if string(decoded) != `protocol="mdns"` {
		t.Fatalf("bad qbase64, decoded=%q", decoded)
	}
	if len(items) != 1 || items[0].IP != "192.168.1.100" || items[0].Port != 5353 || !strings.Contains(items[0].Banner, "qdiscover") {
		t.Fatalf("bad parsed items: %+v", items)
	}
}

func TestClientSearchRequiresCredentials(t *testing.T) {
	oldEmail, oldKey, oldToken := os.Getenv("FOFA_EMAIL"), os.Getenv("FOFA_KEY"), os.Getenv("FOFA_TOKEN")
	t.Cleanup(func() {
		os.Setenv("FOFA_EMAIL", oldEmail)
		os.Setenv("FOFA_KEY", oldKey)
		os.Setenv("FOFA_TOKEN", oldToken)
	})
	os.Unsetenv("FOFA_EMAIL")
	os.Unsetenv("FOFA_KEY")
	os.Unsetenv("FOFA_TOKEN")
	_, err := NewClient().Search(Query{Query: `protocol="mdns"`})
	if err == nil || !strings.Contains(err.Error(), "missing FOFA credentials") {
		t.Fatalf("expected missing credentials error, got %v", err)
	}
}
