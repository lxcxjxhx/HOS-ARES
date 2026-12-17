# G6 兼容性语料

本目录是旧版 Python 实现的兼容性向量。Rust/Go 重写在 G6 阶段使用同一批输入、步骤与期望输出，结果不一致即不得切换默认入口。

| 文件 | 覆盖 | 当前 Python 验收入口 |
|---|---|---|
| `approval-flow-v1.json` | 默认拒绝、待批、自批拒绝、人工批准与落库行 | `tests/unit/test_compat_corpus.py` |
| `capsule-chain-v1.json` | 2 节点哈希链、创世前缀、自哈希与篡改检测 | `tests/unit/test_compat_corpus.py` |
| `report-v1.json` | findings schema、finding/rule/outcome、报告 manifest 形状 | `tests/unit/test_compat_corpus.py` |
| `exec-isolation-v1.json` | 容器成功的显式标记、缺失运行时与 Job Object 的诚实性 | `tests/unit/test_compat_corpus.py` |

## 使用方式

1. 读取向量文件，按 `schema` / `case` 分派到候选实现。
2. 输入字段按步骤执行；期望异常类型、状态和规范化的数据库行必须一致。
3. 哈希类字段必须逐字节一致；不得为了让候选实现通过而修改已发布语料。
4. 新增语料先加 Python 参考测试，再更新本表，并同步 H34。

`fixtures/capsule-{a,b}.payload.json` 是两个 capsule 的哈希输入基线：候选实现读取该 JSON，设置 `chain.prev_sha256` 后按“键排序、紧凑分隔、UTF-8”序列化并做 SHA-256；它们不是期望值，期望值在 `capsule-chain-v1.json`。`fixtures/report-input-v1.json` 是 findings 报告 schema 的最小输入基线；`fixtures/report-manifest-input-v1.json` 是 findings/SARIF/markdown 的 manifest 哈希输入基线，期望值在 `report-v1.json` 的 `manifest_expected`。

语料是**行为兼容**基线，不绑定内部函数名、日志文案或实现语言。
