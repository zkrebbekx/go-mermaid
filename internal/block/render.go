package block

import (
	"fmt"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

// RenderOptions controls block diagram appearance.
type RenderOptions = diagram.Options

const (
	cellW = 110.0
	rowH  = 48.0
	gap   = 8.0
)

// Render parses and renders block-beta source to SVG.
func Render(src string, o RenderOptions) ([]byte, error) {
	d, err := Parse(src)
	if err != nil {
		return nil, err
	}
	return svg(d, o), nil
}

func svg(d *Diagram, o RenderOptions) []byte {
	pal := o.Palette
	pad := o.Padding
	titleH := svgutil.TitleHeight(o.Title, o.FontSize)

	gridW := float64(d.Columns) * cellW
	w := gridW + pad*2
	top := pad + titleH
	h := top + float64(len(d.Rows))*rowH + pad

	var b strings.Builder
	svgutil.Open(&b, w, h, o.FontFace, o.FontSize, pal.Background)
	svgutil.Title(&b, o.Title, w/2, pad+o.FontSize, pal.Text)

	for ri, row := range d.Rows {
		y := top + float64(ri)*rowH
		col := 0
		for _, blk := range row {
			span := blk.Span
			if col+span > d.Columns {
				span = max(d.Columns-col, 1)
			}
			if blk.Space {
				// A gap in the grid: advance the column, draw nothing.
				col += span
				continue
			}
			x := pad + float64(col)*cellW
			bw := float64(span)*cellW - gap
			fmt.Fprintf(&b, `  <rect x="%s" y="%s" width="%s" height="%s" rx="4" fill="%s" stroke="%s"/>`,
				svgutil.Num(x), svgutil.Num(y), svgutil.Num(bw), svgutil.Num(rowH-gap), pal.NodeFill, pal.NodeStroke)
			b.WriteByte('\n')
			fmt.Fprintf(&b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`,
				svgutil.Num(x+bw/2), svgutil.Num(y+(rowH-gap)/2+o.FontSize*0.35), pal.Text, svgutil.Esc(blk.Label))
			b.WriteByte('\n')
			col += blk.Span
		}
	}

	b.WriteString("</svg>\n")
	return []byte(b.String())
}
