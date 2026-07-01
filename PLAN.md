# PLAN.md

## Phase 1：CLI 骨架、模型、parser、testdata

- 建立 Go 模块和目录结构。
- 实现 CLI 参数解析。
- 实现核心 model。
- 实现 CIDR、端口范围解析。
- 实现 TXT、service type、banner parser。
- 创建 mDNS 与 FOFA testdata。

## Phase 2：mDNS / FOFA / scanner / output 实现

- 实现 parse 模式样本解析。
- 实现 DNS 二进制轻量 decoder 和 UDP 5353 查询。
- 实现 mDNS record assembler。
- 实现 scanner 过滤、聚合、去重。
- 实现 FOFA 在线查询与样本回放。
- 实现 text / json / table / yaml 输出。

## Phase 3：测试修复、README、演示和收尾

- 补齐 parser、netutil、fofa、output、scanner 测试。
- 跑 `go test ./...`。
- 完善 README 演示命令和安全边界。
- 更新 STATUS.md。
