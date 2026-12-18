package analyzer

import (
	"testing"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

func TestGoSwallowedErrorAndSilentRecover(t *testing.T) {
	code := `package demo

func bad(err error) {
	if err != nil {
	}
	defer func() {
		recover()
	}()
}

func allowed(err error) error {
	if err != nil { // noqa: ASG001
	}
	if err != nil {
		return err
	}
	return nil
}
`
	findings, _ := AnalyzeGoAST("demo.go", code, model.DefaultConfig(), false)
	asg001 := 0
	for _, f := range findings {
		if f.RuleID == "ASG001" {
			asg001++
		}
	}
	if asg001 != 2 {
		t.Fatalf("expected 2 ASG001 findings, got %d: %+v", asg001, findings)
	}
}

func TestGoStubNestingNolintDebugAndUnsafeExec(t *testing.T) {
	code := `package demo

import (
	"fmt"
	"os/exec"
)

type S struct{}

func (s *S) Close() {}

func LazyStub() {
	panic("not implemented yet")
}

func EmptyExported() {}

func Pyramid(items [][]int) int {
	for _, row := range items {
		if len(row) > 0 {
			for _, v := range row {
				if v > 0 {
					switch v {
					case 1:
						if v == 1 {
							return v
						}
					}
				}
			}
		}
	}
	return 0
}

func FlatLadder(x int) int {
	if x == 1 {
		return 1
	} else if x == 2 {
		return 2
	} else if x == 3 {
		return 3
	} else if x == 4 {
		return 4
	} else if x == 5 {
		return 5
	} else if x == 6 {
		return 6
	}
	return 0
}

//nolint
func Dangerous(cmd string) {
	//nolint:errcheck
	fmt.Println("DEBUG value", cmd)
	_ = exec.Command("sh", "-c", cmd)
	_ = exec.Command("git", "status")
}
`
	findings, _ := AnalyzeGoAST("sloppy.go", code, model.DefaultConfig(), false)
	counts := map[string]int{}
	for _, f := range findings {
		counts[f.RuleID]++
	}
	if counts["ASG002"] != 2 {
		t.Fatalf("expected 2 ASG002 findings (LazyStub + EmptyExported), got %+v (%+v)", counts, findings)
	}
	if counts["ASG005"] != 1 {
		t.Fatalf("expected 1 ASG005 finding (Pyramid only, not FlatLadder), got %+v", counts)
	}
	if counts["ASG006"] != 1 {
		t.Fatalf("expected 1 ASG006 finding (bare nolint only), got %+v", counts)
	}
	if counts["ASG007"] != 1 {
		t.Fatalf("expected 1 ASG007 finding (DEBUG print), got %+v", counts)
	}
	if counts["ASG010"] != 1 {
		t.Fatalf("expected 1 ASG010 finding (sh -c dynamic), got %+v", counts)
	}
}
