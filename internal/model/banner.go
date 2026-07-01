package model

type Banner struct {
	Summary         string            `json:"summary,omitempty"`
	Fields          map[string]string `json:"fields,omitempty"`
	Vendor          string            `json:"vendor,omitempty"`
	Product         string            `json:"product,omitempty"`
	Model           string            `json:"model,omitempty"`
	DisplayModel    string            `json:"display_model,omitempty"`
	FirmwareVersion string            `json:"firmware_version,omitempty"`
	FirmwareBuild   string            `json:"firmware_build,omitempty"`
	AccessType      string            `json:"access_type,omitempty"`
	AccessPort      int               `json:"access_port,omitempty"`
	Path            string            `json:"path,omitempty"`
	MAC             string            `json:"mac,omitempty"`
	ParseErrors     []string          `json:"parse_errors,omitempty"`
	Confidence      float64           `json:"confidence"`
}
