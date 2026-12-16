# HOS-ARES v0.5.1 (R00F05SP01)

> 发布日期：2026-12-16
> 版本号：`0.5.1` ↔ 内部发布标识 `R00F05SP01`
> 上一版本：[v0.5.0](release-v0.5.0.md)；发布规范见 [`release-process.md`](release-process.md)。

## 本版重点

### 发布治理与可复现交付

- `scripts/lint/release_check.py` 把版本号、`R00F05SP01` 标识、发布说明、CHANGELOG 与 tag 对齐纳入 `verify` 门禁。
- Windows 构建工作流在 tag 上校验收发版本，导出 `version` / `release_id` / `notes_path`，生成 `SHA256SUMS.txt`，并以 `HOS-ARES R00F05SP01 (v0.5.1)` 发布附件。
- GitHub Release 固定包含 `HOS-ARES-Setup-0.5.1.exe`、`HOS-ARES.exe` 与 `SHA256SUMS.txt`。

### 全功能模块实际验收与视频证据

- 新增 `scripts/demo/full_features.py`，真实调用并断言：
  - 权限与审批：默认全拒、自批被拒并落库 `REJECTED`、审批人批准落库 `APPROVED`、impact 保留；
  - 证据链：加载真实 run capsules，校验哈希链并验证篡改后的 `self_sha256` 不匹配；
  - 交付物：报告 Markdown / JSON / SARIF / manifest；
  - 容器隔离：WSL podman 真实容器命令与 `tier=container` 标注；
  - 路由缓存：`SingleFlight` 结果与槽位释放。
- 终端录屏新增第六幕 `features`；控制台重录 11 页，终端六幕共 113 行 / 84 帧，总片 `67.77s`、1280×720、H.264。
- 录制脚本在缺少 `ffprobe` 时可由 `ffmpeg -i` 解析时长，并支持 `imageio-ffmpeg` 二进制。

### 旧版收口与重写门

- 新增 `plan-hos-ares/H34-技术栈收口与重写门禁.md`，定义 G0–G6 旧版收口门。
- ADR-0001（Accepted）：先完成 Python 老版本收口，再启动 Rust/Go 重写。
- ADR-0002（Proposed）：Rust/Go 语言选择与 strangler 迁移策略，G6 前不做实现。

## 修复

- `full_features.py` 与录制脚本在严格 mypy 下完成类型对齐。
- 录制清单与文档数字统一为实测值；缺少 `ffprobe` 的环境不再被误判为不能录屏。
- 状态总账更新为当前成片 `67.77s / 984,985 B`。

## 验收

```bash
python scripts/verify.py
node plan-hos-ares/check-plan.cjs
python scripts/lint/release_check.py --tag v0.5.1
python -m hos_ares_cli doctor
python -m hos_ares_cli parity
```

工作流：`.github/workflows/verify.yml`（gates / unit / integration / rest）与
`.github/workflows/build-exe.yml`（Windows 单文件、安装、启动、卸载自检）。

## 已知边界

- 真模型 live 路径需要外部 OpenAI 兼容端点与 key；本版继续以规则模式与本地假端点覆盖协议。
- `features` 录屏幕依赖可用的容器档执行体（当前本机为 WSL podman），无容器环境会如实报告失败。
- 外部导出（`--external`）会剥离地址字段；离线完整链校验以本地 capsule 集合为准。
- v0.5.1 是 Python 老版本的收口补丁发布；Rust/Go 重写仍按 ADR-0002 在 G6 后评估。
