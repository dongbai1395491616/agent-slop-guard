package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSlopguardToml(t *testing.T) {
	dir := t.TempDir()
	tomlBody := `
# Comment with # hash
max_file_lines = 500
max_func_lines = 80
max_nesting_depth = 4
max_context_bytes = 8_192
disabled_rules = [
  "asg007",
  "ASG003", # inline comment
]
exclude = ["tests/fixtures/**", "generated/*.go"]
`
	if err := os.WriteFile(filepath.Join(dir, ".slopguard.toml"), []byte(tomlBody), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(dir, "")
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.MaxFileLines != 500 || cfg.MaxFuncLines != 80 || cfg.MaxNestingDepth != 4 || cfg.MaxContextBytes != 8192 {
		t.Fatalf("unexpected thresholds: %+v", cfg)
	}
	if !cfg.IsRuleDisabled("ASG007") || !cfg.IsRuleDisabled("ASG003") || cfg.IsRuleDisabled("ASG001") {
		t.Fatalf("unexpected disabled rules: %+v", cfg.DisabledRules)
	}
	if len(cfg.ExcludeGlobs) != 2 || cfg.ExcludeGlobs[0] != "tests/fixtures/**" {
		t.Fatalf("unexpected exclude globs: %+v", cfg.ExcludeGlobs)
	}
}

func TestLoadPyprojectSection(t *testing.T) {
	dir := t.TempDir()
	body := `
[project]
name = "demo"

[tool.agent-slop-guard]
max_file_lines = 420
disabled_rules = ["ASG004"]
`
	if err := os.WriteFile(filepath.Join(dir, "pyproject.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir, "")
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.MaxFileLines != 420 || !cfg.IsRuleDisabled("ASG004") {
		t.Fatalf("unexpected pyproject config: %+v", cfg)
	}
}
