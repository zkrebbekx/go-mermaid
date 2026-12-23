package architecture

import (
	"fmt"
	"math"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

const arrowLen = 10.0

// Render parses and renders architecture source to SVG.
func Render(src string, o diagram.Options) ([]byte, error) {
	d, err := Parse(src)
	if err != nil {
		return nil, err
	}
	if o.Title == "" {
		o.Title = d.Title
	}
	face := svgutil.FaceFor(o.FontFace)
	titleH := svgutil.TitleHeight(o.Title, o.FontSize)
	l := arrange(d, face, o.FontSize, o.Padding, o.Padding+titleH)
	r := &renderer{l: l, o: o}
	w := math.Max(l.w, face.Width(o.Title, o.FontSize)) + 2*o.Padding
	h := l.h + titleH + 2*o.Padding
	svgutil.Open(&r.b, w, h, o.FontFace, o.FontSize, o.Palette.Background)
	svgutil.Title(&r.b, o.Title, w/2, o.Padding+o.FontSize, o.Palette.Text)
	r.groups(d.Roots)
	for _, e := range d.Edges {
		r.edge(e)
	}
	for _, n := range d.Nodes {
		if n.Kind == KindService {
			r.service(n)
		}
	}
	r.b.WriteString("</svg>\n")
	return []byte(r.b.String()), nil
}

// renderer writes one diagram.
type renderer struct {
	l *layout
	o diagram.Options
	b strings.Builder
}

// groups draws each group among nodes, outer groups first.
func (r *renderer) groups(nodes []*Node) {
	pal := r.o.Palette
	for _, n := range nodes {
		if n.Kind != KindGroup {
			continue
		}
		f := r.l.at[n].frame
		fmt.Fprintf(&r.b, `  <rect x="%s" y="%s" width="%s" height="%s" rx="4" fill="%s" fill-opacity="0.5" stroke="%s" stroke-width="1.5" stroke-dasharray="8 4"/>`+"\n",
			svgutil.Num(f.X), svgutil.Num(f.Y), svgutil.Num(f.W), svgutil.Num(f.H), pal.ClusterFill, pal.ClusterStroke)
		tx := f.X + 8
		if n.Icon != "" {
			writeIcon(&r.b, n.Icon, tx, f.Y+(r.l.headH-groupIcon)/2, groupIcon)
			tx += groupIcon + 6
		}
		if n.Title != "" {
			fmt.Fprintf(&r.b, `  <text x="%s" y="%s" fill="%s" font-weight="bold">%s</text>`+"\n",
				svgutil.Num(tx), svgutil.Num(f.Y+r.l.headH/2+r.o.FontSize*0.35), pal.Text, svgutil.Esc(n.Title))
		}
		r.groups(n.Children)
	}
}

// service draws a service's icon and, under it, its title.
func (r *renderer) service(n *Node) {
	p := r.l.at[n]
	writeIcon(&r.b, n.Icon, p.icon.X, p.icon.Y, iconSize)
	lh := r.l.lineH()
	cx := p.icon.X + iconSize/2
	for i, line := range p.lines {
		y := p.icon.Y + iconSize + labelGap + lh*float64(i) + r.o.FontSize*0.9
		fmt.Fprintf(&r.b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`+"\n",
			svgutil.Num(cx), svgutil.Num(y), r.o.Palette.Text, svgutil.Esc(line))
	}
}

// edge draws one edge, its arrowheads and its label.
func (r *renderer) edge(e Edge) {
	p1, p2 := r.anchor(e.From), r.anchor(e.To)
	pts := route(p1, e.From.Side, p2, e.To.Side)
	if len(pts) < 2 || (p1 == p2 && len(pts) == 2) {
		return
	}
	col := r.o.Palette.Edge
	if e.From.Arrow {
		pts[0] = r.arrow(p1, e.From.Side, col)
	}
	if e.To.Arrow {
		pts[len(pts)-1] = r.arrow(p2, e.To.Side, col)
	}
	var d strings.Builder
	for i, p := range pts {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&d, "%s%s,%s ", cmd, svgutil.Num(p.X), svgutil.Num(p.Y))
	}
	fmt.Fprintf(&r.b, `  <path d="%s" fill="none" stroke="%s" stroke-width="2"/>`+"\n", strings.TrimSpace(d.String()), col)
	if e.Label != "" {
		m := midpoint(pts)
		y := m.Y + r.o.FontSize*0.35
		svgutil.LabelBackground(&r.b, e.Label, m.X, y, r.l.face, r.o.FontSize, r.o.Palette.Background)
		fmt.Fprintf(&r.b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`+"\n",
			svgutil.Num(m.X), svgutil.Num(y), r.o.Palette.Text, svgutil.Esc(e.Label))
	}
}

// arrow draws an arrowhead with its tip at p, pointing into side s, and
// returns the middle of its base, where the line should stop.
func (r *renderer) arrow(p point, s Side, col string) point {
	ox, oy := float64(s.dx()), float64(s.dy())
	base := point{p.X + ox*arrowLen, p.Y + oy*arrowLen}
	// The base runs across the outward direction (ox, oy).
	hx, hy := -oy*arrowLen/2, ox*arrowLen/2
	fmt.Fprintf(&r.b, `  <path d="M%s,%s L%s,%s L%s,%s Z" fill="%s"/>`+"\n",
		svgutil.Num(p.X), svgutil.Num(p.Y), svgutil.Num(base.X+hx), svgutil.Num(base.Y+hy),
		svgutil.Num(base.X-hx), svgutil.Num(base.Y-hy), col)
	return base
}

// anchor is the point where an edge end meets its node: the middle of the
// named side of the icon, or of the group's frame with {group}. A bottom
// end starts under the label. Every end at a junction meets at its centre.
func (r *renderer) anchor(e End) point {
	p := r.l.at[e.Node]
	c := point{p.icon.X + p.icon.W/2, p.icon.Y + p.icon.H/2}
	if e.Node.Kind == KindJunction {
		return c
	}
	f := box{X: p.icon.X, Y: p.icon.Y, W: p.icon.W, H: p.frame.Y + p.frame.H - p.icon.Y}
	if e.Group {
		f = r.l.at[e.Node.Parent].frame
	}
	switch e.Side {
	case 'L':
		return point{f.X, c.Y}
	case 'R':
		return point{f.X + f.W, c.Y}
	case 'T':
		return point{c.X, f.Y}
	}
	return point{c.X, f.Y + f.H}
}

// route is the line from p1, leaving side s1, to p2, entering side s2: a
// straight line when they line up, else one or two right-angle bends.
func route(p1 point, s1 Side, p2 point, s2 Side) []point {
	switch {
	case s1.horizontal() && s2.horizontal():
		if math.Abs(p1.Y-p2.Y) < 0.5 {
			return []point{p1, p2}
		}
		mx := (p1.X + p2.X) / 2
		return []point{p1, {mx, p1.Y}, {mx, p2.Y}, p2}
	case !s1.horizontal() && !s2.horizontal():
		if math.Abs(p1.X-p2.X) < 0.5 {
			return []point{p1, p2}
		}
		my := (p1.Y + p2.Y) / 2
		return []point{p1, {p1.X, my}, {p2.X, my}, p2}
	case s1.horizontal():
		return []point{p1, {p2.X, p1.Y}, p2}
	default:
		return []point{p1, {p1.X, p2.Y}, p2}
	}
}

// midpoint is the point halfway along the line through pts.
func midpoint(pts []point) point {
	total := 0.0
	for i := 1; i < len(pts); i++ {
		total += math.Hypot(pts[i].X-pts[i-1].X, pts[i].Y-pts[i-1].Y)
	}
	half := total / 2
	for i := 1; i < len(pts); i++ {
		seg := math.Hypot(pts[i].X-pts[i-1].X, pts[i].Y-pts[i-1].Y)
		if seg >= half && seg > 0 {
			t := half / seg
			return point{pts[i-1].X + (pts[i].X-pts[i-1].X)*t, pts[i-1].Y + (pts[i].Y-pts[i-1].Y)*t}
		}
		half -= seg
	}
	return pts[0]
}
