package kanban

import (
	"fmt"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

// RenderOptions controls kanban appearance.
type RenderOptions = diagram.Options

const (
	colW    = 160.0
	colGap  = 14.0
	headerH = 30.0
	cardH   = 34.0
	cardGap = 8.0
)

// Render parses and renders kanban source to SVG.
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

	maxCards := 0
	for _, c := range d.Columns {
		if len(c.Cards) > maxCards {
			maxCards = len(c.Cards)
		}
	}

	top := pad + titleH
	w := pad*2 + float64(len(d.Columns))*(colW+colGap)
	h := top + headerH + 8 + float64(maxCards)*(cardH+cardGap) + pad

	var b strings.Builder
	svgutil.Open(&b, w, h, o.FontFace, o.FontSize, pal.Background)
	svgutil.Title(&b, o.Title, w/2, pad+o.FontSize, pal.Text)

	for ci, col := range d.Columns {
		x := pad + float64(ci)*(colW+colGap)
		color := theme.Series(ci)
		fmt.Fprintf(&b, `  <rect x="%s" y="%s" width="%s" height="%s" rx="4" fill="%s"/>`,
			svgutil.Num(x), svgutil.Num(top), svgutil.Num(colW), svgutil.Num(headerH), color)
		b.WriteByte('\n')
		fmt.Fprintf(&b, `  <text x="%s" y="%s" fill="#ffffff" text-anchor="middle" font-weight="bold">%s</text>`,
			svgutil.Num(x+colW/2), svgutil.Num(top+headerH*0.66), svgutil.Esc(col.Title))
		b.WriteByte('\n')
		cy := top + headerH + 8
		for _, card := range col.Cards {
			fmt.Fprintf(&b, `  <rect x="%s" y="%s" width="%s" height="%s" rx="4" fill="%s" stroke="%s"/>`,
				svgutil.Num(x+6), svgutil.Num(cy), svgutil.Num(colW-12), svgutil.Num(cardH), pal.NodeFill, pal.NodeStroke)
			b.WriteByte('\n')
			fmt.Fprintf(&b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`,
				svgutil.Num(x+colW/2), svgutil.Num(cy+cardH/2+o.FontSize*0.35), pal.Text, svgutil.Esc(card.Text))
			b.WriteByte('\n')
			cy += cardH + cardGap
		}
	}

	b.WriteString("</svg>\n")
	return []byte(b.String())
}
