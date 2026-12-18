package reporter

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

type boxChars struct {
	tl, t, tr  string
	v          string
	bl, b, br  string
	ml, mx, mr string
	tm, bm     string
}

var (
	roundedBox = boxChars{"╭", "─", "╮", "│", "╰", "─", "╯", "├", "┼", "┤", "┬", "┴"}
	heavyBox   = boxChars{"┏", "━", "┓", "┃", "┗", "━", "┛", "┣", "╋", "┫", "┳", "┻"}
)

// RenderRich renders a Unicode terminal scorecard panel and structured findings table.
func RenderRich(summary *model.ScanSummary, roast bool, lang string, width int) string {
	if width < 72 {
		width = 108
	}
	counts := summary.CountsBySeverity()
	title := "🛡️ AGENT-SLOP-GUARD · Deterministic AI Coding Guardrails"
	if roast {
		if lang == "zh" {
			title = "🔥 AGENT-SLOP-GUARD · 毒舌架构师屎山体检卡 (All Code Is Slop — Except Mine?)"
		} else {
			title = "🔥 AGENT-SLOP-GUARD · ROAST MODE (All Code Is Slop — Except Mine?)"
		}
	}
	banner := selectBanner(summary, roast, lang)

	bodyLines := []string{
		fmt.Sprintf("Elegance Score: %d/100  [Grade %s]  Slop Index: %d/100",
			summary.EleganceScore, summary.Grade, summary.SlopScore),
		fmt.Sprintf("Scanned: %d files (%d lines, %d agent context files) | Findings: %d (High: %d, Medium: %d, Low: %d)",
			summary.FilesScanned, summary.LinesScanned, summary.ContextFilesScanned,
			len(summary.Findings), counts.High, counts.Medium, counts.Low),
		banner,
	}

	box := roundedBox
	if roast {
		box = heavyBox
	}
	var out strings.Builder
	out.WriteString(renderPanel(title, bodyLines, box, width))

	if len(summary.Findings) > 0 {
		out.WriteString(renderFindingsTable(summary.Findings, roast, lang, width))
		if len(summary.Findings) > 60 {
			fmt.Fprintf(&out, "... and %d additional findings (use --format json for all).\n", len(summary.Findings)-60)
		}
	}
	return out.String()
}

// RenderRulesTable renders the ASG001-ASG010 deterministic catalog table.
func RenderRulesTable() string {
	headers := []string{"ID", "Severity", "Slug", "Description (ZH / EN)"}
	widths := []int{8, 8, 28, 56}
	rows := make([][]string, 0, len(model.RuleIDs))
	for _, id := range model.RuleIDs {
		meta := model.Rules[id]
		rows = append(rows, []string{
			meta.RuleID,
			strings.ToUpper(string(meta.Sev)),
			meta.Slug,
			meta.TitleZH + "\n" + meta.TitleEN,
		})
	}
	var out strings.Builder
	out.WriteString("agent-slop-guard Deterministic Rule Catalog\n")
	out.WriteString(renderTable(headers, widths, rows, true))
	return out.String()
}

func renderPanel(title string, lines []string, box boxChars, maxWidth int) string {
	innerW := displayWidth(title) + 2
	for _, ln := range lines {
		if w := displayWidth(ln); w > innerW {
			innerW = w
		}
	}
	if maxInner := maxWidth - 4; innerW > maxInner {
		innerW = maxInner
	}

	var b strings.Builder
	titlePad := innerW - displayWidth(title)
	left := titlePad / 2
	right := titlePad - left
	if left < 1 {
		left = 1
	}
	if right < 1 {
		right = 1
	}
	b.WriteString(box.tl)
	b.WriteString(strings.Repeat(box.t, left))
	b.WriteString(" " + title + " ")
	b.WriteString(strings.Repeat(box.t, right))
	b.WriteString(box.tr + "\n")

	contentW := left + displayWidth(title) + 2 + right - 2
	for _, raw := range lines {
		for _, wrapped := range wrapText(raw, contentW) {
			pad := contentW - displayWidth(wrapped)
			if pad < 0 {
				pad = 0
			}
			b.WriteString(box.v + " " + wrapped + strings.Repeat(" ", pad) + " " + box.v + "\n")
		}
	}

	b.WriteString(box.bl)
	b.WriteString(strings.Repeat(box.b, contentW+2))
	b.WriteString(box.br + "\n")
	return b.String()
}

func renderFindingsTable(findings []model.Finding, roast bool, lang string, width int) string {
	ruleW, sevW := 8, 7
	remain := width - ruleW - sevW - 13
	if remain < 40 {
		remain = 40
	}
	locW := remain * 2 / 7
	if locW < 18 {
		locW = 18
	}
	diagW := remain - locW

	diagHeader := "Finding & Deterministic Fix"
	if roast {
		diagHeader = "Diagnosis & Roast"
	}
	headers := []string{"Rule", "Sev", "Location", diagHeader}
	widths := []int{ruleW, sevW, locW, diagW}

	limit := len(findings)
	if limit > 60 {
		limit = 60
	}
	rows := make([][]string, 0, limit)
	for _, item := range findings[:limit] {
		meta := model.Rules[item.RuleID]
		fix := item.FixHint
		if fix == "" {
			fix = meta.FixHint
		}
		detail := fmt.Sprintf("%s\nFix: %s", item.Message, fix)
		if roast {
			quip := meta.RoastEN
			if lang == "zh" {
				quip = meta.RoastZH
			}
			detail = fmt.Sprintf("%s\n💬 %s\n🔧 Fix: %s", item.Message, quip, fix)
		}
		rows = append(rows, []string{
			item.RuleID,
			strings.ToUpper(string(item.Sev)),
			fmt.Sprintf("%s:%d", item.File, item.Line),
			detail,
		})
	}
	return renderTable(headers, widths, rows, roast)
}

func renderTable(headers []string, widths []int, rows [][]string, rowSep bool) string {
	var b strings.Builder
	b.WriteString(tableBorder(widths, roundedBox.tl, roundedBox.t, roundedBox.tm, roundedBox.tr))
	b.WriteString(renderTableRow(headers, widths))
	b.WriteString(tableBorder(widths, roundedBox.ml, roundedBox.t, roundedBox.mx, roundedBox.mr))
	for i, row := range rows {
		b.WriteString(renderTableRow(row, widths))
		if rowSep && i+1 < len(rows) {
			b.WriteString(tableBorder(widths, roundedBox.ml, roundedBox.t, roundedBox.mx, roundedBox.mr))
		}
	}
	b.WriteString(tableBorder(widths, roundedBox.bl, roundedBox.b, roundedBox.bm, roundedBox.br))
	return b.String()
}

func tableBorder(widths []int, left, fill, mid, right string) string {
	var b strings.Builder
	b.WriteString(left)
	for i, w := range widths {
		b.WriteString(strings.Repeat(fill, w+2))
		if i+1 < len(widths) {
			b.WriteString(mid)
		}
	}
	b.WriteString(right + "\n")
	return b.String()
}

func renderTableRow(cols []string, widths []int) string {
	wrappedCols := make([][]string, len(cols))
	maxLines := 1
	for i, col := range cols {
		wrappedCols[i] = wrapText(col, widths[i])
		if len(wrappedCols[i]) > maxLines {
			maxLines = len(wrappedCols[i])
		}
	}
	var b strings.Builder
	for lineIdx := 0; lineIdx < maxLines; lineIdx++ {
		b.WriteString(roundedBox.v)
		for colIdx, w := range widths {
			cell := ""
			if lineIdx < len(wrappedCols[colIdx]) {
				cell = wrappedCols[colIdx][lineIdx]
			}
			pad := w - displayWidth(cell)
			if pad < 0 {
				pad = 0
			}
			b.WriteString(" " + cell + strings.Repeat(" ", pad) + " " + roundedBox.v)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func wrapText(text string, maxW int) []string {
	if maxW < 4 {
		maxW = 4
	}
	var result []string
	for _, para := range strings.Split(text, "\n") {
		if para == "" {
			result = append(result, "")
			continue
		}
		var cur strings.Builder
		curW := 0
		for _, r := range para {
			rw := runeWidth(r)
			if curW+rw > maxW && curW > 0 {
				result = append(result, cur.String())
				cur.Reset()
				curW = 0
			}
			cur.WriteRune(r)
			curW += rw
		}
		if cur.Len() > 0 {
			result = append(result, cur.String())
		}
	}
	return result
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeWidth(r)
	}
	return w
}

func runeWidth(r rune) int {
	if r == '\uFE0F' || r == '\u200D' || unicode.Is(unicode.Mn, r) {
		return 0
	}
	if r >= 0x1F300 || unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hangul, r) ||
		unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) ||
		(r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0x2600 && r <= 0x27BF) {
		return 2
	}
	return 1
}
