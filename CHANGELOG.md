# Changelog

All notable changes to HOS-ARES are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Internal release identifiers use `R<release:02>F<feature:02>SP<servicepack:02>`
(for example `0.5.0` → `R00F05SP00`).

## [Unreleased]

### Changed

- G6 language decision: ADR-0002 accepted Go (score 92 vs Rust 86); Rust spike remains historical only, and migration follows the strangler plan without a new product implementation yet.

### Added

- Python/Go SQLite approvals compatibility check (`scripts/check_go_sqlite_compat.py`): both directions create/read/update rows and compare the same schema; wired into the Go CI job, closing phase 1 of the Go strangler plan (B644).
- Go `selfcheck` contract harness (B642): runs doctor, approval flow/normalized SQLite rows, capsule chain/tamper detection and isolation-honesty corpus checks in one command; closes phase 0 of the Go strangler plan.
- Go Windows Job Object execution tier: real `CreateJobObjectW`/`SetInformationJobObject`/`AssignProcessToJobObject` with kill-on-close and suspended-start resume, Windows exe verified normal/nonzero/timeout paths; non-Windows fails closed (B643).
- Go execution CLI (`hos-ares exec --tier local|container|job-object`): local processes report no isolation, container reports `container` only when a real runtime returns an exit code, unavailable runtime/Job Object fails closed (B641).
- Go capsule evidence CLI (`hos-ares capsule seal|verify|verify-chain`): canonical JSON, self SHA-256, two-node chain and tamper detection matching the compatibility corpus, verified on Windows exe (B640).
- Go approval CLI (`hos-ares approval request|decide|list`) backed by SQLite (`approvals` schema), with default-deny, self-approval rejection persisted as `REJECTED/self_approval`, TTL expiry, reviewer approval and Windows exe verification (B639).
- Go phase 0 product module (`go/`) with runnable `doctor --json` command matching `cli-doctor-v1.schema.json`; Windows amd64 exe build and CI Go job added in B638.
- G6 report manifest contract fixture and Go/Rust manifest hash verification; both candidates match the Python reference sections/files/report_sha256/manifest_sha256.
- G6 raw Go/Rust spike measurements in `docs/rewrite/scorecard.md` (build/run/RSS, binary sizes, Windows cross-compile status).
- G6 initial Go/Rust spike implementations under `spikes/`, capsule payload and report-input fixtures, and `scripts/check_spike_results.py`; both candidates pass approval, capsule-chain, isolation-honesty, findings report JSON schema and SQLite approval persistence checks.
- `contracts/` frozen schemas for capsule v1.1, report findings v1, report and platform manifest v1, approval record v1, replay v1, and the `doctor`, `parity`, `coverage` JSON outputs; a generator for the capsule schema and a contract-freeze test suite.
- Shared `build_platform_manifest` helper for the platform report manifest; contract docs for non-JSON CLI outputs.
- G6 compatibility corpus under `contracts/corpus/` for approval flow, capsule hash chain, report views, and executor isolation honesty, driven by `tests/unit/test_compat_corpus.py`.
- G6 Go/Rust spike plan at `docs/rewrite/spike-plan.md`: corpus mapping, hard gates, scoring weights, toolchain preconditions, and toolchain preflight record (`toolchain-preflight.md`: WSL Go 1.18.1 / Rust 1.75.0 hello-world verification).
- `make install-dev` bootstraps `.venv` and installs `.[dev]` through the venv interpreter.

## [0.5.1] - 2026-12-16

### Added

- Release consistency gate: SemVer ↔ `R00F05SP01` identity, release notes, CHANGELOG and tag are checked in CI.
- Legacy stabilization and rewrite gate plan `H34`, plus ADR-0001 (stabilize Python before rewrite) and proposed ADR-0002 (Rust/Go language and migration choice).
- Full-feature module acceptance script (`scripts/demo/full_features.py`) and a sixth terminal-tour scene covering permissions/approval persistence, evidence chain, deliverables, container isolation, and route cache.
- Media helper for recording scripts: fallback to `imageio-ffmpeg` and ffmpeg-based duration parsing when `ffprobe` is unavailable.

### Changed

- Version aligned to `0.5.1` (`R00F05SP01`) across CLI, MCP client, installer defaults and release documentation.
- Release workflow now validates the tag, exports release metadata and publishes `SHA256SUMS.txt` with the Windows artifacts.

### Fixed

- Recording no longer requires `ffprobe` when a full ffmpeg binary is available.
- Delivery status and tour documentation now report measured video lengths and byte counts from the latest run.

## [0.5.0] - 2026-12-16

### Added

- Approval persistence: request impact survives decisions; self-approval rejection is persisted as `REJECTED`.
- Bounded route cache with LRU eviction and single-flight exception sharing.
- Release governance: version consistency gate, release notes convention, changelog and release metadata.

### Fixed

- Container isolation labels: `ExecResult` no longer defaults to `container`; runtime-missing and host-timeout paths leave isolation unknown.
- External release workflow: version, installer metadata and MCP client identity aligned to `0.5.0`.

### Changed

- Plan package paths and file-management rules cleaned up; merged branches pruned under mechanical safety criteria.

### Security

- Approval gate now preserves requested scope/impact in the audit database and records denied self-approval consistently.

[Unreleased]: https://github.com/lxcxjxhx/HOS-ARES/compare/v0.5.1...HEAD
[0.5.1]: https://github.com/lxcxjxhx/HOS-ARES/releases/tag/v0.5.1
[0.5.0]: https://github.com/lxcxjxhx/HOS-ARES/releases/tag/v0.5.0
