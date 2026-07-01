# STATUS.md

## Current Phase

Phase 3 completed.

## Completed

- Go CLI project created.
- scan / parse / fofa commands implemented.
- mDNS sample parser, DNS decoder, assembler, FOFA sample parser implemented.
- qdiscover / device-info / http / workstation / smb / afpovertcp banner parsing implemented.
- CIDR and port filtering implemented.
- text / json / table / yaml output implemented.
- Tests added and passing.

## Next Step

Use README commands for local demo. Active scan should only be used on authorized local networks.

## Run Command

`go run ./cmd/mdnsmap --version`

## Test Command

`go test ./...`

## Known Issues

- Active scan is a lightweight mDNS implementation for MVP demonstration; real-world networks may vary by firewall, interface, and multicast policy.
- FOFA online mode depends on FOFA credentials, network, quota, and API availability.
