package analyzer

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

func TestTypeScriptSlopRules(t *testing.T) {
	tsCode := "" +
		"// Step 1: Import dependencies\n" +
		"// @ts-ignore\n" +
		"export function parsePayload(input: any): any {\n" +
		"  try {\n" +
		"    console.log('DEBUG payload', input);\n" +
		"    // ... rest of implementation\n" +
		"  } catch (err) {}\n" +
		"}\n"

	findings := AnalyzeSourceText("handler.ts", ".ts", tsCode, model.DefaultConfig(), false)
	seen := map[string]bool{}
	for _, f := range findings {
		seen[f.RuleID] = true
	}
	for _, want := range []string{"ASG001", "ASG002", "ASG003", "ASG006", "ASG007"} {
		if !seen[want] {
			t.Fatalf("expected rule %s in TypeScript findings, got %+v", want, seen)
		}
	}
}

func TestContextFileBloatShoutingAndDuplication(t *testing.T) {
	repeated := "Always run deterministic verification checks before committing any code change to the repository main branch."
	content := strings.Join([]string{
		"# AGENTS.md",
		"CRITICAL!! NEVER EVER break tests!!",
		"IMPORTANT!! YOU MUST ALWAYS obey!!",
		"ABSOLUTELY NEVER!! skip checks!!",
		repeated,
		repeated,
	}, "\n")

	cfg := model.DefaultConfig()
	cfg.MaxContextBytes = 100
	cfg.MaxContextLines = 4
	findings := AuditContextFile("AGENTS.md", content, cfg)
	if len(findings) != 3 {
		t.Fatalf("expected 3 ASG009 findings, got %d: %+v", len(findings), findings)
	}
	for _, f := range findings {
		if f.RuleID != "ASG009" {
			t.Fatalf("expected ASG009, got %s", f.RuleID)
		}
	}
}

func TestGodFileSprawlBudget(t *testing.T) {
	var lines []string
	for i := 0; i < 55; i++ {
		lines = append(lines, fmt.Sprintf("x_%d = %d", i, i))
	}
	cfg := model.DefaultConfig()
	cfg.MaxFileLines = 50
	findings := AnalyzeSourceText("huge.py", ".py", strings.Join(lines, "\n"), cfg, false)
	found := false
	for _, f := range findings {
		if f.RuleID == "ASG004" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected ASG004 god-file finding, got %+v", findings)
	}
}

func TestIsAgentContextFile(t *testing.T) {
	if !IsAgentContextFile("AGENTS.md") || !IsAgentContextFile(".cursor/rules/style.mdc") {
		t.Fatalf("expected agent context files to be detected")
	}
	if IsAgentContextFile("README.md") || IsAgentContextFile("main.go") {
		t.Fatalf("unexpected false positive in IsAgentContextFile")
	}
}
