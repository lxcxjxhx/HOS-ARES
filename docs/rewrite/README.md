# HOS-ARES 重写规划

本目录只放重写阶段的执行计划和测量记录，不替代 ADR 与 H34 决策门。

- `spike-plan.md`：G6 的 Go/Rust 最小内核 spike 计划、语料映射与评分表。
- `toolchain-preflight.md`：WSL 中 Go/Rust 预检版本、hello world 结果与 Windows 原生工具链缺口。
- `scorecard.md`：Go/Rust spike 的构建/运行/二进制原始测量与尚未评分的边界。
- 候选代码：`spikes/go/`、`spikes/rust/`；结果记录在各自 `RESULT.md`，静态对照脚本为 `scripts/check_spike_results.py`。
- 语言选择状态：`docs/adr/0002-rewrite-language-choice.md`（Proposed）。
- 旧版收口门：`plan-hos-ares/H34-技术栈收口与重写门禁.md`。
