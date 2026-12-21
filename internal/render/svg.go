// Package render turns a laid-out graph into SVG bytes. Output is
// deterministic so it can be compared against golden files.
package render

import (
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
		if bx, by, bw, bh, ok := subgraphBox(sg, res.Graph, opts); ok {
			minX, minY = math.Min(minX, bx), math.Min(minY, by)
			maxX, maxY = math.Max(maxX, bx+bw), math.Max(maxY, by+bh)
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
		writeEdge(&b, e, pal, markers, opts.Curved, face, opts.FontSize)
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

func writeEdge(b *strings.Builder, e *domain.Edge, pal theme.Palette, markers map[string]string, curved bool, face svgutil.Face, fontSize float64) {
	if len(e.Points) < 2 {
		return
	}
	if e.Arrow == domain.ArrowInvisible {
		// An invisible link (~~~) only shapes the layout. Its label, if
		// any, is still drawn, as in Mermaid.js.
		writeEdgeLabel(b, e, pal, face, fontSize)
		return
	}
	var d strings.Builder
	if curved && len(e.Points) > 2 {
		d.WriteString(smoothPath(e.Points))
	} else {
		for i, p := range e.Points {
			cmd := "L"
			if i == 0 {
				cmd = "M"
			}
			fmt.Fprintf(&d, "%s%s,%s ", cmd, num(p.X), num(p.Y))
		}
	}
	dash := ""
	if e.Arrow == domain.ArrowDotted {
		dash = ` stroke-dasharray="4,4"`
	}
	width := "1.5"
	if e.Arrow == domain.ArrowThick {
		width = "3"
	}
	stroke := pal.Edge
	// A linkStyle directive overrides the colour, width and dash pattern.
	if st := e.Style; st != nil {
		if st.Stroke != "" {
			stroke = st.Stroke
		}
		if st.StrokeWidth != "" {
			width = st.StrokeWidth
		}
		if st.StrokeDash != "" {
			dash = fmt.Sprintf(` stroke-dasharray="%s"`, esc(st.StrokeDash))
		}
	}
	// The markers take the colour of the line (see writeMarkers).
	marker, suffix := "", markers[stroke]
	if e.Tail != domain.HeadNone {
		marker += fmt.Sprintf(` marker-start="url(#%s%s)"`, e.Tail, suffix)
	}
	if e.Head != domain.HeadNone {
		marker += fmt.Sprintf(` marker-end="url(#%s%s)"`, e.Head, suffix)
	}
	fmt.Fprintf(b, `    <path d="%s" fill="none" stroke="%s" stroke-width="%s"%s%s/>`,
		strings.TrimSpace(d.String()), esc(stroke), width, dash, marker)
	b.WriteByte('\n')

	writeEdgeLabel(b, e, pal, face, fontSize)
}

// writeEdgeLabel draws e's label, if it has one. Layout reserves room for
// every label, so none paints over a node or another label. LabelPos is the
// baseline of the last line, so a multi-line label grows upward.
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

// subgraphBox returns the cluster box (x, y, w, h) enclosing a subgraph's
// member nodes, with padding and title space. ok is false if it has no
// positioned members.
func subgraphBox(sg *domain.Subgraph, g *domain.Graph, opts Options) (x, y, w, h float64, ok bool) {
	const pad = 14.0
	first := true
	var minX, minY, maxX, maxY float64
	for _, id := range sg.NodeIDs {
		n := g.NodeByID(id)
		if n == nil {
			continue
		}
		if first {
			minX, minY = n.Pos.X, n.Pos.Y
			maxX, maxY = n.Pos.X+n.Size.W, n.Pos.Y+n.Size.H
			first = false
			continue
		}
		minX = math.Min(minX, n.Pos.X)
		minY = math.Min(minY, n.Pos.Y)
		maxX = math.Max(maxX, n.Pos.X+n.Size.W)
		maxY = math.Max(maxY, n.Pos.Y+n.Size.H)
	}
	if first {
		return 0, 0, 0, 0, false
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
		lx, ly, lw, lh := svgutil.LabelBox(e.Label, e.LabelPos.X, e.LabelPos.Y, face, opts.FontSize)
		minX, minY = math.Min(minX, lx), math.Min(minY, ly)
		maxX, maxY = math.Max(maxX, lx+lw), math.Max(maxY, ly+lh)
	}
	titleH := 0.0
	if sg.Title != "" {
		titleH = opts.FontSize + 6
	}
	x, y = minX-pad, minY-pad-titleH
	w, h = maxX-minX+2*pad, maxY-minY+2*pad+titleH
	// The title is drawn inside the box at x+titleInset. Widen the box to fit
	// it, or a title longer than the member nodes overflows the cluster and
	// then the canvas.
	if sg.Title != "" {
		if tw := face.Width(svgutil.DecodeEntities(sg.Title), opts.FontSize) + titleInset*2; tw > w {
			w = tw
		}
	}
	return x, y, w, h, true
}

// titleInset is the gap between a subgraph box edge and its title text.
const titleInset = 6.0

// writeSubgraph draws a dashed cluster box around a subgraph's member nodes.
func writeSubgraph(b *strings.Builder, sg *domain.Subgraph, g *domain.Graph, pal theme.Palette, opts Options) {
	x, y, w, h, ok := subgraphBox(sg, g, opts)
	if !ok {
		return
	}
	fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s" stroke-dasharray="4,3" rx="4"/>`,
		num(x), num(y), num(w), num(h), pal.NodeStroke)
	b.WriteByte('\n')
	if sg.Title != "" {
		fmt.Fprintf(b, `    <text x="%s" y="%s" fill="%s">%s</text>`,
			num(x+titleInset), num(y+opts.FontSize), pal.Text, esc(svgutil.DecodeEntities(sg.Title)))
		b.WriteByte('\n')
	}
}

func writeNode(b *strings.Builder, n *domain.Node, pal theme.Palette, opts Options) {
	if n.Link != "" {
		fmt.Fprintf(b, `    <a href="%s" target="_blank">`, esc(n.Link))
		b.WriteByte('\n')
	}
	x, y, w, h := n.Pos.X, n.Pos.Y, n.Size.W, n.Size.H
	fill, stroke, textColor := pal.NodeFill, pal.NodeStroke, pal.Text
	extra := ""
	if n.Style != nil {
		if n.Style.Fill != "" {
			fill = n.Style.Fill
		}
		if n.Style.Stroke != "" {
			stroke = n.Style.Stroke
		}
		if n.Style.Color != "" {
			textColor = n.Style.Color
		}
		if n.Style.StrokeWidth != "" {
			extra += fmt.Sprintf(` stroke-width="%s"`, esc(n.Style.StrokeWidth))
		}
		if n.Style.StrokeDash != "" {
			extra += fmt.Sprintf(` stroke-dasharray="%s"`, esc(n.Style.StrokeDash))
		}
	}
	// stroke-width and stroke-dasharray are inherited, so one wrapping group
	// applies them to whichever shape is drawn below.
	if extra != "" {
		fmt.Fprintf(b, `    <g%s>`, extra)
		b.WriteByte('\n')
	}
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
		pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
			num(cx), num(y), num(x+w), num(cy), num(cx), num(y+h), num(x), num(cy))
		fmt.Fprintf(b, `    <polygon points="%s" fill="%s" stroke="%s"/>`, pts, fill, stroke)
	case domain.ShapeHexagon:
		k := h / 2
		pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s %s,%s %s,%s",
			num(x), num(y+h/2), num(x+k), num(y), num(x+w-k), num(y),
			num(x+w), num(y+h/2), num(x+w-k), num(y+h), num(x+k), num(y+h))
		fmt.Fprintf(b, `    <polygon points="%s" fill="%s" stroke="%s"/>`, pts, fill, stroke)
	case domain.ShapeParallelogram:
		k := h / 2
		pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
			num(x+k), num(y), num(x+w), num(y), num(x+w-k), num(y+h), num(x), num(y+h))
		fmt.Fprintf(b, `    <polygon points="%s" fill="%s" stroke="%s"/>`, pts, fill, stroke)
	case domain.ShapeParallelogramAlt:
		k := h / 2
		pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
			num(x), num(y), num(x+w-k), num(y), num(x+w), num(y+h), num(x+k), num(y+h))
		fmt.Fprintf(b, `    <polygon points="%s" fill="%s" stroke="%s"/>`, pts, fill, stroke)
	case domain.ShapeTrapezoid:
		k := h / 2
		pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
			num(x+k), num(y), num(x+w-k), num(y), num(x+w), num(y+h), num(x), num(y+h))
		fmt.Fprintf(b, `    <polygon points="%s" fill="%s" stroke="%s"/>`, pts, fill, stroke)
	case domain.ShapeTrapezoidAlt:
		k := h / 2
		pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
			num(x), num(y), num(x+w), num(y), num(x+w-k), num(y+h), num(x+k), num(y+h))
		fmt.Fprintf(b, `    <polygon points="%s" fill="%s" stroke="%s"/>`, pts, fill, stroke)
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
	b.WriteByte('\n')

	label := n.Label
	if label == "" {
		label = n.ID
	}
	if extra != "" {
		b.WriteString("    </g>\n")
	}
	b.WriteString("    ")
	svgutil.MultilineText(b, svgutil.SplitLines(label), x+w/2, y+h/2+opts.FontSize*0.35, opts.FontSize+2, textColor, "")
	b.WriteByte('\n')
	if n.Link != "" {
		b.WriteString("    </a>\n")
	}
}
