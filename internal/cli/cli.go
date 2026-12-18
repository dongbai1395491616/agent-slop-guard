// Package cli implements the command-line interface for agent-slop-guard (asg).
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/config"
	"github.com/dongbai1395491616/agent-slop-guard/internal/engine"
	"github.com/dongbai1395491616/agent-slop-guard/internal/mcp"
	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
	"github.com/dongbai1395491616/agent-slop-guard/internal/reporter"
	"github.com/dongbai1395491616/agent-slop-guard/internal/skills"
	"github.com/dongbai1395491616/agent-slop-guard/internal/version"
)

// Run dispatches CLI arguments and returns a POSIX exit code.
func Run(args []string, stdout, stderr io.Writer, stdin io.Reader) int {
	if len(args) == 0 {
		printRootUsage(stdout)
		return 0
	}
	switch args[0] {
	case "-h", "--help", "help":
		printRootUsage(stdout)
		return 0
	case "-V", "--version", "version":
		fmt.Fprintf(stdout, "agent-slop-guard, version %s\n", version.Version)
		return 0
	case "scan":
		return runScan(args[1:], stdout, stderr)
	case "roast":
		return runRoast(args[1:], stdout, stderr)
	case "rules":
		fmt.Fprint(stdout, reporter.RenderRulesTable())
		return 0
	case "init-skills":
		return runInitSkills(args[1:], stdout, stderr)
	case "mcp":
		if err := mcp.ServeStdio(stdin, stdout); err != nil {
			fmt.Fprintf(stderr, "MCP server error: %v\n", err)
			return 1
		}
		return 0
	default:
		fmt.Fprintf(stderr, "Unknown command %q. Run 'asg --help' for usage.\n", args[0])
		return 2
	}
}

func printRootUsage(w io.Writer) {
	fmt.Fprintf(w, `agent-slop-guard (asg) %s — Deterministic anti-slop guardrails & MCP server for AI coding agents.

Usage:
  asg <command> [options]

Commands:
  scan [path]         Scan a repository, file, or git diff for AI-generated code slop
  roast [path]        Shortcut for 'scan --roast' ('All Code Is Slop — Except Mine?' scorecard)
  rules               List all deterministic anti-slop rules (ASG001 - ASG010)
  init-skills [dest]  Install progressive-disclosure SKILL.md pack (claude / codex / cursor)
  mcp                 Run standard JSON-RPC 2.0 MCP server over stdio
  version             Show version information

Run 'asg <command> --help' for command-specific flags.
`, version.Version)
}

func runScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)

	diffOnly := fs.Bool("diff", false, "Scan only added/modified lines in git diff.")
	baseRef := fs.String("base", "", "Git base ref for --diff (e.g. origin/main).")
	contextOnly := fs.Bool("context-only", false, "Audit only AGENTS.md / CLAUDE.md / .cursorrules.")
	roast := fs.Bool("roast", false, "Enable witty 'All Code Is Slop (Except Mine)' Roast Mode.")
	format := fs.String("format", "rich", "Output format: rich, markdown, json, sarif.")
	lang := fs.String("lang", "zh", "Report language: zh, en.")
	failOn := fs.String("fail-on", "none", "Minimum severity that exits 1: none, high, medium, low.")
	maxSlop := fs.Int("max-slop-score", -1, "Exit 1 if Slop Index exceeds this limit (0-100).")
	cfgPath := fs.String("config", "", "Explicit .slopguard.toml config file path.")

	valueFlags := map[string]bool{"base": true, "format": true, "lang": true, "fail-on": true, "max-slop-score": true, "config": true}
	if err := fs.Parse(reorderFlags(args, valueFlags)); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	target := "."
	if fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	fmtLow := strings.ToLower(*format)
	langLow := strings.ToLower(*lang)
	failLow := strings.ToLower(*failOn)
	if !isChoice(fmtLow, "rich", "markdown", "json", "sarif") ||
		!isChoice(langLow, "zh", "en") ||
		!isChoice(failLow, "none", "high", "medium", "low") {
		fmt.Fprintln(stderr, "Invalid option value for --format, --lang, or --fail-on.")
		return 2
	}

	cfg, err := resolveScanConfig(target, *cfgPath)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	summary, err := engine.ScanWorkspace(target, engine.ScanOptions{
		Config:      cfg,
		DiffOnly:    *diffOnly,
		BaseRef:     *baseRef,
		ContextOnly: *contextOnly,
	})
	if err != nil {
		fmt.Fprintf(stderr, "Scan error: %v\n", err)
		return 1
	}

	rendered, err := renderOutput(summary, fmtLow, *roast, langLow)
	if err != nil {
		fmt.Fprintf(stderr, "Render error: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, rendered)

	if shouldFail(summary.Findings, failLow, summary.SlopScore, *maxSlop) {
		return 1
	}
	return 0
}

func runRoast(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("roast", flag.ContinueOnError)
	fs.SetOutput(stderr)

	lang := fs.String("lang", "zh", "Report language: zh, en.")
	asMarkdown := fs.Bool("markdown", false, "Output shareable Markdown roast card.")

	if err := fs.Parse(reorderFlags(args, map[string]bool{"lang": true})); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	target := "."
	if fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	langLow := strings.ToLower(*lang)
	if !isChoice(langLow, "zh", "en") {
		fmt.Fprintln(stderr, "Invalid --lang value (expected zh or en).")
		return 2
	}

	summary, err := engine.ScanWorkspace(target, engine.ScanOptions{})
	if err != nil {
		fmt.Fprintf(stderr, "Scan error: %v\n", err)
		return 1
	}
	if *asMarkdown {
		fmt.Fprint(stdout, reporter.RenderMarkdown(summary, true, langLow))
	} else {
		fmt.Fprint(stdout, reporter.RenderRich(summary, true, langLow, 108))
	}
	return 0
}

func runInitSkills(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init-skills", flag.ContinueOnError)
	fs.SetOutput(stderr)

	target := fs.String("target", "claude", "Agent harness skill directory layout: claude, codex, cursor.")
	overwrite := fs.Bool("overwrite", false, "Overwrite existing SKILL.md files.")

	if err := fs.Parse(reorderFlags(args, map[string]bool{"target": true})); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	dest := "."
	if fs.NArg() > 0 {
		dest = fs.Arg(0)
	}
	written, err := skills.Install(dest, *target, *overwrite)
	if err != nil {
		fmt.Fprintf(stderr, "Install skills error: %v\n", err)
		return 1
	}
	absDest, _ := filepath.Abs(dest)
	fmt.Fprintf(stdout, "Installed %d skill(s) for '%s' into %s:\n", len(written), strings.ToLower(*target), absDest)
	for _, rel := range written {
		fmt.Fprintf(stdout, "  - %s\n", rel)
	}
	return 0
}

func resolveScanConfig(target, explicitCfg string) (*model.ScanConfig, error) {
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(absTarget)
	if err != nil {
		return nil, err
	}
	scanRoot := absTarget
	if !info.IsDir() {
		scanRoot = filepath.Dir(absTarget)
	}
	if explicitCfg != "" {
		if _, err := os.Stat(explicitCfg); err != nil {
			return nil, fmt.Errorf("config file not found: %w", err)
		}
	}
	return config.Load(scanRoot, explicitCfg)
}

func renderOutput(summary *model.ScanSummary, format string, roast bool, lang string) (string, error) {
	switch format {
	case "json":
		return reporter.RenderJSON(summary)
	case "sarif":
		return reporter.RenderSARIF(summary)
	case "markdown":
		return reporter.RenderMarkdown(summary, roast, lang), nil
	default:
		return reporter.RenderRich(summary, roast, lang, 108), nil
	}
}

func shouldFail(findings []model.Finding, failOn string, slopScore int, maxSlopScore int) bool {
	if maxSlopScore >= 0 && slopScore > maxSlopScore {
		return true
	}
	switch failOn {
	case "high":
		for _, f := range findings {
			if f.Sev == model.SeverityHigh {
				return true
			}
		}
	case "medium":
		for _, f := range findings {
			if f.Sev == model.SeverityHigh || f.Sev == model.SeverityMedium {
				return true
			}
		}
	case "low":
		return len(findings) > 0
	}
	return false
}

// reorderFlags moves flags ahead of positional args so stdlib flag supports Click-style UX.
func reorderFlags(args []string, valueFlags map[string]bool) []string {
	var flagsOut, posOut []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			posOut = append(posOut, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flagsOut = append(flagsOut, arg)
			if !strings.Contains(arg, "=") {
				name := strings.TrimLeft(arg, "-")
				if valueFlags[name] && i+1 < len(args) {
					i++
					flagsOut = append(flagsOut, args[i])
				}
			}
		} else {
			posOut = append(posOut, arg)
		}
	}
	return append(flagsOut, posOut...)
}

func isChoice(val string, allowed ...string) bool {
	for _, a := range allowed {
		if val == a {
			return true
		}
	}
	return false
}
