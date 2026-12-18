package analyzer

import (
	"strings"
	"unicode"
)

type pyTokKind int

const (
	pyTokIdent pyTokKind = iota
	pyTokKeyword
	pyTokString
	pyTokNumber
	pyTokOp
	pyTokNewline
	pyTokIndent
	pyTokDedent
	pyTokEOF
)

type pyToken struct {
	Kind pyTokKind
	Val  string
	Line int
}

type pyStmt struct {
	Kind       string
	Name       string
	Decorators []string
	Bases      []string
	Header     []pyToken
	Body       []*pyStmt
	StartLine  int
	EndLine    int
}

var pyKeywords = map[string]bool{
	"False": true, "None": true, "True": true, "and": true, "as": true, "assert": true,
	"async": true, "await": true, "break": true, "class": true, "continue": true, "def": true,
	"del": true, "elif": true, "else": true, "except": true, "finally": true, "for": true,
	"from": true, "global": true, "if": true, "import": true, "in": true, "is": true,
	"lambda": true, "match": true, "nonlocal": true, "not": true, "or": true, "pass": true,
	"raise": true, "return": true, "try": true, "while": true, "with": true, "yield": true,
}

type pyLexer struct {
	src        string
	pos        int
	line       int
	parenDepth int
	atLineHead bool
	indents    []int
	tokens     []pyToken
	comments   map[int]string
}

// ExtractPythonComments extracts real Python '#' comments while ignoring '#' inside string literals.
func ExtractPythonComments(source string) map[int]string {
	_, comments := lexPython(source)
	return comments
}

func lexPython(source string) ([]pyToken, map[int]string) {
	norm := strings.ReplaceAll(source, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	lx := &pyLexer{
		src:        norm,
		line:       1,
		atLineHead: true,
		indents:    []int{0},
		comments:   make(map[int]string),
	}
	lx.run()
	return lx.tokens, lx.comments
}

func (lx *pyLexer) run() {
	for lx.pos < len(lx.src) {
		if lx.atLineHead && lx.parenDepth == 0 {
			if lx.consumeLineLeading() {
				continue
			}
		}
		if lx.pos >= len(lx.src) {
			break
		}
		lx.scanNextToken()
	}
	if len(lx.tokens) > 0 && lx.tokens[len(lx.tokens)-1].Kind != pyTokNewline {
		lx.tokens = append(lx.tokens, pyToken{Kind: pyTokNewline, Line: lx.line})
	}
	for len(lx.indents) > 1 {
		lx.indents = lx.indents[:len(lx.indents)-1]
		lx.tokens = append(lx.tokens, pyToken{Kind: pyTokDedent, Line: lx.line})
	}
	lx.tokens = append(lx.tokens, pyToken{Kind: pyTokEOF, Line: lx.line})
}

func (lx *pyLexer) consumeLineLeading() bool {
	col := 0
	for lx.pos < len(lx.src) {
		ch := lx.src[lx.pos]
		if ch == ' ' {
			col++
			lx.pos++
		} else if ch == '\t' {
			col += 4
			lx.pos++
		} else {
			break
		}
	}
	if lx.pos >= len(lx.src) {
		return true
	}
	ch := lx.src[lx.pos]
	if ch == '\n' {
		lx.pos++
		lx.line++
		return true
	}
	if ch == '#' {
		lx.consumeComment()
		return true
	}
	lx.atLineHead = false
	lx.emitIndentChange(col)
	return false
}

func (lx *pyLexer) emitIndentChange(col int) {
	top := lx.indents[len(lx.indents)-1]
	if col > top {
		lx.indents = append(lx.indents, col)
		lx.tokens = append(lx.tokens, pyToken{Kind: pyTokIndent, Line: lx.line})
		return
	}
	for col < lx.indents[len(lx.indents)-1] && len(lx.indents) > 1 {
		lx.indents = lx.indents[:len(lx.indents)-1]
		lx.tokens = append(lx.tokens, pyToken{Kind: pyTokDedent, Line: lx.line})
	}
}

func (lx *pyLexer) consumeComment() {
	start := lx.pos
	line := lx.line
	for lx.pos < len(lx.src) && lx.src[lx.pos] != '\n' {
		lx.pos++
	}
	if _, exists := lx.comments[line]; !exists {
		lx.comments[line] = lx.src[start:lx.pos]
	}
	if lx.pos < len(lx.src) && lx.src[lx.pos] == '\n' {
		if lx.parenDepth == 0 && !lx.atLineHead {
			lx.tokens = append(lx.tokens, pyToken{Kind: pyTokNewline, Line: line})
			lx.atLineHead = true
		}
		lx.pos++
		lx.line++
	}
}

func (lx *pyLexer) scanNextToken() {
	ch := lx.src[lx.pos]
	switch ch {
	case ' ', '\t':
		lx.pos++
	case '\\':
		lx.pos++
		if lx.pos < len(lx.src) && lx.src[lx.pos] == '\n' {
			lx.pos++
			lx.line++
		}
	case '\n':
		if lx.parenDepth == 0 {
			lx.tokens = append(lx.tokens, pyToken{Kind: pyTokNewline, Line: lx.line})
			lx.atLineHead = true
		}
		lx.pos++
		lx.line++
	case '#':
		lx.consumeComment()
	case '\'', '"':
		lx.scanString(lx.pos)
	default:
		lx.scanWordNumberOrOp()
	}
}

func (lx *pyLexer) scanWordNumberOrOp() {
	ch := lx.src[lx.pos]
	if isStringPrefixStart(lx.src, lx.pos) {
		lx.scanPrefixedString()
		return
	}
	if isIdentStart(ch) {
		lx.scanIdent()
		return
	}
	if ch >= '0' && ch <= '9' {
		lx.scanNumber()
		return
	}
	lx.scanOperator()
}

func isStringPrefixStart(src string, pos int) bool {
	if pos >= len(src) {
		return false
	}
	for n := 2; n >= 1; n-- {
		if pos+n >= len(src) {
			continue
		}
		q := src[pos+n]
		if q != '\'' && q != '"' {
			continue
		}
		pref := strings.ToLower(src[pos : pos+n])
		switch pref {
		case "r", "b", "u", "f", "rb", "br", "rf", "fr":
			return true
		}
	}
	return false
}

func (lx *pyLexer) scanPrefixedString() {
	start := lx.pos
	for lx.pos < len(lx.src) && lx.src[lx.pos] != '\'' && lx.src[lx.pos] != '"' {
		lx.pos++
	}
	lx.scanString(start)
}

func (lx *pyLexer) scanString(start int) {
	line := lx.line
	q := lx.src[lx.pos]
	triple := lx.pos+2 < len(lx.src) && lx.src[lx.pos+1] == q && lx.src[lx.pos+2] == q
	if triple {
		lx.pos += 3
		for lx.pos < len(lx.src) {
			if lx.src[lx.pos] == '\\' && lx.pos+1 < len(lx.src) {
				if lx.src[lx.pos+1] == '\n' {
					lx.line++
				}
				lx.pos += 2
				continue
			}
			if lx.src[lx.pos] == '\n' {
				lx.line++
			}
			if lx.pos+2 < len(lx.src) && lx.src[lx.pos] == q && lx.src[lx.pos+1] == q && lx.src[lx.pos+2] == q {
				lx.pos += 3
				break
			}
			lx.pos++
		}
	} else {
		lx.pos++
		for lx.pos < len(lx.src) && lx.src[lx.pos] != '\n' {
			if lx.src[lx.pos] == '\\' && lx.pos+1 < len(lx.src) {
				lx.pos += 2
				continue
			}
			if lx.src[lx.pos] == q {
				lx.pos++
				break
			}
			lx.pos++
		}
	}
	lx.tokens = append(lx.tokens, pyToken{Kind: pyTokString, Val: lx.src[start:lx.pos], Line: line})
}

func (lx *pyLexer) scanIdent() {
	start := lx.pos
	line := lx.line
	for lx.pos < len(lx.src) && isIdentPart(lx.src[lx.pos]) {
		lx.pos++
	}
	val := lx.src[start:lx.pos]
	kind := pyTokIdent
	if pyKeywords[val] {
		kind = pyTokKeyword
	}
	lx.tokens = append(lx.tokens, pyToken{Kind: kind, Val: val, Line: line})
}

func (lx *pyLexer) scanNumber() {
	start := lx.pos
	line := lx.line
	for lx.pos < len(lx.src) {
		ch := lx.src[lx.pos]
		if (ch >= '0' && ch <= '9') || ch == '.' || ch == '_' || ch == 'x' || ch == 'X' ||
			ch == 'e' || ch == 'E' || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			lx.pos++
			continue
		}
		break
	}
	lx.tokens = append(lx.tokens, pyToken{Kind: pyTokNumber, Val: lx.src[start:lx.pos], Line: line})
}

func (lx *pyLexer) scanOperator() {
	line := lx.line
	if strings.HasPrefix(lx.src[lx.pos:], "...") {
		lx.pos += 3
		lx.tokens = append(lx.tokens, pyToken{Kind: pyTokOp, Val: "...", Line: line})
		return
	}
	if lx.pos+1 < len(lx.src) {
		two := lx.src[lx.pos : lx.pos+2]
		switch two {
		case "==", "!=", "<=", ">=", "+=", "-=", "*=", "/=", "//", "**", "->", ":=", "<<", ">>", "%=", "&=", "|=", "^=":
			lx.pos += 2
			lx.tokens = append(lx.tokens, pyToken{Kind: pyTokOp, Val: two, Line: line})
			return
		}
	}
	ch := lx.src[lx.pos]
	lx.pos++
	switch ch {
	case '(', '[', '{':
		lx.parenDepth++
	case ')', ']', '}':
		if lx.parenDepth > 0 {
			lx.parenDepth--
		}
	}
	lx.tokens = append(lx.tokens, pyToken{Kind: pyTokOp, Val: string(ch), Line: line})
}

func isIdentStart(ch byte) bool {
	return ch == '_' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch >= 0x80
}

func isIdentPart(ch byte) bool {
	return isIdentStart(ch) || (ch >= '0' && ch <= '9') || unicode.IsDigit(rune(ch))
}

type pyParser struct {
	tokens []pyToken
	idx    int
}

func parsePython(source string) ([]*pyStmt, map[int]string) {
	tokens, comments := lexPython(source)
	p := &pyParser{tokens: tokens}
	return p.parseBlock(false), comments
}

func (p *pyParser) peek() pyToken {
	if p.idx >= len(p.tokens) {
		return pyToken{Kind: pyTokEOF}
	}
	return p.tokens[p.idx]
}

func (p *pyParser) next() pyToken {
	tok := p.peek()
	if p.idx < len(p.tokens) {
		p.idx++
	}
	return tok
}

func (p *pyParser) parseBlock(expectDedent bool) []*pyStmt {
	var stmts []*pyStmt
	var pendingDecs []string

	for {
		tok := p.peek()
		if tok.Kind == pyTokEOF {
			break
		}
		if tok.Kind == pyTokNewline {
			p.next()
			continue
		}
		if tok.Kind == pyTokDedent {
			if expectDedent {
				p.next()
			}
			break
		}
		if tok.Kind == pyTokIndent {
			p.next()
			continue
		}
		if tok.Kind == pyTokOp && tok.Val == "@" {
			pendingDecs = append(pendingDecs, p.parseDecorator())
			continue
		}
		stmt := p.parseStmt(pendingDecs)
		pendingDecs = nil
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
	}
	return stmts
}

func (p *pyParser) parseDecorator() string {
	p.next() // consume '@'
	name := ""
	inCall := false
	for p.peek().Kind != pyTokNewline && p.peek().Kind != pyTokEOF {
		t := p.next()
		if t.Kind == pyTokOp && t.Val == "(" {
			inCall = true
		}
		if !inCall && (t.Kind == pyTokIdent || t.Kind == pyTokKeyword) {
			name = t.Val
		}
	}
	if p.peek().Kind == pyTokNewline {
		p.next()
	}
	return name
}

func (p *pyParser) parseStmt(decs []string) *pyStmt {
	lineTokens := p.consumeLogicalLine()
	if len(lineTokens) == 0 {
		return nil
	}

	startLine := lineTokens[0].Line
	endLine := lineTokens[len(lineTokens)-1].Line
	kind, headIdx := detectCompoundKind(lineTokens)
	if kind == "" {
		return &pyStmt{Kind: "simple", Header: lineTokens, StartLine: startLine, EndLine: endLine}
	}

	colonIdx := findTopLevelColon(lineTokens, headIdx)
	header := lineTokens
	var inlineTail []pyToken
	if colonIdx >= 0 {
		header = lineTokens[:colonIdx+1]
		inlineTail = lineTokens[colonIdx+1:]
	}

	stmt := &pyStmt{
		Kind:       kind,
		Decorators: decs,
		Header:     header,
		StartLine:  startLine,
		EndLine:    endLine,
	}
	if kind == "def" {
		stmt.Name = extractDefName(header)
	} else if kind == "class" {
		stmt.Name, stmt.Bases = extractClassMeta(header)
	}

	if len(inlineTail) > 0 {
		stmt.Body = []*pyStmt{{
			Kind:      "simple",
			Header:    inlineTail,
			StartLine: inlineTail[0].Line,
			EndLine:   inlineTail[len(inlineTail)-1].Line,
		}}
	} else if p.peek().Kind == pyTokIndent {
		p.next()
		stmt.Body = p.parseBlock(true)
	}

	if len(stmt.Body) > 0 {
		lastEnd := stmt.Body[len(stmt.Body)-1].EndLine
		if lastEnd > stmt.EndLine {
			stmt.EndLine = lastEnd
		}
	}
	return stmt
}

func (p *pyParser) consumeLogicalLine() []pyToken {
	var out []pyToken
	for {
		tok := p.peek()
		if tok.Kind == pyTokEOF || tok.Kind == pyTokDedent || tok.Kind == pyTokIndent {
			break
		}
		p.next()
		if tok.Kind == pyTokNewline {
			break
		}
		out = append(out, tok)
	}
	return out
}

func detectCompoundKind(tokens []pyToken) (string, int) {
	if len(tokens) == 0 {
		return "", 0
	}
	idx := 0
	if tokens[0].Kind == pyTokKeyword && tokens[0].Val == "async" && len(tokens) > 1 {
		idx = 1
	}
	if tokens[idx].Kind != pyTokKeyword {
		return "", 0
	}
	switch tokens[idx].Val {
	case "def", "class", "if", "elif", "else", "for", "while", "try", "except", "finally", "with", "match":
		if findTopLevelColon(tokens, idx) >= 0 {
			return tokens[idx].Val, idx
		}
	}
	return "", 0
}

func findTopLevelColon(tokens []pyToken, start int) int {
	depth := 0
	for i := start; i < len(tokens); i++ {
		if tokens[i].Kind != pyTokOp {
			continue
		}
		switch tokens[i].Val {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			if depth > 0 {
				depth--
			}
		case ":":
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func extractDefName(header []pyToken) string {
	for i, tok := range header {
		if tok.Kind == pyTokKeyword && tok.Val == "def" && i+1 < len(header) {
			return header[i+1].Val
		}
	}
	return ""
}

func extractClassMeta(header []pyToken) (string, []string) {
	name := ""
	var bases []string
	openIdx := -1
	for i, tok := range header {
		if tok.Kind == pyTokKeyword && tok.Val == "class" && i+1 < len(header) {
			name = header[i+1].Val
		}
		if tok.Kind == pyTokOp && tok.Val == "(" && openIdx < 0 {
			openIdx = i
		}
	}
	if openIdx < 0 {
		return name, nil
	}
	depth := 0
	curIdent := ""
	for i := openIdx + 1; i < len(header); i++ {
		tok := header[i]
		if tok.Kind == pyTokOp && tok.Val == "(" {
			depth++
			continue
		}
		if tok.Kind == pyTokOp && tok.Val == ")" {
			if depth == 0 {
				if curIdent != "" {
					bases = append(bases, curIdent)
				}
				break
			}
			depth--
			continue
		}
		if depth > 0 {
			continue
		}
		if tok.Kind == pyTokOp && tok.Val == "," {
			if curIdent != "" {
				bases = append(bases, curIdent)
				curIdent = ""
			}
		} else if tok.Kind == pyTokIdent {
			curIdent = tok.Val
		}
	}
	return name, bases
}
