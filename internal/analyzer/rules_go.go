package analyzer

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

var bareNolintRe = regexp.MustCompile(`^//\s*nolint(?:\s|$)`)

// AnalyzeGoAST performs compiler-grade Go AST static analysis using go/parser and go/ast.
func AnalyzeGoAST(relPath, source string, cfg *model.ScanConfig, isTestFile bool) ([]model.Finding, []FunctionFingerprint) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, relPath, source, parser.ParseComments)
	if err != nil {
		return nil, nil
	}

	lines := SplitLines(source)
	var findings []model.Finding
	var fingerprints []FunctionFingerprint

	if !isTestFile && !cfg.IsRuleDisabled("ASG006") {
		findings = append(findings, checkGoBareNolint(fset, file, relPath, lines)...)
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.IfStmt:
			if f, ok := checkGoEmptyErrIf(fset, node, relPath, lines, cfg); ok {
				findings = append(findings, f)
			}
		case *ast.DeferStmt:
			if f, ok := checkGoSilentRecover(fset, node, relPath, lines, cfg); ok {
				findings = append(findings, f)
			}
		case *ast.FuncDecl:
			fnFindings, fp := checkGoFuncDecl(fset, node, relPath, lines, cfg, isTestFile)
			findings = append(findings, fnFindings...)
			if fp != nil {
				fingerprints = append(fingerprints, *fp)
			}
		case *ast.CallExpr:
			if !isTestFile {
				findings = append(findings, checkGoCallExpr(fset, node, relPath, lines, cfg)...)
			}
		}
		return true
	})

	return findings, fingerprints
}

func checkGoBareNolint(fset *token.FileSet, file *ast.File, relPath string, lines []string) []model.Finding {
	var out []model.Finding
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			if !bareNolintRe.MatchString(c.Text) {
				continue
			}
			lineno := fset.Position(c.Pos()).Line
			if HasInlineIgnore(lines, lineno, "ASG006") {
				continue
			}
			out = append(out, model.NewFinding(
				"ASG006", relPath, lineno,
				"Unscoped '//nolint' directive missing specific linter name (use '//nolint:<linter>').",
				LineSnippet(lines, lineno), "",
			))
		}
	}
	return out
}

func checkGoEmptyErrIf(
	fset *token.FileSet,
	node *ast.IfStmt,
	relPath string,
	lines []string,
	cfg *model.ScanConfig,
) (model.Finding, bool) {
	if cfg.IsRuleDisabled("ASG001") || node.Else != nil || node.Body == nil || len(node.Body.List) > 0 {
		return model.Finding{}, false
	}
	if !condChecksErr(node.Cond) {
		return model.Finding{}, false
	}
	lineno := fset.Position(node.Pos()).Line
	if HasInlineIgnore(lines, lineno, "ASG001") {
		return model.Finding{}, false
	}
	return model.NewFinding(
		"ASG001", relPath, lineno,
		"Empty 'if err != nil {}' block silently swallows error without handling or logging.",
		LineSnippet(lines, lineno), "",
	), true
}

func condChecksErr(expr ast.Expr) bool {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return false
	}
	return (isErrIdent(bin.X) && isNilIdent(bin.Y)) || (isErrIdent(bin.Y) && isNilIdent(bin.X))
}

func isErrIdent(expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	return id.Name == "err" || strings.HasSuffix(id.Name, "Err")
}

func isNilIdent(expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == "nil"
}

func checkGoSilentRecover(
	fset *token.FileSet,
	node *ast.DeferStmt,
	relPath string,
	lines []string,
	cfg *model.ScanConfig,
) (model.Finding, bool) {
	if cfg.IsRuleDisabled("ASG001") || node.Call == nil {
		return model.Finding{}, false
	}
	lit, ok := node.Call.Fun.(*ast.FuncLit)
	if !ok || lit.Body == nil || len(lit.Body.List) != 1 {
		return model.Finding{}, false
	}
	exprStmt, ok := lit.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return model.Finding{}, false
	}
	call, ok := exprStmt.X.(*ast.CallExpr)
	if !ok {
		return model.Finding{}, false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok || id.Name != "recover" {
		return model.Finding{}, false
	}
	lineno := fset.Position(node.Pos()).Line
	if HasInlineIgnore(lines, lineno, "ASG001") {
		return model.Finding{}, false
	}
	return model.NewFinding(
		"ASG001", relPath, lineno,
		"Deferred recover() discards panics silently without logging or propagating.",
		LineSnippet(lines, lineno), "",
	), true
}

func checkGoFuncDecl(
	fset *token.FileSet,
	fn *ast.FuncDecl,
	relPath string,
	lines []string,
	cfg *model.ScanConfig,
	isTestFile bool,
) ([]model.Finding, *FunctionFingerprint) {
	if fn.Body == nil {
		return nil, nil
	}
	startLine := fset.Position(fn.Pos()).Line
	endLine := fset.Position(fn.End()).Line
	span := endLine - startLine + 1
	var out []model.Finding

	if !isTestFile && !cfg.IsRuleDisabled("ASG002") && isGoStubFunc(fn) && !HasInlineIgnore(lines, startLine, "ASG002") {
		msg := fmt.Sprintf("Function '%s' is an unimplemented stub (empty body or panic TODO).", fn.Name.Name)
		out = append(out, model.NewFinding("ASG002", relPath, startLine, msg, LineSnippet(lines, startLine), ""))
	}

	if !cfg.IsRuleDisabled("ASG005") && !HasInlineIgnore(lines, startLine, "ASG005") {
		depth := maxGoNesting(fn.Body, 0)
		if span > cfg.MaxFuncLines || depth > cfg.MaxNestingDepth {
			reason := fmt.Sprintf("nesting depth %d (limit %d)", depth, cfg.MaxNestingDepth)
			if span > cfg.MaxFuncLines {
				reason = fmt.Sprintf("%d lines (limit %d)", span, cfg.MaxFuncLines)
			}
			msg := fmt.Sprintf("Function '%s' exceeds complexity budget: %s.", fn.Name.Name, reason)
			out = append(out, model.NewFinding("ASG005", relPath, startLine, msg, LineSnippet(lines, startLine), ""))
		}
	}

	var fp *FunctionFingerprint
	if !isTestFile && !cfg.IsRuleDisabled("ASG008") && span >= cfg.MinDupFuncLines {
		digest := fingerprintGoFunc(fn)
		fp = &FunctionFingerprint{
			RelPath:  relPath,
			FuncName: fn.Name.Name,
			Line:     startLine,
			Span:     span,
			Digest:   digest,
			Snippet:  fmt.Sprintf("func %s(...)", fn.Name.Name),
		}
	}
	return out, fp
}

func isGoStubFunc(fn *ast.FuncDecl) bool {
	stmts := fn.Body.List
	if len(stmts) == 0 {
		return fn.Recv == nil && fn.Name.IsExported()
	}
	if len(stmts) != 1 {
		return false
	}
	exprStmt, ok := stmts[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := exprStmt.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok || id.Name != "panic" {
		return false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	text, err := strconv.Unquote(lit.Value)
	if err != nil {
		return false
	}
	low := strings.ToLower(text)
	return strings.Contains(low, "not implemented") || strings.Contains(low, "unimplemented") || strings.Contains(low, "todo")
}

func maxGoNesting(node ast.Node, depth int) int {
	if node == nil {
		return depth
	}
	deepest := depth
	switch n := node.(type) {
	case *ast.FuncLit:
		return depth
	case *ast.BlockStmt:
		for _, stmt := range n.List {
			deepest = maxInt(deepest, maxGoNesting(stmt, depth))
		}
	case *ast.IfStmt:
		next := depth + 1
		deepest = maxInt(deepest, maxGoNesting(n.Body, next))
		if elseIf, ok := n.Else.(*ast.IfStmt); ok {
			deepest = maxInt(deepest, maxGoNesting(elseIf, depth))
		} else if n.Else != nil {
			deepest = maxInt(deepest, maxGoNesting(n.Else, next))
		}
	case *ast.ForStmt:
		deepest = maxInt(deepest, maxGoNesting(n.Body, depth+1))
	case *ast.RangeStmt:
		deepest = maxInt(deepest, maxGoNesting(n.Body, depth+1))
	case *ast.SwitchStmt:
		deepest = maxInt(deepest, maxGoNesting(n.Body, depth+1))
	case *ast.TypeSwitchStmt:
		deepest = maxInt(deepest, maxGoNesting(n.Body, depth+1))
	case *ast.SelectStmt:
		deepest = maxInt(deepest, maxGoNesting(n.Body, depth+1))
	case *ast.CaseClause:
		for _, stmt := range n.Body {
			deepest = maxInt(deepest, maxGoNesting(stmt, depth))
		}
	case *ast.CommClause:
		for _, stmt := range n.Body {
			deepest = maxInt(deepest, maxGoNesting(stmt, depth))
		}
	case *ast.LabeledStmt:
		deepest = maxInt(deepest, maxGoNesting(n.Stmt, depth))
	}
	return deepest
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func checkGoCallExpr(
	fset *token.FileSet,
	call *ast.CallExpr,
	relPath string,
	lines []string,
	cfg *model.ScanConfig,
) []model.Finding {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	lineno := fset.Position(call.Pos()).Line
	var out []model.Finding

	if !cfg.IsRuleDisabled("ASG007") && !HasInlineIgnore(lines, lineno, "ASG007") {
		if isGoDebugPrint(sel, call.Args) {
			out = append(out, model.NewFinding(
				"ASG007", relPath, lineno,
				"Leftover Go DEBUG print statement.",
				LineSnippet(lines, lineno), "",
			))
		}
	}

	if !cfg.IsRuleDisabled("ASG010") && !HasInlineIgnore(lines, lineno, "ASG010") {
		if isGoUnsafeShellExec(sel, call.Args) {
			out = append(out, model.NewFinding(
				"ASG010", relPath, lineno,
				"Unsafe dynamic shell command via exec.Command('sh'/'bash', '-c', ...).",
				LineSnippet(lines, lineno), "",
			))
		}
	}
	return out
}

func isGoDebugPrint(sel *ast.SelectorExpr, args []ast.Expr) bool {
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || (pkg.Name != "fmt" && pkg.Name != "log") {
		return false
	}
	if !strings.HasPrefix(sel.Sel.Name, "Print") || len(args) == 0 {
		return false
	}
	lit, ok := args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	text, err := strconv.Unquote(lit.Value)
	return err == nil && strings.HasPrefix(text, "DEBUG")
}

func isGoUnsafeShellExec(sel *ast.SelectorExpr, args []ast.Expr) bool {
	offset := 0
	switch sel.Sel.Name {
	case "Command":
		offset = 0
	case "CommandContext":
		offset = 1
	default:
		return false
	}
	if len(args) < offset+3 {
		return false
	}
	shellBin, ok1 := unquoteGoString(args[offset])
	shellFlag, ok2 := unquoteGoString(args[offset+1])
	if !ok1 || !ok2 {
		return false
	}
	isShell := shellBin == "sh" || shellBin == "bash" || shellBin == "/bin/sh" || shellBin == "/bin/bash"
	isCmdFlag := shellFlag == "-c" || (shellBin == "cmd" && strings.EqualFold(shellFlag, "/c"))
	if !isShell && !(shellBin == "cmd" && isCmdFlag) {
		return false
	}
	if isShell && !isCmdFlag {
		return false
	}
	_, isStaticLiteral := unquoteGoString(args[offset+2])
	return !isStaticLiteral
}

func unquoteGoString(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	val, err := strconv.Unquote(lit.Value)
	return val, err == nil
}

func fingerprintGoFunc(fn *ast.FuncDecl) string {
	var b strings.Builder
	paramCount := 0
	if fn.Type.Params != nil {
		for _, field := range fn.Type.Params.List {
			if len(field.Names) == 0 {
				paramCount++
			} else {
				paramCount += len(field.Names)
			}
		}
	}
	fmt.Fprintf(&b, "fn(%d){", paramCount)

	selIdents := make(map[*ast.Ident]bool)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			selIdents[sel.Sel] = true
		}
		return true
	})

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if n == nil {
			b.WriteByte(')')
			return false
		}
		writeCanonicalGoToken(&b, n, selIdents)
		return true
	})
	b.WriteByte('}')
	return HashCanonical(b.String())
}

func writeCanonicalGoToken(b *strings.Builder, n ast.Node, selIdents map[*ast.Ident]bool) {
	switch x := n.(type) {
	case *ast.Ident:
		if selIdents[x] {
			fmt.Fprintf(b, "(.%s", x.Name)
		} else {
			b.WriteString("(_id")
		}
	case *ast.BasicLit:
		fmt.Fprintf(b, "(lit:%s:%s", x.Kind.String(), x.Value)
	case *ast.BinaryExpr:
		fmt.Fprintf(b, "(bin:%s", x.Op.String())
	case *ast.UnaryExpr:
		fmt.Fprintf(b, "(un:%s", x.Op.String())
	case *ast.AssignStmt:
		fmt.Fprintf(b, "(asgn:%s", x.Tok.String())
	case *ast.BranchStmt:
		fmt.Fprintf(b, "(br:%s", x.Tok.String())
	case *ast.IncDecStmt:
		fmt.Fprintf(b, "(inc:%s", x.Tok.String())
	default:
		fmt.Fprintf(b, "(%T", n)
	}
}
