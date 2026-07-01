# mdnsmap

`mdnsmap` 是一个 Go mDNS / DNS-SD 资产测绘 CLI MVP。它输入 CIDR 和端口范围，输出 mDNS 暴露的资产服务，重点解析 PTR、SRV、TXT、A、AAAA、TTL，并对 qdiscover、device-info、workstation、http、smb、afpovertcp 做结构化 banner 识别。

> 安全边界：本工具仅用于授权网络、实验环境或公开测绘数据解析。不做漏洞利用、不做爆破、不做未授权大规模扫描。

## 技术栈

- Go 1.22+
- Linux CLI
- 标准库实现，无第三方依赖

## 安装与运行

```bash
go test ./...
go run ./cmd/mdnsmap --version
```

## parse 模式：离线解析题目样本

```bash
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text
```

端口过滤只过滤 SRV port；device-info 没有端口，默认保留并标记 no_port。

```bash
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --ports 5000-5000 --output text
```

JSON 输出：

```bash
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output json
```

## fofa 模式：样本回放与在线查询

样本回放：

```bash
go run ./cmd/mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table
```

在线查询需要环境变量：

```bash
export FOFA_EMAIL='your-email@example.com'
export FOFA_KEY='your-key'
go run ./cmd/mdnsmap fofa --query 'protocol="mdns"' --size 20 --output json
```

也支持：

```bash
export FOFA_TOKEN='your-token'
```

在线 FOFA 受网络、额度、key 和 API 可用性影响；测试不依赖在线 FOFA。

## scan 模式：授权网络 mDNS 查询

```bash
go run ./cmd/mdnsmap scan --cidr 192.168.1.0/24 --ports 1-65535 --timeout 5s --output text
```

说明：本工具不会对每个端口做 TCP connect 扫描。`--ports` 只用于过滤 DNS-SD SRV 记录声明的服务端口。

## 输出示例

```text
services:
  5000/tcp qdiscover:
    Name=slw-nas
    IPv4=192.168.1.100
    IPv6=fe80::265e:beff:fe69:a313
    Hostname=slw-nas.local
    TTL=10
    accessType=https,accessPort=86,model=TS-X64,displayModel=TS-464C,fwVer=5.2.9,fwBuildNum=20260214
answers:
  PTR:
    _qdiscover._tcp.local
```

## 目录结构

```text
cmd/mdnsmap/main.go
internal/config
internal/app
internal/model
internal/netutil
internal/mdns
internal/parser
internal/scanner
internal/fofa
internal/output
```

## 1 分钟面试话术

这个项目不是普通端口扫描器，而是 Go 实现的 mDNS / DNS-SD 资产测绘 CLI。它通过 `_services._dns-sd._udp.local` 枚举服务类型，解析 PTR、SRV、TXT、A、AAAA、TTL，并把同一资产的多个服务聚合输出。端口范围不是 TCP 扫描，而是过滤 SRV 声明端口。项目重点做了 qdiscover 和 device-info 的深度 banner 识别，例如 QNAP 的 accessType、accessPort、model、displayModel、fwVer、fwBuildNum，并保留 raw banner、解析字段和置信度。为了可验收，项目支持 parse 离线样本、FOFA 样本回放、text/json/table 输出和 go test 回归测试。

## 常见追问

**为什么不是普通 TCP 端口扫描？** 题目要求 mDNS / DNS-SD，端口来自 SRV 记录，不能用 TCP connect 代替协议解析。

**qdiscover 的 port 和 accessPort 有什么区别？** Service.Port 来自 SRV；accessPort 是 TXT 里的厂商字段，不能覆盖 SRV port。

**device-info 没有端口怎么办？** 保留为 no_port 服务，Port=0，避免丢失设备信息。

**生产化怎么增强？** 可增加更完整 DNS decoder、网卡选择、IPv6 multicast、结果存储、权限控制、限速、任务队列和更多厂商 parser。
