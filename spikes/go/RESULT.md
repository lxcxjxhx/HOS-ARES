# Go Spike 结果

> 日期：2026-12-17；G6 初始部分实现，不是最终语言结论。

## 工具链与构建

- 工具链：`go version go1.18.1 linux/amd64`（WSL Ubuntu 22.04）。
- 构建：`go build -o out/spike-go-bin .`。
- 二进制约 `7,082,016 B`（当前构建，不含 Windows 交叉编译验证）。
- 实现使用 Go 标准库 `encoding/json`、`crypto/sha256` 与 `github.com/mattn/go-sqlite3 v1.14.22`（cgo）。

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
| SQLite 审批落库 | PASS：建表、插入、关闭重开并回读，规范化行与语料一致 |
| report manifest | PASS：按 fixture 的 findings/SARIF/markdown 计算 sections/files/report_sha256/manifest_sha256，与 Python 参考一致 |

## 未完成项

- report 仅覆盖 findings JSON schema 与 manifest 计算；Markdown/SARIF 完整渲染未实现。
- 未做 Windows 原生构建、启动耗时、内存与并发/HTTP 适配器测量。
- 未修改 ADR-0002 的语言状态；仍需与 Rust 结果逐项比较后评审。
