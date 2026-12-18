// Package skills installs the embedded progressive-disclosure Agent SKILL.md pack.
package skills

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	slopguard "github.com/dongbai1395491616/agent-slop-guard"
)

// TargetDirs maps supported coding agent harnesses to their skill directories.
var TargetDirs = map[string]string{
	"claude": ".claude/skills",
	"codex":  ".agents/skills",
	"cursor": ".cursor/skills",
}

// Install copies all bundled SKILL.md files into the target repository's skill directory.
func Install(destRepo, target string, overwrite bool) ([]string, error) {
	relDest, ok := TargetDirs[strings.ToLower(target)]
	if !ok {
		return nil, fmt.Errorf("unsupported target %q: choose from claude, codex, cursor", target)
	}

	absDest, err := filepath.Abs(destRepo)
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(slopguard.BundledSkills, "skills")
	if err != nil {
		return nil, fmt.Errorf("read bundled skills: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	var installed []string
	outBase := filepath.Join(absDest, filepath.FromSlash(relDest))
	for _, name := range names {
		srcPath := "skills/" + name + "/SKILL.md"
		data, err := fs.ReadFile(slopguard.BundledSkills, srcPath)
		if err != nil {
			continue
		}
		dstFile := filepath.Join(outBase, name, "SKILL.md")
		if !overwrite {
			if _, statErr := os.Stat(dstFile); statErr == nil {
				continue
			}
		}
		if err := os.MkdirAll(filepath.Dir(dstFile), 0o755); err != nil {
			return installed, err
		}
		if err := os.WriteFile(dstFile, data, 0o644); err != nil {
			return installed, err
		}
		if rel, err := filepath.Rel(absDest, dstFile); err == nil {
			installed = append(installed, filepath.ToSlash(rel))
		} else {
			installed = append(installed, dstFile)
		}
	}
	return installed, nil
}
