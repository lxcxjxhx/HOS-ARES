# Go Spike 结果

> 日期：2026-12-17；G6 初始部分实现，不是最终语言结论。

## 工具链与构建

- 工具链：`go version go1.18.1 linux/amd64`（WSL Ubuntu 22.04）。
- 构建：`go build -o out/spike-go-bin .`。
- 二进制约 `2,514,142 B`（当前构建，不含 Windows 交叉编译验证）。
- 实现使用 Go 标准库 `encoding/json`、`crypto/sha256`，无第三方模块依赖。

## 语料执行结果

```bash
out/spike-go-bin --corpus contracts/corpus > out/spike-go-result.json
python scripts/check_spike_results.py \
  --go out/spike-go-result.json --rust out/spike-rust-result.json
```

`go: PASS`（当前语料范围）：

| 检查 | 结果 |
|---|---|
| 审批步骤：默认拒绝、待批、自批拒绝、再次待批、人工批准 | PASS |
| 审批落库规范化行 | PASS |
| 两节点 capsule 链哈希 | PASS：`53e4e9ad...` → `70cce429...` |
| 篡改检测 | PASS：`true` |
| 隔离诚实性语料 | PASS：默认空、容器 `container`、非容器 `job-object` |
| report JSON | PASS：fixture 输入生成的 findings 对象通过 `report-v1.schema.json` 与语料期望字段 |

## 未完成项

- report 仅覆盖 findings JSON schema；Markdown/SARIF/manifest 渲染未实现。
- 审批状态机只在内存中维护，未接 SQLite 持久化驱动。
- 未做 Windows 原生构建、启动耗时、内存与并发/HTTP 适配器测量。
- 未修改 ADR-0002 的语言状态；仍需与 Rust 结果逐项比较后评审。
