package analyzer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

// SourceExtensions defines source file extensions inspected by the polyglot scanner.
var SourceExtensions = map[string]bool{
	".py": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true,
	".go": true, ".rs": true, ".java": true, ".c": true, ".cc": true, ".cpp": true,
	".h": true, ".hpp": true,
}

var cStyleExts = map[string]bool{
	".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true,
	".java": true, ".c": true, ".cc": true, ".cpp": true, ".h": true, ".hpp": true, ".rs": true,
}

var (
	emptyCatchRe         = regexp.MustCompile(`(?s)\bcatch\s*(?:\([^)]*\))?\s*\{\s*(?://[^\n]*|/\*.*?\*/)?\s*\}`)
	commentLineRe        = regexp.MustCompile(`^\s*(?:#|//|/\*|\*)\s*(.+)$`)
	placeholderCommentRe = regexp.MustCompile(
		`(?i)(?:\.\.\.\s*(?:rest of|existing|remaining)\s+(?:code|implementation|logic|methods|lines))` +
			`|(?:TODO\s*:\s*(?:implement|add logic|fill in|complete this)\b)` +
			`|(?:placeholder\s+implementation\b)`,
	)
	narrationCommentRe = regexp.MustCompile(
		`(?i)^(?:as an ai\b|here (?:is|we)\s+(?:define|import|implement|update|create)\b` +
			`|certainly!|sure!|i have (?:updated|fixed|implemented|added)\b` +
			`|step\s+\d+\s*:\s*(?:import|define|initialize|set up|create)\b` +
			`|let'?s\s+(?:import|define|create|initialize)\b)`,
	)
	typeIgnorePrefixRe = regexp.MustCompile(`^#\s*type:\s*ignore\b`)
	tsEscapeRe         = regexp.MustCompile(`(?://\s*@ts-(?:ignore|nocheck)\b)|(?::\s*any\b)|(?:\bas\s+any\b)`)
	pyDebugStmtRe      = regexp.MustCompile(`^\s*(?:breakpoint\s*\(\s*\)|pdb\.set_trace\s*\(\s*\)|print\s*\(\s*['"]DEBUG\b)`)
	jsDebugStmtRe      = regexp.MustCompile(`^\s*(?:debugger\s*;?|console\.log\s*\(\s*['"` + "`" + `]DEBUG\b)`)
)

// AnalyzeSourceText applies polyglot AI slop heuristics and file-size budgets to a source file.
func AnalyzeSourceText(relPath, ext, source string, cfg *model.ScanConfig, isTestFile bool) []model.Finding {
	var findings []model.Finding
	lines := SplitLines(source)

	if !cfg.IsRuleDisabled("ASG004") && len(lines) > cfg.MaxFileLines && !HasInlineIgnore(lines, 1, "ASG004") {
		msg := fmt.Sprintf("File has %d lines (budget %d); split cohesive modules.", len(lines), cfg.MaxFileLines)
		findings = append(findings, model.NewFinding("ASG004", relPath, 1, msg, LineSnippet(lines, 1), ""))
	}

	if cStyleExts[ext] && !cfg.IsRuleDisabled("ASG001") {
		findings = append(findings, findEmptyCatches(relPath, source, lines)...)
	}

	if isTestFile {
		return findings
	}

	var pyComments map[int]string
	if ext == ".py" {
		pyComments = ExtractPythonComments(source)
	}
	for i, line := range lines {
		lineno := i + 1
		if m := commentLineRe.FindStringSubmatch(line); m != nil {
			findings = append(findings, inspectComment(relPath, lineno, strings.TrimSpace(m[1]), lines, cfg)...)
		}
		findings = append(findings, inspectLineEscapesAndDebug(relPath, ext, lineno, line, pyComments[lineno], lines, cfg)...)
	}
	return findings
}

func findEmptyCatches(relPath, source string, lines []string) []model.Finding {
	var out []model.Finding
	for _, loc := range emptyCatchRe.FindAllStringIndex(source, -1) {
		lineno := strings.Count(source[:loc[0]], "\n") + 1
		if HasInlineIgnore(lines, lineno, "ASG001") {
			continue
		}
		out = append(out, model.NewFinding(
			"ASG001", relPath, lineno,
			"Empty catch block silently discards exceptions.",
			LineSnippet(lines, lineno), "",
		))
	}
	return out
}

func inspectComment(relPath string, lineno int, commentBody string, lines []string, cfg *model.ScanConfig) []model.Finding {
	var out []model.Finding
	if !cfg.IsRuleDisabled("ASG002") && placeholderCommentRe.MatchString(commentBody) && !HasInlineIgnore(lines, lineno, "ASG002") {
		out = append(out, model.NewFinding(
			"ASG002", relPath, lineno,
			"Unfinished LLM placeholder comment left in source.",
			LineSnippet(lines, lineno), "",
		))
	}
	if !cfg.IsRuleDisabled("ASG003") && narrationCommentRe.MatchString(commentBody) && !HasInlineIgnore(lines, lineno, "ASG003") {
		out = append(out, model.NewFinding(
			"ASG003", relPath, lineno,
			"Conversational LLM narration comment adds noise instead of intent.",
			LineSnippet(lines, lineno), "",
		))
	}
	return out
}

func isBareTypeIgnore(pyComment string) bool {
	loc := typeIgnorePrefixRe.FindStringIndex(pyComment)
	if loc == nil {
		return false
	}
	rest := strings.TrimSpace(pyComment[loc[1]:])
	return !strings.HasPrefix(rest, "[")
}

func inspectLineEscapesAndDebug(
	relPath, ext string,
	lineno int,
	line, pyComment string,
	lines []string,
	cfg *model.ScanConfig,
) []model.Finding {
	var out []model.Finding
	if !cfg.IsRuleDisabled("ASG006") && !HasInlineIgnore(lines, lineno, "ASG006") {
		if ext == ".py" && pyComment != "" && isBareTypeIgnore(pyComment) {
			out = append(out, model.NewFinding(
				"ASG006", relPath, lineno,
				"Unscoped 'type: ignore' comment missing specific error code '[...]'.",
				LineSnippet(lines, lineno), "",
			))
		} else if (ext == ".ts" || ext == ".tsx") && tsEscapeRe.MatchString(line) {
			out = append(out, model.NewFinding(
				"ASG006", relPath, lineno,
				"TypeScript escape hatch ('any' / '@ts-ignore' / '@ts-nocheck').",
				LineSnippet(lines, lineno), "",
			))
		}
	}

	if !cfg.IsRuleDisabled("ASG007") && !HasInlineIgnore(lines, lineno, "ASG007") {
		isPyDbg := ext == ".py" && pyDebugStmtRe.MatchString(line)
		isJsDbg := isJSExt(ext) && jsDebugStmtRe.MatchString(line)
		if isPyDbg || isJsDbg {
			out = append(out, model.NewFinding(
				"ASG007", relPath, lineno,
				"Leftover debug breakpoint or DEBUG print statement.",
				LineSnippet(lines, lineno), "",
			))
		}
	}
	return out
}

func isJSExt(ext string) bool {
	switch ext {
	case ".ts", ".tsx", ".js", ".jsx", ".mjs":
		return true
	default:
		return false
	}
}
