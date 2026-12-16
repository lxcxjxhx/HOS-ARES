# 发布管理规范

> 适用版本：从 `0.5.0` 起。目标是把“能提交代码”提升为可审计、可回滚、可复现的发布体系。

## 1. 版本与标识

- **唯一事实源**：`pyproject.toml` 的 `[project].version`。
- **Git 标签 / 包版本**：SemVer `MAJOR.MINOR.PATCH`，标签格式 `vX.Y.Z`。
- **内部发布标识**：`R<major:02>F<minor:02>SP<patch:02>`（即 `R00F00SP00` 格式）。
  示例：`0.5.0` → `R00F05SP00`，`0.6.1` → `R00F06SP01`。
- `0..99` 是 R 编号的硬边界；任一段超过 99 时先升级版本体系，不静默溢出。
- CLI `__version__`、MCP `clientInfo.version`、安装器默认 `MyAppVersion`、发布说明和
  `CHANGELOG.md` 必须与事实源一致；`scripts/lint/release_check.py` 是机械门禁。

## 2. 分支与合并

- 采用主干开发：`main` 必须始终可构建、可校验。
- 每个节点从最新 `origin/main` 开 `b<NNN>/<slug>` 短分支，独立 PR，base 必须为 `main`。
- 禁止堆叠 PR、直推 `main`、--no-verify 与改写已发布 tag。
- PR 必须通过 `verify` 工作流（gates / unit / integration / rest）和涉及交付物变更时的 `build-exe` 工作流。
- 合并使用 squash merge；合并后删除本地与远端节点分支。

## 3. 发布前检查单

1. `python scripts/verify.py` → 14 项全绿。
2. `node plan-hos-ares/check-plan.cjs` → structure OK。
3. `python scripts/lint/release_check.py --tag vX.Y.Z` → OK。
4. 对应 `docs/delivery/release-vX.Y.Z.md` 已写清 Added / Changed / Fixed / Security / 已知边界。
5. `CHANGELOG.md` 已包含 `## [X.Y.Z]`，日期为实际发布日期。
6. Windows 自检：`build-exe` 的单文件、安装、打开、卸载、无残留全部通过。

## 4. tag 与 Release

```bash
# 仅在 PR 合并后的 main 上执行
git switch main && git pull --ff-only
git tag -a vX.Y.Z -m "HOS-ARES RxxFyySPzz"
git push origin vX.Y.Z
```

tag 推送会触发 `.github/workflows/build-exe.yml`：

- 校验 tag 与 `pyproject` 版本一致；
- 构建 `HOS-ARES.exe` 和 `HOS-ARES-Setup-X.Y.Z.exe`；
- 生成 `SHA256SUMS.txt`；
- 先做单文件与安装包自检，再将产物附到 GitHub Release；
- Release 标题使用 `HOS-ARES RxxFyySPzz (vX.Y.Z)`，正文取 `docs/delivery/release-vX.Y.Z.md`。

发布后不得移动或重打同一 tag；修正使用新的补丁版本，例如 `0.6.0` → `0.6.1`（`R00F06SP01`）。

## 5. 产物与回滚

- 入库：源码、发布说明、`CHANGELOG.md`、账本 `.hos-ares/batches.jsonl`。
- 不入库：`dist/`、`build/`、`packaging/out/`、日志和运行产物；Release 附件只存于 GitHub Release。
- 对外交付以 GitHub Release 资产 + `SHA256SUMS.txt` 为准。
- 代码问题用单个 PR revert 回滚；已发布版本回滚通过新的补丁版本发布，不删除历史 Release。
- 安全事件按 `SECURITY.md` 私下报告，发布说明中只写已修复事实，不提前泄露利用细节。

## 6. 审批与责任

- 每个 PR 需经过 CI 机械门禁；发布 tag 只由维护者在合并后的 `main` 上创建。
- 审批决定、证据链与容器隔离产物继续按既有审计口径记录；发布本身不绕过运行期审批门。
- 发布后由维护者复核 Release 附件、校验和与工作流结论，并在账本追加一条发布记录。
