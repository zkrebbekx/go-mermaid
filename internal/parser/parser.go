// Package parser turns a token stream into a domain.Graph. It targets the
// flowchart grammar subset: a header (graph/flowchart + direction) followed
// by node and edge statements.
package parser

import (
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/domain"
	"github.com/zkrebbekx/go-mermaid/internal/lexer"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Parse builds a Graph from tokens produced by the lexer.
func Parse(toks []lexer.Token) (*domain.Graph, error) {
	p := &parser{toks: toks}
	return p.parse()
}

type parser struct {
	toks     []lexer.Token
	pos      int
	graph    *domain.Graph
	seen     map[string]*domain.Node
	subOf    map[string]bool // node IDs already claimed by a subgraph
	subStack []*domain.Subgraph
}

func (p *parser) parse() (*domain.Graph, error) {
	p.graph = &domain.Graph{Direction: domain.TopBottom}
	p.seen = map[string]*domain.Node{}
	p.subOf = map[string]bool{}

	p.skipNewlines()
	if err := p.parseHeader(); err != nil {
		return nil, err
	}

	for !p.at(lexer.EOF) {
		p.skipNewlines()
		if p.at(lexer.EOF) {
			break
		}
		if p.cur().Kind == lexer.Keyword && p.cur().Val == "subgraph" {
			p.parseSubgraph()
			continue
		}
		if p.cur().Kind == lexer.Keyword && p.cur().Val == "end" {
			p.next()
			if n := len(p.subStack); n > 0 {
				p.subStack = p.subStack[:n-1]
			}
			continue
		}
		if err := p.parseStatement(); err != nil {
			return nil, err
		}
	}
	return p.graph, nil
}

// parseSubgraph reads "subgraph [id] [\[title\]]" and pushes a subgraph that
// subsequent newly-declared nodes join until a matching "end".
func (p *parser) parseSubgraph() {
	p.next() // subgraph
	sg := &domain.Subgraph{}
	if p.at(lexer.Ident) || p.at(lexer.Text) {
		// A quoted title, as in `subgraph "Two words"`, doubles as the ID.
		sg.ID = p.cur().Val
		sg.Title = sg.ID
		p.next()
	}
	if p.at(lexer.ShapeOpen) {
		p.next()
		if p.at(lexer.Text) {
			sg.Title = p.cur().Val
			p.next()
		}
		if p.at(lexer.ShapeClose) {
			p.next()
		}
	}
	p.graph.Subgraphs = append(p.graph.Subgraphs, sg)
	p.subStack = append(p.subStack, sg)
}

func (p *parser) parseHeader() error {
	t := p.cur()
	if t.Kind != lexer.Keyword || (t.Val != "graph" && t.Val != "flowchart") {
		return p.errAt(t, "expected 'graph' or 'flowchart'")
	}
	p.next()
	if dir := p.cur(); dir.Kind == lexer.Ident {
		d, ok := direction(dir.Val)
		if !ok {
			return p.errAt(dir, "unknown direction %q", dir.Val)
		}
		p.graph.Direction = d
		p.next()
	}
	if !p.at(lexer.Newline) && !p.at(lexer.EOF) {
		return p.errAt(p.cur(), "expected end of header line")
	}
	return nil
}

// parseStatement parses a chain like A[x] --> B -->|label| C.
func (p *parser) parseStatement() error {
	from, err := p.parseNodeList()
	if err != nil {
		return err
	}
	for p.at(lexer.Arrow) {
		opener := p.cur()
		p.next()
		label, arrowTok, err := p.parseEdgeLabel(opener)
		if err != nil {
			return err
		}
		to, err := p.parseNodeList()
		if err != nil {
			return err
		}
		// `A & B --> C & D` links every node on the left to every node on
		// the right, so the lists form a small cross product.
		for _, f := range from {
			for _, t := range to {
				p.graph.Edges = append(p.graph.Edges, &domain.Edge{
					From:  f.ID,
					To:    t.ID,
					Label: label,
					Arrow: arrowKind(arrowTok.Val),
					Head:  headOf(arrowTok.Val),
					Tail:  tailOf(opener.Val),
				})
			}
		}
		from = to
	}
	return nil
}

// parseEdgeLabel reads the label of the link that opener starts, in the
// pipe form (-->|text|) or the middle form (-- text -->). It returns the
// connector that sets the line style and the head: the second connector in
// the middle form, otherwise opener.
func (p *parser) parseEdgeLabel(opener lexer.Token) (label string, arrow lexer.Token, err error) {
	if p.at(lexer.Pipe) {
		label, err = p.parsePipeLabel()
		return label, opener, err
	}
	if !opensLabel(opener.Val) {
		return "", opener, nil
	}
	// Possible middle-form label: A -- text --> B / A == t ==> B.
	saved := p.pos
	var words []string
	for p.at(lexer.Ident) || p.at(lexer.Text) {
		words = append(words, p.cur().Val)
		p.next()
	}
	if len(words) == 0 || !p.at(lexer.Arrow) {
		p.pos = saved // not middle-form; treat as a normal link
		return "", opener, nil
	}
	arrow = p.cur()
	p.next()
	return strings.Join(words, " "), arrow, nil
}

// parsePipeLabel reads |text| after a connector.
func (p *parser) parsePipeLabel() (string, error) {
	p.next()
	if !p.at(lexer.Text) {
		return "", p.errAt(p.cur(), "expected edge label text")
	}
	label := p.cur().Val
	p.next()
	if !p.at(lexer.Pipe) {
		return "", p.errAt(p.cur(), "expected closing '|'")
	}
	p.next()
	return label, nil
}

// parseNodeList reads one or more node references joined by "&". Mermaid uses
// it to link several nodes at once, as in `A --> B & C`.
func (p *parser) parseNodeList() ([]*domain.Node, error) {
	first, err := p.parseNodeRef()
	if err != nil {
		return nil, err
	}
	nodes := []*domain.Node{first}
	for p.at(lexer.Amp) {
		p.next()
		n, err := p.parseNodeRef()
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// parseNodeRef parses an identifier with an optional shape+label, registering
// the node (or merging the label into a previously seen node).
func (p *parser) parseNodeRef() (*domain.Node, error) {
	idTok := p.cur()
	if idTok.Kind != lexer.Ident {
		return nil, p.errAt(idTok, "expected node identifier")
	}
	p.next()

	node := p.seen[idTok.Val]
	if node == nil {
		node = &domain.Node{ID: idTok.Val, Label: idTok.Val, Shape: domain.ShapeRect}
		p.seen[idTok.Val] = node
		p.graph.Nodes = append(p.graph.Nodes, node)
	}
	// Assign membership to the innermost subgraph the node appears in, even if
	// it was declared earlier outside; claim it once so it lands in one cluster.
	if n := len(p.subStack); n > 0 && !p.subOf[node.ID] {
		top := p.subStack[n-1]
		top.NodeIDs = append(top.NodeIDs, node.ID)
		p.subOf[node.ID] = true
	}

	if p.at(lexer.ShapeOpen) {
		open := p.cur().Val
		p.next()
		if !p.at(lexer.Text) {
			return nil, p.errAt(p.cur(), "expected shape label")
		}
		node.Label = p.cur().Val
		p.next()
		if !p.at(lexer.ShapeClose) {
			return nil, p.errAt(p.cur(), "expected closing shape delimiter")
		}
		node.Shape = shapeKind(open, p.cur().Val)
		p.next()
	}
	return node, nil
}

// --- token cursor helpers ---

func (p *parser) cur() lexer.Token     { return p.toks[p.pos] }
func (p *parser) at(k lexer.Kind) bool { return p.toks[p.pos].Kind == k }

func (p *parser) next() {
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
}

func (p *parser) skipNewlines() {
	for p.at(lexer.Newline) {
		p.next()
	}
}

func (p *parser) errAt(t lexer.Token, format string, args ...any) error {
	return syntax.Errorf(t.Line, t.Col, format, args...)
}

// --- mappings ---

func direction(s string) (domain.Direction, bool) {
	switch strings.ToUpper(s) {
	case "TD", "TB":
		return domain.TopBottom, true
	case "BT":
		return domain.BottomTop, true
	case "LR":
		return domain.LeftRight, true
	case "RL":
		return domain.RightLeft, true
	}
	return "", false
}

func shapeKind(open, closer string) domain.Shape {
	switch open {
	case "(":
		return domain.ShapeRound
	case "([":
		return domain.ShapeStadium
	case "((":
		return domain.ShapeCircle
	case "{":
		return domain.ShapeDiamond
	case "{{":
		return domain.ShapeHexagon
	case "[[":
		return domain.ShapeSubroutine
	case "[(":
		return domain.ShapeCylinder
	case "[/":
		if closer == "\\]" {
			return domain.ShapeTrapezoid
		}
		return domain.ShapeParallelogram
	case "[\\":
		if closer == "/]" {
			return domain.ShapeTrapezoidAlt
		}
		return domain.ShapeParallelogramAlt
	default:
		return domain.ShapeRect
	}
}

// opensLabel reports whether a connector can open a middle-form label. As in
// Mermaid, only "--", "==" and "-." can, optionally after a tail head, so
// A --- B --> C stays a chain of two links.
func opensLabel(s string) bool {
	if len(s) == 3 && strings.ContainsRune("xo<", rune(s[0])) {
		s = s[1:]
	}
	return s == "--" || s == "==" || s == "-."
}

// headOf returns the marker at the target end of a connector such as --x.
func headOf(s string) domain.Head {
	return markerOf(s[len(s)-1], '>')
}

// tailOf returns the marker at the source end of a connector such as o--o.
func tailOf(s string) domain.Head {
	return markerOf(s[0], '<')
}

func markerOf(c, arrow byte) domain.Head {
	switch c {
	case arrow:
		return domain.HeadArrow
	case 'x':
		return domain.HeadCross
	case 'o':
		return domain.HeadCircle
	}
	return domain.HeadNone
}

func arrowKind(s string) domain.Arrow {
	switch {
	case strings.Contains(s, "~"):
		return domain.ArrowInvisible
	case strings.Contains(s, "."):
		return domain.ArrowDotted
	case strings.Contains(s, "="):
		return domain.ArrowThick
	case !strings.Contains(s, ">"):
		return domain.ArrowOpen
	default:
		return domain.ArrowNormal
	}
}
