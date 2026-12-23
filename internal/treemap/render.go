package treemap

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/cssval"
	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

const (
	areaW, areaH = 800.0, 500.0 // the drawing area, without padding and title
	minFont      = 8.0          // a label that needs a smaller font is left out
)

// settings are the treemap config keys, with Mermaid's defaults.
type settings struct {
	gap         float64 // padding: the space between neighbouring rectangles
	pad         float64 // diagramPadding: the space around the drawing
	showValues  bool
	labelFS     float64
	valueFS     float64
	borderWidth float64
	format      numFormat
}

func settingsOf(o diagram.Options) settings {
	num := func(key string, def float64) float64 {
		v, err := strconv.ParseFloat(o.Setting("treemap."+key, ""), 64)
		if err != nil || v < 0 || v > 500 {
			return def
		}
		return v
	}
	return settings{
		gap:         num("padding", 10),
		pad:         num("diagramPadding", o.Padding),
		showValues:  o.Setting("treemap.showValues", "true") != "false",
		labelFS:     num("labelFontSize", o.FontSize),
		valueFS:     num("valueFontSize", 12),
		borderWidth: num("borderWidth", 1),
		format:      parseFormat(o.Setting("treemap.valueFormat", ",")),
	}
}

// Render parses and renders treemap source to SVG.
func Render(src string, o diagram.Options) ([]byte, error) {
	d, err := Parse(src)
	if err != nil {
		return nil, err
	}
	if o.Title == "" {
		o.Title = d.Title
	}
	r := &renderer{d: d, o: o, s: settingsOf(o), face: svgutil.FaceFor(o.FontFace)}
	return r.svg(), nil
}

// renderer draws one diagram.
type renderer struct {
	d    *Diagram
	o    diagram.Options
	s    settings
	face svgutil.Face
	b    strings.Builder
}

func (r *renderer) svg() []byte {
	o, s := r.o, r.s
	titleH := svgutil.TitleHeight(o.Title, o.FontSize)
	w, h := areaW+2*s.pad, areaH+2*s.pad+titleH
	svgutil.Open(&r.b, w, h, o.FontFace, o.FontSize, o.Palette.Background)
	svgutil.Title(&r.b, o.Title, w/2, s.pad+o.FontSize, o.Palette.Text)
	area := Rect{X: s.pad, Y: s.pad + titleH, W: areaW, H: areaH}
	rects := squarify(values(r.d.Roots), area)
	for i, n := range r.d.Roots {
		r.node(n, r.gapped(rects[i]), theme.Category(i), 0)
	}
	r.b.WriteString("</svg>\n")
	return []byte(r.b.String())
}

// values returns the value of each node.
func values(nodes []*Node) []float64 {
	v := make([]float64, len(nodes))
	for i, n := range nodes {
		v[i] = n.Value
	}
	return v
}

// gapped shrinks a tile by half the gap on each side, so two neighbours
// end up a whole gap apart.
func (r *renderer) gapped(t Rect) Rect {
	g := r.s.gap / 2
	return t.inset(g, g, g, g)
}

// node draws n in t, and its children inside it. hue is the color of its
// top-level section; depth counts the sections above it.
func (r *renderer) node(n *Node, t Rect, hue string, depth int) {
	if t.W < 1 || t.H < 1 || n.Value <= 0 {
		return
	}
	if len(n.Children) == 0 {
		r.leaf(n, t, hue)
		return
	}
	headH := r.s.labelFS + 12
	r.section(n, t, hue, depth, headH)
	inner := t.inset(r.s.gap/2, headH, r.s.gap/2, r.s.gap/2)
	rects := squarify(values(n.Children), inner)
	for i, c := range n.Children {
		r.node(c, r.gapped(rects[i]), hue, depth+1)
	}
}

// look is the fill, stroke, stroke width and text color of a rectangle.
type look struct{ fill, stroke, width, text string }

// lookOf is the look of a node: the theme's, with its classDef over it.
func (r *renderer) lookOf(n *Node, fill, stroke string) look {
	pal := r.o.Palette
	l := look{fill: fill, stroke: stroke, width: svgutil.Num(r.s.borderWidth)}
	st := cssval.Style{}
	if n.Class != "" {
		st = r.d.ClassDefs[n.Class]
	}
	if st.Fill != "" {
		l.fill = st.Fill
	}
	if st.Stroke != "" {
		l.stroke = st.Stroke
	}
	if st.StrokeWidth != "" {
		l.width = st.StrokeWidth
	}
	l.text = theme.TextOn(l.fill, pal.Text)
	if st.Color != "" {
		l.text = st.Color
	}
	return l
}

// section draws a section: a tinted rectangle with its name, and its total,
// in a header band.
func (r *renderer) section(n *Node, t Rect, hue string, depth int, headH float64) {
	pal := r.o.Palette
	tint := math.Max(0.55, 0.85-0.1*float64(depth))
	l := r.lookOf(n, theme.Mix(hue, pal.Background, tint, pal.NodeFill), hue)
	r.rect(t, l)
	fs := r.s.labelFS
	room := t.W - 12
	if r.s.showValues {
		v := r.s.format.format(n.Value)
		vw := r.face.Width(v, r.s.valueFS)
		if vw+40 < room {
			fmt.Fprintf(&r.b, `  <text x="%s" y="%s" fill="%s" font-size="%s" text-anchor="end">%s</text>`+"\n",
				svgutil.Num(t.X+t.W-6), svgutil.Num(t.Y+headH*0.68), svgutil.Esc(l.text), svgutil.Num(r.s.valueFS), svgutil.Esc(v))
			room -= vw + 8
		}
	}
	if headH > t.H {
		return
	}
	if name := r.fit(n.Name, fs, room); name != "" {
		fmt.Fprintf(&r.b, `  <text x="%s" y="%s" fill="%s" font-size="%s" font-weight="bold">%s</text>`+"\n",
			svgutil.Num(t.X+6), svgutil.Num(t.Y+headH*0.68), svgutil.Esc(l.text), svgutil.Num(fs), svgutil.Esc(name))
	}
}

// leaf draws a leaf: a colored rectangle with its name and value centred,
// each left out when it does not fit.
func (r *renderer) leaf(n *Node, t Rect, hue string) {
	pal := r.o.Palette
	l := r.lookOf(n, theme.Mix(hue, pal.Background, 0.45, pal.NodeFill), hue)
	r.rect(t, l)
	fs := r.s.labelFS
	if w := r.face.Width(n.Name, fs); w > t.W-8 && w > 0 {
		fs = math.Floor(fs * (t.W - 8) / w)
	}
	if fs < minFont || t.H < fs+4 {
		return
	}
	value := ""
	if r.s.showValues && t.H >= fs+r.s.valueFS+10 {
		value = r.s.format.format(n.Value)
		if r.face.Width(value, r.s.valueFS) > t.W-8 {
			value = ""
		}
	}
	cx, cy := t.X+t.W/2, t.Y+t.H/2
	nameY := cy + fs*0.35
	if value != "" {
		nameY = cy - 2
	}
	fmt.Fprintf(&r.b, `  <text x="%s" y="%s" fill="%s" font-size="%s" text-anchor="middle">%s</text>`+"\n",
		svgutil.Num(cx), svgutil.Num(nameY), svgutil.Esc(l.text), svgutil.Num(fs), svgutil.Esc(n.Name))
	if value != "" {
		fmt.Fprintf(&r.b, `  <text x="%s" y="%s" fill="%s" font-size="%s" text-anchor="middle" fill-opacity="0.8">%s</text>`+"\n",
			svgutil.Num(cx), svgutil.Num(cy+r.s.valueFS+2), svgutil.Esc(l.text), svgutil.Num(r.s.valueFS), svgutil.Esc(value))
	}
}

// rect draws one rectangle with look l.
func (r *renderer) rect(t Rect, l look) {
	fmt.Fprintf(&r.b, `  <rect x="%s" y="%s" width="%s" height="%s" rx="2" fill="%s" stroke="%s" stroke-width="%s"/>`+"\n",
		svgutil.Num(t.X), svgutil.Num(t.Y), svgutil.Num(t.W), svgutil.Num(t.H), svgutil.Esc(l.fill), svgutil.Esc(l.stroke), svgutil.Esc(l.width))
}

// fit returns s, or s cut short with an ellipsis, to fit width at fontSize;
// "" when not even one letter fits.
func (r *renderer) fit(s string, fontSize, width float64) string {
	if r.face.Width(s, fontSize) <= width {
		return s
	}
	runes := []rune(s)
	for n := len(runes) - 1; n > 0; n-- {
		if t := string(runes[:n]) + "…"; r.face.Width(t, fontSize) <= width {
			return t
		}
	}
	return ""
}
