# mdnsmap Architecture

mdnsmap is a Linux-friendly Go CLI for mDNS / DNS-SD asset mapping. It is deliberately not a TCP connect scanner. Its port filter is applied to SRV record ports discovered from mDNS responses.

## Data flow

1. CLI parses mode and flags.
2. `app` selects `scan`, `parse`, or `fofa` use case.
3. `mdns` decodes active packets or text samples into records.
4. `parser` enriches services with service type and deep banner fields.
5. `scanner` filters by CIDR and SRV port, merges and de-duplicates.
6. `output` writes text / json / table / yaml.

## Security boundary

Active scan defaults to private, loopback, and link-local CIDR ranges. Public CIDR requires `--allow-public`. The program does not exploit, brute-force, or perform TCP connect scanning.

## Test closure

The project uses four reproducible loops:

- text sample parser regression
- FOFA sample replay
- DNS binary packet golden test
- fake UDP mDNS responder integration test

Online FOFA is implemented but requires user-provided credentials through environment variables.
