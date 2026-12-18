package analyzer

import (
	"testing"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

func TestPythonSwallowedExceptionAndNoqa(t *testing.T) {
	code := "" +
		"def bad():\n" +
		"    try:\n" +
		"        work()\n" +
		"    except Exception:\n" +
		"        return None\n" +
		"\n" +
		"def allowed():\n" +
		"    try:\n" +
		"        work()\n" +
		"    except ValueError:  # noqa: ASG001\n" +
		"        pass\n" +
		"\n" +
		"def handled():\n" +
		"    try:\n" +
		"        work()\n" +
		"    except ValueError as exc:\n" +
		"        log_error(exc)\n" +
		"        raise\n"

	findings, _ := AnalyzePythonAST("app.py", code, model.DefaultConfig(), false)
	foundLine4, foundLine10, foundLine16 := false, false, false
	for _, f := range findings {
		if f.RuleID == "ASG001" && f.Line == 4 {
			foundLine4 = true
		}
		if f.RuleID == "ASG001" && f.Line == 10 {
			foundLine10 = true
		}
		if f.RuleID == "ASG001" && f.Line == 16 {
			foundLine16 = true
		}
	}
	if !foundLine4 || foundLine10 || foundLine16 {
		t.Fatalf("unexpected ASG001 findings: %+v", findings)
	}
}

func TestPythonPlaceholderStubVsAbstractMethod(t *testing.T) {
	code := "" +
		"from abc import ABC, abstractmethod\n" +
		"\n" +
		"class Base(ABC):\n" +
		"    @abstractmethod\n" +
		"    def required(self) -> int:\n" +
		"        raise NotImplementedError\n" +
		"\n" +
		"def lazy_agent_func(x: int) -> int:\n" +
		"    raise NotImplementedError('TODO')\n"

	findings, _ := AnalyzePythonAST("service.py", code, model.DefaultConfig(), false)
	var stubLines []int
	for _, f := range findings {
		if f.RuleID == "ASG002" {
			stubLines = append(stubLines, f.Line)
		}
	}
	if len(stubLines) != 1 || stubLines[0] != 8 {
		t.Fatalf("expected ASG002 only on line 8, got %+v", stubLines)
	}
}

func TestPythonDeepNestingAndUnsafeExec(t *testing.T) {
	code := "" +
		"import subprocess\n" +
		"\n" +
		"def pyramid(items):\n" +
		"    for a in items:\n" +
		"        if a:\n" +
		"            for b in a:\n" +
		"                if b:\n" +
		"                    while True:\n" +
		"                        if b > 1:\n" +
		"                            return b\n" +
		"\n" +
		"def run_unsafe(cmd: str) -> None:\n" +
		"    subprocess.run(cmd, shell=True)\n" +
		"    eval(cmd)\n" +
		"    subprocess.run(['echo', 'ok'], shell=False)\n"

	cfg := model.DefaultConfig()
	cfg.MaxNestingDepth = 5
	findings, _ := AnalyzePythonAST("danger.py", code, cfg, false)
	hasASG005 := false
	asg010Count := 0
	for _, f := range findings {
		if f.RuleID == "ASG005" {
			hasASG005 = true
		}
		if f.RuleID == "ASG010" {
			asg010Count++
		}
	}
	if !hasASG005 || asg010Count != 2 {
		t.Fatalf("expected ASG005 and 2x ASG010, got %+v", findings)
	}
}

func TestPythonBareTypeIgnoreSkipsStringsAndScopedCodes(t *testing.T) {
	code := "" +
		"msg = '# type: ignore'\n" +
		"x = foo()  # type: ignore[arg-type]\n" +
		"y = bar()  # type: ignore\n"

	findings := AnalyzeSourceText("typed.py", ".py", code, model.DefaultConfig(), false)
	var lines []int
	for _, f := range findings {
		if f.RuleID == "ASG006" {
			lines = append(lines, f.Line)
		}
	}
	if len(lines) != 1 || lines[0] != 3 {
		t.Fatalf("expected ASG006 only on line 3, got %+v", lines)
	}
}
