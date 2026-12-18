# Go Strangler 迁移计划

> 状态：阶段 0 进行中。B638 已交付 `go/` 产品模块与只读 `doctor`（CLI doctor JSON 合同、Windows exe 实测、CI Go job）；合同对照 harness 与后续阶段尚未开始。依据 ADR-0002（Accepted，B637）与 H34 G6。
> 原则：Python 是行为 oracle；每个模块独立分支 + PR；未达 100% 合同兼容前不切默认入口；不做 big-bang 重写。

## 1. 边界与固定门

- 默认入口在切换前继续使用 Python；Go 代码通过独立子命令/模块运行，不并行维护第二套控制台。
- Go 工具链使用当前稳定版本（正式开工批次记录版本）；`go.mod`/`go.sum` 入库；Linux 与 Windows CI 都必须构建。
- 所有行为变更先更新 `contracts/` 或 `contracts/corpus/`，再改 Python oracle 与 Go 实现；不得用 Go 单独改变语义。
- SQLite 兼容门：Go 必须能打开旧库、读取旧记录并保持规范化行；迁移/回滚说明随批次更新。
- 每个节点完成：`scripts/verify.py`、相关 pytest、Go 合同测试、Windows 构建、PR 合并与账本记录。

## 2. 阶段

### 阶段 0：Go 工程骨架与合同壳

- [x] 建立产品 Go 模块目录、`go test`、Linux/Windows 构建命令（B638，`go/`；CI Go job）。
- [x] 实现只读 `doctor` 最小壳，输出匹配已冻结 CLI JSON 合同（B638，Windows exe 实测 schema PASS）。
- [x] 建立对照 harness：Go 输出与 `contracts/corpus/` 做逐字段比较（B642：`hos-ares selfcheck` 覆盖 doctor/审批/capsule/隔离诚实性；Windows exe 实测 exit 0/1）；失败保留原始输出，不用 Python 兜底掩盖。

退出条件：Go 空壳能在 Linux/Windows 构建；合同对照 harness 可执行；默认入口不切换。**阶段 0 于 B642 关闭**；阶段 1 进行中。

### 阶段 1：安全不变量内核

按顺序实现并双跑：

1. [x] 审批状态机与 SQLite 持久化（B639：默认拒绝、自批拒绝、impact 保留、人工批准、TTL 过期；Windows exe 实测）。
2. [x] capsule 规范化 JSON、自哈希、两节点链与篡改检测（B640：`capsule seal/verify/verify-chain`，哈希与 corpus 一致，Windows exe 实测）。
3. [x] 执行隔离诚实性（`container`/`job-object`/未知，失败不冒充隔离）——B641 local/容器 fail-closed；B643 Windows 真实 Job Object（KILL_ON_JOB_CLOSE）实现并原生实测，非 Windows fail-closed；真实容器运行时集成测试仍未在本地执行，但不可用时不会报告 container。
4. [x] 上述模块的 Go 合同测试读取同一套 `contracts/corpus/`（B642：`selfcheck` 对照 harness；单测覆盖 approval/capsule/executor）。

退出条件：安全语料全部通过；旧库兼容与回滚测试通过；错误码/拒绝路径与 Python 一致。**阶段 1 于 B644 关闭**：`selfcheck` 通过；`scripts/check_go_sqlite_compat.py` 验证 Python↔Go SQLite 双向读写/更新；Go 审批错误码与拒绝路径与 Python 语料一致；真实容器运行时集成测试留作阶段 2 适配器验收项。下一步进入阶段 2（报告与适配器）。

### 阶段 2：报告与适配器

1. findings JSON schema、report manifest 哈希与自哈希（已由 spike 验证，产品化后重新跑合同）；
2. Markdown/SARIF 完整渲染，按 Python 参考生成字节级差异报告；
3. HTTP 客户端、容器执行器、并发/取消/超时与错误恢复的最小适配；
4. CLI 机器输出（doctor/parity/coverage/replay）逐项接入冻结合同。

退出条件：合同与双跑报告无可解释差异；Windows 原生构建/运行/安装验证完成；每个模块保留独立开关。

### 阶段 3：切换与双跑退出

- 逐个模块切换默认入口；每个切换先跑合同、双跑与回滚演练。
- 连续两个 release 通过兼容性门后，才把 Python 路径降级为只读归档；保留旧 artifact 读取与回滚说明。
- 任何失败回滚到上一个入口/版本开关，不以“删除 Python”作为完成标准。

## 3. 第一批建议任务（下一节点）

1. 选当前稳定 Go 工具链并在 Windows/Linux CI 记录版本；
2. 建立 `go/` 产品模块骨架（不复制 `spikes/go` 作为产品实现）与 `go.mod`/`go.sum`；
3. 实现阶段 0 的只读 CLI 壳 + 对照 harness；
4. 以独立 PR 交付阶段 0 结果，不切换默认入口。

## 4. 交付与回滚

- 产出管理：Go 二进制、构建日志、合同对照结果、发布元数据分开存放；构建产物不入库，锁文件与合同入版本库。
- 发布管理：先在预发布/CI 构建，Windows 原生验证通过后再发布；保留上一条 Python release 作为回滚目标。
- 未完成 Phase 0 前不声称“已开始重写产品”完成；本文只定义迁移路径。
