# AGENTS.md

本项目是 60 分钟 Go mDNS 资产测绘 CLI MVP。

目标：Linux 下可运行、可测试、可演示。用户输入 IP 网段和端口范围后，输出该范围内 mDNS / DNS-SD 暴露的资产信息，至少包含 ip、port、host 和深度识别 banner。

## 必须先读

每次开始前先读 AGENTS.md、PLAN.md、TEST_PLAN.md、REVIEW_CHECKLIST.md、STATUS.md、README.md 和当前代码结构。

不要依赖聊天历史，只用 STATUS.md 记录进度。

## 技术栈

- Go 1.22 / 1.23 / 1.24
- Linux CLI
- 标准库优先
- FOFA key 从环境变量读取，不硬编码

## 项目结构

- cmd/mdnsmap：入口
- internal/config：CLI 参数
- internal/app：scan / fofa / parse 编排
- internal/model：核心结构体
- internal/netutil：CIDR、端口范围、IP 过滤
- internal/mdns：mDNS 查询、记录解析、样本解析、组装
- internal/parser：TXT 和 banner 深度识别
- internal/scanner：过滤、去重、合并
- internal/fofa：FOFA 在线查询和样本回放
- internal/output：text / json / table / yaml 输出

## 核心规则

- 不做 Web、REST API、前端、数据库、Redis、MQ、K8s、微服务。
- 不做漏洞利用、爆破、未授权大规模扫描。
- 端口范围只过滤 mDNS / DNS-SD SRV 记录声明的服务端口，不做 TCP connect 扫描。
- qdiscover 的 Service.Port 和 TXT accessPort 必须区分。
- device-info 无端口也要保留。

## 完成标准

- `go run ./cmd/mdnsmap --version` 可运行。
- `parse` 可解析 testdata 样本。
- `fofa --input` 可回放 FOFA 样本。
- 可解析 PTR / SRV / TXT / A / AAAA / TTL。
- 可深度解析 qdiscover / device-info / workstation / http / smb / afpovertcp。
- 支持 text / json / table 输出。
- 支持 CIDR 和端口过滤。
- 同一资产多服务可聚合、同一服务可去重。
- `go test ./...` 通过。
