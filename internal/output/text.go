package output

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"mdnsmap/internal/model"
)

func WriteText(w io.Writer, result model.ScanResult) error {
	fmt.Fprintln(w, "services:")
	for _, svc := range result.Services {
		header := svc.ServiceType + ":"
		if svc.Port > 0 {
			proto := svc.Protocol
			if proto == "" {
				proto = "tcp"
			}
			header = fmt.Sprintf("%d/%s %s:", svc.Port, proto, svc.ServiceType)
		}
		fmt.Fprintf(w, "  %s\n", header)
		writeKV(w, "Name", svc.Name)
		writeKV(w, "IPv4", svc.IPv4)
		writeKV(w, "IPv6", svc.IPv6)
		writeKV(w, "Hostname", svc.Hostname)
		if svc.TTL > 0 {
			fmt.Fprintf(w, "    TTL=%d\n", svc.TTL)
		}
		if svc.Banner.MAC != "" {
			writeKV(w, "MAC", svc.Banner.MAC)
		}
		if svc.Banner.Path != "" {
			writeKV(w, "path", svc.Banner.Path)
		}
		line := bannerFields(svc.Banner)
		if line != "" {
			fmt.Fprintf(w, "    %s\n", line)
		}
	}
	fmt.Fprintln(w, "answers:")
	writeAnswer(w, "PTR", result.Answers.PTR)
	writeAnswer(w, "SRV", result.Answers.SRV)
	writeAnswer(w, "TXT", result.Answers.TXT)
	writeAnswer(w, "A", result.Answers.A)
	writeAnswer(w, "AAAA", result.Answers.AAAA)
	if len(result.Errors) > 0 {
		fmt.Fprintln(w, "errors:")
		for _, e := range result.Errors {
			fmt.Fprintf(w, "  - %s\n", e)
		}
	}
	return nil
}

func writeKV(w io.Writer, k, v string) {
	if v != "" {
		fmt.Fprintf(w, "    %s=%s\n", k, v)
	}
}

func bannerFields(b model.Banner) string {
	ordered := []string{}
	if b.AccessType != "" {
		ordered = append(ordered, "accessType="+b.AccessType)
	}
	if b.AccessPort > 0 {
		ordered = append(ordered, fmt.Sprintf("accessPort=%d", b.AccessPort))
	}
	if b.Model != "" {
		ordered = append(ordered, "model="+b.Model)
	}
	if b.DisplayModel != "" {
		ordered = append(ordered, "displayModel="+b.DisplayModel)
	}
	if b.FirmwareVersion != "" {
		ordered = append(ordered, "fwVer="+b.FirmwareVersion)
	}
	if b.FirmwareBuild != "" {
		ordered = append(ordered, "fwBuildNum="+b.FirmwareBuild)
	}
	if len(ordered) > 0 {
		return strings.Join(ordered, ",")
	}
	return ""
}

func writeAnswer(w io.Writer, typ string, values []string) {
	if len(values) == 0 {
		return
	}
	sort.Strings(values)
	fmt.Fprintf(w, "  %s:\n", typ)
	for _, v := range values {
		fmt.Fprintf(w, "    %s\n", v)
	}
}
