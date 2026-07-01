# TEST_PLAN.md

## CLI 验收

- `go run ./cmd/mdnsmap --version`
- `go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text`
- `go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output json`
- `go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --ports 5000-5000 --output text`
- `go run ./cmd/mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table`
- `go test ./...`

## 必测项

- CIDR 解析
- 端口范围解析和端口过滤
- PTR / SRV / TXT / A / AAAA / TTL 解析
- qdiscover 深度解析
- device-info 解析
- workstation / http / smb / afpovertcp 识别
- FOFA 样本解析
- 去重合并
- JSON / text / table 输出
- 非法参数错误
