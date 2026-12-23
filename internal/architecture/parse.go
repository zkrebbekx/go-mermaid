// Package architecture renders Mermaid architecture diagrams: services and
// junctions, nested in groups, joined by edges that name the side of each
// end.
package architecture

import (
	"regexp"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Limits that keep hostile source from making the layout run for long.
const (
	maxNodes = 1000
	maxEdges = 5000
)

// Kind is what a node is.
type Kind int

// The node kinds.
const (
	KindService Kind = iota
	KindJunction
	KindGroup
)

// Side is the side of a node that an edge attaches to: one of L, R, T or B.
type Side byte

// horizontal reports whether s is L or R.
func (s Side) horizontal() bool { return s == 'L' || s == 'R' }

// dx is the outward x direction of s: +1 for R, -1 for L, else 0.
func (s Side) dx() int {
	switch s {
	case 'R':
		return 1
	case 'L':
		return -1
	}
	return 0
}

// dy is the outward y direction of s: +1 for B, -1 for T, else 0.
func (s Side) dy() int {
	switch s {
	case 'B':
		return 1
	case 'T':
		return -1
	}
	return 0
}

// Node is a service, a junction or a group.
type Node struct {
	ID       string
	Kind     Kind
	Icon     string
	Title    string
	ParentID string
	Parent   *Node
	Children []*Node // for a group, in declaration order
}

// End is one end of an edge.
type End struct {
	Node  *Node
	Side  Side
	Group bool // the {group} modifier: attach to the node's group instead
	Arrow bool
}

// Edge joins two services or junctions.
type Edge struct {
	From, To End
	Label    string
}

// Align asks for nodes to share a row or a column, in the given order.
type Align struct {
	Row   bool
	Nodes []*Node
}

// Diagram is a parsed architecture diagram.
type Diagram struct {
	Title  string
	Nodes  []*Node // every node, in declaration order
	Roots  []*Node // the nodes with no group, in declaration order
	Edges  []Edge
	Aligns []Align
	byID   map[string]*Node
}

var (
	declRe = regexp.MustCompile(`^(service|group)\s+([\w-]+)\s*(?:\(([^)]*)\))?\s*(?:\[([^\]]*)\])?\s*(?:\s+in\s+([\w-]+))?$`)
	juncRe = regexp.MustCompile(`^junction\s+([\w-]+)(?:\s+in\s+([\w-]+))?$`)
	edgeRe = regexp.MustCompile(`^([\w-]+)(\{group\})?\s*:\s*([LRTB])\s*(<)?(?:--|-\[([^\]]*)\]-)(>)?\s*([LRTB])\s*:\s*([\w-]+)(\{group\})?$`)
)

// edge is an edge as written, before its ids are resolved.
type edge struct {
	line         int
	from, to     string
	fromG, toG   bool
	fromS, toS   Side
	fromAr, toAr bool
	label        string
	alignRow     bool
	alignMembers []string
	isAlign      bool
}

// parser holds the state of one Parse.
type parser struct {
	d     *Diagram
	edges []edge
}

// Parse builds a Diagram from architecture source.
func Parse(src string) (*Diagram, error) {
	p := &parser{d: &Diagram{byID: map[string]*Node{}}}
	header := false
	for i, raw := range strings.Split(src, "\n") {
		text := strings.TrimSpace(syntax.StripComment(raw))
		if text == "" {
			continue
		}
		if !header {
			if w := strings.ToLower(syntax.FirstWord(text)); w != "architecture-beta" && w != "architecture" {
				return nil, syntax.Errorf(i+1, 1, "expected 'architecture-beta' header")
			}
			header = true
			continue
		}
		if err := p.statement(text, i+1); err != nil {
			return nil, err
		}
	}
	if !header {
		return nil, syntax.Errorf(1, 1, "expected 'architecture-beta' header")
	}
	if err := p.link(); err != nil {
		return nil, err
	}
	return p.d, nil
}

// statement reads one line after the header.
func (p *parser) statement(text string, line int) error {
	switch syntax.FirstWord(text) {
	case "title":
		p.d.Title = strings.TrimSpace(strings.TrimPrefix(text, "title"))
		return nil
	case "service", "group":
		m := declRe.FindStringSubmatch(text)
		if m == nil {
			return syntax.Errorf(line, 1, "bad %s: %q", syntax.FirstWord(text), clip(text))
		}
		kind := KindService
		if m[1] == "group" {
			kind = KindGroup
		}
		return p.add(&Node{ID: m[2], Kind: kind, Icon: strings.TrimSpace(m[3]), Title: unquote(m[4]), ParentID: m[5]}, line)
	case "junction":
		m := juncRe.FindStringSubmatch(text)
		if m == nil {
			return syntax.Errorf(line, 1, "bad junction: %q", clip(text))
		}
		return p.add(&Node{ID: m[1], Kind: KindJunction, ParentID: m[2]}, line)
	case "align":
		return p.align(text, line)
	}
	return p.edge(text, line)
}

// add records a declared node.
func (p *parser) add(n *Node, line int) error {
	if _, dup := p.d.byID[n.ID]; dup {
		return syntax.Errorf(line, 1, "%q is declared twice", n.ID)
	}
	if len(p.d.Nodes) >= maxNodes {
		return syntax.Errorf(line, 1, "too many nodes")
	}
	p.d.byID[n.ID] = n
	p.d.Nodes = append(p.d.Nodes, n)
	return nil
}

// align reads `align row a b c` or `align column a b c`.
func (p *parser) align(text string, line int) error {
	f := strings.Fields(text)
	if len(f) < 4 || (f[1] != "row" && f[1] != "column") {
		return syntax.Errorf(line, 1, "align needs row or column and two or more ids")
	}
	p.edges = append(p.edges, edge{line: line, isAlign: true, alignRow: f[1] == "row", alignMembers: f[2:]})
	return nil
}

// edge reads `a:R -- L:b` with optional arrows, label and {group}.
func (p *parser) edge(text string, line int) error {
	m := edgeRe.FindStringSubmatch(text)
	if m == nil {
		return syntax.Errorf(line, 1, "unknown statement %q", clip(text))
	}
	if len(p.edges) >= maxEdges {
		return syntax.Errorf(line, 1, "too many edges")
	}
	p.edges = append(p.edges, edge{
		line: line, from: m[1], fromG: m[2] != "", fromS: Side(m[3][0]), fromAr: m[4] != "",
		label: strings.TrimSpace(unquote(m[5])), toAr: m[6] != "", toS: Side(m[7][0]), to: m[8], toG: m[9] != "",
	})
	return nil
}

// link resolves parents, edges and aligns once every node is known.
func (p *parser) link() error {
	for _, n := range p.d.Nodes {
		if err := p.setParent(n); err != nil {
			return err
		}
	}
	for _, e := range p.edges {
		if err := p.resolve(e); err != nil {
			return err
		}
	}
	return nil
}

// setParent puts n in its group, or in the roots.
func (p *parser) setParent(n *Node) error {
	if n.ParentID == "" {
		p.d.Roots = append(p.d.Roots, n)
		return nil
	}
	g, ok := p.d.byID[n.ParentID]
	if !ok || g.Kind != KindGroup {
		return syntax.Errorf(1, 1, "%q is in %q, which is not a group", n.ID, n.ParentID)
	}
	// A walk longer than the node count has gone round a cycle.
	steps := 0
	for a := g; a != nil; a = p.d.byID[a.ParentID] {
		if a == n || steps > len(p.d.Nodes) {
			return syntax.Errorf(1, 1, "group %q is inside itself", a.ID)
		}
		steps++
	}
	n.Parent = g
	g.Children = append(g.Children, n)
	return nil
}

// resolve turns a written edge or align into one with nodes.
func (p *parser) resolve(e edge) error {
	if e.isAlign {
		a := Align{Row: e.alignRow}
		for _, id := range e.alignMembers {
			n, err := p.endpoint(id, e.line)
			if err != nil {
				return err
			}
			a.Nodes = append(a.Nodes, n)
		}
		p.d.Aligns = append(p.d.Aligns, a)
		return nil
	}
	from, err := p.endpoint(e.from, e.line)
	if err != nil {
		return err
	}
	to, err := p.endpoint(e.to, e.line)
	if err != nil {
		return err
	}
	p.d.Edges = append(p.d.Edges, Edge{
		From:  End{Node: from, Side: e.fromS, Group: e.fromG && from.Parent != nil, Arrow: e.fromAr},
		To:    End{Node: to, Side: e.toS, Group: e.toG && to.Parent != nil, Arrow: e.toAr},
		Label: e.label,
	})
	return nil
}

// endpoint returns the service or junction id names.
func (p *parser) endpoint(id string, line int) (*Node, error) {
	n, ok := p.d.byID[id]
	if !ok {
		return nil, syntax.Errorf(line, 1, "%q is not declared", id)
	}
	if n.Kind == KindGroup {
		return nil, syntax.Errorf(line, 1, "%q is a group: an edge joins services and junctions", id)
	}
	return n, nil
}

// unquote strips one pair of double quotes.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func clip(s string) string {
	r := []rune(s)
	if len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return s
}
