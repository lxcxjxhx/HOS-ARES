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
