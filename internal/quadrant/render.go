package quadrant

import (
	"fmt"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

// RenderOptions controls quadrant chart appearance.
type RenderOptions = diagram.Options

const (
	plotSize = 320.0
	axisGap  = 26.0 // room for axis labels around the plot
)

// Render parses and renders quadrant chart source to SVG.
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

// plot is the geometry of the square chart and the options it draws with.
type plot struct {
	o                RenderOptions
	left, top, w, h  float64
	midX, midY, half float64
}

func newPlot(o RenderOptions) plot {
	titleH := svgutil.TitleHeight(o.Title, o.FontSize)
	left := o.Padding + axisGap
	top := o.Padding + titleH + axisGap
	return plot{
		o:    o,
		left: left,
		top:  top,
		w:    left + plotSize + axisGap + o.Padding,
		h:    top + plotSize + axisGap + o.Padding,
		midX: left + plotSize/2,
		midY: top + plotSize/2,
		half: plotSize / 2,
	}
}

func svg(d *Diagram, o RenderOptions) []byte {
	pl := newPlot(o)
	var b strings.Builder
	svgutil.Open(&b, pl.w, pl.h, o.FontFace, o.FontSize, o.Palette.Background)
	svgutil.Title(&b, o.Title, pl.w/2, o.Padding+o.FontSize, o.Palette.Text)
	pl.writeGrid(&b)
	pl.writeQuadrantLabels(&b, d)
	pl.writeAxisLabels(&b, d)
	pl.writePoints(&b, d)
	b.WriteString("</svg>\n")
	return []byte(b.String())
}

// writeGrid draws the four quadrant fills, the border and the mid lines.
func (pl plot) writeGrid(b *strings.Builder) {
	stroke := pl.o.Palette.NodeStroke
	rect := func(x, y float64, fill string) {
		fmt.Fprintf(b, `  <rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
			svgutil.Num(x), svgutil.Num(y), svgutil.Num(pl.half), svgutil.Num(pl.half), fill)
		b.WriteByte('\n')
	}
	rect(pl.midX, pl.top, "#e8f5e9")  // Q1 top-right
	rect(pl.left, pl.top, "#fff8e1")  // Q2 top-left
	rect(pl.left, pl.midY, "#fbe9e7") // Q3 bottom-left
	rect(pl.midX, pl.midY, "#e3f2fd") // Q4 bottom-right

	fmt.Fprintf(b, `  <rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s"/>`,
		svgutil.Num(pl.left), svgutil.Num(pl.top), svgutil.Num(plotSize), svgutil.Num(plotSize), stroke)
	b.WriteByte('\n')
	fmt.Fprintf(b, `  <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s"/><line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s"/>`,
		svgutil.Num(pl.midX), svgutil.Num(pl.top), svgutil.Num(pl.midX), svgutil.Num(pl.top+plotSize), stroke,
		svgutil.Num(pl.left), svgutil.Num(pl.midY), svgutil.Num(pl.left+plotSize), svgutil.Num(pl.midY), stroke)
	b.WriteByte('\n')
}

// writeQuadrantLabels names each quadrant at its top.
func (pl plot) writeQuadrantLabels(b *strings.Builder, d *Diagram) {
	qlabel := func(text string, cx, qy float64) {
		if text == "" {
			return
		}
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`,
			svgutil.Num(cx), svgutil.Num(qy), pl.o.Palette.Text, svgutil.Esc(text))
		b.WriteByte('\n')
	}
	fs := pl.o.FontSize
	qlabel(d.Quadrant[0], pl.midX+pl.half/2, pl.top+fs+2)
	qlabel(d.Quadrant[1], pl.left+pl.half/2, pl.top+fs+2)
	qlabel(d.Quadrant[2], pl.left+pl.half/2, pl.midY+fs+2)
	qlabel(d.Quadrant[3], pl.midX+pl.half/2, pl.midY+fs+2)
}

// writeAxisLabels writes the x-axis labels under the plot and the y-axis
// labels up its left edge.
func (pl plot) writeAxisLabels(b *strings.Builder, d *Diagram) {
	fs, fill := pl.o.FontSize, pl.o.Palette.Text
	axisText := func(text string, x, y, anchor string) {
		if text == "" {
			return
		}
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="%s">%s</text>`, x, y, fill, anchor, svgutil.Esc(text))
		b.WriteByte('\n')
	}
	by := svgutil.Num(pl.top + plotSize + fs + 4)
	axisText(d.XLeft, svgutil.Num(pl.left), by, "start")
	axisText(d.XRight, svgutil.Num(pl.left+plotSize), by, "end")
	// Y-axis labels run vertically along the left edge so long text fits in the
	// narrow gutter instead of spilling off the canvas.
	yAxisText := func(text string, cy float64) {
		if text == "" {
			return
		}
		lx := pl.left - fs
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle" transform="rotate(-90 %s %s)">%s</text>`,
			svgutil.Num(lx), svgutil.Num(cy), fill, svgutil.Num(lx), svgutil.Num(cy), svgutil.Esc(text))
		b.WriteByte('\n')
	}
	yAxisText(d.YTop, pl.top+plotSize/4)
	yAxisText(d.YBottom, pl.top+plotSize*3/4)
}

// writePoints draws each point, X to the right and Y up, with its label.
func (pl plot) writePoints(b *strings.Builder, d *Diagram) {
	o, pal := pl.o, pl.o.Palette
	face := svgutil.FaceFor(o.FontFace)
	for _, p := range d.Points {
		cx := pl.left + clampUnit(p.X)*plotSize
		cy := pl.top + (1-clampUnit(p.Y))*plotSize
		fmt.Fprintf(b, `  <circle cx="%s" cy="%s" r="6" fill="%s" stroke="%s"/>`,
			svgutil.Num(cx), svgutil.Num(cy), pal.NodeFill, pal.NodeStroke)
		b.WriteByte('\n')
		// Place the label to the right of the dot, but flip it left when it would
		// run past the right margin.
		lx, anchor := cx+9, "start"
		if cx+9+face.Width(p.Label, o.FontSize) > pl.w-o.Padding {
			lx, anchor = cx-9, "end"
		}
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="%s">%s</text>`,
			svgutil.Num(lx), svgutil.Num(cy+o.FontSize*0.35), pal.Text, anchor, svgutil.Esc(p.Label))
		b.WriteByte('\n')
	}
}

func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
