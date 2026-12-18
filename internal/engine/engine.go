// Package engine orchestrates concurrent workspace scanning, clone matching, and scoring.
package engine

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/dongbai1395491616/agent-slop-guard/internal/analyzer"
	"github.com/dongbai1395491616/agent-slop-guard/internal/config"
	"github.com/dongbai1395491616/agent-slop-guard/internal/gitdiff"
	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

// ScanOptions configures workspace scanning behavior.
type ScanOptions struct {
	Config      *model.ScanConfig
	DiffOnly    bool
	BaseRef     string
	ContextOnly bool
}

type fileTask struct {
	absPath string
	relPath string
	ext     string
	isCtx   bool
}

type fileResult struct {
	scanned      bool
	lines        int
	isCtx        bool
	findings     []model.Finding
	fingerprints []analyzer.FunctionFingerprint
}

// ComputeScores calculates Elegance Score (0-100) and Slop Index (0-100).
func ComputeScores(findings []model.Finding, linesScanned int) (int, int) {
	if len(findings) == 0 {
		return 100, 0
	}
	rawPenalty := 0
	for _, f := range findings {
		rawPenalty += f.Sev.Weight()
	}
	baseLines := float64(linesScanned)
	if baseLines < 200 {
		baseLines = 200
	}
	normFactor := math.Log2(baseLines/200.0) * 0.85
	if normFactor < 1.0 {
		normFactor = 1.0
	}
	slopScore := int(math.Round(float64(rawPenalty) / normFactor))
	if slopScore < 1 {
		slopScore = 1
	}
	if slopScore > 100 {
		slopScore = 100
	}
	elegance := 100 - slopScore
	if elegance < 0 {
		elegance = 0
	}
	return elegance, slopScore
}

// ScanWorkspace scans a directory or single file and returns a complete ScanSummary.
func ScanWorkspace(target string, opts ScanOptions) (*model.ScanSummary, error) {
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

	activeCfg := opts.Config
	if activeCfg == nil {
		activeCfg, _ = config.Load(scanRoot, "")
	}

	var diffMap map[string]map[int]bool
	if opts.DiffOnly && info.IsDir() {
		diffMap = gitdiff.Collect(scanRoot, opts.BaseRef)
	}

	tasks := buildFileTasks(absTarget, scanRoot, info.IsDir(), activeCfg, diffMap, opts.ContextOnly)
	results := executeTasksConcurrently(tasks, activeCfg, diffMap)

	findings := make([]model.Finding, 0)
	var fingerprints []analyzer.FunctionFingerprint
	filesScanned, linesScanned, ctxScanned := 0, 0, 0

	for _, res := range results {
		if !res.scanned {
			continue
		}
		filesScanned++
		linesScanned += res.lines
		if res.isCtx {
			ctxScanned++
		}
		findings = append(findings, res.findings...)
		fingerprints = append(fingerprints, res.fingerprints...)
	}

	if !opts.ContextOnly && !activeCfg.IsRuleDisabled("ASG008") {
		findings = append(findings, findDuplicateClones(fingerprints, diffMap)...)
	}

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Sev.Rank() != findings[j].Sev.Rank() {
			return findings[i].Sev.Rank() < findings[j].Sev.Rank()
		}
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].RuleID < findings[j].RuleID
	})

	elegance, slop := ComputeScores(findings, linesScanned)
	grade, vEN, vZH, rZH, rEN := gradeAndVerdicts(elegance)
	summary := &model.ScanSummary{
		Root:                scanRoot,
		FilesScanned:        filesScanned,
		LinesScanned:        linesScanned,
		ContextFilesScanned: ctxScanned,
		EleganceScore:       elegance,
		SlopScore:           slop,
		Grade:               grade,
		VerdictEN:           vEN,
		VerdictZH:           vZH,
		RoastBannerZH:       rZH,
		RoastBannerEN:       rEN,
		Findings:            findings,
	}
	summary.Counts = summary.CountsBySeverity()
	return summary, nil
}

func buildFileTasks(
	absTarget, scanRoot string,
	isDir bool,
	cfg *model.ScanConfig,
	diffMap map[string]map[int]bool,
	contextOnly bool,
) []fileTask {
	candidates := collectCandidateFiles(absTarget, isDir)
	var tasks []fileTask
	for _, absPath := range candidates {
		relPath := filepath.Base(absPath)
		if absPath != scanRoot {
			if r, err := filepath.Rel(scanRoot, absPath); err == nil {
				relPath = filepath.ToSlash(r)
			}
		}
		if matchesExcludes(relPath, cfg.ExcludeGlobs) {
			continue
		}
		if diffMap != nil && diffMap[relPath] == nil {
			continue
		}
		isCtx := analyzer.IsAgentContextFile(absPath)
		ext := strings.ToLower(filepath.Ext(absPath))
		if (contextOnly && !isCtx) || (!isCtx && !analyzer.SourceExtensions[ext]) {
			continue
		}
		tasks = append(tasks, fileTask{absPath: absPath, relPath: relPath, ext: ext, isCtx: isCtx})
	}
	return tasks
}

func collectCandidateFiles(absTarget string, isDir bool) []string {
	if !isDir {
		return []string{absTarget}
	}
	var files []string
	_ = filepath.WalkDir(absTarget, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != absTarget && (config.DefaultExcludedDirs[d.Name()] || strings.HasPrefix(d.Name(), ".git")) {
				return filepath.SkipDir
			}
			return nil
		}
		files = append(files, p)
		return nil
	})
	sort.Strings(files)
	return files
}

func executeTasksConcurrently(
	tasks []fileTask,
	cfg *model.ScanConfig,
	diffMap map[string]map[int]bool,
) []fileResult {
	results := make([]fileResult, len(tasks))
	if len(tasks) == 0 {
		return results
	}
	workers := runtime.GOMAXPROCS(0)
	if workers > len(tasks) {
		workers = len(tasks)
	}
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan int, len(tasks))
	for i := range tasks {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				results[idx] = analyzeOneFile(tasks[idx], cfg, diffMap)
			}
		}()
	}
	wg.Wait()
	return results
}

func analyzeOneFile(task fileTask, cfg *model.ScanConfig, diffMap map[string]map[int]bool) fileResult {
	raw, err := os.ReadFile(task.absPath)
	if err != nil || isBinaryData(raw) {
		return fileResult{}
	}
	content := string(raw)
	lines := analyzer.SplitLines(content)

	var findings []model.Finding
	var fingerprints []analyzer.FunctionFingerprint

	if task.isCtx {
		findings = analyzer.AuditContextFile(task.relPath, content, cfg)
	} else {
		testFlag := analyzer.IsTestPath(task.relPath)
		findings = append(findings, analyzer.AnalyzeSourceText(task.relPath, task.ext, content, cfg, testFlag)...)
		if task.ext == ".py" {
			pyF, pyFP := analyzer.AnalyzePythonAST(task.relPath, content, cfg, testFlag)
			findings = append(findings, pyF...)
			fingerprints = append(fingerprints, pyFP...)
		} else if task.ext == ".go" {
			goF, goFP := analyzer.AnalyzeGoAST(task.relPath, content, cfg, testFlag)
			findings = append(findings, goF...)
			fingerprints = append(fingerprints, goFP...)
		}
	}

	if diffMap != nil {
		touched := diffMap[task.relPath]
		filtered := make([]model.Finding, 0, len(findings))
		for _, f := range findings {
			if touched[f.Line] || f.Line == 1 {
				filtered = append(filtered, f)
			}
		}
		findings = filtered
	}

	return fileResult{
		scanned:      true,
		lines:        len(lines),
		isCtx:        task.isCtx,
		findings:     findings,
		fingerprints: fingerprints,
	}
}

func isBinaryData(raw []byte) bool {
	limit := len(raw)
	if limit > 8000 {
		limit = 8000
	}
	for i := 0; i < limit; i++ {
		if raw[i] == 0 {
			return true
		}
	}
	return false
}

func matchesExcludes(relPath string, globs []string) bool {
	for _, pat := range globs {
		if matchGlob(pat, relPath) {
			return true
		}
	}
	return false
}

func matchGlob(pattern, relPath string) bool {
	pattern = filepath.ToSlash(pattern)
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return relPath == prefix || strings.HasPrefix(relPath, prefix+"/")
	}
	if strings.Contains(pattern, "**") {
		parts := strings.Split(pattern, "**")
		if len(parts) == 2 {
			return strings.HasPrefix(relPath, parts[0]) && strings.HasSuffix(relPath, parts[1])
		}
	}
	ok, err := path.Match(pattern, relPath)
	return err == nil && ok
}

func findDuplicateClones(
	fingerprints []analyzer.FunctionFingerprint,
	diffMap map[string]map[int]bool,
) []model.Finding {
	byDigest := make(map[string][]analyzer.FunctionFingerprint)
	var order []string
	for _, fp := range fingerprints {
		if _, exists := byDigest[fp.Digest]; !exists {
			order = append(order, fp.Digest)
		}
		byDigest[fp.Digest] = append(byDigest[fp.Digest], fp)
	}

	var clones []model.Finding
	for _, digest := range order {
		group := byDigest[digest]
		if len(group) < 2 {
			continue
		}
		origin := group[0]
		for _, dup := range group[1:] {
			if diffMap != nil && diffMap[dup.RelPath] == nil {
				continue
			}
			msg := fmt.Sprintf(
				"Function '%s' (%d lines) is structurally identical to '%s' at %s:%d.",
				dup.FuncName, dup.Span, origin.FuncName, origin.RelPath, origin.Line,
			)
			clones = append(clones, model.NewFinding("ASG008", dup.RelPath, dup.Line, msg, dup.Snippet, ""))
		}
	}
	return clones
}

func gradeAndVerdicts(elegance int) (string, string, string, string, string) {
	if elegance >= 95 {
		return "S+",
			"Certified Non-Slop — Crisp, deterministic engineering.",
			"零屎山认证：边界清晰、克制优雅。",
			"🏆 【全天下代码皆屎山，唯独阁下这仓确实优雅】All Code Is Slop — Except Yours!",
			"🏆 [All Code Is Slop — Except Yours!] Zero detectable agent slop. Chef's kiss."
	}
	if elegance >= 85 {
		return "A",
			"Clean codebase with minor rough edges.",
			"整体干净清爽，仅有少量边角细节可收紧。",
			"✨ 【相当体面】只有一点点 Vibe Coding 余温，顺手铲两下就能封神。",
			"✨ [Respectably Clean] Faint whiff of vibe coding, easily polished to perfection."
	}
	if elegance >= 70 {
		return "B",
			"Moderate slop accumulation; tighten guardrails before scaling agents.",
			"轻度 AI 坏味道堆积，建议上齐门禁防止继续发酵。",
			"🧐 【初现屎山苗头】已经能闻到 Ctrl+C/V 的焦味了，趁还没包浆赶紧重构！",
			"🧐 [Early Slop Fermentation] The Ctrl+C/V aroma is rising. Refactor before it calcifies."
	}
	if elegance >= 50 {
		return "C",
			"Noticeable AI spaghetti patterns impacting maintainability.",
			"中度 AI 意大利面条化，维护成本明显上升。",
			"⚠️ 【中度赛博意大利面】局部注释写得像教科书，全局拼起来已经开始克苏鲁了。",
			"⚠️ [Cyber Spaghetti] Textbook comments locally, Lovecraftian architecture globally."
	}
	if elegance >= 30 {
		return "D",
			"Heavy technical debt and swallowed failure modes.",
			"重度技术债与静默故障隐患。",
			"🚨 【高危祖传屎山预备役】空 catch 与上帝文件齐飞，修一个 Bug 大概率孵出仨。",
			"🚨 [Legacy Hazard Zone] Empty catches and god-files everywhere. Touch one line, break three."
	}
	return "F",
		"Critical AI slop overload — halt autonomous merges immediately.",
		"灾难级 AI 屎山过载，请立即暂停无审查合并。",
		"🏔️ 【史诗级赛博屎山遗址】建议直接围起来立碑申遗，连写它的 Agent 第二天都看不懂！",
		"🏔️ [UNESCO Heritage Shit-Mountain] Even the LLM that generated this has filed a restraining order."
}
