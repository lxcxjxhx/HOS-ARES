# Architecture Decision Records

本目录记录 HOS-ARES 的架构与演进决策。新增 ADR 使用 `NNNN-title.md`，状态按 Proposed → Accepted → Deprecated/Superseded/Rejected 管理。

## Index

| ADR | Title | Status | Date |
|---|---|---|---|
| [0001](0001-stabilize-python-before-rewrite.md) | 先完成 Python 老版本收口，再启动 Rust/Go 重写 | Accepted | 2026-12-16 |
| [0002](0002-rewrite-language-choice.md) | Rust/Go 重写语言与迁移策略 | Accepted（Go） | 2026-12-17 |

## 流程

1. 先写 Context 与可选项，不在 ADR 里写营销结论。
2. 影响默认行为的决策需在 PR 中评审后改状态。
3. 已被替代的 ADR 保留，并指向新的 ADR。
4. 重写门与任务分解见 `plan-hos-ares/H34-技术栈收口与重写门禁.md`。
