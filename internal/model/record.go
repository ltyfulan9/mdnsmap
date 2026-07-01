package model

type MDNSRecord struct {
	Type   string            `json:"type"`
	Name   string            `json:"name"`
	Value  string            `json:"value,omitempty"`
	Target string            `json:"target,omitempty"`
	Port   int               `json:"port,omitempty"`
	TTL    int               `json:"ttl,omitempty"`
	TXT    map[string]string `json:"txt,omitempty"`
	IP     string            `json:"ip,omitempty"`
	Raw    string            `json:"raw,omitempty"`
}

type Answers struct {
	PTR  []string `json:"ptr,omitempty"`
	SRV  []string `json:"srv,omitempty"`
	TXT  []string `json:"txt,omitempty"`
	A    []string `json:"a,omitempty"`
	AAAA []string `json:"aaaa,omitempty"`
}
