package config

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"mdnsmap/internal/model"
)

func ParseArgs(args []string, stderr io.Writer) (model.ScanConfig, error) {
	cfg := model.ScanConfig{Output: "text", Timeout: "5s", Ports: "1-65535", Concurrency: 4, FOFASize: 20, FOFAFields: "host,ip,port,protocol,banner", MaxResults: 0}
	if len(args) == 0 {
		return cfg, fmt.Errorf("missing command: scan, parse, fofa")
	}
	if args[0] == "--version" || args[0] == "version" || args[0] == "-version" {
		cfg.ShowVersion = true
		return cfg, nil
	}
	cmd := args[0]
	cfg.Mode = cmd
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfg.CIDR, "cidr", "", "CIDR filter, required for active scan")
	fs.StringVar(&cfg.Ports, "ports", "1-65535", "Port filter, e.g. 80,443,5000-6000")
	fs.StringVar(&cfg.Timeout, "timeout", "5s", "Timeout, e.g. 5s")
	fs.IntVar(&cfg.Concurrency, "concurrency", 4, "Lightweight concurrency")
	fs.StringVar(&cfg.Output, "output", "text", "Output format: text/json/table/yaml")
	fs.StringVar(&cfg.OutputFile, "output-file", "", "Optional output file")
	fs.StringVar(&cfg.Input, "input", "", "Input sample file")
	fs.StringVar(&cfg.FOFAQuery, "query", `protocol="mdns"`, "FOFA query")
	fs.IntVar(&cfg.FOFASize, "size", 20, "FOFA result size")
	fs.StringVar(&cfg.FOFAFields, "fields", "host,ip,port,protocol,banner", "FOFA fields")
	fs.StringVar(&cfg.Iface, "iface", "", "Network interface name for active mDNS scan")
	fs.BoolVar(&cfg.AllowPublic, "allow-public", false, "Allow public CIDR in active scan; default is private/link-local only")
	fs.IntVar(&cfg.MaxResults, "max-results", 0, "Optional max services to keep after filtering")
	fs.BoolVar(&cfg.Verbose, "verbose", false, "Verbose logging")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "Show version")
	if err := fs.Parse(args[1:]); err != nil {
		return cfg, err
	}
	switch strings.ToLower(cmd) {
	case "scan", "parse", "fofa", "parse-fofa":
		return cfg, nil
	default:
		return cfg, fmt.Errorf("unknown command %q", cmd)
	}
}
