# REVIEW_CHECKLIST.md

## 功能闭环

- [ ] Linux 下 `go run ./cmd/mdnsmap --version` 可运行。
- [ ] Go 版本未超过 1.24，go.mod 使用 1.22/1.23/1.24。
- [ ] 支持 scan / parse / fofa 子命令。
- [ ] 支持 CIDR 和端口范围输入。
- [ ] 端口范围过滤的是 SRV port，不是 TCP connect 扫描。
- [ ] parse 模式可以解析题目样本。
- [ ] FOFA 样本回放可用。
- [ ] scan 模式有 mDNS 查询链路。

## 协议解析

- [ ] PTR 可解析。
- [ ] SRV 可解析，并保留 port / target / TTL。
- [ ] TXT 可解析为 key/value。
- [ ] A / AAAA 可解析。
- [ ] TTL 保留输出。
- [ ] DNS name compression 有 golden test。
- [ ] 畸形 packet 不 panic。

## Banner 深度

- [ ] workstation 识别 Name / MAC / Hostname / IPv4 / IPv6 / TTL。
- [ ] http 识别 path。
- [ ] smb 识别基础字段。
- [ ] qdiscover 识别 accessType / accessPort / model / displayModel / fwVer / fwBuildNum。
- [ ] device-info 识别 model，且无端口也保留。
- [ ] afpovertcp 识别基础字段。
- [ ] qdiscover 的 accessPort 不覆盖 Service.Port。

## 输出

- [ ] text 接近题目示例。
- [ ] json 包含 assets / services / answers / raw_records / summary / errors。
- [ ] table 包含 ip / port / service / host / banner_summary。
- [ ] yaml 可输出轻量结果。

## 安全边界

- [ ] README 说明仅用于授权网络、实验环境或公开测绘数据解析。
- [ ] 不做漏洞利用。
- [ ] 不做爆破。
- [ ] 不做未授权大规模扫描。
- [ ] FOFA key 从环境变量读取，不硬编码。
- [ ] active scan 默认限制私有/链路本地 CIDR，公网需 --allow-public。

## 工程质量

- [ ] main.go 只负责启动。
- [ ] config / app / model / netutil / mdns / parser / scanner / fofa / output 分层清晰。
- [ ] parser 失败不会导致整个程序崩溃。
- [ ] 错误信息清晰。
- [ ] gofmt 已运行。
- [ ] go test ./... 通过。
- [ ] README 和实际代码一致。
