# HOS-ARES 重写规划

本目录只放重写阶段的执行计划和测量记录，不替代 ADR 与 H34 决策门。

- `spike-plan.md`：G6 的 Go/Rust 最小内核 spike 计划、语料映射与评分表。
- `toolchain-preflight.md`：WSL 中 Go/Rust 预检版本、hello world 结果与 Windows 原生工具链缺口。
- `scorecard.md`：Go/Rust spike 的构建/运行/二进制原始测量与最终五维评分（Go 92 / Rust 86）。
- `go-strangler-plan.md`：ADR-0002 之后的 Go strangler 迁移阶段、门禁与第一批任务。
- 候选代码：`spikes/go/`、`spikes/rust/`；结果记录在各自 `RESULT.md`，静态对照脚本为 `scripts/check_spike_results.py`。
- 产品 Go 模块：`go/`；B638 已交付只读 `doctor` 可执行壳，B639 增加 SQLite 审批命令（request/decide/list），B640 增加 capsule seal/verify/verify-chain，B641 增加诚实隔离 reporting 的 exec 命令，B642 增加 `selfcheck` 对照 harness（阶段 0 关闭），B643 增加 Windows 真实 Job Object，B644 增加 Python/Go SQLite 双向兼容校验（阶段 1 关闭），使用说明见 `go/README.md`。
- 语言选择状态：`docs/adr/0002-rewrite-language-choice.md`（Accepted，选择 Go）。
- 旧版收口门：`plan-hos-ares/H34-技术栈收口与重写门禁.md`。
