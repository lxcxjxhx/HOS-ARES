# HOS-ARES v0.5.0 (R00F05SP00)

> 发布日期：2026-12-16
> 版本号：`0.5.0` ↔ 内部发布标识 `R00F05SP00`
> 发布流程见 [`release-process.md`](release-process.md)；现场验证基线以 [`STATUS.md`](STATUS.md) 为准。

## 本版重点

### Agent 权限与审批落库

- 审批申请保留 `impact_json`，批准/拒绝不会再把它清空。
- 自批拒绝同步写入 `approvals` 为 `REJECTED`，并保留申请上下文与决策人。
- 审批门保持默认全拒、不可自批、挂起超时转 `EXPIRED`。

### 容器隔离

- `ExecResult.isolation` 默认不再声称 `container`；运行时缺失与宿主超时路径如实留空。
- 正常容器退出仍由执行体显式标注 `container`，Job Object 与容器档不混写。

### 证据与缓存边界

- 路由缓存有界 LRU，`SingleFlight` 共享异常并释放结果槽位。
- 哈希链、replay、审批与隔离边界的回归用例已补齐。

### 文件与交付

- 修复规划包中旧冻结包/活动包的路径冲突，重生成 MANIFEST。
- 清除已合并历史分支，运行产物统一进 `out/`，不提交构建与安装包产物。

## 验收

```bash
python scripts/verify.py
node plan-hos-ares/check-plan.cjs
python -m hos_ares_cli doctor
python -m hos_ares_cli parity
```

CI 工作流：`.github/workflows/verify.yml`。Windows 安装包由 tag 推送触发
`.github/workflows/build-exe.yml`，构建自检后附到 GitHub Release；B620 起工作流同时写入
`SHA256SUMS.txt`，Release 标题使用 `R00F00SP00` 映射后的发布标识。

## 已知边界

- 真模型需要外部 OpenAI 兼容端点与 key 才能在 live 路径验证。
- 外部导出（`--external`）会剥离地址字段；离线完整链校验以本地 capsule 集合为准。
- 容器隔离依赖宿主 docker 或 WSL 里的 podman；无运行时时按执行路径如实标 `job-object` 或拒绝。
