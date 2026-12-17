# ADR-0002: Rust/Go 重写语言与迁移策略

**Status**: Proposed
**Date**: 2026-12-16
**Deciders**: 待产品负责人与实现评审在 G6 前确认

## Context

产品负责人提出用 Rust 或 Go 重写 HOS-ARES，原因是 Python 老版本经过多轮迭代后模块与脚本数量增长、维护成本上升。当前先决条件是 ADR-0001：在旧版本收口前不启动重写实现。G6 将提供同一组兼容性语料、合同与发布基线。

## Considered Options

### Option 1: Go

- **Pros**: 交付速度快；goroutine 与标准库适合扫描器、编排、网络工具；单二进制和跨平台构建成熟。
- **Cons**: 领域不变量主要靠纪律和测试；JSON/SQLite 与并发边界需要额外约束，容易散在 `map`/`interface`。

### Option 2: Rust

- **Pros**: 所有权、类型系统、`Result` 与枚举适合表达权限、审批状态、证据不可篡改和失败不可冒充；单二进制交付强。
- **Cons**: 团队学习成本、编译时间、异步生命周期和依赖选型成本更高；容易在非核心模块过度建模。

### Option 3: Go 写外围 + Rust 写安全内核

- **Pros**: 兼顾交付速度与核心安全不变量。
- **Cons**: 两套语言、两套构建与排障链路，增加长期维护面；除非 G6 证明收益覆盖复杂度，否则不采用。

## Decision

**尚未决定。** 评估计划见 [`docs/rewrite/spike-plan.md`](../rewrite/spike-plan.md)。在 G6 前完成以下评估后更新本 ADR：

1. 用同一组 golden corpus 做 Go/Rust 最小内核 spike；
2. 记录审批四态、证据链、容器隔离、报告 schema 的兼容性结果；
3. 记录构建、启动、内存/性能、跨平台安装和团队上手成本；
4. 明确迁移策略：默认采用 strangler 并行迁移，big-bang 重写不作为候选。

2026-12-17 初次 spike：Go 1.18.1 与 Rust 1.75.0 在 WSL 对审批状态机、两节点证据链、隔离诚实性、findings 报告 JSON schema、SQLite 审批落库与 report manifest 哈希均 PASS，且哈希一致；原始构建/运行测量见 `docs/rewrite/scorecard.md`（Go 交叉构建 Windows 成功，Rust Windows 目标未装；缓存状态不对称）。Markdown/SARIF 完整渲染、Windows 原生 Rust 构建与最终评分未完成，ADR 仍为 Proposed，不选语言。

## Consequences

- 当前不产生 Rust/Go 代码、构建或发布流水线。
- G6 前所有重写相关讨论只以 ADR 和 spike 任务存在。
- 选定语言后，本 ADR 状态改为 Accepted，并另开迁移批次。

## Related Decisions

- ADR-0001: 先完成 Python 老版本收口，再启动 Rust/Go 重写
- H34: 技术栈收口与重写门禁
