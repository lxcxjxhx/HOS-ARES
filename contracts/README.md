# HOS-ARES 对外合同（G3）

本目录冻结旧版 Python 技术栈对外交换的结构。重写期间，Python 与 Rust/Go 实现以这里的 schema 和 golden 行为为准。

| 文件 | 对应出口 | 版本标识 | 维护方式 |
|---|---|---|---|
| `capsule-v1.1.schema.json` | capsule 证据文件 | `capsule_version: 1.1` | `python scripts/export_contracts.py` 从 `CapsuleDoc` 导出 |
| `report-v1.schema.json` | `findings.json` | `schema: "hos-ares.report/v1"` | 手写 JSON Schema，测试验证真实 `render_json()` 输出 |
| `report-manifest-v1.schema.json` | `report.manifest.json` | `version: 1` | 手写 JSON Schema，测试验证 `build_manifest()` |
| `cli-doctor-v1.schema.json` | `hos-ares doctor --json` | 命令 JSON 顶层合同 | 手写 JSON Schema，测试验证真实 CLI 输出 |
| `approval-record-v1.schema.json` | `approvals` 表行 | `PENDING / APPROVED / REJECTED / EXPIRED` | 手写 JSON Schema，测试验证真实 `ApprovalGate` 落库行 |
| `replay-v1.schema.json` | `replay.json` | `mode: live / dry / offline` | 手写 JSON Schema，测试验证真实离线重放 |
| `cli-parity-v1.schema.json` | `hos-ares parity --json` | 22 项能力矩阵 | 手写 JSON Schema，测试验证真实 CLI 输出 |
| `cli-coverage-v1.schema.json` | `hos-ares coverage --json` | 14 类覆盖矩阵 | 手写 JSON Schema，测试验证 `build_report()` |

## 约束

- 修改 schema 需要同时在 PR 中更新 `tests/unit/test_contract_freeze.py`。
- 已发布版本不改变已有字段语义；新增字段前先更新 schema 版本并记录 ADR/H33 决策。
- `scripts/export_contracts.py` 只生成 capsule schema；其他 schema 以本目录文件为准。
- 该目录不属于产品运行期依赖，构建与 lint 通过现有验证链路检查。
