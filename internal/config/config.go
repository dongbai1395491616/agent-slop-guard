// Package config loads .slopguard.toml and pyproject.toml guardrail settings without external deps.
package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

// DefaultExcludedDirs are skipped during workspace traversal.
var DefaultExcludedDirs = map[string]bool{
	".git":          true,
	".hg":           true,
	".svn":          true,
	".venv":         true,
	"venv":          true,
	"env":           true,
	"node_modules":  true,
	"dist":          true,
	"build":         true,
	"target":        true,
	"vendor":        true,
	"__pycache__":   true,
	".pytest_cache": true,
	".ruff_cache":   true,
	".mypy_cache":   true,
	".tox":          true,
	".next":         true,
	"coverage":      true,
}

type tomlDoc map[string]map[string]string

// Load discovers and parses configuration from an explicit path, .slopguard.toml, or pyproject.toml.
func Load(root string, explicitPath string) (*model.ScanConfig, error) {
	cfg := model.DefaultConfig()
	if explicitPath != "" {
		if info, err := os.Stat(explicitPath); err == nil && !info.IsDir() {
			return loadFromFile(cfg, explicitPath, false)
		}
	}

	slopToml := filepath.Join(root, ".slopguard.toml")
	if info, err := os.Stat(slopToml); err == nil && !info.IsDir() {
		return loadFromFile(cfg, slopToml, false)
	}

	pyproject := filepath.Join(root, "pyproject.toml")
	if info, err := os.Stat(pyproject); err == nil && !info.IsDir() {
		return loadFromFile(cfg, pyproject, true)
	}
	return cfg, nil
}

func loadFromFile(cfg *model.ScanConfig, path string, requireToolSection bool) (*model.ScanConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	doc := parseTOMLSubset(string(raw))
	if sec, ok := doc["tool.agent-slop-guard"]; ok {
		applySection(cfg, sec)
		return cfg, nil
	}
	if !requireToolSection {
		if top, ok := doc[""]; ok {
			applySection(cfg, top)
		}
	}
	return cfg, nil
}

func parseTOMLSubset(text string) tomlDoc {
	doc := make(tomlDoc)
	section := ""
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(stripTOMLComment(lines[i]))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(strings.Trim(line, "[]"))
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if strings.HasPrefix(val, "[") && !hasBalancedBrackets(val) {
			for i+1 < len(lines) && !hasBalancedBrackets(val) {
				i++
				next := strings.TrimSpace(stripTOMLComment(lines[i]))
				if next != "" {
					val += " " + next
				}
			}
		}
		if doc[section] == nil {
			doc[section] = make(map[string]string)
		}
		doc[section][key] = val
	}
	return doc
}

func stripTOMLComment(line string) string {
	var quote byte
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if quote == '"' && ch == '\\' {
			escaped = true
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == '#' {
			return line[:i]
		}
	}
	return line
}

func hasBalancedBrackets(val string) bool {
	depth := 0
	var quote byte
	escaped := false
	for i := 0; i < len(val); i++ {
		ch := val[i]
		if escaped {
			escaped = false
			continue
		}
		if quote == '"' && ch == '\\' {
			escaped = true
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '"', '\'':
			quote = ch
		case '[':
			depth++
		case ']':
			depth--
		}
	}
	return depth <= 0
}

func applySection(cfg *model.ScanConfig, sec map[string]string) {
	setInt := func(key string, dst *int) {
		raw, ok := sec[key]
		if !ok {
			return
		}
		cleaned := strings.ReplaceAll(strings.TrimSpace(raw), "_", "")
		if v, err := strconv.Atoi(cleaned); err == nil {
			*dst = v
		}
	}
	setInt("max_file_lines", &cfg.MaxFileLines)
	setInt("max_func_lines", &cfg.MaxFuncLines)
	setInt("max_nesting_depth", &cfg.MaxNestingDepth)
	setInt("max_context_bytes", &cfg.MaxContextBytes)
	setInt("max_context_lines", &cfg.MaxContextLines)
	setInt("min_dup_func_lines", &cfg.MinDupFuncLines)

	if raw, ok := sec["disabled_rules"]; ok {
		for _, item := range parseStringArray(raw) {
			cfg.DisabledRules[strings.ToUpper(item)] = true
		}
	}
	if raw, ok := sec["exclude"]; ok {
		cfg.ExcludeGlobs = append(cfg.ExcludeGlobs, parseStringArray(raw)...)
	}
}

func parseStringArray(raw string) []string {
	inner := strings.TrimSpace(raw)
	if !strings.HasPrefix(inner, "[") || !strings.HasSuffix(inner, "]") {
		return nil
	}
	inner = inner[1 : len(inner)-1]
	var items []string
	var cur strings.Builder
	var quote byte
	escaped := false

	for i := 0; i < len(inner); i++ {
		ch := inner[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			continue
		}
		if quote == '"' && ch == '\\' {
			escaped = true
			continue
		}
		if quote != 0 {
			if ch == quote {
				items = append(items, cur.String())
				cur.Reset()
				quote = 0
			} else {
				cur.WriteByte(ch)
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
		}
	}
	return items
}
