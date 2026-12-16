# Changelog

All notable changes to HOS-ARES are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Internal release identifiers use `R<release:02>F<feature:02>SP<servicepack:02>`
(for example `0.5.0` → `R00F05SP00`).

## [Unreleased]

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

[Unreleased]: https://github.com/lxcxjxhx/HOS-ARES/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/lxcxjxhx/HOS-ARES/releases/tag/v0.5.0
