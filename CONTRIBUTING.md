# 贡献指南

## 环境

```bash
pip install -e ".[dev]"     # Python 3.11+；或 make install-dev 自动建 .venv
hos-ares doctor              # 25 项自检；缺条件的记 skip，不记 fail
```

没装进 PATH 时，把 `hos-ares` 换成 `python -m hos_ares_cli`，效果相同。

## 提交之前

**本地跑的和 CI 跑的是同一份定义** —— 清单在 `scripts/verify.py`，`.github/workflows/verify.yml`
调用的也是它。所以不要在别处再写一份命令列表。

**看长跑进度别用日志文件大小**：pytest 输出重定向到文件时是**块缓冲**，几十分钟不刷新是正常的，
进程其实在跑（B424 踩过：40 分钟只长 3 字节，被误判成挂死，还写进了账本）。
要么 `PYTHONUNBUFFERED=1`，要么加 `--junit-xml` 看产物；判断"跑完了"只看**退出码**，不看点了多少个。

**看闸门结果也别用管道**：`verify.py | tail -2 && git commit` 里那个 `&&` 判的是 `tail` 的退出码，
不是 `verify.py` 的——闸门红了照样提交、照样推（B441 实际发生过）。正确写法：

```bash
python scripts/verify.py > /tmp/v.log 2>&1; echo "exit=$?"; tail -3 /tmp/v.log
```

**`verify --with-tests` 期间日志会整段空白**：它的 gate 用 `subprocess.run(capture_output=True)`，
pytest 的输出要**整段跑完才落盘**。所以 `[tests-integration] 跑…` 之后可能四五十分钟没有一行新内容，
那不是挂死（B424 的老坑换了张脸）。判活看 CPU：`Get-Process python | Select CPU`。

**数进程之前先把 baseline 清零**：`Get-Process msedge` 的数里可能混着上一轮留下的孤儿，
它们不退，`Get-Process` 一直数得到。所以我曾连续四轮（B428→B506）拿同一个数得出不同结论，
最后一次「跑前 `Stop-Process` 清到 0」才问清：集成正常路径**不产生遗留**。
排查任何「资源泄漏」时，先清空再观察，否则测的是历史。

**定位失败用例要看 junit-xml，别看「第几个点」**：`pytest -q` 的点阵只能告诉你"有 F"，
按 `--collect-only` 的项数反推是哪个文件会算错——fixture 展开与参数化都会改变归组。
B454 就是这么把 `test_compare_transport` 当成 `test_bench_gates`，整轮分析建在错的文件上。
加 `--junit-xml=out/junit.xml` 再读 `testcase` 的 `classname`/`name`，一步到位。

**改「谁都会读」的文件，多加一步**：`pyproject.toml`、`packaging/`、常量表这类东西动过之后，
跑 `verify.py --quick-tests`（14 项 + 单测，约 2 分钟）。不带 `--quick-tests` 的闸门只看 lint、
账本与结构——B439 改了 `pyproject` 的包声明，三条打包用例红了，而当时闸门 12/12 全绿。
`--with-tests` 是加上集成段的全量（本机约 1 小时），留给 CI。

```bash
python scripts/verify.py                 # 快闸门：mypy + 各道 lint + 账本 + 计划结构（约 1 分钟）
python scripts/verify.py --with-tests    # 再加三段 pytest（全量，本机约 1 小时）
```

**用哪个解释器**：仓库根若有 `.venv`，用它跑（`.venv/Scripts/python scripts/verify.py`）。
全局 python 往往缺 `playwright` / `mypy`，得到的是"环境红"而不是代码红（实测：同一个提交
换解释器 = 6 failed / 16 skipped ↔ 全绿）。`verify.py` 与 `hos-ares doctor` 第一行都会打印
它在用哪个解释器；不是 `.venv` 时会明说。
分段跑：

| 命令 | 覆盖 |
|---|---|
| `make test` | pytest |
| `make lint` | `bindings-check` + 各道 lint |
| `make types-check` | mypy |
| `make doctor` | 环境自检 |
| `make verify-all` | 全量 |

## 提交规范

Conventional Commits，scope 用模块名，描述写中文 —— 与现有历史保持一致：

```
feat(agent): 接真模型的三个环境变量，哪里都查不到
test(installer): "装完点开就是界面"只有一次运行证明，没有用例守着
feat(delivery): 交付材料的第一步就跑不通（Windows 上没有 make）
```

**描述写的是「发现的问题」，不是「改了什么」。** 这个仓的 log 当事故记录用：
读的人应该一眼看出原来哪里有个坑，而不是读一遍 diff 才知道。

## PR 检查项

- [ ] `python scripts/verify.py` 全绿（或说明哪一项为何跳过）
- [ ] 新增行为带对应用例；用例放在 `tests/` 下按分段组织，能被 `--only <chunk>` 选中
- [ ] 改了 `scripts/verify.py` 的检查项时，同步更新 `.github/workflows/verify.yml` 的注释
- [ ] 不提交 `out/`、`.hos-ares/` 下的运行产物
- [ ] 改动了判定逻辑时，在 PR 描述里说明「哪些输入的行为变了」——这是纯函数内核，行为变化要可枚举
- [ ] **PR 的 base 是 `main`，不是另一条特性分支**

## 不要堆叠 PR（B547）

曾经这么干过：`#239 ← #238`、`#240 ← #239`… 一条链七八个 PR 互相套着。

**合 #238 进 `main` 的那一刻，GitHub 把下游 PR 全标成了 `merged`**——
但那些提交只进了 `#238` 的**分支**，没进 `main`。于是出现最坏的一种状态：

```
PR 状态：merged          ← 看起来做完了
main 上：只有 #238 一条   ← 实际内容全悬空
```

这次有 9 条提交（B537–B545）这样丢了，靠事后 `git log origin/main | grep` 才发现。

**规矩**：每条 PR 对 `main` 开；内容有依赖就等前一条合完再 rebase。
多花一次 rebase，换「merged 就是 merged」。

对应地，**合 PR 前先查它到底进了哪**：

```bash
gh pr view <N> --json baseRefName -q .baseRefName   # 必须是 main
git log origin/main --oneline | grep <关键字>        # 合完确认真的在
```

## squash 合并会让基于旧分支的新 PR 变成「冲突」（B561）

`squash` 把整条链压成一个**新提交**。于是：

```
main:                 25150c1  ← squash 出来的新对象
你没推的那条分支:      b2c064e  ← 建立在旧的 70ea276 基础上
```

两者**内容相同、历史不同**，GitHub 判 `DIRTY / CONFLICTING`，连 CI 都不跑。

**症状**：`gh pr checks` 返回 `no checks reported`，`mergeStateStatus` 是 `DIRTY`。

**修法**（不要 rebase，那会重演整条链的冲突）：

```bash
git checkout -B <clean> origin/main
git cherry-pick <按顺序的 6 个提交>
git push --force origin <clean>:<原分支名>    # 用干净历史覆盖原分支
```

cherry-pick 的冲突通常只落在 `batches.jsonl`（append-only，两边都在末尾加行），
解法是「两份都要，按批次号排」。

**预防**：合并用 `--squash` 之后，**任何基于旧分支的后续工作都要重建**，
不要指望 `--force-with-lease` 能推上去还能自动解冲突。

## 安全

这是安全工具。漏洞报告走 [SECURITY.md](SECURITY.md)，**不要开公开 issue**。
