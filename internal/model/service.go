package model

type Service struct {
	Name        string            `json:"name,omitempty"`
	ServiceType string            `json:"service_type"`
	Protocol    string            `json:"protocol,omitempty"`
	Port        int               `json:"port"`
	PortText    string            `json:"port_text,omitempty"`
	Host        string            `json:"host,omitempty"`
	Hostname    string            `json:"hostname,omitempty"`
	IPv4        string            `json:"ipv4,omitempty"`
	IPv6        string            `json:"ipv6,omitempty"`
	TTL         int               `json:"ttl,omitempty"`
	TXT         map[string]string `json:"txt,omitempty"`
	Banner      Banner            `json:"banner"`
	Raw         string            `json:"raw,omitempty"`
	Source      string            `json:"source"`
	Confidence  float64           `json:"confidence"`
	NoPort      bool              `json:"no_port,omitempty"`
}
