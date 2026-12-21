package xychart

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

// RenderOptions controls xychart appearance.
type RenderOptions = diagram.Options

// seriesColor returns the color for the i-th series.
func seriesColor(i int) string {
	colors := [...]string{"#5B8FF9", "#F6BD16", "#61DDAA", "#7262FD", "#F6903D"}
	return colors[i%len(colors)]
}

const (
	plotW   = 480.0
	plotH   = 280.0
	axisPad = 44.0 // room for y labels / x labels
)

// Render parses and renders xychart source to SVG.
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

// plot is the geometry of the chart area and the options it draws with.
type plot struct {
	o                        RenderOptions
	left, top, bottom, right float64
	lo, hi, span             float64 // the y range; span is 1 when lo equals hi
	band                     float64 // the width of one x category
}

func newPlot(d *Diagram, o RenderOptions) plot {
	// The y-axis title is drawn rotated in the left margin, so widen it.
	yTitleW := 0.0
	if d.YLabel != "" {
		yTitleW = o.FontSize + 6
	}
	pl := plot{o: o}
	pl.left = o.Padding + axisPad + yTitleW
	pl.top = o.Padding + svgutil.TitleHeight(o.Title, o.FontSize)
	pl.bottom = pl.top + plotH
	pl.right = pl.left + plotW

	lo, hi := d.Bounds()
	pl.lo, pl.hi, pl.span = lo, hi, hi-lo
	if pl.span == 0 {
		pl.span = 1
	}
	pl.band = plotW / float64(categoryCount(d))
	return pl
}

// categoryCount returns the number of x bands: the categories, or else the
// longest series, and at least one.
func categoryCount(d *Diagram) int {
	n := len(d.XCats)
	if n == 0 {
		for _, s := range d.Series {
			n = max(n, len(s.Values))
		}
	}
	return max(n, 1)
}

// y returns the pixel row of value v.
func (pl plot) y(v float64) float64 { return pl.bottom - (v-pl.lo)/pl.span*plotH }

func svg(d *Diagram, o RenderOptions) []byte {
	pl := newPlot(d, o)
	w := pl.right + o.Padding
	h := pl.bottom + axisPad + o.Padding

	var b strings.Builder
	svgutil.Open(&b, w, h, o.FontFace, o.FontSize, o.Palette.Background)
	svgutil.Title(&b, o.Title, w/2, o.Padding+o.FontSize, o.Palette.Text)
	pl.writeAxes(&b, d)
	pl.writeBars(&b, d)
	pl.writeLines(&b, d)
	b.WriteString("</svg>\n")
	return []byte(b.String())
}

// writeAxes draws the y-axis title, both axes, the y range and the x
// category labels.
func (pl plot) writeAxes(b *strings.Builder, d *Diagram) {
	o, pal := pl.o, pl.o.Palette
	if d.YLabel != "" {
		cx, cy := o.Padding+o.FontSize, (pl.top+pl.bottom)/2
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle" transform="rotate(-90 %s %s)">%s</text>`,
			svgutil.Num(cx), svgutil.Num(cy), pal.Text,
			svgutil.Num(cx), svgutil.Num(cy), svgutil.Esc(d.YLabel))
		b.WriteByte('\n')
	}
	fmt.Fprintf(b, `  <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s"/><line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s"/>`,
		svgutil.Num(pl.left), svgutil.Num(pl.top), svgutil.Num(pl.left), svgutil.Num(pl.bottom), pal.NodeStroke,
		svgutil.Num(pl.left), svgutil.Num(pl.bottom), svgutil.Num(pl.right), svgutil.Num(pl.bottom), pal.NodeStroke)
	b.WriteByte('\n')
	fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="end">%s</text>`,
		svgutil.Num(pl.left-6), svgutil.Num(pl.bottom), pal.Text, svgutil.Esc(trimNum(pl.lo)))
	b.WriteByte('\n')
	fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="end">%s</text>`,
		svgutil.Num(pl.left-6), svgutil.Num(pl.top+o.FontSize), pal.Text, svgutil.Esc(trimNum(pl.hi)))
	b.WriteByte('\n')
	for i, c := range d.XCats {
		fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`,
			svgutil.Num(pl.left+pl.band*(float64(i)+0.5)), svgutil.Num(pl.bottom+o.FontSize+4), pal.Text, svgutil.Esc(c))
		b.WriteByte('\n')
	}
}

// writeBars draws the bar series side by side within each band.
func (pl plot) writeBars(b *strings.Builder, d *Diagram) {
	barSeries := filter(d.Series, "bar")
	for bi, s := range barSeries {
		color := seriesColor(seriesIdx(d, s))
		bw := pl.band * 0.7 / float64(len(barSeries))
		for i, v := range s.Values {
			x := pl.left + pl.band*float64(i) + pl.band*0.15 + float64(bi)*bw
			y := pl.y(v)
			fmt.Fprintf(b, `  <rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
				svgutil.Num(x), svgutil.Num(y), svgutil.Num(bw), svgutil.Num(pl.bottom-y), color)
			b.WriteByte('\n')
		}
	}
}

// writeLines draws each line series through the band centres.
func (pl plot) writeLines(b *strings.Builder, d *Diagram) {
	for _, s := range filter(d.Series, "line") {
		var p strings.Builder
		for i, v := range s.Values {
			cmd := "L"
			if i == 0 {
				cmd = "M"
			}
			fmt.Fprintf(&p, "%s%s,%s ", cmd, svgutil.Num(pl.left+pl.band*(float64(i)+0.5)), svgutil.Num(pl.y(v)))
		}
		fmt.Fprintf(b, `  <path d="%s" fill="none" stroke="%s" stroke-width="2"/>`,
			strings.TrimSpace(p.String()), seriesColor(seriesIdx(d, s)))
		b.WriteByte('\n')
	}
}

func filter(series []*Series, kind string) []*Series {
	var out []*Series
	for _, s := range series {
		if s.Kind == kind {
			out = append(out, s)
		}
	}
	return out
}

func seriesIdx(d *Diagram, s *Series) int {
	for i, x := range d.Series {
		if x == s {
			return i
		}
	}
	return 0
}

func trimNum(f float64) string {
	if f == float64(int64(f)) {
		return strconv.FormatInt(int64(f), 10)
	}
	return svgutil.Num(f)
}
