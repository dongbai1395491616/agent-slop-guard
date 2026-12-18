package analyzer

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

// AgentContextFilenames are always-on coding agent instruction files.
var AgentContextFilenames = map[string]bool{
	"AGENTS.md":               true,
	"CLAUDE.md":               true,
	"GEMINI.md":               true,
	".cursorrules":            true,
	".windsurfrules":          true,
	"copilot-instructions.md": true,
}

var shoutingRe = regexp.MustCompile(`\b(?:CRITICAL|IMPORTANT|NEVER EVER|YOU MUST ALWAYS|ABSOLUTELY NEVER)\b[!]{2,}`)

// IsAgentContextFile reports whether path is a known coding agent prompt/instruction file.
func IsAgentContextFile(pathStr string) bool {
	base := filepath.Base(pathStr)
	if AgentContextFilenames[base] {
		return true
	}
	ext := strings.ToLower(filepath.Ext(base))
	if ext != ".md" && ext != ".mdc" {
		return false
	}
	parts := strings.Split(filepath.ToSlash(pathStr), "/")
	hasCursor := false
	hasRules := false
	for _, p := range parts {
		if p == ".cursor" {
			hasCursor = true
		}
		if p == "rules" {
			hasRules = true
		}
	}
	return hasCursor && hasRules
}

// AuditContextFile checks an agent instruction file for bloat, shouting, and verbatim duplication.
func AuditContextFile(relPath, content string, cfg *model.ScanConfig) []model.Finding {
	if cfg.IsRuleDisabled("ASG009") {
		return nil
	}

	var findings []model.Finding
	rawBytes := len([]byte(content))
	lines := SplitLines(content)
	estTokens := rawBytes / 4
	if estTokens < 1 {
		estTokens = 1
	}

	if rawBytes > cfg.MaxContextBytes || len(lines) > cfg.MaxContextLines {
		msg := fmt.Sprintf(
			"Always-on agent context file is bloated (%d B / %d lines, ~%d tokens/turn; budget %d B / %d lines).",
			rawBytes, len(lines), estTokens, cfg.MaxContextBytes, cfg.MaxContextLines,
		)
		findings = append(findings, model.NewFinding("ASG009", relPath, 1, msg, LineSnippet(lines, 1), ""))
	}

	if f, ok := checkShoutingLines(relPath, lines); ok {
		findings = append(findings, f)
	}
	if f, ok := checkDuplicateMandates(relPath, lines); ok {
		findings = append(findings, f)
	}
	return findings
}

func checkShoutingLines(relPath string, lines []string) (model.Finding, bool) {
	var shouting []int
	for idx, ln := range lines {
		if shoutingRe.MatchString(ln) {
			shouting = append(shouting, idx+1)
		}
	}
	if len(shouting) < 3 {
		return model.Finding{}, false
	}
	first := shouting[0]
	msg := fmt.Sprintf(
		"Found %d lines of ALL-CAPS exclamation begging; replace prose pleading with deterministic lints/CI checks.",
		len(shouting),
	)
	return model.NewFinding("ASG009", relPath, first, msg, LineSnippet(lines, first), ""), true
}

func checkDuplicateMandates(relPath string, lines []string) (model.Finding, bool) {
	seen := make(map[string]int)
	for idx, ln := range lines {
		norm := strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(ln))), " ")
		if len(norm) < 90 || hasIgnoredPrefix(norm) {
			continue
		}
		if prev, ok := seen[norm]; ok {
			msg := fmt.Sprintf("Duplicate mandate line repeats line %d verbatim.", prev)
			hint := "State each invariant once to keep prompt signal density high."
			return model.NewFinding("ASG009", relPath, idx+1, msg, LineSnippet(lines, idx+1), hint), true
		}
		seen[norm] = idx + 1
	}
	return model.Finding{}, false
}

func hasIgnoredPrefix(norm string) bool {
	return strings.HasPrefix(norm, "|") || strings.HasPrefix(norm, "```") || strings.HasPrefix(norm, "http")
}
