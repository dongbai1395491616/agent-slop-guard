// Package analyzer implements compiler-grade Go/Python AST, polyglot, and context hygiene checks.
package analyzer

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"strings"
)

// FunctionFingerprint identifies a function by its normalized AST structure hash.
type FunctionFingerprint struct {
	RelPath  string
	FuncName string
	Line     int
	Span     int
	Digest   string
	Snippet  string
}

// SplitLines splits source text into lines without a phantom trailing empty line.
func SplitLines(source string) []string {
	if source == "" {
		return nil
	}
	norm := strings.ReplaceAll(source, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	norm = strings.TrimSuffix(norm, "\n")
	if norm == "" {
		return []string{""}
	}
	return strings.Split(norm, "\n")
}

// HasInlineIgnore reports whether the given 1-based line opts out of ruleID.
func HasInlineIgnore(lines []string, lineno int, ruleID string) bool {
	if lineno < 1 || lineno > len(lines) {
		return false
	}
	text := lines[lineno-1]
	if strings.Contains(text, "slop-guard: ignore") {
		return true
	}
	return strings.Contains(text, "noqa") && (strings.Contains(text, ruleID) || !strings.Contains(text, "ASG"))
}

// LineSnippet returns the trimmed line capped at 120 Unicode runes.
func LineSnippet(lines []string, lineno int) string {
	if lineno < 1 || lineno > len(lines) {
		return ""
	}
	trimmed := strings.TrimSpace(lines[lineno-1])
	runes := []rune(trimmed)
	if len(runes) > 120 {
		return string(runes[:120])
	}
	return trimmed
}

// IsTestPath reports whether a slash-separated relative path belongs to a test suite or fixture.
func IsTestPath(relPath string) bool {
	parts := strings.Split(relPath, "/")
	for _, p := range parts {
		switch p {
		case "tests", "test", "__tests__", "fixtures":
			return true
		}
	}
	base := path.Base(relPath)
	if strings.HasPrefix(base, "test_") {
		return true
	}
	for _, suffix := range []string{"_test.py", "_test.go", ".test.ts", ".spec.ts", ".test.js", ".spec.js"} {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	return false
}

// HashCanonical computes a short deterministic SHA-256 digest of a canonical AST stream.
func HashCanonical(canonical string) string {
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])[:16]
}
