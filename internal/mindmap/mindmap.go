// Package mindmap parses and renders Mermaid mindmaps to SVG using an
// indentation-based hierarchy drawn as a left-to-right tree.
//
// Syntax:
//
//	mindmap
//	  root((Root))
//	    Origins
//	      Long history
//	    Tools
package mindmap

import (
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Node is a mindmap node with children.
type Node struct {
	Text     string
	Depth    int
	Children []*Node

	X float64
	Y float64
}

// Diagram is a parsed mindmap.
type Diagram struct {
	Root *Node
}

// Parse builds a Diagram from mindmap source using leading-space indentation.
func Parse(src string) (*Diagram, error) {
	var t tree
	headerSeen := false
	for i, raw := range strings.Split(src, "\n") {
		lineNo := i + 1
		if strings.TrimSpace(stripComment(raw)) == "" {
			continue
		}
		if !headerSeen {
			if strings.TrimSpace(raw) != "mindmap" {
				return nil, syntax.Errorf(lineNo, 1, "expected 'mindmap' header")
			}
			headerSeen = true
			continue
		}
		indent := leadingSpaces(raw)
		trimmed := strings.TrimSpace(stripComment(raw))
		// ::icon(...) and :::className decorate the node above them. Without
		// this they became child nodes labelled with the decoration text.
		if strings.HasPrefix(trimmed, "::") {
			continue
		}
		t.add(&Node{Text: cleanText(trimmed)}, indent)
	}
	if !headerSeen {
		return nil, syntax.Errorf(1, 1, "expected 'mindmap' header")
	}
	if t.root == nil {
		return nil, syntax.Errorf(1, 1, "mindmap has no root node")
	}
	return &Diagram{Root: t.root}, nil
}

// tree builds the node hierarchy from indentation.
type tree struct {
	root  *Node
	stack []frame // the open ancestors of the next node, outermost first
}

type frame struct {
	node   *Node
	indent int
}

// add places n under the nearest open node that is indented less.
func (t *tree) add(n *Node, indent int) {
	for len(t.stack) > 0 && t.stack[len(t.stack)-1].indent >= indent {
		t.stack = t.stack[:len(t.stack)-1]
	}
	switch {
	case len(t.stack) > 0:
		parent := t.stack[len(t.stack)-1].node
		n.Depth = parent.Depth + 1
		parent.Children = append(parent.Children, n)
	case t.root == nil:
		t.root = n
	default:
		// Additional roots attach under the first root.
		t.root.Children = append(t.root.Children, n)
	}
	t.stack = append(t.stack, frame{node: n, indent: indent})
}

// cleanText extracts a node's display text from an optional shape, e.g.
// "root((Ideas))" -> "Ideas", "id[Text]" -> "Text", "Plain" -> "Plain".
func cleanText(s string) string {
	for _, pair := range [][2]string{{"((", "))"}, {"{{", "}}"}, {"([", "])"}, {"[", "]"}, {"(", ")"}, {"{", "}"}} {
		open, closer := pair[0], pair[1]
		if !strings.HasSuffix(s, closer) {
			continue
		}
		i := strings.Index(s, open)
		if i >= 0 && i+len(open) <= len(s)-len(closer) {
			return strings.TrimSpace(s[i+len(open) : len(s)-len(closer)])
		}
	}
	return s
}

func leadingSpaces(s string) int {
	n := 0
	for _, r := range s {
		switch r {
		case ' ':
			n++
		case '\t':
			n += 2
		default:
			return n
		}
	}
	return n
}

func stripComment(s string) string {
	if before, _, ok := strings.Cut(s, "%%"); ok {
		return before
	}
	return s
}
