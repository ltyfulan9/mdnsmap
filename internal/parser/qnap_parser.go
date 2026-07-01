package parser

import (
	"strconv"

	"mdnsmap/internal/model"
)

func parseQDiscover(s *model.Service, b *model.Banner) {
	b.Vendor = "QNAP"
	b.Product = "QNAP NAS Discovery"
	b.AccessType = first(s.TXT, "accessType", "access_type")
	if p := first(s.TXT, "accessPort", "access_port"); p != "" {
		if port, err := strconv.Atoi(p); err == nil {
			b.AccessPort = port
		} else {
			b.ParseErrors = append(b.ParseErrors, "invalid accessPort: "+p)
		}
	}
	b.Model = first(s.TXT, "model")
	b.DisplayModel = first(s.TXT, "displayModel", "display_model")
	b.FirmwareVersion = first(s.TXT, "fwVer", "firmware", "firmwareVersion")
	b.FirmwareBuild = first(s.TXT, "fwBuildNum", "fwBuild", "build")
	b.Confidence = 0.98
}
