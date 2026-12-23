package zenuml

import (
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/sequence"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Limits that keep hostile source from running long or deep.
const (
	maxTokens = 20000
	maxDepth  = 100
)

// starterID is the participant that sends a call with no sender at the top
// level. ZenUML draws such a call as coming from outside the diagram; it is
// drawn here as an actor with no name.
const starterID = "_starter"

// parser builds a sequence diagram from ZenUML tokens.
type parser struct {
	b       *sequence.Builder
	toks    []token
	pos     int
	title   string
	comment []string // the comment lines above the next message
	reply   bool     // @return or @reply came before the next message
	depth   int
}

// Parse builds a sequence diagram from ZenUML source.
func Parse(src string) (*sequence.Diagram, error) {
	toks := scan(src)
	i := 0
	for i < len(toks) && toks[i].kind != tokStmt {
		i++
	}
	if i == len(toks) || !isHeader(toks[i].text) {
		return nil, syntax.Errorf(1, 1, "expected 'zenuml' header")
	}
	if len(toks) > maxTokens {
		return nil, syntax.Errorf(1, 1, "too many statements")
	}
	p := &parser{b: sequence.NewBuilder(""), toks: toks, pos: i + 1}
	for p.pos < len(p.toks) {
		if _, err := p.block("", ""); err != nil {
			return nil, err
		}
		if p.pos < len(p.toks) && p.toks[p.pos].kind == tokClose {
			p.pos++ // a stray }
		}
	}
	d := p.b.Diagram()
	d.Title = p.title
	return d, nil
}

// isHeader reports whether text is the zenuml header line.
func isHeader(text string) bool {
	return strings.EqualFold(syntax.FirstWord(text), "zenuml")
}

// block reads statements up to the } that closes it, or the end. callee is
// the participant whose method the block is the body of, and caller is the
// participant that called it; both are "" at the top level. It reports
// whether the block returned to the caller.
func (p *parser) block(callee, caller string) (returned bool, err error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxDepth {
		return false, syntax.Errorf(p.line(), 1, "blocks are nested too deep")
	}
	for p.pos < len(p.toks) {
		t := p.toks[p.pos]
		switch t.kind {
		case tokClose:
			return returned, nil
		case tokComment:
			p.comment = append(p.comment, t.text)
			p.pos++
		case tokOpen:
			// A block with no statement before it: read it in place.
			p.pos++
			r, err := p.block(callee, caller)
			if err != nil {
				return false, err
			}
			p.skipClose()
			returned = returned || r
		case tokStmt:
			p.pos++
			r, err := p.statement(t, callee, caller)
			if err != nil {
				return false, err
			}
			returned = returned || r
		}
	}
	return returned, nil
}

// line is the line of the current token, or of the last one.
func (p *parser) line() int {
	if p.pos < len(p.toks) {
		return p.toks[p.pos].line
	}
	if len(p.toks) > 0 {
		return p.toks[len(p.toks)-1].line
	}
	return 1
}

// skipClose moves past a }, when the next token is one.
func (p *parser) skipClose() {
	if p.pos < len(p.toks) && p.toks[p.pos].kind == tokClose {
		p.pos++
	}
}

// opensBlock reports whether a { comes next, and moves past it.
func (p *parser) opensBlock() bool {
	if p.pos < len(p.toks) && p.toks[p.pos].kind == tokOpen {
		p.pos++
		return true
	}
	return false
}

// statement reads one statement in the body of callee.
func (p *parser) statement(t token, callee, caller string) (returned bool, err error) {
	text := t.text
	word := syntax.FirstWord(text)
	head := strings.ToLower(strings.TrimRight(strings.SplitN(word, "(", 2)[0], " "))
	switch {
	case strings.HasPrefix(text, "%%"):
		return false, nil
	case word == "title":
		p.title = strings.TrimSpace(strings.TrimPrefix(text, "title"))
		return false, nil
	case strings.EqualFold(text, "@return") || strings.EqualFold(text, "@reply"):
		p.reply = true
		return false, nil
	case word == "return":
		p.ret(strings.TrimSpace(strings.TrimPrefix(text, "return")), callee, caller)
		return true, nil
	case fragmentTab(head) != "":
		return p.fragment(head, text, callee, caller)
	}
	if arrow := index(text, "->"); arrow >= 0 && isAsync(text[arrow+2:]) {
		p.async(text[:arrow], text[arrow+2:], callee)
		return false, nil
	}
	if isCall(text) {
		return false, p.call(text, callee, t.line)
	}
	return false, p.declare(text, t.line)
}

// fragmentTab is the frame tab for a fragment keyword, or "".
func fragmentTab(kw string) string {
	switch kw {
	case "if":
		return "alt"
	case "while", "for", "foreach", "loop":
		return "loop"
	case "opt", "par", "try", "critical":
		return kw
	}
	return ""
}

// condition is the text inside the parentheses after a keyword, or "".
func condition(text string) string {
	open := strings.IndexByte(text, '(')
	shut := strings.LastIndexByte(text, ')')
	if open < 0 || shut < open {
		return ""
	}
	return strings.TrimSpace(text[open+1 : shut])
}

// fragment reads if/else, a loop, opt, par, try/catch/finally or critical,
// with the blocks that follow it.
func (p *parser) fragment(kw, text, callee, caller string) (returned bool, err error) {
	p.b.OpenFrame(fragmentTab(kw), condition(text))
	for {
		if !p.opensBlock() {
			return false, syntax.Errorf(p.line(), 1, "%s needs a { block }", kw)
		}
		r, err := p.block(callee, caller)
		if err != nil {
			return false, err
		}
		p.skipClose()
		returned = returned || r
		label, more := p.nextSection(kw)
		if !more {
			break
		}
		p.b.Section(label)
	}
	p.b.CloseFrame()
	return returned, nil
}

// nextSection reads an else, else if, catch or finally that continues the
// fragment kw, and returns the label of the section it starts.
func (p *parser) nextSection(kw string) (label string, ok bool) {
	if p.pos >= len(p.toks) || p.toks[p.pos].kind != tokStmt {
		return "", false
	}
	text := p.toks[p.pos].text
	word := strings.ToLower(strings.SplitN(syntax.FirstWord(text), "(", 2)[0])
	switch {
	case kw == "if" && word == "else":
		rest := strings.TrimSpace(text[len("else"):])
		label = "else"
		if strings.HasPrefix(strings.ToLower(rest), "if") {
			label = condition(rest)
		}
	case kw == "try" && (word == "catch" || word == "finally"):
		label = word
		if c := condition(text); c != "" {
			label += " " + c
		}
	default:
		return "", false
	}
	p.pos++
	return label, true
}

// index is the first i where sub starts in text outside quotes and
// parentheses, or -1.
func index(text, sub string) int {
	depth, quoted := 0, false
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '(':
			depth++
		case c == ')':
			depth = max(0, depth-1)
		case depth == 0 && strings.HasPrefix(text[i:], sub):
			return i
		}
	}
	return -1
}

// isAsync reports whether rest, the text after "->", is "To: text" rather
// than a call such as "A.method()".
func isAsync(rest string) bool {
	colon := index(rest, ":")
	if colon < 0 {
		return !strings.ContainsAny(rest, ".(")
	}
	return !strings.ContainsAny(rest[:colon], ".(")
}

// isCall reports whether text is a method call or a creation.
func isCall(text string) bool {
	return index(text, ".") >= 0 || index(text, "=") >= 0 || strings.HasPrefix(text, "new ") ||
		strings.Contains(text, "->") || strings.HasSuffix(text, ")")
}
