# 🛡️ agent-slop-guard (`asg`)

**Deterministic Anti-Slop Guardrails, Context Bloat Auditor, Roast Scorecard, Stdio MCP Server & `SKILL.md` Pack for AI Coding Agents**

[![CI & Self-Dogfooding Guardrails](https://github.com/dongbai1395491616/agent-slop-guard/actions/workflows/ci.yml/badge.svg)](https://github.com/dongbai1395491616/agent-slop-guard/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENSE)
[![Python 3.10+](https://img.shields.io/badge/Python-3.10%20--%203.13-blue.svg)](./pyproject.toml)
[![MCP Ready](https://img.shields.io/badge/MCP-Stdio%20Server-8A2BE2.svg)](#mcp-server-integration)
[![Self Score](https://img.shields.io/badge/Self%20Elegance-100%2F100%20(S%2B)-brightgreen.svg)](#rules-catalog-asg001--asg010)

[简体中文](./README.md) | **English**

> *"All Code Is Slop (Except Mine)."*
> Pleading with coding agents in a 3,000-line `AGENTS.md` just creates **context slop** before the model even reads your code. Real engineering taste belongs in **deterministic guardrails**.

`agent-slop-guard` (`asg`) is an all-in-one quality gate built for **Claude Code, OpenAI Codex, Cursor, Windsurf, and GitHub Actions**. It combines compiler-grade AST analysis, polyglot AI-smell heuristics, `git diff` incremental gating, `AGENTS.md` / `CLAUDE.md` prompt-bloat auditing, a native **stdio MCP Server**, and progressive-disclosure **`SKILL.md` skills**.

---

## ✨ What's Inside

1. **Compiler-Grade AST + Polyglot Slop Detection (`ASG001`–`ASG010`)**: Catches swallowed exceptions, unfinished `// ... rest of implementation` stubs, leaked LLM chat narration, structural AST duplicate helper clones, `>800`-line god files, unscoped `any` / `# type: ignore`, debug leaks, and unsafe `eval` / `shell=True`.
2. **Agent Context Hygiene Auditor (`ASG009`)**: Flags bloated `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, and `.cursorrules` files (`>16 KiB` / `>400` lines), verbatim duplicate mandates, and ALL-CAPS prompt begging.
3. **Dual Personas — Pro CI / SARIF 2.1.0 & `--roast` Mode**: Crisp `Rich` tables, JSON, Markdown Job Summaries, and SARIF 2.1.0 for serious CI, plus `--roast` (`asg roast .`) for shareable *"All Code Is Slop — Except Mine?"* scorecards.
4. **MCP Server + Progressive `SKILL.md` Installer + Composite GitHub Action**: Let agents self-audit diffs via MCP before handing code back to humans.

---

## 🚀 Quick Start

```bash
pip install git+https://github.com/dongbai1395491616/agent-slop-guard.git

# Standard repository scan
asg scan .

# 🔥 Witty Roast Mode scorecard (--lang en or --lang zh)
asg roast . --lang en

# Gate only lines touched by the current git diff
asg scan --diff --fail-on medium

# Audit AGENTS.md / CLAUDE.md / .cursorrules prompt hygiene
asg scan --context-only

# Install progressive-disclosure SKILL.md pack
asg init-skills --target claude   # or: codex | cursor
```

### MCP Server Integration

```bash
claude mcp add agent-slop-guard -- asg mcp
```

### GitHub Action PR Gate

```yaml
- uses: dongbai1395491616/agent-slop-guard@v0.1.0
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
| `ASG001` | `HIGH` | `swallowed-exception` | Empty `except`/`catch` or broad exception handlers returning constants silently |
| `ASG002` | `HIGH` | `placeholder-stub` | Unimplemented `pass`/`NotImplementedError` stubs or `// ... rest of code` comments |
| `ASG003` | `MEDIUM` | `conversational-slop-comment` | Leaked LLM chat narration (`# Here we import...`, `// As an AI...`) |
| `ASG004` | `MEDIUM` | `god-file-sprawl` | Monolithic files exceeding line budget (default `800` lines) |
| `ASG005` | `MEDIUM` | `monster-function-nesting` | Oversized functions (`>100` lines) or deep control-flow pyramids (`>5` levels) |
| `ASG006` | `MEDIUM` | `type-escape-hatch` | Bare `# type: ignore`, `: any`, `as any`, `@ts-ignore` |
| `ASG007` | `LOW` | `debug-artifact-leak` | Leftover `breakpoint()`, `debugger;`, or `DEBUG` prints |
| `ASG008` | `MEDIUM` | `duplicate-helper-clone` | Structurally identical AST function clones reinvented across files |
| `ASG009` | `HIGH` | `context-doc-bloat` | Oversized `AGENTS.md`/`CLAUDE.md`, duplicate mandates, or ALL-CAPS prompt begging |
| `ASG010` | `HIGH` | `unsafe-dynamic-exec` | Dynamic `eval()`/`exec()` or `subprocess(..., shell=True)` |

---

## 📄 License

Released under the **[MIT License](./LICENSE)**.
