# 🛡️ agent-slop-guard (`asg`)

**Zero-Dependency Go Single Binary · Deterministic Anti-Slop Guardrails, Context Bloat Auditor, Roast Scorecard, Stdio MCP Server & Embedded `SKILL.md` Pack for AI Coding Agents**

[![CI & Self-Dogfooding Guardrails](https://github.com/dongbai1395491616/agent-slop-guard/actions/workflows/ci.yml/badge.svg)](https://github.com/dongbai1395491616/agent-slop-guard/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENSE)
[![Go 1.23+](https://img.shields.io/badge/Go-1.23%2B-00ADD8.svg)](./go.mod)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-Zero%20(Stdlib%20Only)-brightgreen.svg)](./go.mod)
[![MCP Ready](https://img.shields.io/badge/MCP-Stdio%20Server-8A2BE2.svg)](#mcp-server-integration)
[![Self Score](https://img.shields.io/badge/Self%20Elegance-100%2F100%20(S%2B)-brightgreen.svg)](#rules-catalog-asg001--asg010)

[简体中文](./README.md) | **English**

> *"All Code Is Slop (Except Mine)."*
> Pleading with coding agents in a 3,000-line `AGENTS.md` just creates **context slop** before the model even reads your code. Real engineering taste belongs in **deterministic guardrails**.

`agent-slop-guard` (`asg`) is an all-in-one, **zero-dependency Go static binary** quality gate built for **Claude Code, OpenAI Codex, Cursor, Windsurf, and GitHub Actions**. It pairs **native Go `go/ast` analysis**, a **pure-Go Python structural AST engine** (no Python runtime required), concurrent polyglot slop heuristics, `git diff` incremental gating, `AGENTS.md` / `CLAUDE.md` prompt-hygiene auditing, a fast **stdio MCP Server**, and `//go:embed` progressive-disclosure **`SKILL.md` skills**.

> Note: The original Python prototype remains preserved at git tag [`v0.1.0`](https://github.com/dongbai1395491616/agent-slop-guard/tree/v0.1.0). Starting with `v1.0.0`, `agent-slop-guard` is written purely in Go.

<p align="center">
  <img src="./docs/assets/roast-before-after.svg" alt="agent-slop-guard Before vs After Roast Mode Comparison" width="100%" />
</p>

---

## ✨ Architecture & What's Inside

<p align="center">
  <img src="./docs/assets/architecture.svg" alt="agent-slop-guard Zero-Dependency Go Architecture" width="100%" />
</p>

1. **Dual Compiler-Grade AST + Concurrent Polyglot Slop Detection (`ASG001`–`ASG010`)**: Native Go `go/ast` + pure-Go Python AST + TypeScript / JavaScript / Rust / Java / C / C++ scanning. Catches swallowed exceptions & empty `if err != nil {}`, unfinished stubs, leaked LLM chat narration, cross-file AST structural function clones, `>800`-line god files, unscoped `any` / `# type: ignore` / `//nolint`, debug leaks, and unsafe `eval` / `shell=True` / `exec.Command("sh", "-c", ...)`.
2. **Agent Context Hygiene Auditor (`ASG009`)**: Flags bloated `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.cursorrules`, `.windsurfrules`, and `.cursor/rules/*.mdc` files (`>16 KiB` / `>400` lines), verbatim duplicate mandates, and ALL-CAPS prompt begging.
3. **Dual Personas — Pro CI / SARIF 2.1.0 & `--roast` Mode**: CJK-aligned Unicode terminal scorecards, JSON, Markdown Job Summaries, and SARIF 2.1.0 for serious CI, plus `--roast` (`asg roast .`) for shareable *"All Code Is Slop — Except Mine?"* scorecards.
4. **Zero-Dep MCP Server + Embedded `SKILL.md` Installer + Composite GitHub Action**: Instant cold start for agent self-auditing before handing diffs back to humans.

---

## 🎬 Live Terminal Recording

<p align="center">
  <img src="./docs/assets/demo-terminal.gif" alt="agent-slop-guard Live Terminal Demo" width="100%" />
</p>

## 🚀 Quick Start

```bash
# Install via Go
go install github.com/dongbai1395491616/agent-slop-guard/cmd/asg@latest

# Or download prebuilt static binaries from GitHub Releases (Linux / macOS / Windows)

# Standard repository scan
asg scan .

# 🔥 Witty Roast Mode scorecard (--lang en or --lang zh)
asg roast . --lang en

# Gate only lines touched by the current git diff
asg scan --diff --fail-on medium

# Audit AGENTS.md / CLAUDE.md / .cursorrules prompt hygiene
asg scan --context-only

# Install embedded progressive-disclosure SKILL.md pack
asg init-skills --target claude   # or: codex | cursor
```

### MCP Server & Closed-Loop PR Gate

<p align="center">
  <img src="./docs/assets/mcp-ci-loop.svg" alt="MCP Self-Check and GitHub Actions PR Gate Loop" width="100%" />
</p>

```bash
claude mcp add agent-slop-guard -- asg mcp
```

### GitHub Action PR Gate

```yaml
- uses: dongbai1395491616/agent-slop-guard@v1.0.0
  with:
    diff-only: "true"
    base-ref: "origin/${{ github.base_ref }}"
    roast: "true"
    lang: "en"
    fail-on: "high"
```

---

## 📏 Rules Catalog (`ASG001` – `ASG010`)

| ID | Severity | Slug | What It Catches |
| :--- | :--- | :--- | :--- |
| `ASG001` | `HIGH` | `swallowed-exception` | Empty `except`/`catch`/`if err != nil {}`, silent `recover()`, or broad handlers returning constants |
| `ASG002` | `HIGH` | `placeholder-stub` | Unimplemented `pass`/`NotImplementedError`/`panic("TODO")` stubs or `// ... rest of code` comments |
| `ASG003` | `MEDIUM` | `conversational-slop-comment` | Leaked LLM chat narration (`# Here we import...`, `// As an AI...`) |
| `ASG004` | `MEDIUM` | `god-file-sprawl` | Monolithic files exceeding line budget (default `800` lines) |
| `ASG005` | `MEDIUM` | `monster-function-nesting` | Oversized functions (`>100` lines) or deep control-flow pyramids (`>5` levels) |
| `ASG006` | `MEDIUM` | `type-escape-hatch` | Bare `# type: ignore`, bare `//nolint`, `: any`, `as any`, `@ts-ignore` |
| `ASG007` | `LOW` | `debug-artifact-leak` | Leftover `breakpoint()`, `debugger;`, or `DEBUG` prints |
| `ASG008` | `MEDIUM` | `duplicate-helper-clone` | Structurally identical Go & Python AST function clones reinvented across files |
| `ASG009` | `HIGH` | `context-doc-bloat` | Oversized `AGENTS.md`/`CLAUDE.md`, duplicate mandates, or ALL-CAPS prompt begging |
| `ASG010` | `HIGH` | `unsafe-dynamic-exec` | Dynamic `eval()`/`exec()`, `subprocess(..., shell=True)`, or dynamic `exec.Command("sh", "-c", ...)` |

---

## 📋 Changelog & Contributing

- Release history and fixes: [CHANGELOG.md](./CHANGELOG.md)
- Contribution checklist: [CONTRIBUTING.md](./CONTRIBUTING.md)

## 📄 License

Released under the **[MIT License](./LICENSE)**.
