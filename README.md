# 🛡️ agent-slop-guard (`asg`)

**零依赖 Go 单文件二进制 · AI Agent 编程防“屎山”确定性护栏 · 上下文膨胀审计器 · 毒舌体检卡 · 原生 MCP Server & 内嵌 `SKILL.md` 套件**

[![CI & Self-Dogfooding Guardrails](https://github.com/dongbai1395491616/agent-slop-guard/actions/workflows/ci.yml/badge.svg)](https://github.com/dongbai1395491616/agent-slop-guard/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENSE)
[![Go 1.23+](https://img.shields.io/badge/Go-1.23%2B-00ADD8.svg)](./go.mod)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-Zero%20(Stdlib%20Only)-brightgreen.svg)](./go.mod)
[![MCP Ready](https://img.shields.io/badge/MCP-Stdio%20Server-8A2BE2.svg)](#3-接入-claude-code--cursor--codex-作为-mcp-server)
[![Self Score](https://img.shields.io/badge/Self%20Elegance-100%2F100%20(S%2B)-brightgreen.svg)](#设计哲学为什么靠长篇-prompt-治不了-ai-屎山)

**简体中文** | [English](./README_EN.md)

> *“All Code Is Slop (Except Mine).”*
> 靠在 `AGENTS.md` 里写三千行感叹号“祈祷” AI 别写烂代码，最后只会先造出一座污染注意力窗口的 **上下文屎山**。真正的工程品味必须下沉为 **确定性的代码护栏（Deterministic Guardrails）**。

`agent-slop-guard`（短命令 `asg`）专为 **Claude Code、OpenAI Codex、Cursor、Windsurf** 等 AI 编程工作流打造：基于 **纯 Go 标准库零依赖**重写，编译为 ~4 MB 静态单文件二进制，内置 **Go 原生 `go/ast` + 纯 Go Python 结构 AST 解析器 + 多语言并发扫描引擎**、`git diff` 增量拦截、`AGENTS.md`/`CLAUDE.md` 上下文瘦身审计、原生 **MCP Server** 以及通过 `//go:embed` 内嵌的 **`SKILL.md` 技能包**，在 AI 生成的意大利面条代码合入主干前把它毫秒级精准拦下。

> 注：早期 Python 原型版本已永久保留在 [`v0.1.0`](https://github.com/dongbai1395491616/agent-slop-guard/tree/v0.1.0) 标签中；`v1.0.0+` 全面升级为 Go 单文件静态二进制实现。

<p align="center">
  <img src="./docs/assets/roast-before-after.svg" alt="agent-slop-guard Before vs After Roast Mode Comparison" width="100%" />
</p>

---

## ✨ 四合一核心能力

<p align="center">
  <img src="./docs/assets/architecture.svg" alt="agent-slop-guard Zero-Dependency Go Architecture" width="100%" />
</p>

1. **双编译器级 AST + 多语言 Goroutine 并发猎杀（`ASG001`–`ASG010`）**
   - 专抓 **AI 最爱生成的高危工程坏味道**：静默吞异常（空 `except` / `catch` / `if err != nil {}` / 静默 `recover()`）、偷懒半成品占位符（`pass` / `NotImplementedError` / `panic("TODO")` / `// ... rest of implementation`）、复制粘贴对话旁白（`# Here we import...`）、AST 结构级重复造轮子克隆函数、>800 行上帝文件、裸 `any` / `# type: ignore` / `//nolint`、遗留调试断点以及高危 `eval` / `shell=True` / `exec.Command("sh", "-c", ...)`。
   - **Go 原生 `go/ast` 深度分析** + **纯 Go 实现的 Python AST 分析（无需本机安装 Python）** + **TypeScript / JavaScript / Rust / Java / C / C++** 多语言扫描。
2. **Agent 上下文膨胀审计（Context Hygiene，`ASG009`）**
   - 扫描仓库内的 `AGENTS.md`、`CLAUDE.md`、`GEMINI.md`、`.cursorrules`、`.windsurfrules`、`copilot-instructions.md` 与 `.cursor/rules/*.mdc`，量化估算每轮对话白白烧掉的常驻 Token，自动揪出超标大文档（>16 KiB）、重复粘贴规则段与全大写感叹号“祈祷式 Prompt”。
3. **双模式输出：严肃 CI 门禁 & `--roast` 毒舌屎山体检卡**
   - 默认输出 CJK 宽度对齐的 Unicode 终端诊断卡片，支持 `--format json | markdown | sarif`（可直连 GitHub Code Scanning）；
   - 开启 `--roast`（或直接运行 `asg roast .`）一键生成 **《All Code Is Slop — Except Mine?》毒舌架构师屎山体检卡**，测测你的仓库是 `S+（唯独阁下这仓确实优雅）` 还是 `F（史诗级赛博屎山遗址）`。
4. **原生 MCP Server + 内嵌渐进式 `SKILL.md` + GitHub Action 开箱即用**
   - `asg mcp`：零外部依赖的标准 JSON-RPC 2.0 `stdio` MCP 服务，毫秒级冷启动，让 Agent 写完代码自己先调工具消掉坏味道再交卷；
   - `asg init-skills`：直接从二进制内置资源释放 4 个高信噪比技能到 `.claude/skills`、`.agents/skills` 或 `.cursor/skills`；
   - `uses: dongbai1395491616/agent-slop-guard@v1.0.0`：一行接入 GitHub Actions PR 门禁并自动输出精美 Job Summary 评分卡。

---

## 🎬 真实终端录屏（Real CLI Demo）

<p align="center">
  <img src="./docs/assets/demo-terminal.gif" alt="agent-slop-guard 真实终端录屏" width="100%" />
</p>

## 🚀 快速上手

### 1. 安装（单文件零依赖）

**方式 A：直接从 [GitHub Releases](https://github.com/dongbai1395491616/agent-slop-guard/releases) 下载对应平台静态二进制**（支持 Linux / macOS / Windows，`amd64` & `arm64`）。

**方式 B：通过 Go 一行安装：**

```bash
go install github.com/dongbai1395491616/agent-slop-guard/cmd/asg@latest
```

**方式 C：从源码编译安装：**

```bash
git clone https://github.com/dongbai1395491616/agent-slop-guard.git
cd agent-slop-guard
make install   # 构建静态二进制并安装 asg 到 ~/.local/bin
```

### 2. 扫描代码库或 AI 刚改动的 `git diff`

```bash
# 全仓专业体检
asg scan .

# 🔥 召唤毒舌架构师，出“屎山体检卡”（支持 --lang zh / en）
asg roast .

# 只扫描当前 Agent 会话刚改动的 git diff，发现中/高危坏味道直接返回非零退出码
asg scan --diff --fail-on medium

# 专门审计 AGENTS.md / CLAUDE.md / .cursorrules 是否膨胀成“文档屎山”
asg scan --context-only

# 导出 GitHub Code Scanning 兼容的 SARIF 2.1.0 报告
asg scan . --format sarif > results.sarif
```

<p align="center">
  <img src="./docs/assets/mcp-ci-loop.svg" alt="MCP Self-Check and GitHub Actions PR Gate Loop" width="100%" />
</p>

### 3. 接入 Claude Code / Cursor / Codex 作为 MCP Server

在 Claude Code 中一行注册：

```bash
claude mcp add agent-slop-guard -- asg mcp
```

或在 `.cursor/mcp.json` / `claude_desktop_config.json` 中添加：

```json
{
  "mcpServers": {
    "agent-slop-guard": {
      "command": "asg",
      "args": ["mcp"]
    }
  }
}
```

暴露的 4 个原生 MCP 工具：
- `scan_codebase`：全仓 Elegance Score 评分与坏味道定位；
- `scan_git_diff`：仅针对当前未提交改动或分支增量的快速自检；
- `audit_agent_context`：审计常驻规则文档膨胀与重复指令；
- `list_guardrail_rules`：查询 `ASG001`–`ASG010` 确定性修复规范。

### 4. 一键安装渐进式 Agent `SKILL.md` 技能包

```bash
# 安装到 Claude Code (.claude/skills/)
asg init-skills --target claude

# 安装到 OpenAI Codex (.agents/skills/)
asg init-skills --target codex

# 安装到 Cursor (.cursor/skills/)
asg init-skills --target cursor
```

内置 4 个高信噪比技能：
| Skill 名称 | 触发时机与作用 |
| :--- | :--- |
| `restate-first` | 改多文件或复杂逻辑前，用 <=6 行复述目标、不变量边界与确定性验收判据 |
| `de-slop-diff` | 提交前强制跑 `asg scan --diff`，清理吞异常、废话注释和重复造轮子函数 |
| `rule-to-guardrail` | 当人类纠正 AI 错误时，把口头教训转化为单测/Lint/CI 脚本，拒绝往文档堆废话 |
| `context-diet` | 定期给 `AGENTS.md` / `CLAUDE.md` 瘦身（控制在 16 KiB 内），拆分按需加载技能 |

### 5. 在 GitHub Actions 中作为 PR 门禁使用

```yaml
name: Anti-Slop PR Gate
on: [pull_request]

jobs:
  slop-guard:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: dongbai1395491616/agent-slop-guard@v1.0.0
        with:
          diff-only: "true"
          base-ref: "origin/${{ github.base_ref }}"
          roast: "true"
          lang: "zh"
          fail-on: "high"
```

---

## 📏 确定性规则一览（`ASG001` – `ASG010`）

| 规则 ID | 级别 | 规则标识 | 检测目标 |
| :--- | :--- | :--- | :--- |
| `ASG001` | `HIGH` | `swallowed-exception` | 空 `except` / `catch` / `if err != nil {}`、静默 `recover()` 或宽泛捕获后静默返回常量 |
| `ASG002` | `HIGH` | `placeholder-stub` | 未实现的空壳函数（`pass` / `...` / `NotImplementedError` / `panic("TODO")`）或 `// ... rest of logic` |
| `ASG003` | `MEDIUM` | `conversational-slop-comment` | LLM 聊天旁白泄漏进代码注释（`As an AI...`、`# Step 1: Import...`） |
| `ASG004` | `MEDIUM` | `god-file-sprawl` | 单文件无限追加突破行数预算（默认 `> 800` 行） |
| `ASG005` | `MEDIUM` | `monster-function-nesting` | 超长函数（默认 `> 100` 行）或控制流金字塔嵌套过深（`> 5` 层） |
| `ASG006` | `MEDIUM` | `type-escape-hatch` | 无作用域的裸 `# type: ignore`、裸 `//nolint`、`: any`、`as any`、`@ts-ignore` |
| `ASG007` | `LOW` | `debug-artifact-leak` | 生产代码中遗留 `breakpoint()`、`debugger;` 或 `DEBUG` 临时打印 |
| `ASG008` | `MEDIUM` | `duplicate-helper-clone` | 基于 Go & Python AST 归一化结构哈希跨文件揪出“重复造轮子”的克隆函数 |
| `ASG009` | `HIGH` | `context-doc-bloat` | `AGENTS.md` / `CLAUDE.md` / `.cursorrules` 体积膨胀、重复段落或全大写咆哮式提示词 |
| `ASG010` | `HIGH` | `unsafe-dynamic-exec` | 未受控的 `eval()` / `exec()`、`subprocess(..., shell=True)` 或动态 `exec.Command("sh", "-c", ...)` |

支持在仓库根目录放置 `.slopguard.toml` 或在 `pyproject.toml` 的 `[tool.agent-slop-guard]` 中自定义阈值、忽略目录与禁用规则；单行豁免支持 `# noqa: ASG001`、`// noqa: ASG001` 或 `slop-guard: ignore`。

---

## 💡 设计哲学：为什么靠长篇 Prompt 治不了 AI 屎山？

本项目受工程社区关于 **《All Code Is Slop (Except Mine)》** 与严谨 Agent 工程化实践的启发：
- LLM 不是因为“笨”才写出意大利面条代码，而是因为**缺少确定性的环境反馈闭环**；
- 每往 `AGENTS.md` 追加一段软性叮嘱，都会稀释所有其他指令的权重；每把它沉淀成一条自动化检查（`asg` 规则、AST 测试、CI 门禁），你的代码库就永久免疫一类坏味道。
- 本仓库自身在每次 CI 中都会执行自举门禁：`asg scan . --fail-on low --max-slop-score 0`，确保自身 Go 源码持续保持 **100/100 (`S+`)**。

---

## 📋 变更日志与贡献

- 版本演进与修复记录详见 [CHANGELOG.md](./CHANGELOG.md)
- 提 Issue / PR 前请参考 [CONTRIBUTING.md](./CONTRIBUTING.md)

## 📄 开源协议

本项目基于 **[MIT License](./LICENSE)** 开源。
