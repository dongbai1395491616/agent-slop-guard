package reporter

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

func sampleSummary(withFindings bool) *model.ScanSummary {
	s := &model.ScanSummary{
		Root:          ".",
		FilesScanned:  3,
		LinesScanned:  120,
		EleganceScore: 100,
		SlopScore:     0,
		Grade:         "S+",
		VerdictEN:     "Clean",
		VerdictZH:     "优雅",
	}
	if withFindings {
		s.EleganceScore = 65
		s.SlopScore = 35
		s.Grade = "C"
		s.Findings = []model.Finding{
			model.NewFinding("ASG001", "handler.py", 7, "Exception handler silently swallows error.", "except Exception: pass", ""),
		}
		s.Counts = s.CountsBySeverity()
	}
	return s
}

func TestRenderFormats(t *testing.T) {
	dirty := sampleSummary(true)
	clean := sampleSummary(false)

	md := RenderMarkdown(dirty, true, "en")
	if !strings.Contains(md, "ASG001") || !strings.Contains(md, "handler.py") {
		t.Fatalf("unexpected markdown output:\n%s", md)
	}

	richZH := RenderRich(clean, true, "zh", 100)
	if !strings.Contains(richZH, "100/100") || !strings.Contains(richZH, "S+") {
		t.Fatalf("unexpected rich zh output:\n%s", richZH)
	}
	richEN := RenderRich(dirty, true, "en", 110)
	if !strings.Contains(richEN, "ASG001") {
		t.Fatalf("unexpected rich en output:\n%s", richEN)
	}

	if tbl := RenderRulesTable(); !strings.Contains(tbl, "ASG001") || !strings.Contains(tbl, "ASG010") {
		t.Fatalf("unexpected rules table:\n%s", tbl)
	}

	js, err := RenderJSON(dirty)
	if err != nil || !strings.Contains(js, `"slop_score": 35`) {
		t.Fatalf("unexpected json: err=%v out=%s", err, js)
	}

	sarifStr, err := RenderSARIF(dirty)
	if err != nil {
		t.Fatalf("RenderSARIF failed: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(sarifStr), &doc); err != nil {
		t.Fatalf("invalid SARIF JSON: %v", err)
	}
	if doc["version"] != "2.1.0" {
		t.Fatalf("expected SARIF 2.1.0, got %v", doc["version"])
	}
}
