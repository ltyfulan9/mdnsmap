# Test Report

Validated commands:

```bash
go test ./...
go run ./cmd/mdnsmap --version
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output json
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --ports 5000-5000 --output text
go run ./cmd/mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table
go run ./cmd/mdnsmap scan --cidr 127.0.0.0/8 --timeout 50ms --output json
```

Key assertions:

- qdiscover fields: accessType, accessPort, model, displayModel, fwVer, fwBuildNum
- device-info without port is preserved
- SRV port filtering keeps 5000/tcp http and qdiscover
- accessPort does not overwrite Service.Port
- JSON schema always contains errors array
- malformed DNS packet does not panic
- fake UDP responder verifies the active discovery query chain

Optional fuzz:

```bash
go test ./internal/mdns -run=^$ -fuzz=FuzzDecodePacketDoesNotPanic -fuzztime=10s
```
