// Package git parses and renders Mermaid gitGraph diagrams to SVG.
//
// Syntax:
//
//	gitGraph
//	   commit
//	   branch develop
//	   commit id: "x"
//	   checkout main
//	   merge develop tag: "v1"
package git

import (
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Commit is a point on a branch lane. Order is its global x position.
type Commit struct {
	Order  int
	Branch string
	ID     string
	Tag    string
	Merge  bool
}

// Branch is a lane in the graph.
type Branch struct {
	Name string
	Lane int
}

// Merge connects a source branch's tip to a merge commit.
type Merge struct {
	FromOrder int
	ToOrder   int
}

// Diagram is a parsed gitGraph.
type Diagram struct {
	Branches []*Branch
	Commits  []*Commit
	Merges   []*Merge
}

// Branch returns the lane index for a branch name (−1 if absent).
func (d *Diagram) lane(name string) int {
	for _, b := range d.Branches {
		if b.Name == name {
			return b.Lane
		}
	}
	return -1
}

// Parse builds a Diagram from gitGraph source.
func Parse(src string) (*Diagram, error) {
	g := &graphBuilder{
		d:         &Diagram{Branches: []*Branch{{Name: "main", Lane: 0}}},
		current:   "main",
		lastOrder: map[string]int{},
	}
	headerSeen := false
	for i, raw := range strings.Split(src, "\n") {
		lineNo := i + 1
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		if !headerSeen {
			if w := strings.TrimRight(strings.ToLower(firstWord(line)), ":"); w != "gitgraph" {
				return nil, syntax.Errorf(lineNo, 1, "expected 'gitGraph' header")
			}
			headerSeen = true
			continue
		}
		if !g.statement(line) {
			return nil, syntax.Errorf(lineNo, 1, "unrecognized statement %q", line)
		}
	}
	if !headerSeen {
		return nil, syntax.Errorf(1, 1, "expected 'gitGraph' header")
	}
	return g.d, nil
}

// graphBuilder holds the state of a parse: the checked-out branch and the
// next commit position.
type graphBuilder struct {
	d         *Diagram
	current   string         // the checked-out branch
	order     int            // the position of the next commit
	lastOrder map[string]int // branch -> tip commit order
}

// statement applies one statement. It reports false for an unknown one.
func (g *graphBuilder) statement(line string) bool {
	switch kw := firstWord(line); kw {
	case "commit", "cherry-pick":
		c := &Commit{Order: g.order, Branch: g.current}
		c.ID, c.Tag = commitMeta(line)
		g.addCommit(c)
	case "branch":
		// `branch dev order: 2` names the branch "dev"; the order operand
		// is a layout hint, not part of the name.
		name := firstWord(strings.TrimSpace(line[len("branch"):]))
		if name != "" && g.d.lane(name) < 0 {
			g.d.Branches = append(g.d.Branches, &Branch{Name: name, Lane: len(g.d.Branches)})
			g.current = name
		}
	case "checkout", "switch":
		if name := strings.TrimSpace(line[len(kw):]); g.d.lane(name) >= 0 {
			g.current = name
		}
	case "merge":
		from := firstWord(strings.TrimSpace(line[len("merge"):]))
		c := &Commit{Order: g.order, Branch: g.current, Merge: true}
		_, c.Tag = commitMeta(line)
		if src, ok := g.lastOrder[from]; ok {
			g.d.Merges = append(g.d.Merges, &Merge{FromOrder: src, ToOrder: g.order})
		}
		g.addCommit(c)
	default:
		return false
	}
	return true
}

// addCommit appends c on the current branch and advances the position.
func (g *graphBuilder) addCommit(c *Commit) {
	g.d.Commits = append(g.d.Commits, c)
	g.lastOrder[g.current] = g.order
	g.order++
}

// commitMeta extracts id: "..." and tag: "..." from a commit/merge line.
func commitMeta(line string) (id, tag string) {
	return quotedAfter(line, "id:"), quotedAfter(line, "tag:")
}

func quotedAfter(line, key string) string {
	_, after, ok := strings.Cut(line, key)
	if !ok {
		return ""
	}
	rest := after
	if q := strings.IndexByte(rest, '"'); q >= 0 {
		rest = rest[q+1:]
		if before, _, ok := strings.Cut(rest, "\""); ok {
			return before
		}
	}
	return ""
}

func firstWord(s string) string {
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}

func stripComment(s string) string {
	if before, _, ok := strings.Cut(s, "%%"); ok {
		return before
	}
	return s
}
