# STATUS.md

## Current Phase

Phase 3：测试修复、README、演示和收尾已完成。

## Completed

- Go CLI 工程结构已完成。
- 支持 scan / parse / fofa 子命令。
- 支持 --cidr、--ports、--timeout、--concurrency、--output、--input、--query、--size、--fields、--iface、--allow-public、--max-results、--version。
- 支持 mDNS / DNS-SD PTR、SRV、TXT、A、AAAA、TTL 解析。
- 支持 qdiscover、device-info、workstation、http、smb、afpovertcp 深度 banner 解析。
- 支持 parse 文本样本。
- 支持 FOFA 在线查询和 FOFA 样本回放。
- 支持 text / json / table / yaml 输出。
- 支持 CIDR 过滤、SRV 端口过滤、无端口服务保留、去重聚合。
- JSON 输出稳定包含 assets / services / answers / raw_records / summary / errors。
- active scan 默认限制私有/链路本地 CIDR，授权公网需 --allow-public。
- 新增 DNS packet golden test、discovery 查询链路测试、fake UDP mDNS responder 集成测试、畸形 packet 不 panic 测试和 fuzz 入口。
- 新增 CLI app 端到端测试、output-file 测试、FOFA client httptest。
- 新增 Makefile、scripts/smoke.sh、GitHub Actions CI、docs/ARCHITECTURE.md、docs/TEST_REPORT.md。
- README 已更新运行、测试、演示、安全边界和面试话术。

## Run Command

```bash
go run ./cmd/mdnsmap --version
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text
go run ./cmd/mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table
go run ./cmd/mdnsmap scan --cidr 192.168.1.0/24 --ports 1-65535 --timeout 5s --output text
```

## Test Command

```bash
go test ./...
bash scripts/smoke.sh
go test ./internal/mdns -run=^$ -fuzz=FuzzDecodePacketDoesNotPanic -fuzztime=10s
```

## Known Issues

- 在线 FOFA 查询需要用户自己的 FOFA 环境变量和网络额度，离线测试使用 testdata 回放。
- active scan 受 Linux 网卡、组播、防火墙和真实设备响应策略影响。
- IPv6 multicast 已保留解析能力，但 active scan 主要围绕 IPv4 224.0.0.251:5353。
