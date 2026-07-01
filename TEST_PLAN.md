# TEST_PLAN.md

## 基础命令

```bash
go run ./cmd/mdnsmap --version
go test ./...
bash scripts/smoke.sh
make build
```

## parse 样本闭环

```bash
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output text
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output json
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --output table
go run ./cmd/mdnsmap parse --input testdata/mdns_qnap_sample.txt --ports 5000-5000 --output text
```

必须验证：

- workstation port 9。
- http port 5000。
- smb port 445。
- qdiscover port 5000。
- device-info 无端口但保留。
- afpovertcp port 548。
- qdiscover.accessType=https。
- qdiscover.accessPort=86。
- qdiscover.model=TS-X64。
- qdiscover.displayModel=TS-464C。
- qdiscover.fwVer=5.2.9。
- qdiscover.fwBuildNum=20260214。
- device-info.model=Xserve。
- http.path=/。
- answers.PTR 至少包含 6 个服务类型。
- ports=5000-5000 时保留 http 和 qdiscover，过滤 workstation / smb / afpovertcp。

## FOFA 样本和在线模式

```bash
go run ./cmd/mdnsmap fofa --input testdata/fofa_mdns_sample.json --output table
```

在线模式需要：

```bash
export FOFA_EMAIL='your-email@example.com'
export FOFA_KEY='your-key'
go run ./cmd/mdnsmap fofa --query 'protocol="mdns"' --size 20 --output json
```

或：

```bash
export FOFA_TOKEN='your-token'
```

在线失败必须返回明确错误，不能影响样本回放测试。

## scan 模式

```bash
go run ./cmd/mdnsmap scan --cidr 192.168.1.0/24 --ports 1-65535 --timeout 5s --output text
go run ./cmd/mdnsmap scan --iface eth0 --cidr 192.168.1.0/24 --ports 4000-6000 --timeout 5s --output json
```

必须验证：

- scan 模式没有 --cidr 时返回错误。
- 默认拒绝非私有/链路本地 CIDR。
- `--allow-public` 可以显式允许授权公网 CIDR。
- 无响应时返回清晰 summary / errors。

## 单元测试覆盖

```bash
go test ./...
```

覆盖：

- CIDR 解析。
- 私有/链路本地 CIDR 判断。
- 端口范围解析。
- 端口过滤。
- TXT key/value 解析。
- qdiscover 深度解析。
- device-info 解析。
- mDNS 文本样本解析。
- FOFA 样本解析。
- mDNS DNS 二进制 packet golden test。
- discovery 查询链路测试。
- fake UDP mDNS responder 集成测试。
- CLI app 端到端测试。
- FOFA client httptest。
- output-file 测试。
- 畸形 DNS packet 不 panic。
- 去重合并。
- JSON 输出字段完整。
- text 输出包含 services 和 answers.PTR。

## 可选 fuzz

```bash
go test ./internal/mdns -run=^$ -fuzz=FuzzDecodePacketDoesNotPanic -fuzztime=10s
```

目标：畸形 mDNS packet 不 panic、不死循环、不越界。
