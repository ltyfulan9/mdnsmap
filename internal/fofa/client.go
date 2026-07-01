package fofa

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"mdnsmap/internal/model"
)

type Client struct {
	HTTPClient *http.Client
	BaseURL    string
}

func NewClient() Client {
	return Client{HTTPClient: &http.Client{Timeout: 15 * time.Second}, BaseURL: "https://fofa.info/api/v1/search/all"}
}

func (c Client) Search(q Query) ([]model.FOFAResult, error) {
	email := os.Getenv("FOFA_EMAIL")
	key := os.Getenv("FOFA_KEY")
	token := os.Getenv("FOFA_TOKEN")
	if token == "" && (email == "" || key == "") {
		return nil, fmt.Errorf("missing FOFA credentials: set FOFA_EMAIL+FOFA_KEY or FOFA_TOKEN")
	}
	if q.Query == "" {
		q.Query = `protocol="mdns"`
	}
	if q.Size <= 0 {
		q.Size = 20
	}
	if q.Fields == "" {
		q.Fields = "host,ip,port,protocol,banner"
	}
	u, _ := url.Parse(c.BaseURL)
	params := u.Query()
	params.Set("qbase64", base64.StdEncoding.EncodeToString([]byte(q.Query)))
	params.Set("size", strconv.Itoa(q.Size))
	params.Set("fields", q.Fields)
	if token != "" {
		params.Set("key", token)
	} else {
		params.Set("email", email)
		params.Set("key", key)
	}
	u.RawQuery = params.Encode()
	resp, err := c.HTTPClient.Get(u.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("fofa api status %s", resp.Status)
	}
	var api APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&api); err != nil {
		return nil, err
	}
	if api.Error {
		return nil, fmt.Errorf("fofa api error: %s", api.ErrMsg)
	}
	fields := strings.Split(q.Fields, ",")
	out := []model.FOFAResult{}
	for _, row := range api.Results {
		item := model.FOFAResult{Raw: row}
		for i, f := range fields {
			if i >= len(row) {
				continue
			}
			v := fmt.Sprint(row[i])
			switch strings.TrimSpace(f) {
			case "host":
				item.Host = v
			case "ip":
				item.IP = v
			case "port":
				p, _ := strconv.Atoi(v)
				item.Port = p
			case "protocol":
				item.Protocol = v
			case "banner":
				item.Banner = v
			}
		}
		out = append(out, item)
	}
	return out, nil
}
