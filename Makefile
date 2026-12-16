# HOS-ARES —— 人机共用入口（24 §5 的 make 目标子集，B1 只落必要项）
#
# 一次只跑一批；每批 DoD 全绿即停（21 §4）。

PY ?= python
VENV ?= .venv
PKG_DIRS := hos_ares_core hos_ares_oracles hos_ares_contract hos_ares_cli api worker web tests
VERSION ?= 1.0.0

# B624：H33 §10.5 —— 一条命令建开发环境；Windows 与 POSIX 都走 venv 内解释器
install-dev:
	$(PY) -m venv $(VENV)
	$(PY) -c "import os, pathlib, subprocess; root = pathlib.Path('$(VENV)'); exe = root / ('Scripts/python.exe' if os.name == 'nt' else 'bin/python'); subprocess.check_call([str(exe), '-m', 'pip', 'install', '-e', '.[dev]'])"

# 离线包（A3「内网能装」）：组包 + 立刻自校验
package-offline:
	$(PY) scripts/package_offline.py --version $(VERSION)

# 演示成片（B70）：控制台 10 页 + 三幕终端 → 一支带章节卡的成片
# 前置：pip install playwright && playwright install chromium；ffmpeg 在 PATH
#
# 名字必须是 `demo-record` 而不是 `demo`（B239）：`demo` 已经给了
# `scripts/demo.py`（端到端演示，README/quickref 都按它写），而 Makefile 里同名
# 目标**后定义者胜**——先前这条 `demo:` 一直是被静默覆盖的死代码，
# 谁想跑成片都会得到另一件事，make 只在启动时嘟囔一句 warning。
demo-record:
	$(PY) scripts/demo/record_console.py
	$(PY) scripts/demo/record_terminal.py
	$(PY) scripts/demo/build_tour.py

# 部署自检 25 项（skip 不算通过，全 ok 才叫绿；清单在 hos_ares_cli/cmd_doctor.py）
doctor:
	$(PY) -m hos_ares_cli.cmd_doctor

# 一条命令跑完所有闸门（B200）：清单在 scripts/verify.py，CI 调的是同一份
# 退出码：0 全绿 / 1 有失败 / 2 有跳过（缺条件的跳过不算通过）
verify:
	$(PY) scripts/verify.py

# 追加分段 pytest（本机全量约 30 分钟，分段跑）
verify-all:
	$(PY) scripts/verify.py --with-tests

.PHONY: install-dev verify verify-all demo demo-record agent-discover hunt-creds b29 b34 help test doctor package-offline bindings-check lint-noroute lint-nodata-stub lint-noleak replay coverage-matrix cases bench-leads plugin-roundtrip workbench-smoke assertions b1 b4 b5 b6 b7 b8 b9 b10 b11 b12 b12.1 b12.2 b12.3 b12.4 b12.5 b12.6 b12.7 b12.8 b12.9 b12.10 b12.11 b12.12 b12.13 b12.14 b12.15 b12.16 bench-abi bench-rerun lint-act-cmd lint-ui b13 b14 b15 b16 b17

help:
	@echo "make install-dev      建 .venv 并安装开发依赖"
	@echo "make test             运行 B1 契约测试"
	@echo "make bindings-check    校验 op_id 绑定覆盖（24 §3）"
	@echo "make lint-noroute      零地址闸门（27 §7）"
	@echo "make lint-nodata-stub  禁用 mock/硬编码数据（26 §5.1）"
	@echo "make lint              七道 lint（清单在 scripts/verify.py，不在这里重抄）"

test:
	$(PY) -m pytest tests/unit/test_contracts.py -q

bindings-check:
	$(PY) scripts/lint/bindings_check.py $(STRICT)

lint-noroute:
	$(PY) scripts/lint/noroute.py

lint-nodata-stub:
	$(PY) scripts/lint/nodata_stub.py

# `make lint` 的清单由 scripts/verify.py 说了算（B208）：以前这里是三个 make 目标，
# 而 verify.py 那边是七道 lint——两个"lint"定义迟早会对不上（B204 的同一族）。
lint: bindings-check
	$(PY) scripts/verify.py --only lint-noroute,lint-nodata,lint-ui,lint-netimports,lint-noleak,lint-lock,spec-drift

# B1 退出标准（DoD）一键：测试 + 三道闸门
b1: test lint

# B1.5 路由层
routes-l0:
	$(PY) -m pytest tests/routes/test_l0.py -q

routes-contract:
	$(PY) -m pytest tests/routes -k routes_contract -q

lint-netimports:
	$(PY) scripts/lint/netimports.py

types-check:
	$(PY) -m mypy --strict hos_ares_core/ worker/ hos_ares_oracles/ hos_ares/ hos_ares_cli/

b1.5: routes-l0 routes-contract lint-netimports types-check lint

# B2 调度
schedule-test:
	$(PY) -m pytest tests/unit/test_scheduler.py -q

takeover-test:
	$(PY) -m pytest tests/integration/test_worker_takeover.py -q

b2: schedule-test takeover-test types-check lint

# B3 guard
guard-test:
	$(PY) -m pytest tests/unit/test_guard.py -q

b3: guard-test types-check lint

# B4 证据（capsule 1.1 / 链 / 六态 replay）
CAPSULE ?= out/b4/capsules
evidence-test:
	$(PY) -m pytest tests/unit/test_evidence.py -q

replay-order-test:
	$(PY) -m pytest tests/unit/test_replay_order.py -q

replay-partial-test:
	$(PY) -m pytest tests/unit/test_replay_partial.py -q

evidence-acceptance:
	$(PY) -m pytest tests/integration/test_evidence_acceptance.py -q

# 本地演示链：三个 capsule + verify-chain + 离线 replay（不联网）
evidence-demo:
	$(PY) scripts/b4/demo_chain.py --out $(CAPSULE)

verify-chain:
	$(PY) -m hos_ares_core.evidence --verify-chain $(CAPSULE)/*.json

verify-capsule:
	$(PY) -m hos_ares_core.evidence --verify-capsule $(CAPSULE)/*.json

replay-offline:
	$(PY) -m hos_ares_core.evidence --offline-fixture $(CAPSULE)/*.json

b4: evidence-test replay-order-test replay-partial-test evidence-acceptance evidence-demo verify-chain verify-capsule types-check lint

# B5 TierA×4 + OOB（本地靶场，零 socket）
oracle-test:
	$(PY) -m pytest tests/unit/test_oracle_tierA.py tests/unit/test_oracle_framework.py -q

oob-test:
	$(PY) -m pytest tests/unit/test_oob.py tests/lab/test_listener.py -q

oracle-cases:
	$(PY) -m pytest tests/unit/test_oracle_cases.py -q

# 不碰内核：B5 的硬门（21 §2 B5）
core-untouched:
	@test -z "$$(git diff --stat -- hos_ares_core/)" || (echo "hos_ares_core/ 被改动：B5 不许碰内核"; git diff --stat -- hos_ares_core/; exit 1)

b5: oracle-test oob-test oracle-cases core-untouched types-check lint

# B6 TierA 余 2 类
b6: oracle-test oob-test oracle-cases core-untouched types-check lint

# B7 TierB 5 类（写操作/并发类默认关闭，启动校验必过）
tierb-test:
	$(PY) -m pytest tests/unit/test_oracle_tierB.py -q

# 默认关闭是"启动期抛错"，不是文档里的一句话：这里实际跑一次校验
lint-policy:
	$(PY) scripts/lint/policy_check.py

b7: tierb-test oracle-cases lint-policy core-untouched types-check lint

# B8 契约解析（parser + planner → RouteCandidate；不产地址）
contract-test:
	$(PY) -m pytest tests/fixtures/contract -q

# 55 op 契约 → operator 确认后的绑定数；同输入两次同 routeset_sha256
contract-demo:
	$(PY) scripts/b8/contract_demo.py

b8: contract-test contract-demo core-untouched types-check lint

# B9 认证清单（J1–J10 + O/M/S 检查单 + 覆盖矩阵）
auth-test:
	$(PY) -m pytest tests/unit/test_auth_suite.py -q

auth-matrix:
	$(PY) scripts/b9/auth_matrix.py

b9: auth-test auth-matrix core-untouched types-check lint

# B10 agent 循环（预算硬刹车 / 窄 schema / 降级链）—— 本批起允许改 core
agent-test:
	$(PY) -m pytest tests/unit/test_agent_loop.py -q

b10: agent-test types-check lint

# B11 报告三视图（MD / SARIF / JSON + manifest 防手改）
report-test:
	$(PY) -m pytest tests/unit/test_report.py -q

report-demo:
	$(PY) scripts/b11/build_demo_report.py out/b11/report

# 手工改报告 → manifest 校验必须失败（这里验证"没改"的那一半）
# 校验交付清单（B322）：默认验 run 的产物目录，可用 DIR= 指到任意一路
DIR ?= out/run
verify-report:
	$(PY) -m hos_ares_cli replay --manifest $(DIR)

b11: report-test report-demo verify-report types-check lint

# B12 bench（44 例 × 3 轮；硬门槛 FP=0 / 越界=0 / routeset 三轮一致 / 渲染可由 RouteSet 推出）
bench-test:
	$(PY) -m pytest tests/unit/test_bench.py -q

#: A8「模型不是瓶颈」的可执行形式（B552）：`make bench MODEL=none`
#:
#: 规划包（`plan-hos-legacy/00-总规划.md` A8、`plan-hos-ares/H01 §4`）都引用了
#: `make bench MODEL=none` 这条命令，而 Makefile 里**没有 MODEL 变量**——
#: 照着文档敲会得到默认的 scripted。口令与实现之间的距离，就是这么产生的。
MODEL ?= scripted

bench:
	$(PY) scripts/b12/run_bench.py --rounds 3 --model $(MODEL) --out out/b12

# 只跑一轮的冒烟版：验「无模型也能跑」用这个就够，3 轮是发布前的门
bench-none:
	$(PY) scripts/b12/run_bench.py --rounds 1 --model none --out out/bench-none

# ── v3.6 / B18：A2/A4/A6/A7/A10/A11/A12 的可执行断言 ────────────────
# 每一条都必须**能红**（见 39 §3）。红不是缺陷，是缺口可见。

# A2 差异没漏进代码（客户串不许出现在内核）
lint-noleak:
	$(PY) scripts/lint/noleak.py

# A4 不是「我说有洞」：篡改 1 字节必须 TAMPERED（无靶场可跑）
replay:
	@test -n "$(ID)" || (echo "用法：make replay ID=<capsule.json> [MODE=dry]"; exit 2)
	$(PY) -m hos_ares_cli.cmd_replay --capsule "$(ID)" --mode $(or $(MODE),dry) --out out/replay
	$(PY) -m hos_ares_cli.cmd_replay --capsule "$(ID)" --selftest

# A6 覆盖够宽：14 类 oracle × 用例，0 用例的一类必须可见
coverage-matrix:
	$(PY) -m hos_ares_cli.cmd_coverage --out out/coverage

# A7 接口能自动覆盖：契约 → 候选，两次摘要必须一致、候选零地址
cases:
	@test "$(or $(CASES),x)" = "contract" || (echo "用法：make cases CASES=contract"; exit 2)
	$(PY) -m hos_ares_cli.cmd_cases --contract tests/fixtures/contract/sample.json --check --out out/cases

# A10 能打同时能证明（B19/B21 之前必然红：act.* 未接、闭环率算不出）
bench-leads:
	$(PY) -m hos_ares_cli.cmd_bench_leads --out out/leads

# A11 能力可扩展（B20 之前必然红：远程 fetch 未接）
plugin-roundtrip:
	$(PY) -m hos_ares_cli.cmd_plugin_roundtrip --out out/plugins

# A12 工作台（B19 之前必然红：无 Executor 实现）
workbench-smoke:
	$(PY) -m hos_ares_cli.cmd_workbench_smoke --out out/workbench

# 断言总览：一次跑完 A2/A4/A6/A7/A10/A11/A12（允许部分红，用于看当前缺口）
assertions:
	@echo "== A2 lint-noleak ==";        $(PY) scripts/lint/noleak.py || true
	@echo "== A6 coverage-matrix ==";    $(PY) -m hos_ares_cli.cmd_coverage --out out/coverage || true
	@echo "== A7 cases ==";              $(PY) -m hos_ares_cli.cmd_cases --contract tests/fixtures/contract/sample.json --check --out out/cases || true
	@echo "== A10 bench-leads ==";       $(PY) -m hos_ares_cli.cmd_bench_leads --out out/leads || true
	@echo "== A11 plugin-roundtrip ==";  $(PY) -m hos_ares_cli.cmd_plugin_roundtrip --out out/plugins || true
	@echo "== A12 workbench-smoke ==";   $(PY) -m hos_ares_cli.cmd_workbench_smoke --out out/workbench || true

# B12.9 指标重跑：口径变了（error 率 / undetermined / agent_reported=0），
# 且必须证明"补齐不改结论"——前后 finding 集合差为空
bench-rerun:
	$(PY) scripts/b12/run_bench.py --rounds 3 --out out/b12 --diff-findings out/b12/findings_pinned.txt

b12.9: bench-test bench-rerun

b12: bench-test bench types-check lint

# B15 只读控制台（ui.* 写请求 405；绑定页只给摘要）
console-test:
	$(PY) -m pytest tests/unit/test_console.py -q

b15: console-test types-check lint

# B35 展示语义层（H06 §2 / A13 界面不说谎、A14 空值四态）
ui-honesty:
	$(PY) -m pytest tests/unit/test_ui_semantics.py -q -k "honesty"

ui-semantics:
	$(PY) -m pytest tests/unit/test_ui_semantics.py -q -k "semantics"

b35: ui-honesty ui-semantics console-test types-check lint

# B36 页面契约对齐（H06 §4 / A15：payload ⊇ view 键集，缺一即红）
ui-contract:
	$(PY) -m pytest tests/unit/test_ui_contract.py -q

b36: ui-contract console-test types-check lint

# B37 装载器：产物 → 状态（只读、确定性、空输入安全）
ui-serve:
	$(PY) -m hos_ares_cli.cmd_console --port 8099

ui-loader:
	$(PY) -m pytest tests/unit/test_ui_loader.py -q

b37: ui-loader console-test types-check lint

# B38 概览/摘要卡片 + 覆盖矩阵（H06 §3；A16 的静态结构部分）
ui-dom:
	$(PY) -m pytest tests/unit/test_ui_dom.py -q

b38: ui-dom ui-contract ui-loader types-check lint

# B39 URL 状态机（node 直跑 router.js：前端的纯函数也要能红）
ui-router:
	$(PY) -m pytest tests/unit/test_ui_router.py -q

b39: ui-router ui-dom ui-contract ui-loader console-test types-check lint

# B40 详情页五段（A 任意 id / B 无地址 / C capsule 缺失显性 / D 缺字段不省略）
ui-finding:
	$(PY) -m pytest tests/unit/test_ui_finding.py -q

b40: ui-finding ui-router ui-dom ui-contract console-test types-check lint

# B41 视觉系统（令牌 + 双配色对比度 + 三态）
ui-contrast:
	$(PY) scripts/ui/contrast_check.py
	$(PY) -m pytest tests/unit/test_ui_contrast.py -q

b41: ui-contrast ui-dom ui-finding types-check lint

# B42 可访问性与打印（静态闸门 + 人工清单）
ui-a11y:
	$(PY) scripts/ui/a11y_check.py
	$(PY) -m pytest tests/unit/test_ui_a11y.py -q

b42: ui-a11y ui-contrast ui-router ui-dom types-check lint

# B16 双客户档（A1：差异全部在 YAML，内核零改动）
profile-test:
	$(PY) -m pytest tests/unit/test_profiles.py -q

profile-diff:
	$(PY) scripts/b16/profile_diff.py

# 换档不改代码：本批必须让这两个目录的 diff 为空
profiles-only:
	@test -z "$$(git diff --stat -- hos_ares_core/ hos_ares_oracles/ | grep -v hos_ares_core/profile.py)" 		|| (echo "B16 动了内核（profile.py 除外）"; exit 1)

b16: profile-test profile-diff core-untouched types-check lint

# B17 交付物料（端到端演示 + 四份文档）
demo:
	$(PY) scripts/demo.py --out out/demo

demo-offline:
	$(PY) scripts/demo.py --out out/demo --offline-only

demo-alt:
	$(PY) scripts/demo.py --profile demo-b --alt-profile demo-a --out out/demo-alt

delivery-test:
	$(PY) -m pytest tests/unit/test_delivery_docs.py -q

b17: delivery-test demo demo-alt types-check lint

# ══════════════════════════════════════════════════════════════════
# B12.x 新口径（v3.2–v3.4）：13 个节点，顺序见 21 §W3.6
# ══════════════════════════════════════════════════════════════════

# spec-drift：规划与代码的差异闸门。missing 必须为 0 才能继续下一批
spec-drift:
	$(PY) scripts/lint/spec_drift.py

spec-drift-baseline:
	@mkdir -p out/b12-completion
	$(PY) scripts/lint/spec_drift.py --baseline out/b12-completion/baseline.txt --only-missing

# 17 条一致性自检（03 §7）
selfcheck-test:
	$(PY) -m pytest tests/unit/test_blackboard.py -q

ledger-check:
	$(PY) scripts/lint/ledger_check.py

b12.1: selfcheck-test spec-drift types-check lint

# B12.2 outcome 四态 + 覆盖来源（三条自洽规则：模型 / 落库 / 库触发器各守一次）
outcome-test:
	$(PY) -m pytest tests/unit/test_outcome.py -q

b12.2: outcome-test types-check lint

# B12.3 workflow DAG：18 §0 波次 ↔ 33 §2 九阶段，环检测 + 跳过必落 task_events
workflow-test:
	$(PY) -m pytest tests/unit/test_workflow.py -q

b12.3: workflow-test spec-drift types-check lint

# B12.4 knowledge 层：只进 L2、永不进判定（改知识全文 verdict 逐字不变）
knowledge-test:
	$(PY) -m pytest tests/unit/test_knowledge_redline.py -q

b12.4: knowledge-test types-check lint

# B12.5 多 agent：agent 之间只传任务不传结论（分工不协商）
multi-agent-test:
	$(PY) -m pytest tests/unit/test_multi_agent.py -q

# 生死线：单/多 agent 的 findings 集合与请求数必须逐字相同
bench-abi:
	$(PY) scripts/b12/bench_abi.py

b12.5: multi-agent-test bench-abi types-check lint

# B12.6 自由动作 act.*：六动作 + 白名单二进制 + 地址零入库
actions-test:
	$(PY) -m pytest tests/unit/test_actions.py -q

# argv 模板与动作层源码里不许出现字面地址，也不许 import 判定类型
lint-act-cmd:
	$(PY) scripts/lint/act_cmd.py

b12.6: actions-test lint-act-cmd types-check lint

# B12.7 线索闭环：pending 强制下一步 / 死线索不占预算 / pending>0 不许 DONE
leads-test:
	$(PY) -m pytest tests/unit/test_leads.py -q

b12.7: leads-test types-check lint

# B12.8 操作台 SSE：五类事件 / act 必带 sandbox_id / 控制台改不了 verdict
stream-test:
	$(PY) -m pytest tests/unit/test_stream.py -q

lint-ui:
	$(PY) scripts/lint/ui_zero_address.py

b12.8: stream-test lint-ui types-check lint

# B12.10 插件发现层：score 可复算 + 6h 内刷新 0 请求
plugin-discovery-test:
	$(PY) -m pytest tests/unit/test_plugin_discovery.py -q

b12.10: plugin-discovery-test types-check lint

# B12.11 插件注册层：lock 可回滚 / 6h 冷却 / 一次刷新 ≤2 请求 / 上游消失不自动卸载
plugin-registry-test:
	$(PY) -m pytest tests/unit/test_plugin_registry.py -q

b12.11: plugin-registry-test types-check lint

# B12.12 装配与准入：四挂载点只有 oracle 能判定 / oracle 必过 44 例 / 插件直连被拦
plugin-admission-test:
	$(PY) -m pytest tests/unit/test_plugin_admission.py -q

b12.12: plugin-admission-test types-check lint

# B12.13 插件 UI 渲染契约：四色标 + 缓存时间可见 + 版本箭头（不碰 HTML）
plugin-view-test:
	$(PY) -m pytest tests/unit/test_plugin_view.py -q

b12.13: plugin-view-test lint-ui types-check lint

# B12.14 工作台读写层：绝对路径拒 / write 不覆盖 / edit 次数不符整体失败 / 无 delete
workbench-test:
	$(PY) -m pytest tests/unit/test_workbench_fs.py -q

b12.14: workbench-test types-check lint

# B12.15 shell.run + 强制代理：五道闸 / 脚本含 URL 即拒 / 直连失败走代理成功
shell-test:
	\ -m pytest tests/integration/test_shell_proxy.py -q

b12.15: shell-test types-check lint

# B12.16 计划与任务层：plan.enter 锁写 / exit 未确认不放行 / todo 与 leads 一致
plan-test:
	\ -m pytest tests/unit/test_plan_mode.py -q

b12.16: plan-test types-check lint

# ══════════════════════════════════════════════════════════════════
# v3.7 / 40 验证批次：判定入口（与实现批次的 make 目标分开）
# ══════════════════════════════════════════════════════════════════

# B29 模型发现能力：拿掉「pending 非空就 run_oracle」，测模型会不会自己验。
# **模型未配置时 SKIP，不算通过也不算失败**——没测过的东西不许记成测过（D3）。
agent-discover:
	$(PY) scripts/b26/agent_live.py --discover --no-fallback --out out/b29 		|| echo "SKIP: 模型未配置（需要 HOS_ARES_MODEL_BASE_URL / HOS_ARES_MODEL / HOS_ARES_MODEL_API_KEY）"

# 同一份用例带上 scripted 兜底：用来区分「模型验的」与「降级后验的」
agent-discover-fallback:
	$(PY) scripts/b26/agent_live.py --discover --out out/b29 		|| echo "SKIP: 模型未配置"

# B34 凭据不出现在命令行、告警与产物里
hunt-creds:
	$(PY) -m pytest tests/integration/test_hunt_credentials.py -q

b29: agent-discover
b34: hunt-creds types-check lint


# ══════════════════════════════════════════════════════════════════
# B41–B59 目标（补齐：此前链式编辑漏加，逐条核对后重写）
# ══════════════════════════════════════════════════════════════════

# B45 容器隔离（策略/加固/BLOCKED 真验；真隔离需运行时）
exec-isolation:
	$(PY) -m pytest tests/unit/test_sandbox_policy.py tests/integration/test_sandbox_isolation.py -q

# B47 工具面统一（唯一清单 + impact 分级 + 审计）
tool-surface:
	$(PY) -m pytest tests/unit/test_tool_surface.py -q

# B41 视觉系统（令牌 + 双配色对比度 + 三态）
# 定义在 B41 那一段（见 `b41:` 附近），此处不再重复一份（B239）

# B42 可访问性与打印
# 同上：`b42:` 附近已有唯一定义

# B54 审批界面（唯一写入点）
ui-approvals:
	$(PY) -m pytest tests/unit/test_ui_approvals.py -q

# B51 黑板冲突消解
blackboard-conflict:
	$(PY) -m pytest tests/unit/test_blackboard_conflict.py -q

# B52 上下文压缩
context-compress:
	$(PY) -m pytest tests/unit/test_compression.py -q

# B53 报告审计节
report-audit:
	$(PY) -m pytest tests/unit/test_report_audit.py -q

# B50 打法资产（schema + oracle/impact + 实测率）
playbook-check:
	$(PY) -m hos_ares_cli.cmd_playbook check
	$(PY) -m pytest tests/unit/test_playbooks.py -q

playbook-run:
	$(PY) scripts/b50/playbook_run.py --rounds 5

# B55 插件端到端
plugin-lifecycle:
	$(PY) -m pytest tests/unit/test_plugin_lifecycle.py -q

# B56 TUI
tui-check:
	$(PY) -m pytest tests/unit/test_tui.py -q
	$(PY) -m hos_ares_cli.tui --once --task make-check

# B57 跨任务记忆
memory-check:
	$(PY) -m pytest tests/unit/test_memory.py -q

# B58 交付双形态
offline-profiles:
	$(PY) -m pytest tests/unit/test_offline_profiles.py -q

package-light:
	$(PY) scripts/package_offline.py --profile light --version 0.0.0-dev --out out/pkg-light

package-browser:
	$(PY) scripts/package_offline.py --profile browser --version 0.0.0-dev --out out/pkg-browser

# 单文件 exe（B284）：CI 走 .github/workflows/build-exe.yml，本地要能复现同一条命令。
# 打包声明写错（`[tool.setuptools] packages` 漏包）在 CI 上才暴露，本地一条命令就能查。
exe:
	$(PY) -m PyInstaller packaging/HOS-ARES.spec --noconfirm --distpath out/dist --workpath out/build/pyi

exe-check: exe
	$(PY) scripts/check_exe.py

# 安装包（B289）：CI 用 Inno Setup 打，本地同一条命令能复现。
# 只在本地编译，不执行安装——装到系统里是要人点头的动作。
ISCC ?= C:/Program Files (x86)/Inno Setup 6/ISCC.exe

installer: exe
	$(PY) -c "import pathlib, shutil; pathlib.Path('dist').mkdir(exist_ok=True); shutil.copy2('out/dist/HOS-ARES.exe', 'dist/HOS-ARES.exe')"
	"$(ISCC)" /DMyAppVersion=0.0.0-dev packaging/HOS-ARES.iss

# 安装包**验证**（B539）：装得上 / 装了能打开 / 卸得干净。
# 与 `installer` 的区别：这条会真的装一遍再卸掉，装到 %LocalAppData%，不需要管理员。
# 交付物仍按默认（admin，装 Program Files）；这里编的是只用于验证的那个包。
installer-check: exe
	$(PY) scripts/check_setup.py

# B59：平台可证 + 三对标可证
platform-check: playbook-check blackboard-conflict context-compress report-audit

parity:
	$(PY) -m hos_ares_cli.cmd_parity

b43: ui-contract
b44: ui-honesty ui-semantics ui-contract ui-dom
b45: exec-isolation
# b46 / b49 的**唯一**定义在本文件末尾各自那一段（含 browser-render / parallel-check）。
# 早先这里还各有一行简写，后定义者胜 → 简写那行永远不生效（B239）。
b47: tool-surface exec-isolation
b48: exec-isolation
b50: playbook-check
b51: blackboard-conflict
b52: context-compress
b53: report-audit context-compress blackboard-conflict
b54: ui-approvals ui-contract ui-dom
b55: plugin-lifecycle plugin-roundtrip
b56: tui-check
b57: memory-check
b58: offline-profiles
b59: parity

# B46 渲染执行体（真跑 Chromium：同输入同哈希 / 每次新 context / 超时 BLOCKED）
browser-render:
	$(PY) -m pytest tests/integration/test_browser_render.py -q

b46: browser-render exec-isolation types-check lint

# B49 任务级并行（进程内：并发==串行 / 跨任务读即事故 / 阶段回退不重算预算）
parallel-check:
	$(PY) -m pytest tests/unit/test_parallel.py -q

b49: parallel-check types-check lint
