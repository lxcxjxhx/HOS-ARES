# G6 工具链预检记录

> 日期：2026-12-17。依据 `docs/rewrite/spike-plan.md`；只验证工具链可构建运行 hello world，不代表语言 spike 已执行。

## 环境

- Windows 主机：`go` / `rustc` / `cargo` 不在 PATH。
- WSL：Ubuntu 22.04.5 LTS（amd64），root 可安装发行版包。
- 安装命令（仅记录，不在构建流程自动执行）：

```bash
wsl -- bash -lc "DEBIAN_FRONTEND=noninteractive apt-get install -y golang-go rustc cargo"
```

## 实测版本

```text
go version go1.18.1 linux/amd64
rustc 1.75.0 (82e1608df 2023-12-21) (built from a source tarball)
cargo 1.75.0
```

工具链路径位于 WSL 的 `/usr/bin/go`、`/usr/bin/rustc`、`/usr/bin/cargo`。

## 构建运行验证

在 WSL 临时目录中分别构建一个只打印固定字符串的最小程序，均成功运行：

```text
go-hello-ok
rust-hello-ok
hello-go 1763278
hello-rs 13273680
```

## 结论与限制

- 两个候选语言已具备开展 G6 最小内核 spike 的工具链条件（Linux/WSL 基线）。
- 本机 Windows 原生仍无 Go/Rust；Windows 单文件交付与安装仍需另行验证或交叉编译，不能由本预检推断。
- Ubuntu 22.04 提供的 Go 1.18 / Rust 1.75 是**预检版本**，不是最终候选版本的默认依据；正式 spike 记录必须写清实际版本，并在选型前复核当前稳定工具链。
- 本次没有执行 `contracts/corpus/*.json` 的语言候选实现，不支持任何语言胜负结论。
