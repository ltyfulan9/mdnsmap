package model

type Summary struct {
	AssetCount   int `json:"asset_count"`
	ServiceCount int `json:"service_count"`
	ErrorCount   int `json:"error_count"`
}

type ScanResult struct {
	Assets     []Asset      `json:"assets"`
	Services   []Service    `json:"services"`
	Answers    Answers      `json:"answers"`
	RawRecords []MDNSRecord `json:"raw_records,omitempty"`
	Summary    Summary      `json:"summary"`
	Errors     []string     `json:"errors,omitempty"`
}

type PortRange struct {
	Raw     string   `json:"raw"`
	Ranges  [][2]int `json:"ranges"`
	Any     bool     `json:"any"`
	NoPorts bool     `json:"no_ports"`
}

type ScanConfig struct {
	Mode        string
	CIDR        string
	Ports       string
	Timeout     string
	Concurrency int
	Output      string
	OutputFile  string
	Input       string
	FOFAQuery   string
	FOFASize    int
	FOFAFields  string
	Iface       string
	Verbose     bool
	ShowVersion bool
}
