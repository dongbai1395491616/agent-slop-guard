package analyzer

import (
	"fmt"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

var pyAbstractDecorators = map[string]bool{
	"abstractmethod":   true,
	"abstractproperty": true,
	"overload":         true,
}

var pySubprocessCalls = map[string]bool{
	"run":          true,
	"Popen":        true,
	"call":         true,
	"check_call":   true,
	"check_output": true,
	"getoutput":    true,
}

// AnalyzePythonAST runs pure-Go structural Python AST checks for ASG001, ASG002, ASG005, ASG008, and ASG010.
func AnalyzePythonAST(relPath, source string, cfg *model.ScanConfig, isTestFile bool) ([]model.Finding, []FunctionFingerprint) {
	stmts, _ := parsePython(source)
	lines := SplitLines(source)

	var findings []model.Finding
	var fingerprints []FunctionFingerprint
	walkPyStmts(stmts, false, relPath, lines, cfg, isTestFile, &findings, &fingerprints)
	return findings, fingerprints
}

func walkPyStmts(
	stmts []*pyStmt,
	inAbstractClass bool,
	relPath string,
	lines []string,
	cfg *model.ScanConfig,
	isTestFile bool,
	findings *[]model.Finding,
	fingerprints *[]FunctionFingerprint,
) {
	for _, stmt := range stmts {
		if !isTestFile {
			*findings = append(*findings, checkPyUnsafeCalls(stmt.Header, relPath, lines, cfg)...)
		}
		switch stmt.Kind {
		case "except":
			if f, ok := checkPyExceptStmt(stmt, relPath, lines, cfg); ok {
				*findings = append(*findings, f)
			}
			walkPyStmts(stmt.Body, inAbstractClass, relPath, lines, cfg, isTestFile, findings, fingerprints)
		case "def":
			fnF, fp := checkPyDefStmt(stmt, inAbstractClass, relPath, lines, cfg, isTestFile)
			*findings = append(*findings, fnF...)
			if fp != nil {
				*fingerprints = append(*fingerprints, *fp)
			}
			walkPyStmts(stmt.Body, false, relPath, lines, cfg, isTestFile, findings, fingerprints)
		case "class":
			isAbs := isPyAbstractClass(stmt.Bases)
			walkPyStmts(stmt.Body, isAbs, relPath, lines, cfg, isTestFile, findings, fingerprints)
		default:
			if len(stmt.Body) > 0 {
				walkPyStmts(stmt.Body, inAbstractClass, relPath, lines, cfg, isTestFile, findings, fingerprints)
			}
		}
	}
}

func isPyAbstractClass(bases []string) bool {
	for _, b := range bases {
		if b == "Protocol" || b == "ABC" || strings.HasSuffix(b, "Error") || strings.HasSuffix(b, "Exception") {
			return true
		}
	}
	return false
}

func checkPyExceptStmt(stmt *pyStmt, relPath string, lines []string, cfg *model.ScanConfig) (model.Finding, bool) {
	if cfg.IsRuleDisabled("ASG001") || HasInlineIgnore(lines, stmt.StartLine, "ASG001") {
		return model.Finding{}, false
	}
	isPassOnly := len(stmt.Body) == 1 && isPyPassStmt(stmt.Body[0])
	allSilent := len(stmt.Body) > 0 && allPyTrivialSilence(stmt.Body)
	if !isPassOnly && !(isPyBroadExcept(stmt.Header) && allSilent) {
		return model.Finding{}, false
	}
	return model.NewFinding(
		"ASG001", relPath, stmt.StartLine,
		"Exception handler silently swallows error without logging or re-raising.",
		LineSnippet(lines, stmt.StartLine), "",
	), true
}

func isPyPassStmt(stmt *pyStmt) bool {
	return stmt.Kind == "simple" && len(stmt.Header) == 1 && stmt.Header[0].Kind == pyTokKeyword && stmt.Header[0].Val == "pass"
}

func isPyBroadExcept(header []pyToken) bool {
	// Strip 'except' and trailing ':' and optional 'as <name>'
	var expr []pyToken
	for i := 1; i < len(header); i++ {
		tok := header[i]
		if tok.Kind == pyTokKeyword && tok.Val == "as" {
			break
		}
		if tok.Kind == pyTokOp && tok.Val == ":" {
			break
		}
		expr = append(expr, tok)
	}
	if len(expr) == 0 {
		return true
	}
	for _, tok := range expr {
		if tok.Kind == pyTokIdent && (tok.Val == "Exception" || tok.Val == "BaseException") {
			return true
		}
	}
	return false
}

func allPyTrivialSilence(body []*pyStmt) bool {
	for _, stmt := range body {
		if !isPyTrivialSilenceStmt(stmt) {
			return false
		}
	}
	return true
}

func isPyTrivialSilenceStmt(stmt *pyStmt) bool {
	if stmt.Kind != "simple" || len(stmt.Header) == 0 {
		return false
	}
	first := stmt.Header[0]
	if first.Kind == pyTokKeyword {
		switch first.Val {
		case "pass", "continue", "break":
			return len(stmt.Header) == 1
		case "return":
			return isPyTrivialReturn(stmt.Header[1:])
		case "None", "True", "False":
			return len(stmt.Header) == 1
		}
	}
	if len(stmt.Header) == 1 && (first.Kind == pyTokString || first.Kind == pyTokNumber || first.Val == "...") {
		return true
	}
	return false
}

func isPyTrivialReturn(expr []pyToken) bool {
	if len(expr) == 0 {
		return true
	}
	if len(expr) == 1 {
		t := expr[0]
		return t.Kind == pyTokString || t.Kind == pyTokNumber ||
			(t.Kind == pyTokKeyword && (t.Val == "None" || t.Val == "True" || t.Val == "False"))
	}
	if len(expr) == 2 && expr[0].Kind == pyTokOp && expr[1].Kind == pyTokOp {
		pair := expr[0].Val + expr[1].Val
		return pair == "[]" || pair == "{}" || pair == "()"
	}
	return false
}

func checkPyDefStmt(
	stmt *pyStmt,
	inAbstractClass bool,
	relPath string,
	lines []string,
	cfg *model.ScanConfig,
	isTestFile bool,
) ([]model.Finding, *FunctionFingerprint) {
	var out []model.Finding
	if !isTestFile && !inAbstractClass && !hasAbstractPyDecorator(stmt.Decorators) &&
		!strings.HasPrefix(stmt.Name, "_") && !cfg.IsRuleDisabled("ASG002") &&
		isPyStubBody(stmt.Body) && !HasInlineIgnore(lines, stmt.StartLine, "ASG002") {
		msg := fmt.Sprintf("Function '%s' is an unimplemented stub (pass / ... / NotImplementedError).", stmt.Name)
		out = append(out, model.NewFinding("ASG002", relPath, stmt.StartLine, msg, LineSnippet(lines, stmt.StartLine), ""))
	}

	span := stmt.EndLine - stmt.StartLine + 1
	if !cfg.IsRuleDisabled("ASG005") && !HasInlineIgnore(lines, stmt.StartLine, "ASG005") {
		depth := maxPyNesting(stmt.Body, 0)
		if span > cfg.MaxFuncLines || depth > cfg.MaxNestingDepth {
			reason := fmt.Sprintf("nesting depth %d (limit %d)", depth, cfg.MaxNestingDepth)
			if span > cfg.MaxFuncLines {
				reason = fmt.Sprintf("%d lines (limit %d)", span, cfg.MaxFuncLines)
			}
			msg := fmt.Sprintf("Function '%s' exceeds complexity budget: %s.", stmt.Name, reason)
			out = append(out, model.NewFinding("ASG005", relPath, stmt.StartLine, msg, LineSnippet(lines, stmt.StartLine), ""))
		}
	}

	var fp *FunctionFingerprint
	if !isTestFile && !cfg.IsRuleDisabled("ASG008") && span >= cfg.MinDupFuncLines {
		fp = &FunctionFingerprint{
			RelPath:  relPath,
			FuncName: stmt.Name,
			Line:     stmt.StartLine,
			Span:     span,
			Digest:   fingerprintPyFunc(stmt),
			Snippet:  fmt.Sprintf("def %s(...)", stmt.Name),
		}
	}
	return out, fp
}

func hasAbstractPyDecorator(decs []string) bool {
	for _, d := range decs {
		if pyAbstractDecorators[d] {
			return true
		}
	}
	return false
}

func isPyStubBody(body []*pyStmt) bool {
	var real []*pyStmt
	for _, s := range body {
		if s.Kind == "simple" && len(s.Header) == 1 && s.Header[0].Kind == pyTokString {
			continue
		}
		real = append(real, s)
	}
	if len(real) != 1 || real[0].Kind != "simple" || len(real[0].Header) == 0 {
		return false
	}
	toks := real[0].Header
	if len(toks) == 1 && (toks[0].Val == "pass" || toks[0].Val == "...") {
		return true
	}
	if toks[0].Kind == pyTokKeyword && toks[0].Val == "raise" && len(toks) >= 2 {
		return toks[1].Kind == pyTokIdent && toks[1].Val == "NotImplementedError"
	}
	return false
}

func maxPyNesting(stmts []*pyStmt, depth int) int {
	deepest := depth
	for _, s := range stmts {
		if s.Kind == "def" || s.Kind == "class" {
			continue
		}
		next := depth
		switch s.Kind {
		case "if", "elif", "else", "for", "while", "try", "except", "finally", "with", "match":
			next = depth + 1
		}
		if next > deepest {
			deepest = next
		}
		if len(s.Body) > 0 {
			sub := maxPyNesting(s.Body, next)
			if sub > deepest {
				deepest = sub
			}
		}
	}
	return deepest
}

func fingerprintPyFunc(fn *pyStmt) string {
	var b strings.Builder
	fmt.Fprintf(&b, "pyfn(%s){", canonicalPyParams(fn.Header))
	body := fn.Body
	if len(body) > 0 && body[0].Kind == "simple" && len(body[0].Header) == 1 && body[0].Header[0].Kind == pyTokString {
		body = body[1:]
	}
	writeCanonicalPyStmts(&b, body)
	b.WriteByte('}')
	return HashCanonical(b.String())
}

func canonicalPyParams(header []pyToken) string {
	openIdx := -1
	for i, tok := range header {
		if tok.Kind == pyTokOp && tok.Val == "(" {
			openIdx = i
			break
		}
	}
	if openIdx < 0 {
		return "0"
	}
	depth := 0
	posArgs, hasVar, hasKw := 0, false, false
	inParam := false
	for i := openIdx + 1; i < len(header); i++ {
		tok := header[i]
		if tok.Kind == pyTokOp && tok.Val == "(" {
			depth++
			continue
		}
		if tok.Kind == pyTokOp && tok.Val == ")" {
			if depth == 0 {
				break
			}
			depth--
			continue
		}
		if depth > 0 {
			continue
		}
		if tok.Kind == pyTokOp && tok.Val == "," {
			inParam = false
			continue
		}
		if inParam {
			continue
		}
		if tok.Kind == pyTokOp && tok.Val == "**" {
			hasKw = true
			inParam = true
		} else if tok.Kind == pyTokOp && tok.Val == "*" {
			hasVar = true
			inParam = true
		} else if tok.Kind == pyTokIdent {
			posArgs++
			inParam = true
		}
	}
	return fmt.Sprintf("%d:%t:%t", posArgs, hasVar, hasKw)
}

func writeCanonicalPyStmts(b *strings.Builder, stmts []*pyStmt) {
	for _, s := range stmts {
		b.WriteString(s.Kind)
		b.WriteByte('[')
		for i, tok := range s.Header {
			if i > 0 {
				b.WriteByte(' ')
			}
			if tok.Kind == pyTokIdent {
				if i > 0 && s.Header[i-1].Kind == pyTokOp && s.Header[i-1].Val == "." {
					b.WriteString(tok.Val)
				} else {
					b.WriteString("_id")
				}
			} else {
				b.WriteString(tok.Val)
			}
		}
		b.WriteByte(']')
		if len(s.Body) > 0 {
			b.WriteByte('{')
			writeCanonicalPyStmts(b, s.Body)
			b.WriteByte('}')
		}
	}
}

func checkPyUnsafeCalls(tokens []pyToken, relPath string, lines []string, cfg *model.ScanConfig) []model.Finding {
	if cfg.IsRuleDisabled("ASG010") {
		return nil
	}
	var out []model.Finding
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if tok.Kind != pyTokIdent || i+1 >= len(tokens) || tokens[i+1].Kind != pyTokOp || tokens[i+1].Val != "(" {
			continue
		}
		if (tok.Val == "eval" || tok.Val == "exec") && !isPrevDotOrDef(tokens, i) {
			if !HasInlineIgnore(lines, tok.Line, "ASG010") {
				msg := fmt.Sprintf("Unsafe dynamic '%s()' execution call.", tok.Val)
				out = append(out, model.NewFinding("ASG010", relPath, tok.Line, msg, LineSnippet(lines, tok.Line), ""))
			}
			continue
		}
		if pySubprocessCalls[tok.Val] && isPrevDot(tokens, i) && callHasShellTrue(tokens, i+1) {
			if !HasInlineIgnore(lines, tok.Line, "ASG010") {
				msg := fmt.Sprintf("Subprocess call '%s(..., shell=True)' risks command injection.", tok.Val)
				out = append(out, model.NewFinding("ASG010", relPath, tok.Line, msg, LineSnippet(lines, tok.Line), ""))
			}
		}
	}
	return out
}

func isPrevDot(tokens []pyToken, idx int) bool {
	return idx > 0 && tokens[idx-1].Kind == pyTokOp && tokens[idx-1].Val == "."
}

func isPrevDotOrDef(tokens []pyToken, idx int) bool {
	if idx == 0 {
		return false
	}
	prev := tokens[idx-1]
	return (prev.Kind == pyTokOp && prev.Val == ".") || (prev.Kind == pyTokKeyword && prev.Val == "def")
}

func callHasShellTrue(tokens []pyToken, openParenIdx int) bool {
	depth := 0
	for i := openParenIdx; i < len(tokens); i++ {
		tok := tokens[i]
		if tok.Kind == pyTokOp && tok.Val == "(" {
			depth++
			continue
		}
		if tok.Kind == pyTokOp && tok.Val == ")" {
			depth--
			if depth <= 0 {
				return false
			}
			continue
		}
		if depth == 1 && tok.Kind == pyTokIdent && tok.Val == "shell" && i+2 < len(tokens) {
			if tokens[i+1].Kind == pyTokOp && tokens[i+1].Val == "=" &&
				tokens[i+2].Kind == pyTokKeyword && tokens[i+2].Val == "True" {
				return true
			}
		}
	}
	return false
}
