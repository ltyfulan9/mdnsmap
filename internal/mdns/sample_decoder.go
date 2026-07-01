package mdns

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"mdnsmap/internal/model"
	"mdnsmap/internal/parser"
)

var serviceHeaderRe = regexp.MustCompile(`^\s*(?:(\d+)/(tcp|udp)\s+)?([A-Za-z0-9_.-]+):\s*$`)

func DecodeSample(r io.Reader, source string) (model.ScanResult, error) {
	var res model.ScanResult
	res.Answers = model.Answers{}
	var current *model.Service
	section := ""
	answerType := ""
	flush := func() {
		if current != nil {
			parser.EnrichService(current)
			res.Services = append(res.Services, *current)
			current = nil
		}
	}
	s := bufio.NewScanner(r)
	for s.Scan() {
		line := strings.TrimRight(s.Text(), "\r")
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		lower := strings.ToLower(trim)
		switch lower {
		case "services:":
			flush()
			section = "services"
			answerType = ""
			continue
		case "answers:":
			flush()
			section = "answers"
			answerType = ""
			continue
		}
		if section == "answers" {
			if strings.HasSuffix(trim, ":") && !strings.Contains(trim, "=") {
				answerType = strings.ToUpper(strings.TrimSuffix(trim, ":"))
				continue
			}
			appendAnswer(&res.Answers, answerType, trim)
			res.RawRecords = append(res.RawRecords, model.MDNSRecord{Type: answerType, Value: trim, Raw: line})
			continue
		}
		if section == "services" {
			if m := serviceHeaderRe.FindStringSubmatch(line); len(m) > 0 && !strings.Contains(trim, "=") {
				flush()
				port := 0
				noPort := false
				if m[1] != "" {
					port, _ = strconv.Atoi(m[1])
				} else {
					noPort = true
				}
				serviceType := parser.ClassifyServiceType(m[3])
				portText := ""
				if port > 0 {
					portText = fmt.Sprintf("%d/%s", port, firstNonEmpty(m[2], "tcp"))
				}
				current = &model.Service{
					ServiceType: serviceType,
					Protocol:    firstNonEmpty(m[2], "tcp"),
					Port:        port,
					PortText:    portText,
					TXT:         map[string]string{},
					Source:      source,
					NoPort:      noPort,
					Raw:         trim,
				}
				continue
			}
			if current == nil {
				res.Errors = append(res.Errors, "field without service: "+trim)
				continue
			}
			if !strings.Contains(trim, "=") {
				res.Errors = append(res.Errors, "unrecognized service line: "+trim)
				continue
			}
			kv := strings.SplitN(trim, "=", 2)
			key, val := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
			current.TXT[key] = val
			switch strings.ToLower(key) {
			case "name":
				current.Name = val
			case "ipv4":
				current.IPv4 = val
			case "ipv6":
				current.IPv6 = val
			case "hostname", "host":
				current.Hostname = val
				current.Host = val
			case "ttl":
				if ttl, err := strconv.Atoi(val); err == nil {
					current.TTL = ttl
				}
			case "txt":
				for k, v := range parser.ParseTXT(val) {
					current.TXT[k] = v
				}
			}
			res.RawRecords = append(res.RawRecords, model.MDNSRecord{Type: "TXT", Name: current.ServiceType, Value: key + "=" + val, TTL: current.TTL, Raw: line})
		}
	}
	flush()
	if err := s.Err(); err != nil {
		return res, err
	}
	for i := range res.Services {
		if res.Services[i].Source == "" {
			res.Services[i].Source = source
		}
	}
	res.Assets = AssembleAssets(res.Services, res.Answers, res.RawRecords, source)
	res.Summary.AssetCount = len(res.Assets)
	res.Summary.ServiceCount = len(res.Services)
	res.Summary.ErrorCount = len(res.Errors)
	if len(res.Assets) == 0 && len(res.Services) > 0 {
		res.Assets = []model.Asset{{Services: res.Services, Answers: res.Answers, Source: source, RawRecords: res.RawRecords, FirstSeen: time.Now()}}
	}
	return res, nil
}

func appendAnswer(a *model.Answers, typ, val string) {
	switch strings.ToUpper(typ) {
	case "PTR":
		a.PTR = append(a.PTR, val)
	case "SRV":
		a.SRV = append(a.SRV, val)
	case "TXT":
		a.TXT = append(a.TXT, val)
	case "A":
		a.A = append(a.A, val)
	case "AAAA":
		a.AAAA = append(a.AAAA, val)
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
