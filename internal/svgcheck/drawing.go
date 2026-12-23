// Package svgcheck reads the lines and label boxes out of a rendered
// relationship diagram, so a test can check that no label hides a line or
// another label. Only tests use it.
package svgcheck

import (
	"encoding/xml"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/curve"
	"github.com/zkrebbekx/go-mermaid/internal/domain"
)

// Drawing is what a relationship-diagram picture holds, in the picture's own
// coordinates: its open lines (each <path fill="none"> outside <defs>,
// curves sampled) and its label backgrounds (each rect with rx="2" and
// fill-opacity="0.85", the renderers' label plate).
type Drawing struct {
	Lines  [][]domain.Point
	Labels []curve.Box
}

// reader walks the elements of a picture, keeping the transform in force
// and whether it is inside <defs>.
type reader struct {
	out   Drawing
	stack []affine
	defs  int
}

// ReadDrawing reads the lines and label plates of svg.
func ReadDrawing(svg []byte) (Drawing, error) {
	r := &reader{stack: []affine{identity()}}
	d := xml.NewDecoder(strings.NewReader(string(svg)))
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return r.out, nil
		}
		if err != nil {
			return r.out, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if err := r.start(t); err != nil {
				return r.out, err
			}
		case xml.EndElement:
			if t.Name.Local == "defs" {
				r.defs--
			}
			r.stack = r.stack[:len(r.stack)-1]
		}
	}
}

// start reads one opening element: its transform, and the line or label
// plate it draws.
func (r *reader) start(t xml.StartElement) error {
	m := r.stack[len(r.stack)-1]
	attr := map[string]string{}
	for _, a := range t.Attr {
		attr[a.Name.Local] = a.Value
	}
	if v, ok := attr["transform"]; ok {
		tm, err := parseTransform(v)
		if err != nil {
			return err
		}
		m = m.mul(tm)
	}
	r.stack = append(r.stack, m)
	switch {
	case t.Name.Local == "defs":
		r.defs++
	case r.defs > 0:
	case t.Name.Local == "path" && attr["fill"] == "none":
		if pts := pathPoints(attr["d"], m); len(pts) > 1 {
			r.out.Lines = append(r.out.Lines, pts)
		}
	case t.Name.Local == "rect" && attr["rx"] == "2" && attr["fill-opacity"] == "0.85":
		r.out.Labels = append(r.out.Labels, plate(attr, m))
	}
	return nil
}

// plate is the box a label rect covers, after the transform m.
func plate(attr map[string]string, m affine) curve.Box {
	f := func(k string) float64 { v, _ := strconv.ParseFloat(attr[k], 64); return v }
	x0, y0 := m.apply(f("x"), f("y"))
	x1, y1 := m.apply(f("x")+f("width"), f("y")+f("height"))
	return curve.Box{X: math.Min(x0, x1), Y: math.Min(y0, y1), W: math.Abs(x1 - x0), H: math.Abs(y1 - y0)}
}

// HiddenLabels counts the label plates drawn over a line other than their
// own (a plate sits on its own line, so one crossed by two lines hides
// another), and the pairs of plates that overlap.
func HiddenLabels(svg []byte) (onLines, overlapping int, err error) {
	dr, err := ReadDrawing(svg)
	if err != nil {
		return 0, 0, err
	}
	for i, b := range dr.Labels {
		hits := 0
		for _, l := range dr.Lines {
			if curve.Crosses(l, b) {
				hits++
			}
		}
		if hits > 1 {
			onLines++
		}
		for _, o := range dr.Labels[i+1:] {
			if math.Min(b.X+b.W, o.X+o.W)-math.Max(b.X, o.X) > 1 && math.Min(b.Y+b.H, o.Y+o.H)-math.Max(b.Y, o.Y) > 1 {
				overlapping++
			}
		}
	}
	return onLines, overlapping, nil
}
