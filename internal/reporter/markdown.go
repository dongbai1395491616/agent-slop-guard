// Package reporter renders scan results as Rich terminal panels, Markdown, JSON, and SARIF 2.1.0.
package reporter

import (
	"fmt"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

// RenderMarkdown formats a ScanSummary as a GitHub Job Summary / PR Markdown report.
func RenderMarkdown(summary *model.ScanSummary, roast bool, lang string) string {
	counts := summary.CountsBySeverity()
	banner := selectBanner(summary, roast, lang)
	heading := "🛡️ Agent Slop Guard Report"
	if roast {
		heading = "🔥 Agent Slop Guard — Roast Report"
	}

	out := []string{
		fmt.Sprintf("## %s", heading),
		"",
		fmt.Sprintf(
			"- **Elegance Score**: `%d/100` (**Grade `%s`**) | **Slop Index**: `%d/100`",
			summary.EleganceScore, summary.Grade, summary.SlopScore,
		),
		fmt.Sprintf(
			"- **Coverage**: `%d` files (`%d` lines, `%d` context docs)",
			summary.FilesScanned, summary.LinesScanned, summary.ContextFilesScanned,
		),
		fmt.Sprintf(
			"- **Findings**: `%d` (`%d` high, `%d` medium, `%d` low)",
			len(summary.Findings), counts.High, counts.Medium, counts.Low,
		),
		fmt.Sprintf("- **Verdict**: %s", banner),
		"",
	}

	if len(summary.Findings) == 0 {
		out = append(out, "✅ **Zero AI slop patterns detected.**")
		return strings.Join(out, "\n") + "\n"
	}

	out = append(out,
		"| Rule | Severity | Location | Diagnosis |",
		"| :--- | :--- | :--- | :--- |",
	)
	limit := len(summary.Findings)
	if limit > 50 {
		limit = 50
	}
	for _, item := range summary.Findings[:limit] {
		meta := model.Rules[item.RuleID]
		extra := ""
		if roast {
			quip := meta.RoastEN
			if lang == "zh" {
				quip = meta.RoastZH
			}
			extra = fmt.Sprintf(" *(%s)*", quip)
		}
		msg := strings.ReplaceAll(item.Message, "|", `\|`)
		row := fmt.Sprintf("| `%s` | `%s` | `%s:%d` | %s%s |",
			item.RuleID, strings.ToUpper(string(item.Sev)), item.File, item.Line, msg, extra)
		out = append(out, row)
	}
	return strings.Join(out, "\n") + "\n"
}

func selectBanner(summary *model.ScanSummary, roast bool, lang string) string {
	if roast {
		if lang == "zh" {
			return summary.RoastBannerZH
		}
		return summary.RoastBannerEN
	}
	if lang == "zh" {
		return summary.VerdictZH
	}
	return summary.VerdictEN
}
