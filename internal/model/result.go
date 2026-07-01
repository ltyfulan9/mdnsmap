package model

// Summary is intentionally explicit because the CLI is used as a measurement
// tool. It lets users see whether an empty result came from no responses,
// filtering, or parser errors.
type Summary struct {
	Source          string `json:"source,omitempty"`
	AssetCount      int    `json:"asset_count"`
	ServiceCount    int    `json:"service_count"`
	RecordCount     int    `json:"record_count"`
	PTRCount        int    `json:"ptr_count"`
	SRVCount        int    `json:"srv_count"`
	TXTCount        int    `json:"txt_count"`
	ACount          int    `json:"a_count"`
	AAAACount       int    `json:"aaaa_count"`
	FilteredByCIDR  int    `json:"filtered_by_cidr"`
	FilteredByPort  int    `json:"filtered_by_port"`
	ParseErrorCount int    `json:"parse_error_count"`
	ErrorCount      int    `json:"error_count"`
}

type ScanResult struct {
	Assets     []Asset      `json:"assets"`
	Services   []Service    `json:"services"`
	Answers    Answers      `json:"answers"`
	RawRecords []MDNSRecord `json:"raw_records"`
	Summary    Summary      `json:"summary"`
	Errors     []string     `json:"errors"`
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
	AllowPublic bool
	MaxResults  int
}
