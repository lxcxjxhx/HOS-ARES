# G6 语言 Spike

这里是 Go/Rust 的最小内核候选实现，不进入产品运行路径，也不改变默认入口。两者读取同一批 `contracts/corpus/`，结果由 `scripts/check_spike_results.py` 对照。

## 目录

- `go/`：Go 1.18+ 最小实现（标准库 JSON/SHA-256）。
- `rust/`：Rust 1.75+ 最小实现（`serde`、`serde_json`、`sha2`）。
- `go/RESULT.md`、`rust/RESULT.md`：实际执行记录与未完成项。

## 运行（WSL）

```bash
# Go
cd spikes/go
go build -o ../../out/spike-go-bin .
../../out/spike-go-bin --corpus ../../contracts/corpus > ../../out/spike-go-result.json

# Rust
cd ../rust
cargo build --release
target/release/hos-ares-spike --corpus ../../contracts/corpus > ../../out/spike-rust-result.json

# 对照语料（严格模式）
cd ../..
python scripts/check_spike_results.py \
  --go out/spike-go-result.json --rust out/spike-rust-result.json
```

当前已完成审批状态机、两节点证据链、隔离诚实性与 findings 报告 JSON schema；Markdown/SARIF/manifest、SQLite 持久化与 Windows/成本测量仍未完成，不能作为语言选型结论。
