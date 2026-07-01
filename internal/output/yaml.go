package output

import (
	"fmt"
	"io"

	"mdnsmap/internal/model"
)

func WriteYAML(w io.Writer, result model.ScanResult) error {
	fmt.Fprintln(w, "assets:")
	for _, a := range result.Assets {
		fmt.Fprintf(w, "  - ip: %q\n", a.IP)
		fmt.Fprintf(w, "    hostname: %q\n", a.Hostname)
		fmt.Fprintln(w, "    services:")
		for _, s := range a.Services {
			fmt.Fprintf(w, "      - service_type: %q\n", s.ServiceType)
			fmt.Fprintf(w, "        port: %d\n", s.Port)
			fmt.Fprintf(w, "        banner_summary: %q\n", s.Banner.Summary)
		}
	}
	return nil
}
