// Package treemap renders Mermaid treemap diagrams: a hierarchy of named
// sections whose leaves carry values, drawn as nested rectangles whose
// areas follow the values.
package treemap

import (
	"math"
	"strconv"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/cssval"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// maxNodes caps the nodes one diagram may hold, so hostile source cannot
// make the layout run for long.
const maxNodes = 5000

// Node is a section, which holds other nodes, or a leaf, which holds a
// value. A section's value is the sum of its children's values.
type Node struct {
	Name     string
	Value    float64
	Class    string // the classDef applied with :::, or ""
	Children []*Node
	indent   int
}

// Diagram is a parsed treemap.
type Diagram struct {
	Title     string
	Roots     []*Node
	ClassDefs map[string]cssval.Style
}

// parser holds the state of one Parse.
type parser struct {
	d     *Diagram
	stack []*Node // the open sections, outermost first
	count int
}

// Parse builds a Diagram from treemap source. A node is a quoted name on a
// line of its own; a leaf adds ": value". Indentation sets the nesting: a
// node belongs to the nearest node above it that is indented less.
func Parse(src string) (*Diagram, error) {
	p := &parser{d: &Diagram{ClassDefs: map[string]cssval.Style{}}}
	header := false
	for i, raw := range strings.Split(src, "\n") {
		line := strings.TrimRight(raw, " \t\r")
		text := strings.TrimSpace(line)
		if text == "" || strings.HasPrefix(text, "%%") {
			continue
		}
		if !header {
			if w := strings.ToLower(syntax.FirstWord(text)); w != "treemap" && w != "treemap-beta" {
				return nil, syntax.Errorf(i+1, 1, "expected 'treemap' header")
			}
			header = true
			continue
		}
		if err := p.statement(line, text, i+1); err != nil {
			return nil, err
		}
	}
	if !header {
		return nil, syntax.Errorf(1, 1, "expected 'treemap' header")
	}
	for _, r := range p.d.Roots {
		sum(r)
	}
	return p.d, nil
}

// statement reads one line after the header.
func (p *parser) statement(line, text string, lineNo int) error {
	switch syntax.FirstWord(text) {
	case "title":
		p.d.Title = strings.TrimSpace(strings.TrimPrefix(text, "title"))
		return nil
	case "classDef":
		rest := strings.TrimSpace(strings.TrimPrefix(text, "classDef"))
		name := syntax.FirstWord(rest)
		decls := strings.TrimSuffix(strings.TrimSpace(rest[len(name):]), ";")
		if name == "" {
			return syntax.Errorf(lineNo, 1, "classDef needs a name")
		}
		p.d.ClassDefs[name] = cssval.Parse(decls)
		return nil
	}
	n, err := parseNode(text, lineNo)
	if err != nil {
		return err
	}
	p.count++
	if p.count > maxNodes {
		return syntax.Errorf(lineNo, 1, "too many nodes")
	}
	n.indent = indentOf(line)
	p.place(n)
	return nil
}

// place adds n under the nearest open section indented less than n.
func (p *parser) place(n *Node) {
	for len(p.stack) > 0 && p.stack[len(p.stack)-1].indent >= n.indent {
		p.stack = p.stack[:len(p.stack)-1]
	}
	if len(p.stack) == 0 {
		p.d.Roots = append(p.d.Roots, n)
	} else {
		top := p.stack[len(p.stack)-1]
		top.Children = append(top.Children, n)
	}
	p.stack = append(p.stack, n)
}

// indentOf counts the leading blanks of line, a tab as four.
func indentOf(line string) int {
	n := 0
	for _, r := range line {
		switch r {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

// parseNode reads `"Name"`, `"Name": 12` or either with `:::class`.
func parseNode(text string, lineNo int) (*Node, error) {
	if !strings.HasPrefix(text, `"`) {
		return nil, syntax.Errorf(lineNo, 1, "expected a quoted name, got %q", clip(text))
	}
	end := strings.IndexByte(text[1:], '"')
	if end < 0 {
		return nil, syntax.Errorf(lineNo, 1, "unclosed quote in %q", clip(text))
	}
	n := &Node{Name: text[1 : end+1]}
	rest := strings.TrimSpace(text[end+2:])
	if before, class, ok := strings.Cut(rest, ":::"); ok {
		n.Class = strings.TrimSpace(class)
		rest = strings.TrimSpace(before)
	}
	if rest == "" {
		return n, nil
	}
	num, ok := strings.CutPrefix(rest, ":")
	if !ok {
		return nil, syntax.Errorf(lineNo, 1, "unexpected %q after the name", clip(rest))
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
	if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, syntax.Errorf(lineNo, 1, "value %q is not a number of 0 or more", clip(strings.TrimSpace(num)))
	}
	n.Value = v
	return n, nil
}

// sum sets each section's value to the sum of its children's values.
func sum(n *Node) float64 {
	if len(n.Children) == 0 {
		return n.Value
	}
	total := 0.0
	for _, c := range n.Children {
		total += sum(c)
	}
	n.Value = total
	return total
}

func clip(s string) string {
	r := []rune(s)
	if len(r) > 30 {
		return string(r[:30]) + "…"
	}
	return s
}
