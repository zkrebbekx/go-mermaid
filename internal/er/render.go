package er

import (
	"fmt"
	"math"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/curve"
	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/domain"
	"github.com/zkrebbekx/go-mermaid/internal/layout"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

const (
	maxLabelW = 200.0
	selfLoop  = 56.0 // how far a relationship of an entity to itself bulges
)

type metrics struct {
	face                     svgutil.Face
	fs, cellPad, headH, rowH float64
}

// renderer holds what one Render works over.
type renderer struct {
	d      *Diagram
	o      diagram.Options
	m      metrics
	dir    domain.Direction
	vert   bool
	cols   map[*Entity][]float64
	edgeOf []*domain.Edge
}

// drawnRel is a relationship ready to draw: its line, and its label's
// lines and centre.
type drawnRel struct {
	r      *Relationship
	sh     curve.Shape
	lx, ly float64
	lines  []string
}

// Render parses and renders ER diagram source to SVG.
func Render(src string, o diagram.Options) ([]byte, error) {
	d, err := Parse(src)
	if err != nil {
		return nil, err
	}
	fs := o.FontSize
	if fs <= 0 {
		fs = 14
	}
	dir := domain.DirectionOf(d.Direction)
	r := &renderer{
		d: d, o: o, dir: dir, vert: dir == domain.TopBottom || dir == domain.BottomTop,
		m:      metrics{face: svgutil.FaceFor(o.FontFace), fs: fs, cellPad: fs * 0.6, headH: fs * 2.3, rowH: fs * 1.9},
		cols:   map[*Entity][]float64{},
		edgeOf: make([]*domain.Edge, len(d.Relationships)),
	}
	g, res, err := r.layout()
	if err != nil {
		return nil, err
	}
	return r.svg(g, res), nil
}

// labelLines wraps a relationship label for its box.
func (r *renderer) labelLines(label string) []string {
	return r.m.face.Wrap(label, r.m.fs*0.9, maxLabelW)
}

// loopRoom returns, for each entity with a relationship to itself, the room
// the layout keeps beside its box for the loop and the loop's label.
func (r *renderer) loopRoom() map[string]float64 {
	room := map[string]float64{}
	for _, rel := range r.d.Relationships {
		if rel.From != rel.To {
			continue
		}
		tw, th := textSize(r.m.face, r.labelLines(rel.Label), r.m.fs*0.9)
		if !r.vert {
			tw = th
		}
		room[rel.From] = max(room[rel.From], selfLoop+tw+12)
	}
	return room
}

// graph builds the layout graph: one node for each entity, grown by its
// loop room, and one edge for each relationship between two entities. It
// returns each entity's own size too.
func (r *renderer) graph(room map[string]float64) (g *domain.Graph, own map[string]domain.Size) {
	g = &domain.Graph{Direction: r.dir}
	own = map[string]domain.Size{}
	for _, e := range r.d.Entities {
		w, h, c := entitySize(e, r.m)
		r.cols[e] = c
		own[e.Name] = domain.Size{W: w, H: h}
		sz := domain.Size{W: w, H: h}
		if r.vert {
			sz.W += room[e.Name]
		} else {
			sz.H += room[e.Name]
		}
		g.Nodes = append(g.Nodes, &domain.Node{ID: e.Name, Label: " ", Shape: domain.ShapeRect, Size: sz})
	}
	for i, rel := range r.d.Relationships {
		if rel.From == rel.To {
			continue
		}
		e := &domain.Edge{From: rel.From, To: rel.To}
		if rel.Label != "" {
			e.Label = strings.Join(r.labelLines(rel.Label), "\n")
		}
		r.edgeOf[i] = e
		g.Edges = append(g.Edges, e)
	}
	return g, own
}

// rankSep returns the gap between ranks. Each line holds a glyph at both
// ends and its label between them; across the page the label's width is
// what needs the room.
func (r *renderer) rankSep() float64 {
	sep := 96.0
	if r.vert {
		return sep
	}
	for _, rel := range r.d.Relationships {
		tw, _ := textSize(r.m.face, r.labelLines(rel.Label), r.m.fs*0.9)
		sep = max(sep, tw+80)
	}
	return sep
}

// layout lays the entities out, gives each looped box back its own size,
// and spreads the line ends along each box side.
func (r *renderer) layout() (*domain.Graph, *layout.Result, error) {
	room := r.loopRoom()
	g, own := r.graph(room)
	res, err := layout.Compute(g, layout.Options{NodeSep: 50, RankSep: r.rankSep(), FontSize: r.m.fs * 0.9, FontFace: r.o.FontFace})
	if err != nil {
		return nil, nil, err
	}
	for _, n := range g.Nodes {
		if room[n.ID] != 0 {
			r.shrink(g, n, own[n.ID])
		}
	}
	spreadEnds(g, r.edgeOf)
	return g, res, nil
}

// shrink gives node n back its own size rs after the layout placed it with
// room for its loop, and moves the line ends that met it onto the box.
func (r *renderer) shrink(g *domain.Graph, n *domain.Node, rs domain.Size) {
	if !r.vert {
		// The room was added above the box.
		n.Pos.Y += n.Size.H - rs.H
	}
	for _, e := range g.Edges {
		if len(e.Points) < 2 {
			continue
		}
		if e.From == n.ID {
			r.moveEnd(e, 0, n, rs)
		}
		if e.To == n.ID {
			r.moveEnd(e, len(e.Points)-1, n, rs)
		}
	}
	n.Size = rs
}

// moveEnd moves the end point i of edge e onto box n of size rs. An end on
// the top or bottom is squeezed onto the box, and a vertical first leg
// stays vertical; an end on the left or right side stays where it is.
func (r *renderer) moveEnd(e *domain.Edge, i int, n *domain.Node, rs domain.Size) {
	p := &e.Points[i]
	nb := 1
	if i > 0 {
		nb = len(e.Points) - 2
	}
	q := &e.Points[nb]
	if r.vert && p.X > n.Pos.X+1 && p.X < n.Pos.X+n.Size.W-1 {
		nx := n.Pos.X + 8 + (p.X-n.Pos.X)*(rs.W-16)/n.Size.W
		if len(e.Points) > 2 && math.Abs(q.X-p.X) < 0.5 {
			q.X = nx
		}
		p.X = nx
	}
	p.X = min(max(p.X, n.Pos.X), n.Pos.X+rs.W)
	p.Y = min(max(p.Y, n.Pos.Y), n.Pos.Y+rs.H)
}

// columns says which optional columns an entity's table has.
type columns struct{ keys, comment bool }

// columnsOf returns the optional columns that any attribute of e fills.
func columnsOf(e *Entity) columns {
	var c columns
	for _, a := range e.Attributes {
		c.keys = c.keys || len(a.Keys) > 0
		c.comment = c.comment || a.Comment != ""
	}
	return c
}

// entitySize sizes an entity's table and returns its column widths: type,
// name, then keys and comment when any row has them.
func entitySize(e *Entity, m metrics) (w, h float64, cols []float64) {
	head := m.face.Width(e.Label(), m.fs) + 2*m.fs*1.2
	if len(e.Attributes) == 0 {
		return math.Ceil(max(head, m.fs*7)), math.Ceil(m.fs * 3.2), nil
	}
	have := columnsOf(e)
	n := 2
	if have.keys {
		n++
	}
	if have.comment {
		n++
	}
	cols = make([]float64, n)
	for _, a := range e.Attributes {
		for i, c := range rowCells(a, have) {
			cols[i] = max(cols[i], m.face.Width(c, m.fs*0.95)+2*m.cellPad)
		}
	}
	for _, c := range cols {
		w += c
	}
	if w < head {
		cols[len(cols)-1] += head - w
		w = head
	}
	return math.Ceil(w), math.Ceil(m.headH + float64(len(e.Attributes))*m.rowH), cols
}

// rowCells returns the cells of a's row: type, name, then keys and comment
// when the table has those columns.
func rowCells(a Attribute, have columns) []string {
	cells := []string{a.Type, a.Name}
	if have.keys {
		cells = append(cells, strings.Join(a.Keys, ", "))
	}
	if have.comment {
		cells = append(cells, a.Comment)
	}
	return cells
}

// relationships builds the drawn line and label of each relationship, and
// grows bd to hold them.
func (r *renderer) relationships(g *domain.Graph, bd *svgutil.Bounds) []drawnRel {
	lfs := r.m.fs * 0.9
	var rels []drawnRel
	for i, rel := range r.d.Relationships {
		var lines []string
		if rel.Label != "" {
			lines = r.labelLines(rel.Label)
		}
		tw, th := textSize(r.m.face, lines, lfs)
		if rel.From == rel.To {
			if n := g.NodeByID(rel.From); n != nil {
				sh, lx, ly := r.selfShape(n, tw, th)
				rels = append(rels, drawnRel{rel, sh, lx, ly, lines})
				r.addLoopRoom(bd, n, tw, th)
			}
			continue
		}
		e := r.edgeOf[i]
		if e == nil || len(e.Points) < 2 {
			continue
		}
		sh := curve.Edge(e.Points, g.Direction, obstacles(g, rel), 0, 0)
		lx, ly := e.LabelPos.X, e.LabelPos.Y
		if sh.Curved {
			lx, ly = sh.Mid.X, sh.Mid.Y
		} else if len(lines) > 0 {
			ly -= float64(len(lines)-1)*lfs*1.3/2 + lfs*0.3
		}
		for _, p := range e.Points {
			bd.Add(p.X, p.Y)
		}
		rels = append(rels, drawnRel{rel, sh, lx, ly, lines})
	}
	return rels
}

// addLoopRoom grows bd to hold the loop of node n and its label.
func (r *renderer) addLoopRoom(bd *svgutil.Bounds, n *domain.Node, tw, th float64) {
	if r.vert {
		bd.AddRect(n.Pos.X+n.Size.W, n.Pos.Y, selfLoop+tw+12, n.Size.H)
		return
	}
	bd.AddRect(n.Pos.X, n.Pos.Y-selfLoop-th-8, n.Size.W, selfLoop+th+8)
}

// obstacles returns the boxes of every entity that rel does not join.
func obstacles(g *domain.Graph, rel *Relationship) []curve.Box {
	var obs []curve.Box
	for _, n := range g.Nodes {
		if n.ID != rel.From && n.ID != rel.To {
			obs = append(obs, curve.Box{X: n.Pos.X, Y: n.Pos.Y, W: n.Size.W, H: n.Size.H})
		}
	}
	return obs
}

// placeLabels moves each label that would hide another line along its own
// line.
func (r *renderer) placeLabels(g *domain.Graph, rels []drawnRel) {
	lfs := r.m.fs * 0.9
	shapes := make([]curve.Shape, len(rels))
	var labels []curve.Label
	var at []int
	for i := range rels {
		de := &rels[i]
		shapes[i] = de.sh
		if de.lines == nil {
			continue
		}
		tw, th := textSize(r.m.face, de.lines, lfs)
		line := i
		if de.r.From == de.r.To {
			line = -1 // a loop's label stays beside its loop
		}
		labels = append(labels, curve.Label{Line: line, W: tw + 8, H: th + 4, X: de.lx, Y: de.ly})
		at = append(at, i)
	}
	boxes := make([]curve.Box, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		boxes = append(boxes, curve.Box{X: n.Pos.X, Y: n.Pos.Y, W: n.Size.W, H: n.Size.H})
	}
	curve.PlaceLabels(shapes, labels, boxes)
	for k, l := range labels {
		rels[at[k]].lx, rels[at[k]].ly = l.X, l.Y
	}
}

// labelBox is the box behind a relationship label.
type labelBox struct{ x0, y0, x1, y1 float64 }

// boxOf returns the box behind de's label.
func (r *renderer) boxOf(de *drawnRel) labelBox {
	tw, th := textSize(r.m.face, de.lines, r.m.fs*0.9)
	return labelBox{de.lx - tw/2 - 4, de.ly - th/2 - 2, de.lx + tw/2 + 4, de.ly + th/2 + 2}
}

// separateLabels nudges labels apart where two would overlap, and grows bd
// to hold each label.
func (r *renderer) separateLabels(rels []drawnRel, bd *svgutil.Bounds) {
	for i := range rels {
		if rels[i].lines == nil {
			continue
		}
		for range 4 {
			if !r.nudge(rels, i) {
				break
			}
		}
		a := r.boxOf(&rels[i])
		bd.AddRect(a.x0, a.y0, a.x1-a.x0, a.y1-a.y0)
	}
}

// nudge moves label i off each earlier label it overlaps, and reports
// whether it moved.
func (r *renderer) nudge(rels []drawnRel, i int) bool {
	moved := false
	a := r.boxOf(&rels[i])
	for j := range i {
		if rels[j].lines == nil {
			continue
		}
		o := r.boxOf(&rels[j])
		if a.x0 >= o.x1 || a.x1 <= o.x0 || a.y0 >= o.y1 || a.y1 <= o.y0 {
			continue
		}
		if rels[i].ly >= rels[j].ly {
			rels[i].ly += o.y1 - a.y0 + 2
		} else {
			rels[i].ly -= a.y1 - o.y0 + 2
		}
		moved = true
		a = r.boxOf(&rels[i])
	}
	return moved
}

func (r *renderer) svg(g *domain.Graph, res *layout.Result) []byte {
	o, m := r.o, r.m
	pal := o.Palette
	pad := o.Padding
	titleH := svgutil.TitleHeight(o.Title, m.fs)

	var bd svgutil.Bounds
	bd.AddRect(0, 0, res.Width, res.Height)
	for _, n := range g.Nodes {
		bd.AddRect(n.Pos.X, n.Pos.Y, n.Size.W, n.Size.H)
	}
	rels := r.relationships(g, &bd)
	r.placeLabels(g, rels)
	r.separateLabels(rels, &bd)

	shiftX, shiftY := bd.Offset()
	contentW, contentH := bd.Size()
	w := contentW + pad*2
	h := contentH + titleH + pad*2
	if o.Title != "" {
		w = max(w, m.face.Bold().Width(o.Title, m.fs)+2*pad)
	}
	shiftX += (w - contentW - pad*2) / 2

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" font-family="%s" font-size="%s">`+"\n",
		svgutil.Num(w), svgutil.Num(h), svgutil.Num(w), svgutil.Num(h), svgutil.Esc(o.FontFace), svgutil.Num(m.fs))
	fmt.Fprintf(&b, `  <rect width="100%%" height="100%%" fill="%s"/>`+"\n", svgutil.Esc(pal.Background))
	if o.Title != "" {
		fmt.Fprintf(&b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle" font-weight="bold">%s</text>`+"\n",
			svgutil.Num(w/2), svgutil.Num(pad+m.fs), svgutil.Esc(pal.Text), svgutil.Esc(o.Title))
	}
	fmt.Fprintf(&b, `  <g transform="translate(%s,%s)">`+"\n", svgutil.Num(pad+shiftX), svgutil.Num(pad+titleH+shiftY))
	r.writeBody(&b, g, rels)
	b.WriteString("  </g>\n</svg>\n")
	return []byte(b.String())
}

// writeBody writes the relationship lines, the entities, the crow's-foot
// glyphs over the entity borders, and the labels over everything.
func (r *renderer) writeBody(b *strings.Builder, g *domain.Graph, rels []drawnRel) {
	pal := r.o.Palette
	edge := svgutil.Esc(pal.Edge)
	for i := range rels {
		dash := ""
		if rels[i].r.Dashed {
			dash = ` stroke-dasharray="6 4"`
		}
		fmt.Fprintf(b, `    <path d="%s" fill="none" stroke="%s" stroke-width="1.3"%s/>`+"\n", rels[i].sh.D, edge, dash)
	}
	for _, e := range r.d.Entities {
		writeEntity(b, r.d, e, g.NodeByID(e.Name), r.cols[e], pal, r.m)
	}
	for i := range rels {
		writeCrow(b, rels[i].r.LeftKind, rels[i].sh.Start, rels[i].sh.StartDir, pal)
		writeCrow(b, rels[i].r.RightKind, rels[i].sh.End, rels[i].sh.EndDir, pal)
	}
	lfs := r.m.fs * 0.9
	labelFill := svgutil.Esc(theme.Mix(pal.Background, pal.Text, 0.1, pal.Background))
	for i := range rels {
		de := &rels[i]
		if de.lines == nil {
			continue
		}
		tw, th := textSize(r.m.face, de.lines, lfs)
		fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" rx="2" fill="%s" fill-opacity="0.85"/>`+"\n",
			svgutil.Num(de.lx-tw/2-4), svgutil.Num(de.ly-th/2-2), svgutil.Num(tw+8), svgutil.Num(th+4), labelFill)
		writeLines(b, de.lines, de.lx, de.ly, lfs, svgutil.Esc(pal.Text), "middle")
	}
}

// selfShape is the loop of a relationship from an entity to itself, with
// where its label goes.
func (r *renderer) selfShape(n *domain.Node, tw, th float64) (sh curve.Shape, lx, ly float64) {
	if r.vert {
		x, cy := n.Pos.X+n.Size.W, n.Pos.Y+n.Size.H/2
		a, z := domain.Point{X: x, Y: cy - 14}, domain.Point{X: x, Y: cy + 14}
		c1, c2 := domain.Point{X: x + selfLoop, Y: cy - 14 - selfLoop*0.6}, domain.Point{X: x + selfLoop, Y: cy + 14 + selfLoop*0.6}
		return loopShape(a, c1, c2, z), x + selfLoop*0.75 + 8 + tw/2, cy
	}
	cx, y := n.Pos.X+n.Size.W/2, n.Pos.Y
	a, z := domain.Point{X: cx - 14, Y: y}, domain.Point{X: cx + 14, Y: y}
	c1, c2 := domain.Point{X: cx - 14 - selfLoop*0.6, Y: y - selfLoop}, domain.Point{X: cx + 14 + selfLoop*0.6, Y: y - selfLoop}
	return loopShape(a, c1, c2, z), cx, y - selfLoop*0.75 - th/2 - 4
}

// loopShape is the cubic curve from a to z with control points c1 and c2.
func loopShape(a, c1, c2, z domain.Point) curve.Shape {
	num := svgutil.Num
	return curve.Shape{
		Start: a, End: z, Curved: true, StartDir: curve.UnitTo(a, c1, z), EndDir: curve.UnitTo(z, c2, a), Pts: curve.Bezier(a, c1, c2, z),
		D: fmt.Sprintf("M%s,%s C%s,%s %s,%s %s,%s", num(a.X), num(a.Y), num(c1.X), num(c1.Y), num(c2.X), num(c2.Y), num(z.X), num(z.Y)),
	}
}

// entityStyle merges the class and style lines that apply to e, later ones
// over earlier ones.
func entityStyle(d *Diagram, e *Entity) Style {
	var st Style
	for _, c := range e.Classes {
		cd := d.ClassDefs[c]
		for _, f := range [][2]*string{{&st.Fill, &cd.Fill}, {&st.Stroke, &cd.Stroke}, {&st.StrokeWidth, &cd.StrokeWidth}, {&st.Dash, &cd.Dash}, {&st.Color, &cd.Color}} {
			if *f[1] != "" {
				*f[0] = *f[1]
			}
		}
	}
	return st
}

// entityLook is the escaped colours and extra stroke attributes of an
// entity's box.
type entityLook struct {
	fill, stroke, text, rowText, extra string
}

// lookOf returns the look of an entity styled st.
func lookOf(st Style, pal theme.Palette) entityLook {
	fill, stroke, text := pal.Node(st.Fill, st.Stroke, st.Color)
	lk := entityLook{fill: svgutil.Esc(fill), stroke: svgutil.Esc(stroke), text: svgutil.Esc(text), rowText: svgutil.Esc(pal.Text)}
	// The attribute rows keep the theme's fills, so their text does not
	// follow a styled fill.
	if st.Color != "" {
		lk.rowText = svgutil.Esc(st.Color)
	}
	if st.StrokeWidth != "" {
		lk.extra += ` stroke-width="` + svgutil.Esc(st.StrokeWidth) + `"`
	}
	if st.Dash != "" {
		lk.extra += ` stroke-dasharray="` + svgutil.Esc(st.Dash) + `"`
	}
	return lk
}

func writeEntity(b *strings.Builder, d *Diagram, e *Entity, n *domain.Node, cols []float64, pal theme.Palette, m metrics) {
	if n == nil {
		return
	}
	lk := lookOf(entityStyle(d, e), pal)
	num := svgutil.Num
	x, y, w, h := n.Pos.X, n.Pos.Y, n.Size.W, n.Size.H
	fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="%s" stroke="%s"%s/>`+"\n", num(x), num(y), num(w), num(h), lk.fill, lk.stroke, lk.extra)
	if len(e.Attributes) == 0 {
		writeLines(b, []string{e.Label()}, x+w/2, y+h/2, m.fs, lk.text, "middle")
		return
	}
	writeLines(b, []string{e.Label()}, x+w/2, y+m.headH/2, m.fs, lk.text, "middle")
	writeRows(b, e, n, cols, pal, m, lk.rowText)
	writeGrid(b, e, n, cols, m, lk)
}

// writeRows writes the attribute rows of entity e, in alternating fills.
func writeRows(b *strings.Builder, e *Entity, n *domain.Node, cols []float64, pal theme.Palette, m metrics, rowText string) {
	num := svgutil.Num
	have := columnsOf(e)
	odd, even := svgutil.Esc(pal.Background), theme.Mix(pal.NodeFill, pal.Background, 0.55, svgutil.Esc(pal.Background))
	x, w := n.Pos.X, n.Size.W
	ry := n.Pos.Y + m.headH
	for i, a := range e.Attributes {
		rowFill := odd
		if i%2 == 1 {
			rowFill = even
		}
		fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`+"\n", num(x+0.5), num(ry), num(w-1), num(m.rowH), rowFill)
		cx := x
		for ci, c := range rowCells(a, have) {
			if c != "" {
				writeLines(b, []string{c}, cx+m.cellPad, ry+m.rowH/2, m.fs*0.95, rowText, "start")
			}
			cx += cols[ci]
		}
		ry += m.rowH
	}
}

// writeGrid writes the header rule, the row and column rules, then the
// border again so the row fills do not cover it.
func writeGrid(b *strings.Builder, e *Entity, n *domain.Node, cols []float64, m metrics, lk entityLook) {
	num := svgutil.Num
	x, y, w, h := n.Pos.X, n.Pos.Y, n.Size.W, n.Size.H
	fmt.Fprintf(b, `    <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s"/>`+"\n", num(x), num(y+m.headH), num(x+w), num(y+m.headH), lk.stroke)
	for i := 1; i < len(e.Attributes); i++ {
		yy := y + m.headH + float64(i)*m.rowH
		fmt.Fprintf(b, `    <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-opacity="0.35"/>`+"\n", num(x), num(yy), num(x+w), num(yy), lk.stroke)
	}
	cx := x
	for _, c := range cols[:len(cols)-1] {
		cx += c
		fmt.Fprintf(b, `    <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-opacity="0.35"/>`+"\n", num(cx), num(y+m.headH), num(cx), num(y+h), lk.stroke)
	}
	fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s"%s/>`+"\n", num(x), num(y), num(w), num(h), lk.stroke, lk.extra)
}

// writeCrow draws the crow's-foot glyph for kind at tip, the point where
// the line meets the entity; dir points from the tip along the line.
// Reading outward from the entity: a crow's foot for "many", then a bar
// for "one" or a ring for "zero"; "exactly one" is two bars.
func writeCrow(b *strings.Builder, kind Card, tip domain.Point, dir [2]float64, pal theme.Palette) {
	dx, dy := dir[0], dir[1]
	if dx == 0 && dy == 0 {
		return
	}
	px, py := -dy, dx
	edge, bg := svgutil.Esc(pal.Edge), svgutil.Esc(pal.Background)
	num := svgutil.Num
	at := func(d float64) (float64, float64) { return tip.X + dx*d, tip.Y + dy*d }
	bar := func(d float64) {
		x, y := at(d)
		fmt.Fprintf(b, `    <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="1.3"/>`+"\n",
			num(x+px*7), num(y+py*7), num(x-px*7), num(y-py*7), edge)
	}
	ring := func(d float64) {
		x, y := at(d)
		fmt.Fprintf(b, `    <circle cx="%s" cy="%s" r="5" fill="%s" stroke="%s" stroke-width="1.3"/>`+"\n", num(x), num(y), bg, edge)
	}
	foot := func() {
		x, y := at(14)
		fmt.Fprintf(b, `    <path d="M%s,%s L%s,%s M%s,%s L%s,%s M%s,%s L%s,%s" fill="none" stroke="%s" stroke-width="1.3"/>`+"\n",
			num(tip.X+px*8), num(tip.Y+py*8), num(x), num(y),
			num(tip.X-px*8), num(tip.Y-py*8), num(x), num(y),
			num(tip.X), num(tip.Y), num(x), num(y), edge)
	}
	switch kind {
	case CardOne:
		bar(8)
		bar(14)
	case CardZeroOne:
		bar(8)
		ring(20)
	case CardOneMany:
		foot()
		bar(19)
	case CardZeroMany:
		foot()
		ring(23)
	}
}

func textSize(face svgutil.Face, lines []string, size float64) (w, h float64) {
	for _, l := range lines {
		w = max(w, face.Width(l, size))
	}
	return w, float64(len(lines)) * size * 1.3
}

// writeLines writes lines with their block centred vertically on cy.
func writeLines(b *strings.Builder, lines []string, x, cy, size float64, fill, anchor string) {
	lh := size * 1.3
	y0 := cy - float64(len(lines)-1)*lh/2 + size*0.35
	fmt.Fprintf(b, `    <text fill="%s" font-size="%s" text-anchor="%s">`, fill, svgutil.Num(size), anchor)
	for i, l := range lines {
		fmt.Fprintf(b, `<tspan x="%s" y="%s">%s</tspan>`, svgutil.Num(x), svgutil.Num(y0+float64(i)*lh), svgutil.Esc(l))
	}
	b.WriteString("</text>\n")
}
