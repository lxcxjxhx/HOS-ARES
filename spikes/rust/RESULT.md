# Rust Spike 结果

> 日期：2026-12-17；G6 初始部分实现，不是最终语言结论。

## 工具链与构建

- 工具链：`rustc 1.75.0 (82e1608df 2023-12-21)`、`cargo 1.75.0`（WSL Ubuntu 22.04）。
- 依赖：`serde`（derive）、`serde_json`、`sha2`、`rusqlite 0.31`（`bundled`），版本记录在 `Cargo.lock`。
- 构建：`cargo build --release`，结果二进制约 `15,586,464 B`（当前构建，未做 strip）。
- Windows 原生构建未验证。

## 语料执行结果

```bash
cargo run --release -- --corpus ../../contracts/corpus > ../../out/spike-rust-result.json
python scripts/check_spike_results.py \
  --go out/spike-go-result.json --rust out/spike-rust-result.json
```

`rust: PASS`（当前语料范围）：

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
- 未修改 ADR-0002 的语言状态；仍需与 Go 结果逐项比较后评审。
