#!/usr/bin/env bash
set -euo pipefail

go test ./...
go run ./cmd/mdnsmap --version >/tmp/mdnsmap_version.txt
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text >/tmp/mdnsmap_parse.txt
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output json >/tmp/mdnsmap_parse.json
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --ports 5000-5000 --output text >/tmp/mdnsmap_ports.txt
go run ./cmd/mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table >/tmp/mdnsmap_fofa_table.txt
go run ./cmd/mdnsmap scan --cidr 127.0.0.0/8 --timeout 50ms --output json >/tmp/mdnsmap_scan_empty.json || true

grep -q "5000/tcp qdiscover" /tmp/mdnsmap_parse.txt
grep -q "accessType=https" /tmp/mdnsmap_parse.txt
grep -q '"errors": \[\]' /tmp/mdnsmap_parse.json
grep -q "5000/tcp http" /tmp/mdnsmap_ports.txt
grep -q "qdiscover" /tmp/mdnsmap_fofa_table.txt

echo "smoke ok"
