package model

import "time"

type Asset struct {
	IP         string       `json:"ip"`
	IPv4       string       `json:"ipv4,omitempty"`
	IPv6       string       `json:"ipv6,omitempty"`
	Hostname   string       `json:"hostname,omitempty"`
	Services   []Service    `json:"services"`
	Answers    Answers      `json:"answers"`
	Source     string       `json:"source"`
	RawRecords []MDNSRecord `json:"raw_records,omitempty"`
	FirstSeen  time.Time    `json:"first_seen"`
}
