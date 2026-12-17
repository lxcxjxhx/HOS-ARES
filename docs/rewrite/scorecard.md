# G6 Go/Rust Spike 原始测量

> 日期：2026-12-17。环境：WSL Ubuntu 22.04.5 LTS amd64；Go 1.18.1、Rust 1.75.0（发行版预检版本）。
> 这些是 spike 原始数据，不是最终评分，也不构成语言选型结论。

## 测量命令

```bash
# 在 WSL 执行；out/measure_spikes.sh 仅本地忽略目录中的临时脚本
go build -o out/spike-go-bin .                  # GOCACHE 清空
cargo build --release --quiet                   # CARGO_TARGET_DIR 清空，crate 源缓存保留
/usr/bin/time -f '%e %M' <binary> --corpus contracts/corpus
```

## 原始结果

| 项 | Go 1.18.1 | Rust 1.75.0 |
|---|---:|---:|
| 构建耗时（5 次运行前的一次） | 49.43 s | 30.16 s |
| 构建峰值 RSS | 400,880 KB | 415,160 KB |
| Linux 可执行文件 | 7,082,016 B | 15,586,464 B（未 strip） |
| 运行耗时中位数（5 次） | 0.06 s | 0.08 s |
| 运行峰值 RSS 中位数（5 次） | 5,688 KB | 4,436 KB |
| 源码行数（含注释/空行） | 426 | 327 |
| Windows amd64 交叉构建 | 成功，2,972,672 B | `x86_64-pc-windows-gnu` 目标不可用，未验证 |
| 语料严格检查 | PASS | PASS |

说明：构建缓存状态并不完全对称（Go 清了 GOCACHE，Cargo 保留已缓存的 crate 源但清空 target），因此构建耗时不可直接当作最终发布基准。两份实现都只覆盖当前最小语料，未包含完整报告渲染、HTTP/容器适配和完整产品模块。

## 评分表状态

`docs/rewrite/spike-plan.md` 的五维评分表**尚未填写最终分值**；语言选择仍保持 `docs/adr/0002-rewrite-language-choice.md` 的 Proposed 状态。缺少的最终证据：

- Markdown/SARIF 的完整报告渲染（manifest 哈希已按 `report-manifest-input-v1.json` 与 Python 参考对齐）；
- Windows 原生构建/运行与安装交付验证（Go 仅做交叉编译，Rust 目标未装）；
- 正式稳定工具链版本下的对称构建基准；
- HTTP、容器执行器、并发与错误恢复的候选用例。

在这些项完成前，不将原始速度或二进制大小当作语言胜负依据。
