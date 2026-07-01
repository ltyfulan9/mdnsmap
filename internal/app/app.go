package app

import (
	"fmt"
	"io"
	"os"

	"mdnsmap/internal/config"
	"mdnsmap/internal/output"
	"mdnsmap/internal/version"
)

func Run(args []string, stdout, stderr io.Writer) int {
	cfg, err := config.ParseArgs(args, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		printUsage(stderr)
		return 2
	}
	if cfg.ShowVersion {
		fmt.Fprintf(stdout, "mdnsmap %s\n", version.Version)
		return 0
	}
	var out io.Writer = stdout
	var file *os.File
	if cfg.OutputFile != "" {
		file, err = os.Create(cfg.OutputFile)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		defer file.Close()
		out = file
	}
	res, err := Execute(cfg)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := output.Write(out, cfg.Output, res); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  mdnsmap scan --cidr 192.168.1.0/24 --ports 1-65535 --timeout 5s --output text")
	fmt.Fprintln(w, "  mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text")
	fmt.Fprintln(w, "  mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table")
}
