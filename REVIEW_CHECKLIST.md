# REVIEW_CHECKLIST.md

- [ ] CLI 支持 scan / fofa / parse。
- [ ] Linux 下 `go run ./cmd/mdnsmap` 可运行。
- [ ] Go 版本不超过 1.24。
- [ ] 理解 mDNS / DNS-SD：PTR / SRV / TXT / A / AAAA / TTL。
- [ ] 端口范围过滤 SRV port，而不是 TCP connect 扫描。
- [ ] qdiscover 深度字段解析完整。
- [ ] device-info 无端口仍保留。
- [ ] raw banner、parsed banner、parse_errors、confidence 保留。
- [ ] FOFA 在线查询不硬编码 key，样本回放可测试。
- [ ] 输出 text / json / table。
- [ ] README 包含安全边界。
- [ ] `go test ./...` 通过。
