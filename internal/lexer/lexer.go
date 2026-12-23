// Package lexer turns Mermaid flowchart source into a flat token stream.
// It captures shape and edge-label text as single Text tokens so the
// parser can stay grammar-focused.
package lexer

import (
	"strings"
	"unicode"

	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Lex scans src and returns its tokens, always terminated by an EOF token.
func Lex(src string) ([]Token, error) {
	l := &lexer{src: []rune(src), line: 1, col: 1}
	return l.run()
}

type lexer struct {
	src  []rune
	pos  int
	line int
	col  int
}

// isKeyword reports whether an identifier is a flowchart keyword.
func isKeyword(s string) bool {
	switch s {
	case "graph", "flowchart", "subgraph", "end":
		return true
	default:
		return false
	}
}

func (l *lexer) run() ([]Token, error) {
	var toks []Token
	for l.pos < len(l.src) {
		r := l.src[l.pos]
		switch {
		case r == '\n':
			toks = append(toks, l.emit(Newline, "\n"))
			l.advance()
		case r == ';':
			// Statement separator, equivalent to a newline.
			toks = append(toks, l.emit(Newline, ";"))
			l.advance()
		case r == '\r':
			l.advance()
		case r == ' ' || r == '\t':
			l.advance()
		case r == '%' && l.peek(1) == '%':
			l.skipComment() // %% line comment
		case r == '&':
			toks = append(toks, l.emit(Amp, "&"))
			l.advance()
		case r == '|':
			tok, err := l.lexPipeLabel()
			if err != nil {
				return nil, err
			}
			toks = append(toks, tok...)
		case r == '#' && l.entityLen() > 0:
			// An entity code such as #quot; is one word of label text. The
			// renderer decodes it; its ; does not end the statement.
			n, line, col := l.entityLen(), l.line, l.col
			text := string(l.src[l.pos : l.pos+n])
			for range n {
				l.advance()
			}
			toks = append(toks, Token{Kind: Text, Val: text, Line: line, Col: col})
		case r == '"':
			tok, err := l.lexQuoted()
			if err != nil {
				return nil, err
			}
			toks = append(toks, tok)
		case isShapeOpen(r):
			tok, err := l.lexShape()
			if err != nil {
				return nil, err
			}
			toks = append(toks, tok...)
		case isConnectorRune(r), isHeadRune(r) && l.startsLink(toks):
			toks = append(toks, l.lexArrow())
		case isIdentRune(r):
			toks = append(toks, l.lexIdent())
		default:
			return nil, syntax.Errorf(l.line, l.col, "unexpected character %q", string(r))
		}
	}
	toks = append(toks, Token{Kind: EOF, Line: l.line, Col: l.col})
	return toks, nil
}

func (l *lexer) lexIdent() Token {
	start, col := l.pos, l.col
	for l.pos < len(l.src) {
		r := l.src[l.pos]
		if isIdentRune(r) {
			l.advance()
			continue
		}
		// A single hyphen or dot joins an identifier, as in "node-1" and
		// "a.b", but only when a word character follows. That keeps the
		// connectors "-->" and "-.->" out of the identifier.
		if (r == '-' || r == '.') && l.pos+1 < len(l.src) && isIdentRune(l.src[l.pos+1]) {
			l.advance()
			continue
		}
		break
	}
	val := string(l.src[start:l.pos])
	k := Ident
	if isKeyword(val) {
		k = Keyword
	}
	return Token{Kind: k, Val: val, Line: l.line, Col: col}
}

// lexArrow consumes a maximal run of connector runes (e.g. -->, -.->, ==>),
// with a cross or circle head on either end (x--x, --o).
func (l *lexer) lexArrow() Token {
	start, col := l.pos, l.col
	if isHeadRune(l.src[l.pos]) {
		l.advance()
	}
	run := l.pos
	for l.pos < len(l.src) && isConnectorRune(l.src[l.pos]) {
		l.advance()
	}
	if l.pos-run >= 2 && l.endsLink() {
		l.advance()
	}
	return Token{Kind: Arrow, Val: string(l.src[start:l.pos]), Line: l.line, Col: col}
}

// startsLink reports whether the x or o at pos is the tail of a link, as in
// A x--x B, rather than a node ID. It must follow a node, after a space, and
// lead straight into "--", "==" or "-.", so x-1 and A & x --> B keep their
// node x.
func (l *lexer) startsLink(toks []Token) bool {
	if len(toks) == 0 || l.pos == 0 || (l.src[l.pos-1] != ' ' && l.src[l.pos-1] != '\t') {
		return false
	}
	if k := toks[len(toks)-1].Kind; k != Ident && k != ShapeClose {
		return false
	}
	a, b := l.peek(1), l.peek(2)
	return (a == '-' && (b == '-' || b == '.')) || (a == '=' && b == '=')
}

// endsLink reports whether the x or o at pos is the head of the link just
// lexed, as in --x. The link must end in a line rune and the head must not
// run on into a word, so A --- ops keeps its node and A --oops stays a node
// called oops.
func (l *lexer) endsLink() bool {
	if l.pos >= len(l.src) || !isHeadRune(l.src[l.pos]) {
		return false
	}
	if prev := l.src[l.pos-1]; prev != '-' && prev != '=' {
		return false
	}
	next := l.peek(1)
	return !isIdentRune(next) && !isConnectorRune(next)
}

// lexShape captures a node shape: opener, inner text, closer. Some openers
// admit more than one closer (e.g. "[/" closes with "/]" for a parallelogram
// or "\]" for a trapezoid); the first matching closer wins.
func (l *lexer) lexShape() ([]Token, error) {
	col := l.col
	open := l.readOpener()
	candidates := shapeClosers(open)
	start := l.pos
	if err := l.skipQuotedText(col); err != nil {
		return nil, err
	}
	var closer string
	for l.pos < len(l.src) {
		if l.src[l.pos] == '\n' {
			return nil, syntax.Errorf(l.line, col, "unterminated shape %q", open)
		}
		if m := l.matchCloser(candidates); m != "" {
			closer = m
			break
		}
		l.advance()
	}
	if closer == "" {
		return nil, syntax.Errorf(l.line, col, "unterminated shape %q", open)
	}
	text := strings.TrimSpace(string(l.src[start:l.pos]))
	textCol := col + len([]rune(open))
	for range closer {
		l.advance()
	}
	return []Token{
		{Kind: ShapeOpen, Val: open, Line: l.line, Col: col},
		{Kind: Text, Val: stripQuotes(text), Line: l.line, Col: textCol},
		{Kind: ShapeClose, Val: closer, Line: l.line, Col: l.col},
	}, nil
}

// skipQuotedText moves past a "quoted" label that starts after blanks at
// the current position, so a delimiter inside the quotes, as in B("f(x)"),
// stays text. It does nothing when no quote comes first. col is the column
// of the construct, for the error.
func (l *lexer) skipQuotedText(col int) error {
	i := l.pos
	for i < len(l.src) && (l.src[i] == ' ' || l.src[i] == '\t') {
		i++
	}
	if i >= len(l.src) || l.src[i] != '"' {
		return nil
	}
	for l.pos <= i {
		l.advance()
	}
	for l.pos < len(l.src) && l.src[l.pos] != '"' {
		if l.src[l.pos] == '\n' {
			return syntax.Errorf(l.line, col, "unterminated string")
		}
		l.advance()
	}
	if l.pos >= len(l.src) {
		return syntax.Errorf(l.line, col, "unterminated string")
	}
	l.advance() // closing "
	return nil
}

// matchCloser returns the candidate closer present at the current position.
func (l *lexer) matchCloser(candidates []string) string {
	for _, c := range candidates {
		if l.hasPrefix(c) {
			return c
		}
	}
	return ""
}

// lexPipeLabel captures |text| used for inline edge labels.
func (l *lexer) lexPipeLabel() ([]Token, error) {
	col := l.col
	l.advance() // opening |
	start := l.pos
	if err := l.skipQuotedText(col); err != nil {
		return nil, err
	}
	for l.pos < len(l.src) && l.src[l.pos] != '|' {
		if l.src[l.pos] == '\n' {
			return nil, syntax.Errorf(l.line, col, "unterminated label")
		}
		l.advance()
	}
	if l.pos >= len(l.src) {
		return nil, syntax.Errorf(l.line, col, "unterminated label")
	}
	text := strings.TrimSpace(string(l.src[start:l.pos]))
	l.advance() // closing |
	return []Token{
		{Kind: Pipe, Val: "|", Line: l.line, Col: col},
		{Kind: Text, Val: stripQuotes(text), Line: l.line, Col: col + 1},
		{Kind: Pipe, Val: "|", Line: l.line, Col: l.col - 1},
	}, nil
}

// entityLen returns the length of the entity code, such as #quot; or #35;,
// that starts at pos, or 0 if there is none.
func (l *lexer) entityLen() int {
	i := l.pos + 1
	for i < len(l.src) && isIdentRune(l.src[i]) {
		i++
	}
	if i == l.pos+1 || i >= len(l.src) || l.src[i] != ';' {
		return 0
	}
	return i + 1 - l.pos
}

// lexQuoted captures a "quoted string" outside a shape or pipe label, as in
// the middle-form edge label A -- "text" --> B. Delimiters inside the quotes,
// such as parentheses, are kept as text.
func (l *lexer) lexQuoted() (Token, error) {
	line, col := l.line, l.col
	l.advance() // opening "
	start := l.pos
	for l.pos < len(l.src) && l.src[l.pos] != '"' {
		if l.src[l.pos] == '\n' {
			return Token{}, syntax.Errorf(line, col, "unterminated string")
		}
		l.advance()
	}
	if l.pos >= len(l.src) {
		return Token{}, syntax.Errorf(line, col, "unterminated string")
	}
	text := string(l.src[start:l.pos])
	l.advance() // closing "
	return Token{Kind: Text, Val: text, Line: line, Col: col}, nil
}

// shapeOpeners lists opening delimiters, longest first so the longest match
// at a position wins (e.g. "[[" before "[").
func shapeOpeners() [10]string {
	return [...]string{"[[", "[(", "[/", "[\\", "([", "((", "{{", "[", "(", "{"}
}

// shapeClosers returns the candidate closing delimiters for an opener.
func shapeClosers(open string) []string {
	switch open {
	case "[[":
		return []string{"]]"}
	case "[(":
		return []string{")]"}
	case "[/":
		return []string{"/]", "\\]"} // parallelogram or trapezoid
	case "[\\":
		return []string{"\\]", "/]"} // parallelogram-alt or trapezoid-alt
	case "([":
		return []string{"])"}
	case "((":
		return []string{"))"}
	case "{{":
		return []string{"}}"}
	case "[":
		return []string{"]"}
	case "(":
		return []string{")"}
	case "{":
		return []string{"}"}
	default:
		return nil
	}
}

// readOpener consumes the longest valid opening delimiter at pos.
func (l *lexer) readOpener() string {
	for _, o := range shapeOpeners() {
		if l.hasPrefix(o) {
			for range o {
				l.advance()
			}
			return o
		}
	}
	o := string(l.src[l.pos])
	l.advance()
	return o
}

func (l *lexer) skipComment() {
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		l.advance()
	}
}

func (l *lexer) hasPrefix(s string) bool {
	rs := []rune(s)
	if l.pos+len(rs) > len(l.src) {
		return false
	}
	for i, r := range rs {
		if l.src[l.pos+i] != r {
			return false
		}
	}
	return true
}

func (l *lexer) peek(n int) rune {
	if l.pos+n >= len(l.src) {
		return 0
	}
	return l.src[l.pos+n]
}

func (l *lexer) advance() {
	if l.pos < len(l.src) && l.src[l.pos] == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	l.pos++
}

func (l *lexer) emit(k Kind, v string) Token {
	return Token{Kind: k, Val: v, Line: l.line, Col: l.col}
}

func isShapeOpen(r rune) bool { return r == '[' || r == '(' || r == '{' }

func isConnectorRune(r rune) bool {
	switch r {
	case '-', '.', '=', '>', '<', '~':
		return true
	}
	return false
}

// isHeadRune reports whether r can be a cross or circle link head.
func isHeadRune(r rune) bool { return r == 'x' || r == 'o' }

func isIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func stripQuotes(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
