// Package gitdiff parses unified git diffs for incremental agent-session and PR scanning.
package gitdiff

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var hunkRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// ParseUnifiedDiff extracts a mapping of relative path -> 1-based added/modified line numbers.
func ParseUnifiedDiff(diffText string) map[string]map[int]bool {
	changed := make(map[string]map[int]bool)
	currentFile := ""
	curLine := 0

	lines := strings.Split(strings.ReplaceAll(diffText, "\r\n", "\n"), "\n")
	for _, rawLine := range lines {
		if strings.HasPrefix(rawLine, "+++ ") {
			target := strings.TrimSpace(rawLine[4:])
			if target == "/dev/null" {
				currentFile = ""
			} else {
				currentFile = strings.TrimPrefix(target, "b/")
				if changed[currentFile] == nil {
					changed[currentFile] = make(map[int]bool)
				}
			}
			continue
		}
		if currentFile == "" {
			continue
		}
		if m := hunkRe.FindStringSubmatch(rawLine); m != nil {
			start, err := strconv.Atoi(m[1])
			if err == nil {
				curLine = start
			}
			continue
		}
		if strings.HasPrefix(rawLine, "+") && !strings.HasPrefix(rawLine, "+++") {
			changed[currentFile][curLine] = true
			curLine++
		} else if strings.HasPrefix(rawLine, " ") {
			curLine++
		}
	}

	for path, set := range changed {
		if len(set) == 0 {
			delete(changed, path)
		}
	}
	return changed
}

// Collect invokes git diff without a shell and parses touched line numbers.
func Collect(root string, baseRef string) map[string]map[int]bool {
	ref := "HEAD"
	if baseRef != "" {
		ref = baseRef
	}
	cmd := exec.Command("git", "-C", root, "diff", "--unified=0", "--no-color", ref)
	out, err := cmd.Output()
	if err != nil {
		fallback := exec.Command("git", "-C", root, "diff", "--unified=0", "--no-color")
		out, _ = fallback.Output()
	}
	return ParseUnifiedDiff(string(out))
}
