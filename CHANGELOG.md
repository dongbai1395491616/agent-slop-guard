# Changelog

All notable changes to `agent-slop-guard` (`asg`) will be documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Fixed
- **MCP JSON-RPC 2.0 Notifications**: Treat any incoming request without an `id` field (including `initialized`) as a notification and suppress responses, improving compatibility with strict stdio MCP clients.

### Added
- Optional `lang` (`en` / `zh`) argument on the `scan_codebase` MCP tool.
- Unit test suites for `internal/mcp`, `internal/reporter` (Markdown, Rich, JSON, SARIF 2.1.0), and `internal/skills` (`claude` / `codex` / `cursor` embedded skill installation).
- Real PTY terminal recording (`docs/assets/demo-terminal.gif`) in READMEs, plus `CHANGELOG.md`, `CONTRIBUTING.md`, and GitHub Issue/PR templates.

## [1.0.0] - 2026-12-18

### Changed
- Rewrote `agent-slop-guard` in zero-dependency Go 1.23+ (`CGO_ENABLED=0` static binaries for Linux, macOS, and Windows).
- Added native Go `go/ast` + pure-Go Python structural AST analysis, concurrent polyglot scanning (`ASG001`–`ASG010`), `git diff` gating, context hygiene auditing, stdio MCP server, and `//go:embed` progressive-disclosure `SKILL.md` skills.

## [0.1.0] - 2026-12-17

### Added
- Initial Python prototype of `agent-slop-guard` (preserved at git tag `v0.1.0`).
