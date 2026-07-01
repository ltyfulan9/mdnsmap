# mdnsmap

`mdnsmap` 是一个 Go mDNS / DNS-SD 资产测绘 CLI。用户输入 CIDR 和端口范围后，工具输出该范围内 mDNS 暴露的资产服务，至少包含 IP、端口、host、TTL 和深度 banner。

它不是 TCP connect 端口扫描器。`--ports` 只过滤 DNS-SD SRV 记录声明的服务端口；例如 qdiscover 的 `Service.Port=5000` 来自 SRV，TXT 里的 `accessPort=86` 只作为厂商 banner 字段保留，不能覆盖服务端口。

> 安全边界：本工具仅用于授权网络、实验环境或公开测绘数据解析。不做漏洞利用、不做爆破、不做未授权大规模扫描。active scan 默认只允许私有/链路本地网段；确有授权公网测试时需要显式加 `--allow-public`。

## 核心能力

- CLI 子命令：`scan` / `parse` / `fofa`。
- mDNS / DNS-SD：解析 PTR、SRV、TXT、A、AAAA、TTL。
- 服务识别：workstation、http、smb、qdiscover、device-info、afpovertcp。
- 深度 banner：QNAP qdiscover、device-info、http path、workstation MAC。
- 资产聚合：同一 IP / hostname 下多个服务合并输出。
- 过滤去重：CIDR 过滤、SRV 端口范围过滤、重复服务去重。
- FOFA 闭环：支持在线查询和本地样本回放，测试不依赖实时 FOFA。
- 输出格式：text / json / table / yaml。
- 协议鲁棒性：DNS packet golden test、fake UDP mDNS responder、畸形包不 panic、FuzzDecodePacket 入口。
- 工程闭环：Makefile、smoke 脚本、GitHub Actions CI、架构文档和测试报告。

## 技术栈

- Go 1.22，兼容 Go 1.24 或之前版本。
- Linux CLI。
- 标准库实现，无第三方依赖。

## 快速验证

```bash
go test ./...
go run ./cmd/mdnsmap --version
```

一键冒烟测试：

```bash
make smoke
# 或 bash scripts/smoke.sh
```

构建 Linux CLI：

```bash
make build
./bin/mdnsmap --version
```

## parse 模式：离线解析题目样本

```bash
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text
```

端口过滤示例，只保留 SRV port 为 5000 的服务；`device-info` 无端口，默认保留为 `no_port`：

```bash
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --ports 5000-5000 --output text
```

JSON 输出包含稳定 schema：`assets`、`services`、`answers`、`raw_records`、`summary`、`errors`。

```bash
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output json
```

## fofa 模式：样本回放与在线查询

样本回放：

```bash
go run ./cmd/mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table
```

在线查询需要环境变量，不允许硬编码 key：

```bash
export FOFA_EMAIL='your-email@example.com'
export FOFA_KEY='your-key'
go run ./cmd/mdnsmap fofa --query 'protocol="mdns"' --size 20 --output json
```

也支持：

```bash
export FOFA_TOKEN='your-token'
```

在线 FOFA 受网络、额度、key 和 API 可用性影响；`go test ./...` 使用 `testdata/fofa_mdns_sample.json` 回放，不依赖实时网络。

## scan 模式：授权网络 mDNS 查询

```bash
go run ./cmd/mdnsmap scan --cidr 192.168.1.0/24 --ports 1-65535 --timeout 5s --output text
```

指定网卡：

```bash
go run ./cmd/mdnsmap scan --iface eth0 --cidr 192.168.1.0/24 --ports 4000-6000 --timeout 5s
```

公网或非私有网段默认被拒绝，授权场景下显式开启：

```bash
go run ./cmd/mdnsmap scan --cidr 203.0.113.0/24 --allow-public --timeout 5s
```

active scan 实现路径：

1. 查询 `_services._dns-sd._udp.local`。
2. 从 PTR 枚举 service type。
3. 查询每个 service type 的 PTR，得到服务实例。
4. 查询服务实例的 SRV / TXT。
5. 查询 SRV target 的 A / AAAA。
6. 组装资产、过滤端口、去重输出。

真实局域网效果会受 Linux 网卡、组播、防火墙和设备响应策略影响；这也是项目保留 `parse` 和 `fofa --input` 可复现验证链路的原因。

## 输出示例

```text
services:
  9/tcp workstation:
    Name=slw-nas [24:5e:be:69:a3:13]
    IPv4=192.168.1.100
    IPv6=fe80::265e:beff:fe69:a313
    Hostname=slw-nas.local
    TTL=10
    MAC=24:5e:be:69:a3:13
  5000/tcp http:
    Name=slw-nas
    IPv4=192.168.1.100
    IPv6=fe80::265e:beff:fe69:a313
    Hostname=slw-nas.local
    TTL=10
    path=/
  5000/tcp qdiscover:
    Name=slw-nas
    IPv4=192.168.1.100
    IPv6=fe80::265e:beff:fe69:a313
    Hostname=slw-nas.local
    TTL=10
    accessType=https,accessPort=86,model=TS-X64,displayModel=TS-464C,fwVer=5.2.9,fwBuildNum=20260214
answers:
  PTR:
    _afpovertcp._tcp.local
    _device-info._tcp.local
    _http._tcp.local
    _qdiscover._tcp.local
    _smb._tcp.local
    _workstation._tcp.local
```

## 目录结构

```text
cmd/mdnsmap/main.go              CLI 入口
internal/config                  参数解析
internal/app                     scan / parse / fofa 编排
internal/model                   Asset / Service / Banner / Record
internal/netutil                 CIDR、端口范围、IP 过滤
internal/mdns                    DNS packet、mDNS 查询、服务组装
internal/parser                  TXT、qdiscover、device-info 等 banner 解析
internal/scanner                 过滤、去重、结果合并
internal/fofa                    FOFA 在线查询和样本回放
internal/output                  text/json/table/yaml 输出
```

## 测试覆盖

运行：

```bash
go test ./...
```

当前覆盖：

- CIDR 解析和私有网段判断。
- 端口范围解析和端口过滤。
- TXT key/value 解析。
- qdiscover 深度字段解析。
- device-info 解析。
- 题目文本样本解析。
- FOFA 样本回放解析。
- mDNS DNS 二进制包 golden test。
- discovery 查询链路测试。
- fake UDP mDNS responder 集成测试，验证真实 UDP 查询/响应闭环。
- 畸形 DNS packet 不 panic。
- CLI app 端到端测试和 output-file 测试。
- FOFA client httptest，验证 qbase64 查询和响应解析。
- 去重合并。
- JSON / text 输出。

可选 fuzz：

```bash
go test ./internal/mdns -run=^$ -fuzz=FuzzDecodePacketDoesNotPanic -fuzztime=10s
```

## 常见错误

- `scan mode requires --cidr`：scan 模式必须指定 CIDR。
- `active scan is limited to private/link-local CIDR`：默认只允许授权局域网/链路本地网段，公网需要 `--allow-public`。
- `missing FOFA credentials`：在线 FOFA 模式需要配置 `FOFA_EMAIL+FOFA_KEY` 或 `FOFA_TOKEN`。
- `no mDNS response received before timeout`：超时内没有设备响应，可能与网卡、组播、防火墙或网络环境有关。

## 协作说明

本项目通过 ChatGPT + Codex 协同工作完成：ChatGPT 用于需求拆解、方案讨论和文档校准，Codex 负责在本地工作区完成代码实现、测试验证、Git 提交和推送。最终交付以当前仓库代码、测试用例和 README 为准。

