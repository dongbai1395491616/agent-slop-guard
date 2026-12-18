// Package model defines core data structures and the deterministic rule catalog.
package model

import "strings"

// Severity represents finding impact level.
type Severity string

const (
	SeverityHigh   Severity = "high"
	SeverityMedium Severity = "medium"
	SeverityLow    Severity = "low"
)

// Weight returns the scoring penalty for a severity level.
func (s Severity) Weight() int {
	switch s {
	case SeverityHigh:
		return 14
	case SeverityMedium:
		return 7
	default:
		return 3
	}
}

// Rank returns sort priority (lower is more severe).
func (s Severity) Rank() int {
	switch s {
	case SeverityHigh:
		return 0
	case SeverityMedium:
		return 1
	default:
		return 2
	}
}

// RuleMeta describes one deterministic anti-slop rule.
type RuleMeta struct {
	RuleID  string
	Slug    string
	Sev     Severity
	TitleEN string
	TitleZH string
	RoastZH string
	RoastEN string
	FixHint string
}

// RuleIDs preserves canonical display order for ASG001-ASG010.
var RuleIDs = []string{
	"ASG001", "ASG002", "ASG003", "ASG004", "ASG005",
	"ASG006", "ASG007", "ASG008", "ASG009", "ASG010",
}

// Rules is the complete deterministic rule catalog.
var Rules = map[string]RuleMeta{
	"ASG001": {
		RuleID:  "ASG001",
		Slug:    "swallowed-exception",
		Sev:     SeverityHigh,
		TitleEN: "Silent or swallowed exception / error handler",
		TitleZH: "静默吞异常（空 except / catch / if err != nil {}）",
		RoastZH: "把报错直接塞进地毯底下，线上炸了连个响儿都听不见——典型 AI 糊弄学。",
		RoastEN: "Sweeping exceptions under the rug so prod dies in complete silence.",
		FixHint: "Handle narrow error types, log context, or propagate explicitly.",
	},
	"ASG002": {
		RuleID:  "ASG002",
		Slug:    "placeholder-stub",
		Sev:     SeverityHigh,
		TitleEN: "Unfinished AI placeholder or TODO stub",
		TitleZH: "AI 偷懒占位符或未实现空壳",
		RoastZH: "‘此处省略一万字实现’都敢直接提交？Agent 摸鱼你也跟着摸？",
		RoastEN: "'// rest of implementation here' made it into real code. Bold move.",
		FixHint: "Complete the implementation or mark intentional interfaces explicitly.",
	},
	"ASG003": {
		RuleID:  "ASG003",
		Slug:    "conversational-slop-comment",
		Sev:     SeverityMedium,
		TitleEN: "LLM conversational narration leaked into comments",
		TitleZH: "AI 对话腔/废话旁白残留注释",
		RoastZH: "注释里满屏‘好的，接下来我们导入库’，生怕别人不知道你是 Ctrl+C/V 侠。",
		RoastEN: "Chatlog narration inside source comments screams zero-review copy-paste.",
		FixHint: "Delete narration comments; comment only non-obvious invariants and why.",
	},
	"ASG004": {
		RuleID:  "ASG004",
		Slug:    "god-file-sprawl",
		Sev:     SeverityMedium,
		TitleEN: "Monolithic god-file exceeding line budget",
		TitleZH: "单文件无限追加形成上帝文件",
		RoastZH: "Agent 每次都在文件末尾无脑续写，这单文件快赶上清明上河图了。",
		RoastEN: "Agents love appending forever until one file develops its own gravity field.",
		FixHint: "Split cohesive responsibilities into focused modules under 800 lines.",
	},
	"ASG005": {
		RuleID:  "ASG005",
		Slug:    "monster-function-nesting",
		Sev:     SeverityMedium,
		TitleEN: "Oversized function or deep control-flow pyramid",
		TitleZH: "超长函数或金字塔式深层嵌套",
		RoastZH: "if 套 for 再套 try，缩进深得需要买带鱼屏才能看见右括号。",
		RoastEN: "Control-flow pyramid so deep archaeologists are applying for excavation permits.",
		FixHint: "Use guard clauses / early returns and extract focused helper functions.",
	},
	"ASG006": {
		RuleID:  "ASG006",
		Slug:    "type-escape-hatch",
		Sev:     SeverityMedium,
		TitleEN: "Unscoped type-checker or linter escape hatch (any / bare ignore / nolint)",
		TitleZH: "无脑 any / 裸 ignore / 裸 nolint 逃避检查",
		RoastZH: "编译器一报错就糊一张 any / type: ignore / nolint 创可贴，掩耳盗铃大师。",
		RoastEN: "Slapping 'any' or bare ignore/nolint on compiler errors is duct-tape engineering.",
		FixHint: "Model concrete types or scope ignores to an explicit error code and reason.",
	},
	"ASG007": {
		RuleID:  "ASG007",
		Slug:    "debug-artifact-leak",
		Sev:     SeverityLow,
		TitleEN: "Leftover debug breakpoint or temporary debug print",
		TitleZH: "遗留调试断点或临时 DEBUG 打印",
		RoastZH: "手术做完了把止血钳忘在病人肚子里——breakpoint / DEBUG 打印还没收。",
		RoastEN: "Surgery succeeded, except you left the forceps (debug prints) inside the patient.",
		FixHint: "Remove debug statements or route structured diagnostics through a logger.",
	},
	"ASG008": {
		RuleID:  "ASG008",
		Slug:    "duplicate-helper-clone",
		Sev:     SeverityMedium,
		TitleEN: "Structurally duplicated function clone across codebase",
		TitleZH: "AST 结构级重复造轮子函数",
		RoastZH: "AI 不看上下文又原地重造了一个一模一样的轮子，改 Bug 时记得两边一起改哦。",
		RoastEN: "The agent didn't search the repo and reinvented an identical helper clone.",
		FixHint: "Consolidate structurally identical helpers into one shared module.",
	},
	"ASG009": {
		RuleID:  "ASG009",
		Slug:    "context-doc-bloat",
		Sev:     SeverityHigh,
		TitleEN: "Bloated or shouting AI agent instruction file",
		TitleZH: "Agent 规则文档膨胀成“上下文屎山”",
		RoastZH: "AGENTS.md 写得比新华字典还厚、满篇感叹号祈祷，AI 还没读代码脑容量先溢出了。",
		RoastEN: "Your AGENTS.md is a novel of ALL-CAPS begging that poisons every prompt window.",
		FixHint: "Keep root instructions <16 KiB; split workflows into on-demand skills/*/SKILL.md.",
	},
	"ASG010": {
		RuleID:  "ASG010",
		Slug:    "unsafe-dynamic-exec",
		Sev:     SeverityHigh,
		TitleEN: "Unsafe dynamic eval/exec or shell command invocation",
		TitleZH: "高危 eval/exec 或动态 Shell 拼接执行",
		RoastZH: "直接 eval / shell=True / sh -c 一把梭，黑客看了都要给你磕一个。",
		RoastEN: "Unfiltered eval/shell execution in agent output: an RCE invitation wrapped in a bow.",
		FixHint: "Pass argument lists directly without a shell and parse data safely without eval/exec.",
	},
}

// Finding represents a single deterministic guardrail violation.
type Finding struct {
	RuleID  string   `json:"rule_id"`
	Slug    string   `json:"slug"`
	Sev     Severity `json:"severity"`
	File    string   `json:"file"`
	Line    int      `json:"line"`
	Message string   `json:"message"`
	Snippet string   `json:"snippet"`
	FixHint string   `json:"fix_hint"`
}

// NewFinding constructs a Finding pre-populated with rule catalog metadata.
func NewFinding(ruleID, file string, line int, message, snippet, fixHint string) Finding {
	meta := Rules[ruleID]
	if fixHint == "" {
		fixHint = meta.FixHint
	}
	return Finding{
		RuleID:  ruleID,
		Slug:    meta.Slug,
		Sev:     meta.Sev,
		File:    file,
		Line:    line,
		Message: message,
		Snippet: snippet,
		FixHint: fixHint,
	}
}

// ScanConfig holds thresholds and rule/path exclusions.
type ScanConfig struct {
	MaxFileLines    int
	MaxFuncLines    int
	MaxNestingDepth int
	MaxContextBytes int
	MaxContextLines int
	MinDupFuncLines int
	DisabledRules   map[string]bool
	ExcludeGlobs    []string
}

// DefaultConfig returns default guardrail budgets.
func DefaultConfig() *ScanConfig {
	return &ScanConfig{
		MaxFileLines:    800,
		MaxFuncLines:    100,
		MaxNestingDepth: 5,
		MaxContextBytes: 16384,
		MaxContextLines: 400,
		MinDupFuncLines: 8,
		DisabledRules:   make(map[string]bool),
		ExcludeGlobs:    []string{},
	}
}

// IsRuleDisabled reports whether ruleID is disabled in configuration.
func (c *ScanConfig) IsRuleDisabled(ruleID string) bool {
	if c == nil || len(c.DisabledRules) == 0 {
		return false
	}
	return c.DisabledRules[strings.ToUpper(ruleID)]
}

// SeverityCounts summarizes finding totals per severity.
type SeverityCounts struct {
	High   int `json:"high"`
	Medium int `json:"medium"`
	Low    int `json:"low"`
}

// ScanSummary holds full scan telemetry, scores, verdicts, and findings.
type ScanSummary struct {
	Root                string         `json:"root"`
	FilesScanned        int            `json:"files_scanned"`
	LinesScanned        int            `json:"lines_scanned"`
	ContextFilesScanned int            `json:"context_files_scanned"`
	EleganceScore       int            `json:"elegance_score"`
	SlopScore           int            `json:"slop_score"`
	Grade               string         `json:"grade"`
	VerdictEN           string         `json:"verdict_en"`
	VerdictZH           string         `json:"verdict_zh"`
	RoastBannerZH       string         `json:"-"`
	RoastBannerEN       string         `json:"-"`
	Counts              SeverityCounts `json:"counts"`
	Findings            []Finding      `json:"findings"`
}

// CountsBySeverity aggregates findings across high, medium, and low severities.
func (s *ScanSummary) CountsBySeverity() SeverityCounts {
	var counts SeverityCounts
	for _, f := range s.Findings {
		switch f.Sev {
		case SeverityHigh:
			counts.High++
		case SeverityMedium:
			counts.Medium++
		default:
			counts.Low++
		}
	}
	return counts
}
