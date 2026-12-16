# H10 · PR 与文件管理规范

> 目标两个：**任一批次能单独回滚**、**任一时刻能说清"这份文件是谁的"**。
> 本卷 25 批、跨 5 个面，文件会散在两个包 + 至少 6 个新目录里——不管住，半年后没人敢动。

---

## 1. 包与目录边界（谁在哪写）

```
HOS-ARES/
├─ plan-hos-legacy/              ★ 冻结（plan-v3.9）：判定内核规格 + B1–B34 账本
│                                 自带 _verify-manifest.cjs；只按 H10 例外改
├─ plan-hos-ares/                ★ 活动规划包：H00–H33 + check-plan.cjs + MANIFEST.md
├─ hos_ares_core/                判定/发现/执行/审批/证据/沙箱/插件等核心模块
├─ hos_ares_cli/ hos_ares/       CLI 与报告层
├─ hos_ares_contract/ hos_ares_oracles/ 契约解析与 oracle
├─ web/ worker/                  控制台与后台执行
├─ playbooks/ profiles/ sandbox/ 可配置资产与隔离定义
├─ scripts/                      验证、审计、lint、度量脚本（verify.py 为唯一闸门清单）
├─ tests/unit|integration|routes|lab|fixtures 测试分层
├─ docs/delivery/                状态总账、交付与观测文档
├─ .hos-ares/batches.jsonl       append-only，每批一行
└─ .github/                      CI 与 PR/Issue 模板
```

**本地产物不入库**（由 `.gitignore` 拦截）：`out/`、`dist/`、`build/`、`packaging/out/`、
`vendor/`、`samples/`、`.venv/`、`.codegraph/`、`.mypy_cache/`、`.pytest_cache/`、`.ruff_cache/`、`ci*.txt`。
运行产物放 `out/<batch>/`；发布包由 CI 从 tag 构建后附到 GitHub Release，不提交二进制。

**冻结规则的四种例外**（其余一律不许动 `plan-hos-legacy/`）：

| 例外 | 谁批准 | 附带要求 |
|---|---|---|
| B44/B59 改 `16 §4.1` + `check-plan.cjs` 阈值 | operator 在 PR 确认 | 重生成旧包 `MANIFEST.md`；`check-plan.cjs` 与 `_verify-manifest.cjs` 双绿 |
| 判定语义确有 bug | 先写"判据为何不合理" | 走 D2：改完重跑全部历史 |
| 旧包机械门误报 | 单独 PR | 不许在功能 PR 里顺手改门 |
| 规格与实现冲突 | 先改本包 | 判定/安全类冲突才许改旧包 |

---

## 2. 分支与提交

| 项 | 约定 |
|---|---|
| 基线 | `main`（开始新节点前先 `git fetch origin --prune`，从 `origin/main` 开分支） |
| 分支名 | `b<NNN>/<slug>`：如 `b616/approval-persistence`、`b617/file-management` |
| 一分支一批 | 禁止在已开 PR 的分支上继续追加下一节点；每个节点独立分支、独立 PR，base 必须是 `main` |
| 合并方式 | PR 的 checks 全绿后 squash 合并；合并后删除本地与远端分支，再拉取最新 `main` |
| 提交前缀 | `feat(<scope>):` / `fix(<scope>):` / `test(<scope>):` / `docs(<scope>):` / `chore(<scope>):` |
| 提交正文 | 必带判据结论（通过/未通过/未验）+ 判据命令 |
| 禁止 | `--no-verify`、直推 main、force push 已评审分支、堆叠 PR（详情见 `CONTRIBUTING.md`） |
| 文件范围 | 一个 PR 同时写清改动文件；运行产物、缓存、日志只落 `out/`，不加入暂存区 |

---

## 3. PR 模板（每批照填）

```markdown
## 本批判据
- [ ] 涉及断言（A13–A20 中具体一条）
- [ ] 反例注入已实测（贴红输出）
- [ ] 现有 test_console.py 23 例未改断言

## 证据
- 命令与输出（最后 10 行）
- 反例命令与输出
- 快照 diff（有视觉改动时，`-/+` 各 ≤20 行）

## 账本
- [ ] `.hos-ares/batches.jsonl` 已 append（dod/evidence/open/notes）

## 回滚
- 单提交 revert / 需连带回滚项

## 负结论（D4）
- 未验的（含环境缺失 SKIP）、跳过的、没做的
```

---

## 4. 合并前检查单

```bash
node plan-hos-ares/check-plan.cjs                # 本包结构 + 能力矩阵/批次一致性 + 锚点 + MANIFEST
python -m pytest tests/unit/test_console.py -q   # 23 例基线
python -m pytest tests/unit/test_ui_*.py -q      # 本批新增
node plan-hos-ares/check-plan.cjs                 # 旧包机械门仍绿（B44/B59 前应始终绿）
curl -s -o /dev/null -w "%{http_code}\n" -X POST http://127.0.0.1:8099/ui/findings   # 405
```

`make ui-serve` + `H08 §5` 的 10 分钟人工脚本；PR 贴"走到第几步、哪步异常"。

---

## 5. 文件落位与体积

| 产物 | 落位 | 入库 | 上限 |
|---|---|---|---|
| 方案（本包） | `plan-hos-ares/*.md` | ✅ | 单篇 ≤ 40KB |
| 冻结规格 | `plan-hos-legacy/*.md` | ✅（冻结） | 改后重生成旧包 MANIFEST |
| Playbook | `playbooks/*.yaml` | ✅ | 20KB/个 |
| 快照基线 | `web/static/__baselines__/*.txt` | ✅ | 200KB/个 |
| 检查脚本 | `scripts/**/*.py` | ✅ | 无第三方依赖 |
| 容器镜像定义 | `sandbox/`（Dockerfile 等） | ✅ | **不含地址** |
| 本批 raw 输出 | `out/<batch>/*` | ❌（gitignore） | — |
| 构建/安装包 | `dist/`、`build/`、`packaging/out/` | ❌（CI 生成） | — |
| 发布产物 | GitHub Release assets（tag 构建） | ❌（不入库） | 只在 Release 附上 |
| 缓存/索引 | `.venv/`、`.mypy_cache/`、`.pytest_cache/`、`.ruff_cache/`、`.codegraph/` | ❌（gitignore） | — |
| 截图（人工） | 贴 PR 或放 `out/` | ❌ | — |
| 账本 | `.hos-ares/batches.jsonl` | ✅ append-only | — |

---

## 6. 账本协议

| 规则 | 内容 |
|---|---|
| 只增不改 | 修正用新行（`"state":"done(fixup)"`） |
| 一行一批 | `batch` 唯一，重复即事故 |
| 必填 | `batch/state/started/ended/scope/files/dod/evidence/open/notes` |
| `dod` 写法 | 逐条判据 + `✅/❌/未验`，不写"基本完成" |
| `open` | 留给哪批 |
| `notes` | 负结论、口径变化、环境缺失 |

---

## 7. 回滚矩阵

| 批次 | 回滚 | 连带 |
|---|---|---|
| B35/B36/B40 | revert 单提交 | 前端兼容未知字段，不必回滚前端 |
| B37 | revert | 薄壳保留旧路径一版 |
| B38–B42 | revert | 基线随提交回滚 |
| B43/B48 | revert（纯文档） | 无 |
| B44 | revert | **必须同时回滚断言表 4 行与阈值 16→12**，重生成旧包 MANIFEST |
| B45 | revert | `act.*` 回旧行为，同时把 `exec-isolation` 标红（不许留"绿但无用"的断言） |
| B46 | 执行体可摘除 | profile 关闭即可，不动判定链 |
| B47 | revert | 旧注册表保留一版 |
| B49 | 并行开关默认关 | revert 回单任务 |
| B51/B52 | revert | 旧行为回落（只记不消解 / 裁剪不变） |
| B57 | 列可空保留 | 旧代码忽略新列 |
| B54 | revert | approvals 页消失，CLI 审批仍可用 |
| B59 | revert | **必须连带回滚断言表 4 行与阈值 20→16** |

**跨批回滚禁令**：B39 出问题不许回滚 B35（不同语义层），否则把"不说谎"一起扔了。

---

## 8. 编号字典（防撞号）

| 类型 | 已用 | 本包新增 | 规则 |
|---|---|---|---|
| 批次 | B1–B34 | **B35 起连续递增** | 全局唯一，续账本最大号；原 25 批是初始计划 |
| 断言 | A1–A12 | **A13–A20** | 对外只讲这 8 条 |
| 红线 | D1–D4 | **H1–H4** | 面级红线 |
| 决策 | D-01–D-10 | **D-H-01–D-H-08** | 前缀区分 |
| 风险 | R1–R6c | **R-H1–R-H10** | 同上 |
| 文档 | 00–40, 99 | **H00–H10** | `grep -l 'H0'` 即分流 |

---

## 9. 一次完整流程

```bash
# 0 基线同步
git fetch origin --prune
git switch main && git pull --ff-only

# 1 开独立分支
git switch -c bNNN/slug main

# 2 做活 + 本地测试 + 账本 append + 状态数字复核

# 3 闸门与提交（正文带判据结论）
python scripts/verify.py
git add <exact-files>
git commit -m "fix(<scope>): <问题描述>" -m "判据与命令见账本 BNNN"

# 4 推 + PR（base 必须是 main）
git push -u origin bNNN/slug
gh pr create --base main --head bNNN/slug --title "<标题>" --body-file out/prNNN-body.md

# 5 等 checks 全绿后合并并清理
gh pr checks <PR号> --watch
gh pr merge <PR号> --squash --delete-branch
git switch main && git pull --ff-only
git branch -D bNNN/slug
git fetch origin --prune
```

---

## 10. 分支与产物清理（B617 收口）

清理分支前必须满足以下 **任一** 机械判据，且该分支没有对应的 open PR：

1. `git merge-base --is-ancestor <branch-sha> origin/main` 为真（已进入主干历史）；
2. 分支 tip 等于某个已合并 PR 的 `headRefOid`（squash merge 后的等价校验）。

不满足以上判据的分支保留为备查，不按“看起来很旧”删除。清理后执行 `git fetch origin --prune`，
使远端引用与 GitHub 一致。本地缓存、日志、构建目录按 `§5` 的落位表处理；移动或删除前先确认绝对路径位于本仓库内。

当前仓库在 B617 已完成一次安全清理：55 个已合并本地分支、64 个已合并远端分支按上述判据删除（`b615/route-cache-bounds` 已随 PR #253 合并由 GitHub 自动删除）；未满足判据的分支保留。`plan-hos-legacy/` 与 `plan-hos-ares/` 各自保留独立 MANIFEST 校验。
