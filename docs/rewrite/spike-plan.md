# Rust/Go 重写 Spike 计划（G6）

> 依据：`docs/adr/0001-stabilize-python-before-rewrite.md`、`docs/adr/0002-rewrite-language-choice.md`、`plan-hos-ares/H34-技术栈收口与重写门禁.md`。
> 状态：计划已写；2026-12-17 本机 Windows 与 WSL 均未检出 `go` / `rustc` / `cargo`，spike 尚未执行。工具链版本必须在执行记录中写明，不预填结果。

## 1. 目的与边界

用同一批兼容性语料、同一台机器、同一组验收命令比较 Go 与 Rust。只实现最小内核，不写完整产品，不新建第二套控制台，不把候选实现作为默认入口。

输入基线：`contracts/corpus/` 的四组 JSON 向量，以及 `contracts/` 的 JSON schema。Python 参考实现保持只读，负责产生期望值。

## 2. 候选与硬门

候选：Go（标准库 + 选定 SQLite/HTTP 依赖）与 Rust（稳定版工具链 + 选定 serde/sha2/SQLite 依赖）；混合方案只在两者均未通过硬门时重新评估。

硬门（任一不过，不得进入评分）：

1. **语料兼容**：四组 `contracts/corpus/*.json` 全部通过，哈希逐字节一致，审批四态行一致。
2. **安全不变量**：默认拒绝、自批拒绝、审批影响保留、证据篡改可检出、隔离档位不冒充容器。
3. **构建与发布**：候选在干净目录可重复构建，产出单一可执行文件；构建命令、依赖锁与版本写入报告。
4. **数据边界**：不得把真实地址、凭据、个人数据写进语料或构建产物；输出遵守零地址规则。

## 3. Spike 范围与语料映射

| Spike 模块 | 最小要求 | 对应语料/测试 |
|---|---|---|
| 审批状态机 | 默认全拒、PENDING、自批拒绝并落库、人工批准并保留 impact | `approval-flow-v1.json`、`approval-record-v1.schema.json` |
| 证据与哈希链 | 规范化 JSON、SHA256 自哈希、2 节点链、篡改检测 | `capsule-chain-v1.json`、`capsule-v1.1.schema.json` |
| 报告接口 | 输出符合 report schema 的最小 findings 文档与 manifest | `report-v1.json`、`report-v1.schema.json`、`report-manifest-v1.schema.json` |
| 隔离诚实性 | 执行结果显式区分 `container` / `job-object` / 未知；失败不伪装隔离 | `exec-isolation-v1.json` |
| 工具链与交付 | 编译、启动、错误退出码、单二进制体积、冷启动耗时 | 无外部语料，记录原始测量值 |
| 开发与维护 | 实现行数、依赖数量、首次跑通时间、已有工具链安装/升级步骤 | 记录操作记录，不编造 |

Spike 不实现完整 31 个 oracle、完整控制台、发布工作流与全部 MCP/TUI 功能；这些属于后续 strangler 批次。

## 4. 统一执行步骤

```text
# 工具链（记录实际版本）
# Go: <go version output>
# Rust: <rustc --version / cargo --version output>

# 每个候选仓库内执行（占位目录，未创建）
<BUILD_CMD>                 # 例如 go build ./... / cargo build --release
<TEST_CMD>                  # 运行候选自带的语料测试
<RUN_CORPUS_CMD>            # 读取 contracts/corpus/*.json，输出 result JSON

# 记录
<binary_path> --version
<binary_size_bytes>
<startup_ms_median_of_5>
```

执行时必须把 `<...>` 替换为候选实际命令，并把原始 stdout/exit code 附到 PR；没有跑过的项写 `not-run`，不写推算值。

## 5. 评分表（满分 100）

| 维度 | 权重 | 评分依据 |
|---|---:|---|
| 语料与合同兼容 | 35 | 四组语料逐项通过；任何硬门失败直接淘汰 |
| 安全不变量表达 | 20 | 类型/状态机是否使自批、越级、隔离冒充更难写错；拒绝路径测试 |
| 构建与单文件交付 | 15 | 干净环境构建、Windows 兼容、二进制大小、启动时间 |
| 开发与排障成本 | 15 | 行数、依赖数、编译耗时、错误定位、团队上手时间 |
| 生态与长期维护 | 15 | SQLite/HTTP/JSON/异步/容器适配的成熟度与升级成本 |

决策规则：

1. 先过硬门，再看总分；总分相同或相差不超过 5 分时，优先选择让审批/证据不变量更难写错的一项。
2. 若某候选要求长期维护双语言才能成立（例如混合方案），单独列出复杂度成本，不默认采用。
3. 任何处理中不得用“Python 先兜底”掩盖候选失败；失败项必须在报告中原样保留。

## 6. 交付物

- `spikes/go/RESULT.md` 与 `spikes/rust/RESULT.md`（实现完成后再创建）：工具链版本、命令、语料结果、测量值、失败项。
- 每个候选一个可复现的测试命令和一份原始 `result.json`。
- `docs/adr/0002-rewrite-language-choice.md`：根据本计划结果改为 Accepted 或保留 Proposed 并写明原因。
- H34 G6 状态、`STATUS.md` 与账本各追加一条实际执行批次。

## 7. 工具链前置条件

2026-12-17 初始检查 Windows 与 WSL 均未检出 Go/Rust；随后在 WSL Ubuntu 22.04 安装预检工具链：

```text
Go     go1.18.1 linux/amd64
Rust   rustc 1.75.0 / cargo 1.75.0
hello  go-hello-ok / rust-hello-ok 均成功
```

详见 [`toolchain-preflight.md`](toolchain-preflight.md)。Windows 原生工具链仍缺；spike 可先在 WSL 做语言评估，Windows 交付能力必须单独测量。专属凭据或环境变量不得写入记录。

## 8. 初次部分 Spike 结果（B632）

Go 与 Rust 已分别实现最小审批状态机、两节点胶囊哈希链和隔离诚实性读取，并用同一语料运行。两侧都通过已实现的三项，哈希逐字节一致；结果文件为 `out/spike-{go,rust}-result.json`，对照命令：

```bash
python scripts/check_spike_results.py \
  --go out/spike-go-result.json --rust out/spike-rust-result.json --allow-partial
```

严格模式会把 `report=not-run` 报为未通过，因此当前仍是**部分实现**：报告 schema 渲染、SQLite 持久化、Windows 原生构建/测量尚未做；不能据此决定语言。Go 构建 2,514,142 B，Rust 未剥离构建 13,605,672 B，仅作原始记录，不能跨工具链直接比较发布体积。详见 `spikes/go/RESULT.md` 与 `spikes/rust/RESULT.md`。

下一步补报告 schema/渲染、SQLite 适配和 Windows/启动/编译成本测量，再完成评分并更新 ADR-0002。
