package radar

import (
	"fmt"
	"math"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

// RenderOptions controls radar appearance.
type RenderOptions = diagram.Options

// curveColor returns the stroke for the i-th curve.
func curveColor(i int) string {
	colors := [...]string{"#5B8FF9", "#F6903D", "#61DDAA", "#7262FD", "#F6BD16"}
	return colors[i%len(colors)]
}

const (
	radius = 150.0
	margin = 70.0 // room for axis labels around the plot
)

// Render parses and renders radar-beta source to SVG.
func Render(src string, o RenderOptions) ([]byte, error) {
	d, err := Parse(src)
	if err != nil {
		return nil, err
	}
	if o.Title == "" {
		o.Title = d.Title
	}
	return svg(d, o), nil
}

// chart is the geometry of the radar and the options it draws with.
type chart struct {
	o      RenderOptions
	titleH float64
	cx, cy float64 // centre
	n      int     // number of axes
}

// point returns the position at frac of the radius along axis i.
func (c chart) point(i int, frac float64) (x, y float64) {
	a := -math.Pi/2 + 2*math.Pi*float64(i)/float64(c.n)
	return c.cx + radius*frac*math.Cos(a), c.cy + radius*frac*math.Sin(a)
}

// polygon returns closed path data through one point per axis, at the
// fraction of the radius that frac gives for the axis.
func (c chart) polygon(frac func(i int) float64) string {
	var p strings.Builder
	for i := range c.n {
		x, y := c.point(i, frac(i))
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&p, "%s%s,%s ", cmd, svgutil.Num(x), svgutil.Num(y))
	}
	return p.String() + "Z"
}

func svg(d *Diagram, o RenderOptions) []byte {
	titleH := svgutil.TitleHeight(o.Title, o.FontSize)
	c := chart{
		o:      o,
		titleH: titleH,
		cx:     o.Padding + margin + radius,
		cy:     o.Padding + titleH + margin + radius,
		n:      len(d.Axes),
	}
	w := c.cx + radius + margin + o.Padding
	h := c.cy + radius + margin + o.Padding

	var b strings.Builder
	svgutil.Open(&b, w, h, o.FontFace, o.FontSize, o.Palette.Background)
	svgutil.Title(&b, o.Title, w/2, o.Padding+o.FontSize, o.Palette.Text)
	c.writeGrid(&b, d)
	c.writeCurves(&b, d)
	c.writeLegend(&b, d)
	b.WriteString("</svg>\n")
	return []byte(b.String())
}

// writeGrid draws the concentric rings, the spokes and the axis labels.
func (c chart) writeGrid(b *strings.Builder, d *Diagram) {
	pal := c.o.Palette
	for _, frac := range []float64{0.25, 0.5, 0.75, 1.0} {
		ring := c.polygon(func(int) float64 { return frac })
		fmt.Fprintf(b, `  <path d="%s" fill="none" stroke="%s" stroke-opacity="0.4"/>`, ring, pal.NodeStroke)
		b.WriteByte('\n')
	}
	for i, ax := range d.Axes {
		x, y := c.point(i, 1)
		fmt.Fprintf(b, `  <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-opacity="0.4"/>`,
			svgutil.Num(c.cx), svgutil.Num(c.cy), svgutil.Num(x), svgutil.Num(y), pal.NodeStroke)
		b.WriteByte('\n')
		lx, ly := c.point(i, 1.12)
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`,
			svgutil.Num(lx), svgutil.Num(ly), pal.Text, svgutil.Esc(ax))
		b.WriteByte('\n')
	}
}

// writeCurves draws one filled polygon per curve. A missing value is zero.
func (c chart) writeCurves(b *strings.Builder, d *Diagram) {
	maxV := d.Max()
	for ci, cv := range d.Curves {
		color := curveColor(ci)
		poly := c.polygon(func(i int) float64 {
			if i < len(cv.Values) {
				return cv.Values[i] / maxV
			}
			return 0
		})
		fmt.Fprintf(b, `  <path d="%s" fill="%s" fill-opacity="0.2" stroke="%s" stroke-width="2"/>`, poly, color, color)
		b.WriteByte('\n')
	}
}

// writeLegend lists each curve's color and name in the top-left corner.
func (c chart) writeLegend(b *strings.Builder, d *Diagram) {
	o := c.o
	for ci, cv := range d.Curves {
		ly := o.Padding + c.titleH + float64(ci)*(o.FontSize+6)
		fmt.Fprintf(b, `  <rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
			svgutil.Num(o.Padding), svgutil.Num(ly), svgutil.Num(o.FontSize), svgutil.Num(o.FontSize), curveColor(ci))
		b.WriteByte('\n')
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s">%s</text>`,
			svgutil.Num(o.Padding+o.FontSize+5), svgutil.Num(ly+o.FontSize*0.85), o.Palette.Text, svgutil.Esc(cv.Name))
		b.WriteByte('\n')
	}
}
