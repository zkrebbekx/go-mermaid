package architecture

import (
	"maps"
	"math"
	"slices"

	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

const (
	iconSize  = 80.0 // the side of a service icon
	cellGap   = 60.0 // the space between neighbouring grid cells
	groupPad  = 20.0 // the space inside a group's frame
	groupIcon = 24.0 // the side of a group's icon
	labelGap  = 6.0  // the space between an icon and its label
	maxLabelW = iconSize * 1.75
)

// box is an axis-aligned rectangle.
type box struct{ X, Y, W, H float64 }

// point is a position.
type point struct{ X, Y float64 }

// cell is a place in a grid.
type cell struct{ col, row int }

// link says that b goes at the cell of a moved by (dx, dy).
type link struct {
	a, b   *Node
	dx, dy int
}

// grid is the arrangement of the nodes of one group, or of the top level.
type grid struct {
	units []*Node
	cells map[*Node]cell
	colW  []float64
	rowH  []float64
}

// size is the width and height of g with its gaps.
func (g *grid) size() (w, h float64) {
	for _, c := range g.colW {
		w += c
	}
	for _, r := range g.rowH {
		h += r
	}
	if n := len(g.colW); n > 1 {
		w += cellGap * float64(n-1)
	}
	if n := len(g.rowH); n > 1 {
		h += cellGap * float64(n-1)
	}
	return w, h
}

// place is where one node is drawn.
type place struct {
	frame box      // the whole node: icon and label, or a group's frame
	icon  box      // a service's icon; a zero-size box at a junction
	lines []string // the wrapped title
}

// layout places every node of a diagram.
type layout struct {
	d     *Diagram
	face  svgutil.Face
	fs    float64
	headH float64          // the height of a group's title band
	at    map[*Node]*place //
	grids map[*Node]*grid  // by group; nil is the top level
	links map[*Node][]link // by group; nil is the top level
	w, h  float64          // the size of the whole layout
}

// arrange lays d out with its top-left corner at (x, y).
func arrange(d *Diagram, face svgutil.Face, fs, x, y float64) *layout {
	l := &layout{
		d: d, face: face, fs: fs, headH: math.Max(groupIcon, fs) + 12,
		at: map[*Node]*place{}, grids: map[*Node]*grid{}, links: map[*Node][]link{},
	}
	l.collectLinks()
	l.measure(nil, d.Roots)
	l.w, l.h = l.grids[nil].size()
	l.position(nil, x, y)
	return l
}

// collectLinks files each edge and align under the group whose grid it
// shapes: the deepest group that holds both ends.
func (l *layout) collectLinks() {
	// Aligns go first: a link placed earlier wins a contested cell.
	for _, a := range l.d.Aligns {
		dx, dy := 0, 1
		if a.Row {
			dx, dy = 1, 0
		}
		for i := 1; i < len(a.Nodes); i++ {
			l.addLink(a.Nodes[i-1], a.Nodes[i], dx, dy)
		}
	}
	for _, e := range l.d.Edges {
		dx, dy := offset(e.From.Side, e.To.Side)
		l.addLink(e.From.Node, e.To.Node, dx, dy)
	}
}

// offset is where an edge's sides put its far end, in grid steps from its
// near end. a:R -- L:b puts b to the right of a; a:R -- T:b puts b to the
// right of a and below it.
func offset(from, to Side) (dx, dy int) {
	switch {
	case from.horizontal() && to.horizontal():
		return from.dx(), 0
	case !from.horizontal() && !to.horizontal():
		return 0, from.dy()
	case from.horizontal():
		return from.dx(), -to.dy()
	default:
		return -to.dx(), from.dy()
	}
}

// addLink files a link between the units that hold a and b.
func (l *layout) addLink(a, b *Node, dx, dy int) {
	ca, cb := ancestry(a), ancestry(b)
	i := 0
	for i < len(ca) && i < len(cb) && ca[i] == cb[i] {
		i++
	}
	if i == len(ca) || i == len(cb) {
		return // a self-loop
	}
	var group *Node
	if i > 0 {
		group = ca[i-1]
	}
	l.links[group] = append(l.links[group], link{a: ca[i], b: cb[i], dx: dx, dy: dy})
}

// ancestry is n's groups, outermost first, then n.
func ancestry(n *Node) []*Node {
	var out []*Node
	for a := n; a != nil; a = a.Parent {
		out = append(out, a)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// measure sizes each unit of group, inner groups first, and builds the grid
// that holds them.
func (l *layout) measure(group *Node, units []*Node) {
	g := &grid{units: units, cells: cells(units, l.links[group])}
	for _, u := range units {
		p := &place{}
		l.at[u] = p
		switch u.Kind {
		case KindGroup:
			l.measure(u, u.Children)
			w, h := l.grids[u].size()
			p.frame = box{W: w + 2*groupPad, H: h + 2*groupPad + l.headH}
		case KindJunction:
			p.frame = box{H: iconSize}
		case KindService:
			p.lines = l.face.Wrap(u.Title, l.fs, maxLabelW)
			if u.Title == "" {
				p.lines = nil
			}
			w := math.Max(iconSize, l.face.LinesWidth(p.lines, l.fs))
			h := iconSize
			if len(p.lines) > 0 {
				h += labelGap + l.lineH()*float64(len(p.lines))
			}
			p.frame = box{W: w, H: h}
		}
		c := g.cells[u]
		g.colW = grow(g.colW, c.col, p.frame.W)
		g.rowH = grow(g.rowH, c.row, p.frame.H)
	}
	l.grids[group] = g
}

// lineH is the height of one label line.
func (l *layout) lineH() float64 { return l.fs * 1.25 }

// grow sets s[i] to the larger of s[i] and v, lengthening s as needed.
func grow(s []float64, i int, v float64) []float64 {
	for len(s) <= i {
		s = append(s, 0)
	}
	s[i] = math.Max(s[i], v)
	return s
}

// position sets the place of each unit of group, with the grid's top-left
// corner at (x, y), and then of the nodes inside each group.
func (l *layout) position(group *Node, x, y float64) {
	g := l.grids[group]
	colX, rowY := starts(g.colW, x), starts(g.rowH, y)
	for _, u := range g.units {
		c := g.cells[u]
		p := l.at[u]
		p.frame.X = colX[c.col] + (g.colW[c.col]-p.frame.W)/2
		p.frame.Y = rowY[c.row]
		switch u.Kind {
		case KindGroup:
			l.position(u, p.frame.X+groupPad, p.frame.Y+l.headH+groupPad)
		case KindJunction:
			p.icon = box{X: p.frame.X, Y: p.frame.Y + iconSize/2}
		case KindService:
			p.icon = box{X: p.frame.X + (p.frame.W-iconSize)/2, Y: p.frame.Y, W: iconSize, H: iconSize}
		}
	}
}

// starts is the start of each column or row, from origin, with gaps.
func starts(sizes []float64, origin float64) []float64 {
	out := make([]float64, len(sizes))
	at := origin
	for i, s := range sizes {
		out[i] = at
		at += s + cellGap
	}
	return out
}

// cells places units on a grid so each link's b is (dx, dy) from its a,
// as far as the links agree. Each connected set of units starts at the
// first of them in declaration order; the sets go side by side, left to
// right.
func cells(units []*Node, links []link) map[*Node]cell {
	adj := map[*Node][]link{}
	for _, k := range links {
		adj[k.a] = append(adj[k.a], k)
		adj[k.b] = append(adj[k.b], link{a: k.b, b: k.a, dx: -k.dx, dy: -k.dy})
	}
	out := map[*Node]cell{}
	nextCol := 0
	for _, u := range units {
		if _, done := out[u]; done {
			continue
		}
		comp := component(u, adj)
		minC, minR, maxC := math.MaxInt, math.MaxInt, math.MinInt
		for _, c := range comp {
			minC, minR, maxC = min(minC, c.col), min(minR, c.row), max(maxC, c.col)
		}
		for n, c := range comp {
			out[n] = cell{col: c.col - minC + nextCol, row: c.row - minR}
		}
		nextCol += maxC - minC + 1
	}
	return compact(out)
}

// compact renumbers the columns and rows that hold a unit as 0, 1, 2 …,
// so a cell skipped over leaves no empty column or row.
func compact(pos map[*Node]cell) map[*Node]cell {
	cols, rows := map[int]int{}, map[int]int{}
	for _, c := range pos {
		cols[c.col], rows[c.row] = 0, 0
	}
	rank := func(m map[int]int) {
		keys := slices.Sorted(maps.Keys(m))
		for i, k := range keys {
			m[k] = i
		}
	}
	rank(cols)
	rank(rows)
	for n, c := range pos {
		pos[n] = cell{col: cols[c.col], row: rows[c.row]}
	}
	return pos
}

// component places the units linked to start, breadth first.
func component(start *Node, adj map[*Node][]link) map[*Node]cell {
	pos := map[*Node]cell{start: {}}
	taken := map[cell]bool{{}: true}
	queue := []*Node{start}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, k := range adj[u] {
			if _, done := pos[k.b]; done {
				continue
			}
			c := free(pos[u], k.dx, k.dy, taken)
			pos[k.b], taken[c] = c, true
			queue = append(queue, k.b)
		}
	}
	return pos
}

// free is the cell for a unit linked to the unit at from by (dx, dy). When
// that cell is taken, it tries the cells beside it, nearest first, so that
// several units linked to one side of a unit fan out side by side, and then
// the cells one step further on. A diagonal link has no side, so it only
// goes further on.
func free(from cell, dx, dy int, taken map[cell]bool) cell {
	px, py := dy, dx // across the link
	if dx != 0 && dy != 0 {
		px, py = 0, 0
	}
	for dist := 1; ; dist++ {
		base := cell{col: from.col + dx*dist, row: from.row + dy*dist}
		if !taken[base] {
			return base
		}
		for s := 1; s <= dist*len(taken) && (px != 0 || py != 0); s++ {
			for _, sign := range [2]int{1, -1} {
				c := cell{col: base.col + px*s*sign, row: base.row + py*s*sign}
				if !taken[c] {
					return c
				}
			}
			if s >= len(taken) {
				break
			}
		}
	}
}
