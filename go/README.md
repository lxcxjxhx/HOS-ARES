# HOS-ARES Go 产品模块

阶段 0 的只读 `doctor` 与阶段 1 的 SQLite 审批命令。默认入口仍是 Python 版本，这些命令是并行 Go 迁移的可运行产物。

## 本地运行

在仓库根目录执行：

```bash
cd go
go test ./...
go run ./cmd/hos-ares doctor --json --corpus ../contracts/corpus
```

Windows 交叉构建（WSL/Linux，SQLite 需要 cgo + MinGW）：

```bash
cd go
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
  go build -o ../out/hos-ares-go.exe ./cmd/hos-ares
```

然后在仓库根目录运行：

```powershell
.\out\hos-ares-go.exe doctor --json --corpus contracts/corpus
```

## 审批命令

```powershell
.\out\hos-ares-go.exe approval request --db out\approvals.db --task-id T-001 `
  --action-class scope_expand --allow scope_expand --impact '{"target":"ASSET-A"}' --now 100 --json
.\out\hos-ares-go.exe approval decide --db out\approvals.db --task-id T-001 `
  --action-class scope_expand --by agent --lease-owner agent --approved=true --now 101 --json
.\out\hos-ares-go.exe approval decide --db out\approvals.db --task-id T-001 `
  --action-class scope_expand --by reviewer --lease-owner agent --approved=true --now 103 --json
.\out\hos-ares-go.exe approval list --db out\approvals.db --task-id T-001 --json
```

行为：无审批门返回 `NoApprovalGate`；首次申请返回 `ApprovalRequired` 并写入 `PENDING`；自批返回 `PermissionError` 且数据库行落为 `REJECTED/self_approval`；人工批准后行更新为 `APPROVED`；审批行符合 `contracts/approval-record-v1.schema.json`。退出码：`0` 成功、`1` 业务拒绝/审批未通过、`2` 用法错误。

## 证据链命令

```powershell
# 规范化 JSON + SHA-256 自哈希；prev 省略时保留已有链前驱或使用全零创世值
.\out\hos-ares-go.exe capsule seal --file contracts\corpus\fixtures\capsule-a.payload.json `
  --prev 0000000000000000000000000000000000000000000000000000000000000000 --out out\capsule-a.sealed.json --json

.\out\hos-ares-go.exe capsule verify --file out\capsule-a.sealed.json --json
.\out\hos-ares-go.exe capsule verify-chain --files out\capsule-a.sealed.json,out\capsule-b.sealed.json --json
```

`verify-chain` 校验每个自哈希、首节点全零前驱、相邻节点 `prev_sha256` 等于前一节点 `self_sha256`；篡改任一字段或断链返回 exit 1。

## 执行隔离命令

```powershell
# 本地进程：明确报告 isolation=""（不冒充容器或隔离档位）
.\out\hos-ares-go.exe exec --tier local --json -- cmd /c echo exec-ok

# 容器：只有真实容器运行时返回进程退出码时才报告 isolation="container"
.\out\hos-ares-go.exe exec --tier container --image <IMAGE> --json -- <COMMAND>
```

Windows 上 `--tier job-object` 使用真实 Job Object（`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`，进程挂起后分配并恢复）；只有成功分配并运行才报告 `isolation="job-object"`。非 Windows 上该档位失败关闭并返回 `JobObjectIsolationUnavailable`。容器运行时不可用时返回 `ContainerIsolationUnavailable` 且 `isolation=""`；本地子进程退出码原样返回，容器运行路径使用 `--network=none`。

## 自检对照

```powershell
.\out\hos-ares-go.exe selfcheck --json --corpus contracts\corpus
```

`selfcheck` 在同一份 corpus 上检查 doctor、审批状态流与规范化 SQLite 行、两节点 capsule 链与篡改检测、隔离诚实性语料；全部通过返回 exit 0，任一失败返回 exit 1。它是阶段 0 的 Go 对照 harness，可在 CI 或部署前直接运行。

Python/Go SQLite 审批库双向兼容检查：

```powershell
python scripts\check_go_sqlite_compat.py --go-bin out\hos-ares-go.exe
```

脚本用 Python 建库写入待批行 → Go 读取/审批 → Python 重读；再 Go 建库写入待批 → Python 读取/更新 → Go 重读，输出 `cross-sqlite-compat: PASS`。
