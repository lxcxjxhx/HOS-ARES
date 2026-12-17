# G6 Go/Rust Spike 原始测量

> 日期：2026-12-17。环境：WSL Ubuntu 22.04.5 LTS amd64；Go 1.18.1、Rust 1.75.0（发行版预检版本）。
> 本页是 G6 spike 原始测量与评分依据；最终评分与 ADR-0002 决策见末尾（B637）。
> 原始测量对象为 B635 时点版本（report manifest 计算加入前）；B636 增加 manifest 计算后未重跑对称基准，评分中的构建/体积数字按此边界解读。

## 测量命令

```bash
# 在 WSL 执行；out/measure_spikes.sh 仅本地忽略目录中的临时脚本
go build -o out/spike-go-bin .                  # GOCACHE 清空
cargo build --release --quiet                   # CARGO_TARGET_DIR 清空，crate 源缓存保留
/usr/bin/time -f '%e %M' <binary> --corpus contracts/corpus
```

## 原始结果

| 项 | Go 1.18.1 | Rust 1.75.0 |
|---|---:|---:|
| 构建耗时（5 次运行前的一次） | 49.43 s | 30.16 s |
| 构建峰值 RSS | 400,880 KB | 415,160 KB |
| Linux 可执行文件 | 7,082,016 B | 15,586,464 B（未 strip） |
| 运行耗时中位数（5 次） | 0.06 s | 0.08 s |
| 运行峰值 RSS 中位数（5 次） | 5,688 KB | 4,436 KB |
| 源码行数（含注释/空行） | 426 | 327 |
| Windows amd64 交叉构建 | 成功，2,972,672 B | `x86_64-pc-windows-gnu` 目标不可用，未验证 |
| 语料严格检查 | PASS | PASS |

说明：构建缓存状态并不完全对称（Go 清了 GOCACHE，Cargo 保留已缓存的 crate 源但清空 target），因此构建耗时不可直接当作最终发布基准。两份实现都只覆盖当前最小语料，未包含完整报告渲染、HTTP/容器适配和完整产品模块。

## 最终评分与决策（B637）

评分范围是基于当前 spike 证据的产品评审判断，不是纯基准测试；Go/Rust 都通过硬门：四组语料、审批与证据安全不变量、SQLite 落库、report manifest，以及可重复单二进制构建与依赖锁记录。

| 维度 | 权重 | Go | Rust | 依据 |
|---|---:|---:|---:|---|
| 语料与合同兼容 | 35 | 35 | 35 | 四组 corpus + manifest + SQLite 均通过 |
| 安全不变量表达 | 20 | 15 | 18 | Go 依赖错误返回与测试纪律；Rust 所有权/Result/枚举更能降低非法状态 |
| 构建与单文件交付 | 15 | 14 | 10 | Go 单二进制、7.08 MB、Windows amd64 交叉构建成功；Rust 15.59 MB、Windows target 不可用、构建 30.16s |
| 开发与排障成本 | 15 | 14 | 10 | Go 工具链和团队上手更简单；Rust 类型/生命周期学习与依赖成本更高 |
| 生态与长期维护 | 15 | 14 | 13 | 两者生态成熟；Go 标准库与网络/并发适配更直接，Rust 异步与 feature 复杂度更高 |
| **总分** | **100** | **92** | **86** | **Go 胜出 6 分** |

按 `spike-plan.md` 规则，差距超过 5 分时按总分选择，因此 ADR-0002 接受 **Go 为唯一重写主语言**；Rust 不进入双语言维护，保留 spike 作历史对照。迁移采用 strangler 并行迁移，见 [`go-strangler-plan.md`](go-strangler-plan.md)。

仍需在 Go 迁移阶段兑现、但不再阻塞语言决策的门：Markdown/SARIF 完整渲染、Windows 原生构建/运行/安装、正式稳定 Go 工具链对称基准、HTTP/容器/并发适配与两个 release 的合同双跑。当前环境仅完成 Go 交叉构建，不能视为 Windows 原生交付已经通过。
