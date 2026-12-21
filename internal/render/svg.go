// Package render turns a laid-out graph into SVG bytes. Output is
// deterministic so it can be compared against golden files.
package render

import (
	"cmp"
	"fmt"
	"math"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/domain"
	"github.com/zkrebbekx/go-mermaid/internal/layout"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

// Options controls SVG appearance.
type Options struct {
	Palette  theme.Palette
	FontFace string
	FontSize float64
	Padding  float64
	Title    string
	Curved   bool
}

// smoothPath builds a quadratic-smoothed path through the waypoints, rounding
// the interior corners of an orthogonal polyline.
func smoothPath(pts []domain.Point) string {
	var b strings.Builder
	fmt.Fprintf(&b, "M%s,%s ", num(pts[0].X), num(pts[0].Y))
	for i := 1; i < len(pts); i++ {
		mx, my := (pts[i-1].X+pts[i].X)/2, (pts[i-1].Y+pts[i].Y)/2
		fmt.Fprintf(&b, "Q%s,%s %s,%s ", num(pts[i-1].X), num(pts[i-1].Y), num(mx), num(my))
	}
	last := pts[len(pts)-1]
	fmt.Fprintf(&b, "L%s,%s", num(last.X), num(last.Y))
	return strings.TrimSpace(b.String())
}

// writeTitle draws a centered, bold diagram title at (x, y) if non-empty.
func writeTitle(b *strings.Builder, title string, x, y float64, pal theme.Palette) {
	if title == "" {
		return
	}
	fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle" font-weight="bold">%s</text>`,
		num(x), num(y), pal.Text, esc(title))
	b.WriteByte('\n')
}

// SVG renders a laid-out graph to an SVG document.
func SVG(res *layout.Result, opts Options) ([]byte, error) {
	pal := opts.Palette
	pad := opts.Padding
	titleH := svgutil.TitleHeight(opts.Title, opts.FontSize)

	// Union node bounds with subgraph boxes (which can extend past the nodes
	// and into negative coordinates) so nothing clips.
	minX, minY, maxX, maxY := 0.0, 0.0, res.Width, res.Height
	for _, sg := range res.Graph.Subgraphs {
		if box, ok := subgraphBox(sg, res.Graph, opts); ok {
			minX, minY = math.Min(minX, box.X), math.Min(minY, box.Y)
			maxX, maxY = math.Max(maxX, box.X+box.W), math.Max(maxY, box.Y+box.H)
		}
	}
	contentW := maxX - minX
	face := svgutil.FaceFor(opts.FontFace)
	if tw := face.Width(opts.Title, opts.FontSize); tw > contentW {
		contentW = tw
	}
	shiftX, shiftY := -minX, -minY
	w := contentW + pad*2
	h := (maxY - minY) + titleH + pad*2

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" font-family="%s" font-size="%s">`,
		num(w), num(h), num(w), num(h), esc(opts.FontFace), num(opts.FontSize))
	b.WriteByte('\n')

	markers := writeMarkers(&b, res.Graph, pal)

	fmt.Fprintf(&b, `  <rect width="100%%" height="100%%" fill="%s"/>`, pal.Background)
	b.WriteByte('\n')

	writeTitle(&b, opts.Title, w/2, pad+opts.FontSize, pal)

	fmt.Fprintf(&b, `  <g transform="translate(%s,%s)">`, num(pad+shiftX), num(pad+titleH+shiftY))
	b.WriteByte('\n')

	for _, sg := range res.Graph.Subgraphs {
		writeSubgraph(&b, sg, res.Graph, pal, opts)
	}
	for _, e := range res.Graph.Edges {
		writeEdge(&b, e, pal, markers, opts.pathStyle(), face, opts.FontSize)
	}
	for _, n := range res.Graph.Nodes {
		writeNode(&b, n, pal, opts)
	}

	b.WriteString("  </g>\n</svg>\n")
	return []byte(b.String()), nil
}

// writeMarkers defines the edge end markers and returns the marker id suffix
// for each stroke colour that a linkStyle sets. The theme colour uses the
// plain ids (arrow, cross, circle); every other colour gets its own copies,
// such as arrow-1, so a marker matches the colour of its line, as in
// Mermaid.js. The arrowhead is always defined; the others only when used.
//
// Each marker is drawn with its outer edge on the node border, and reversed
// at a path's start. Markers are sized in user space, so a thick line does
// not make them bigger; all three are 10.5 px.
func writeMarkers(b *strings.Builder, g *domain.Graph, pal theme.Palette) map[string]string {
	type set struct {
		suffix, color string
		used          map[domain.Head]bool
	}
	def := &set{color: pal.Edge, used: map[domain.Head]bool{domain.HeadArrow: true}}
	sets := []*set{def}
	byColor := map[string]*set{pal.Edge: def}
	suffixes := map[string]string{}
	for _, e := range g.Edges {
		c := pal.Edge
		if e.Style != nil && e.Style.Stroke != "" {
			c = e.Style.Stroke
		}
		st, ok := byColor[c]
		if !ok {
			st = &set{suffix: fmt.Sprintf("-%d", len(sets)), color: c, used: map[domain.Head]bool{}}
			sets = append(sets, st)
			byColor[c] = st
			suffixes[c] = st.suffix
		}
		st.used[e.Head], st.used[e.Tail] = true, true
	}
	b.WriteString(`  <defs>`)
	const box = `viewBox="0 0 10 10" refX="9" refY="5" orient="auto-start-reverse" markerUnits="userSpaceOnUse" markerWidth="10.5" markerHeight="10.5"`
	for _, st := range sets {
		c := esc(st.color)
		if st.used[domain.HeadArrow] {
			fmt.Fprintf(b, `<marker id="arrow%s" %s><path d="M0,0 L10,5 L0,10 z" fill="%s"/></marker>`, st.suffix, box, c)
		}
		if st.used[domain.HeadCross] {
			fmt.Fprintf(b, `<marker id="cross%s" %s><path d="M1,1 L9,9 M1,9 L9,1" stroke="%s" stroke-width="2"/></marker>`, st.suffix, box, c)
		}
		if st.used[domain.HeadCircle] {
			fmt.Fprintf(b, `<marker id="circle%s" %s><circle cx="5" cy="5" r="4" fill="%s"/></marker>`, st.suffix, box, c)
		}
	}
	b.WriteString("</defs>\n")
	return suffixes
}

func writeEdge(b *strings.Builder, e *domain.Edge, pal theme.Palette, markers map[string]string, style pathStyle, face svgutil.Face, fontSize float64) {
	if len(e.Points) < 2 {
		return
	}
	if e.Arrow == domain.ArrowInvisible {
		// An invisible link (~~~) only shapes the layout. Its label, if
		// any, is still drawn, as in Mermaid.js.
		writeEdgeLabel(b, e, pal, face, fontSize)
		return
	}
	stroke, width, dash := edgeStroke(e, pal)
	// The markers take the colour of the line (see writeMarkers).
	marker, suffix := "", markers[stroke]
	if e.Tail != domain.HeadNone {
		marker += fmt.Sprintf(` marker-start="url(#%s%s)"`, e.Tail, suffix)
	}
	if e.Head != domain.HeadNone {
		marker += fmt.Sprintf(` marker-end="url(#%s%s)"`, e.Head, suffix)
	}
	fmt.Fprintf(b, `    <path d="%s" fill="none" stroke="%s" stroke-width="%s"%s%s/>`,
		edgePath(e.Points, style), esc(stroke), width, dash, marker)
	b.WriteByte('\n')

	writeEdgeLabel(b, e, pal, face, fontSize)
}

// writeEdgeLabel draws e's label, if it has one. Layout reserves room for
// every label, so none paints over a node or another label. LabelPos is the
// baseline of the last line, so a multi-line label grows upward.
// pathStyle is how an edge runs between its points.
type pathStyle int

const (
	straightPaths pathStyle = iota // straight segments
	smoothPaths                    // one smooth curve through the points
)

func (o Options) pathStyle() pathStyle {
	if o.Curved {
		return smoothPaths
	}
	return straightPaths
}

// edgePath returns the path data through pts in the given style. A path
// with no bend is always straight.
func edgePath(pts []domain.Point, style pathStyle) string {
	if style == smoothPaths && len(pts) > 2 {
		return strings.TrimSpace(smoothPath(pts))
	}
	var d strings.Builder
	for i, p := range pts {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&d, "%s%s,%s ", cmd, num(p.X), num(p.Y))
	}
	return strings.TrimSpace(d.String())
}

// edgeStroke returns the line colour, the width and the dash attribute of e.
// A linkStyle directive overrides the arrow kind's defaults.
func edgeStroke(e *domain.Edge, pal theme.Palette) (stroke, width, dash string) {
	stroke, width = pal.Edge, "1.5"
	switch e.Arrow {
	case domain.ArrowDotted:
		dash = ` stroke-dasharray="4,4"`
	case domain.ArrowThick:
		width = "3"
	case domain.ArrowNormal, domain.ArrowOpen, domain.ArrowInvisible:
		// A solid line at the default width.
	}
	st := e.Style
	if st == nil {
		return stroke, width, dash
	}
	stroke = cmp.Or(st.Stroke, stroke)
	width = cmp.Or(st.StrokeWidth, width)
	if st.StrokeDash != "" {
		dash = fmt.Sprintf(` stroke-dasharray="%s"`, esc(st.StrokeDash))
	}
	return stroke, width, dash
}

func writeEdgeLabel(b *strings.Builder, e *domain.Edge, pal theme.Palette, face svgutil.Face, fontSize float64) {
	if e.Label != "" {
		midX, midY := e.LabelPos.X, e.LabelPos.Y
		lines := svgutil.SplitLines(e.Label)
		svgutil.LabelBackground(b, e.Label, midX, midY, face, fontSize, pal.Background)
		for i, ln := range lines {
			y := midY - fontSize*float64(len(lines)-1-i)
			fmt.Fprintf(b, `    <text x="%s" y="%s" fill="%s" text-anchor="middle" dy="-2">%s</text>`,
				num(midX), num(y), pal.Text, esc(ln))
			b.WriteByte('\n')
		}
	}
}

// subgraphBox returns the cluster box enclosing a subgraph's member nodes,
// with padding and title space. ok is false if it has no positioned members.
func subgraphBox(sg *domain.Subgraph, g *domain.Graph, opts Options) (svgutil.Box, bool) {
	const pad = 14.0
	var bd svgutil.Bounds
	for _, id := range sg.NodeIDs {
		if n := g.NodeByID(id); n != nil {
			bd.AddRect(n.Pos.X, n.Pos.Y, n.Size.W, n.Size.H)
		}
	}
	if bd.Empty() {
		return svgutil.Box{}, false
	}
	// The label of an edge between two members belongs inside the box too.
	// Layout keeps such a label within the cluster, but it can be wider than
	// every member node.
	members := make(map[string]bool, len(sg.NodeIDs))
	for _, id := range sg.NodeIDs {
		members[id] = true
	}
	face := svgutil.FaceFor(opts.FontFace)
	for _, e := range g.Edges {
		if e.Label == "" || len(e.Points) == 0 || !members[e.From] || !members[e.To] {
			continue
		}
		bd.AddBox(svgutil.LabelBox(e.Label, e.LabelPos.X, e.LabelPos.Y, face, opts.FontSize))
	}
	if sg.Title == "" {
		return bd.Frame(pad, 0), true
	}
	box := bd.Frame(pad, opts.FontSize+6)
	// The title is drawn inside the box at x+titleInset. Widen the box to fit
	// it, or a title longer than the member nodes overflows the cluster and
	// then the canvas.
	box.W = max(box.W, face.Width(svgutil.DecodeEntities(sg.Title), opts.FontSize)+titleInset*2)
	return box, true
}

// titleInset is the gap between a subgraph box edge and its title text.
const titleInset = 6.0

// writeSubgraph draws a dashed cluster box around a subgraph's member nodes.
func writeSubgraph(b *strings.Builder, sg *domain.Subgraph, g *domain.Graph, pal theme.Palette, opts Options) {
	box, ok := subgraphBox(sg, g, opts)
	if !ok {
		return
	}
	fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s" stroke-dasharray="4,3" rx="4"/>`,
		num(box.X), num(box.Y), num(box.W), num(box.H), pal.NodeStroke)
	b.WriteByte('\n')
	if sg.Title != "" {
		fmt.Fprintf(b, `    <text x="%s" y="%s" fill="%s">%s</text>`,
			num(box.X+titleInset), num(box.Y+opts.FontSize), pal.Text, esc(svgutil.DecodeEntities(sg.Title)))
		b.WriteByte('\n')
	}
}

// paint is the resolved look of one node: the theme colors with the node's
// own style applied.
type paint struct {
	fill, stroke, text string
	extra              string // stroke-width and stroke-dasharray attributes
}

func nodePaint(n *domain.Node, pal theme.Palette) paint {
	p := paint{fill: pal.NodeFill, stroke: pal.NodeStroke, text: pal.Text}
	st := n.Style
	if st == nil {
		return p
	}
	p.fill = cmp.Or(st.Fill, p.fill)
	p.stroke = cmp.Or(st.Stroke, p.stroke)
	p.text = cmp.Or(st.Color, p.text)
	if st.StrokeWidth != "" {
		p.extra += fmt.Sprintf(` stroke-width="%s"`, esc(st.StrokeWidth))
	}
	if st.StrokeDash != "" {
		p.extra += fmt.Sprintf(` stroke-dasharray="%s"`, esc(st.StrokeDash))
	}
	return p
}

func writeNode(b *strings.Builder, n *domain.Node, pal theme.Palette, opts Options) {
	if n.Link != "" {
		fmt.Fprintf(b, `    <a href="%s" target="_blank">`, esc(n.Link))
		b.WriteByte('\n')
	}
	p := nodePaint(n, pal)
	// stroke-width and stroke-dasharray are inherited, so one wrapping group
	// applies them to whichever shape is drawn below.
	if p.extra != "" {
		fmt.Fprintf(b, `    <g%s>`, p.extra)
		b.WriteByte('\n')
	}
	writeShape(b, n, p)
	b.WriteByte('\n')

	label := n.Label
	if label == "" {
		label = n.ID
	}
	if p.extra != "" {
		b.WriteString("    </g>\n")
	}
	b.WriteString("    ")
	x, y, w, h := n.Pos.X, n.Pos.Y, n.Size.W, n.Size.H
	svgutil.MultilineText(b, svgutil.SplitLines(label), x+w/2, y+h/2+opts.FontSize*0.35, opts.FontSize+2, p.text, "")
	b.WriteByte('\n')
	if n.Link != "" {
		b.WriteString("    </a>\n")
	}
}

// writePolygon draws a closed polygon through the points given as x, y pairs.
func writePolygon(b *strings.Builder, p paint, xy ...float64) {
	pts := make([]string, 0, len(xy)/2)
	for i := 0; i+1 < len(xy); i += 2 {
		pts = append(pts, num(xy[i])+","+num(xy[i+1]))
	}
	fmt.Fprintf(b, `    <polygon points="%s" fill="%s" stroke="%s"/>`, strings.Join(pts, " "), p.fill, p.stroke)
}

// writeShape draws the outline of n in its shape, without the label.
func writeShape(b *strings.Builder, n *domain.Node, p paint) {
	x, y, w, h := n.Pos.X, n.Pos.Y, n.Size.W, n.Size.H
	fill, stroke := p.fill, p.stroke
	k := h / 2 // the slant of the sloped shapes
	switch n.Shape {
	case domain.ShapeRound, domain.ShapeStadium:
		rx := h / 2
		if n.Shape == domain.ShapeRound {
			rx = 6
		}
		fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s" stroke="%s"/>`,
			num(x), num(y), num(w), num(h), num(rx), fill, stroke)
	case domain.ShapeCircle:
		fmt.Fprintf(b, `    <circle cx="%s" cy="%s" r="%s" fill="%s" stroke="%s"/>`,
			num(x+w/2), num(y+h/2), num(w/2), fill, stroke)
	case domain.ShapeDiamond:
		cx, cy := x+w/2, y+h/2
		writePolygon(b, p, cx, y, x+w, cy, cx, y+h, x, cy)
	case domain.ShapeHexagon:
		writePolygon(b, p, x, y+h/2, x+k, y, x+w-k, y, x+w, y+h/2, x+w-k, y+h, x+k, y+h)
	case domain.ShapeParallelogram:
		writePolygon(b, p, x+k, y, x+w, y, x+w-k, y+h, x, y+h)
	case domain.ShapeParallelogramAlt:
		writePolygon(b, p, x, y, x+w-k, y, x+w, y+h, x+k, y+h)
	case domain.ShapeTrapezoid:
		writePolygon(b, p, x+k, y, x+w-k, y, x+w, y+h, x, y+h)
	case domain.ShapeTrapezoidAlt:
		writePolygon(b, p, x, y, x+w, y, x+w-k, y+h, x+k, y+h)
	case domain.ShapeCylinder:
		ry := h * 0.12
		// Body: down the left, curve under the bottom, up the right, dome over
		// the top. The front lip is overdrawn so the top reads as a 3-D rim.
		fmt.Fprintf(b, `    <path d="M%s,%s L%s,%s A%s,%s 0 0 0 %s,%s L%s,%s A%s,%s 0 0 0 %s,%s Z" fill="%s" stroke="%s"/>`,
			num(x), num(y+ry), num(x), num(y+h-ry),
			num(w/2), num(ry), num(x+w), num(y+h-ry),
			num(x+w), num(y+ry),
			num(w/2), num(ry), num(x), num(y+ry),
			fill, stroke)
		fmt.Fprintf(b, `<path d="M%s,%s A%s,%s 0 0 0 %s,%s" fill="none" stroke="%s"/>`,
			num(x), num(y+ry), num(w/2), num(ry), num(x+w), num(y+ry), stroke)
	case domain.ShapeSubroutine:
		fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="%s" stroke="%s"/>`,
			num(x), num(y), num(w), num(h), fill, stroke)
		fmt.Fprintf(b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s"/><line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s"/>`,
			num(x+6), num(y), num(x+6), num(y+h), stroke,
			num(x+w-6), num(y), num(x+w-6), num(y+h), stroke)
	case domain.ShapeRect:
		fallthrough
	default:
		fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="%s" stroke="%s"/>`,
			num(x), num(y), num(w), num(h), fill, stroke)
	}
}
