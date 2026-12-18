# ADR-0002: Rust/Go 重写语言与迁移策略

**Status**: Accepted
**Date**: 2026-12-17
**Deciders**: 产品负责人与实现评审（G6 评审）
**Supersedes**: 初始 Proposed 记录（2026-12-16）

## Context

产品负责人提出用 Rust 或 Go 重写 HOS-ARES，原因是 Python 老版本经过多轮迭代后模块与脚本数量增长、维护成本上升。前置 ADR-0001 要求先完成 Python 老版本收口；G0–G5 已在 v0.5.1 通过，G6 提供了 Go/Rust 共用的兼容性语料、合同、SQLite 与报告 manifest 基线。

2026-12-17 的实际 spike 证据（WSL Ubuntu 22.04，Go 1.18.1 / Rust 1.75.0 预检工具链）：

- 四组 `contracts/corpus/*.json` 逐项通过：审批状态机、两节点证据链、隔离诚实性、findings 报告 schema；
- 报告 manifest 的 `sections/files/report_sha256/manifest_sha256` 与 Python 参考逐字段一致；
- SQLite 建表、写入、关闭重开、回读通过；
- 原始测量与评分见 [`docs/rewrite/scorecard.md`](../rewrite/scorecard.md)。

## Considered Options

### Option 1: Go

- **Pros**: 交付速度快；goroutine 与标准库适合扫描器、编排、网络工具；单二进制和跨平台构建成熟；本次 WSL 可直接交叉构建 Windows amd64 可执行文件；团队上手成本较低。
- **Cons**: 领域不变量主要靠纪律和测试；JSON/SQLite 与并发边界需要额外约束，容易散在 `map`/`interface`。

### Option 2: Rust

- **Pros**: 所有权、类型系统、`Result` 与枚举适合表达权限、审批状态、证据不可篡改和失败不可冒充；单二进制与性能强。
- **Cons**: 团队学习成本、编译时间、异步生命周期和依赖选型成本更高；本次预检环境没有可用的 Windows Rust target；容易在非核心模块过度建模。

### Option 3: Go 写外围 + Rust 写安全内核

- **Pros**: 兼顾交付速度与核心安全不变量。
- **Cons**: 两套语言、两套构建与排障链路，增加长期维护面；G6 证据不足以覆盖其复杂度成本，本次不采用。

## Decision

**选择 Go 作为重写主语言。**

依据 [`docs/rewrite/scorecard.md`](../rewrite/scorecard.md) 的五维评分：

| 维度 | 权重 | Go | Rust |
|---|---:|---:|---:|
| 语料与合同兼容 | 35 | 35 | 35 |
| 安全不变量表达 | 20 | 15 | 18 |
| 构建与单文件交付 | 15 | 14 | 10 |
| 开发与排障成本 | 15 | 14 | 10 |
| 生态与长期维护 | 15 | 14 | 13 |
| **总分** | **100** | **92** | **86** |

Go 在构建/Windows 交付、团队成本和运维生态上的优势覆盖了 Rust 在类型安全表达上的优势；差距 6 分，按评分规则选择 Go。Rust 的 spike 与结果保留为历史对照，不进入默认实现，也不引入双语言维护。

迁移策略采用 **strangler 并行迁移**，详见 [`docs/rewrite/go-strangler-plan.md`](../rewrite/go-strangler-plan.md)：Python 参考实现保持只读 oracle；Go 按模块实现并通过合同/双跑门禁；未达到 100% 合同兼容前不切换默认入口；不采用 big-bang 重写。

### 决策边界与待兑现项

- 本决策基于发行版预检工具链（Go 1.18.1 / Rust 1.75.0）；正式 Go 代码开工前必须记录当前稳定 Go 版本并在 Windows CI 验证本机构建。当前 Windows 仅完成 Go 交叉编译，不能冒充原生运行测试。
- Markdown/SARIF 的完整渲染、HTTP/容器执行器/并发适配、安装交付和两个 release 的合同门是 Go 迁移阶段的验收项，不是“语言已经写完”的声明。
- H34 G6 的语言决策已完成；下一步只按 strangler 计划创建 Go 实现批次，不再并行维护两套默认实现。

## Consequences

- `spikes/go` 保留为行为参考，不直接复制为产品代码；产品 Go 代码从独立模块按迁移阶段建立。
- `spikes/rust` 保留用于复盘与未来有明确内核需求时重新评估，不参与默认构建。
- 所有 Go 模块必须带 `go.mod`/`go.sum` 锁定、合同测试、Windows/Linux CI 和回滚路径；每个节点独立分支与 PR。
- Markdown/SARIF 渲染和正式稳定工具链基准列入迁移阶段门；未通过前不切换默认入口。
- 旧 Python 版本继续作为行为 oracle，直到两个 release 的兼容性门通过后才降级为只读归档。

## Related Decisions

- ADR-0001: 先完成 Python 老版本收口，再启动 Rust/Go 重写
- [`docs/rewrite/scorecard.md`](../rewrite/scorecard.md): 原始测量与五维评分
- [`docs/rewrite/go-strangler-plan.md`](../rewrite/go-strangler-plan.md): Go strangler 迁移计划
- H34: 技术栈收口与重写门禁
