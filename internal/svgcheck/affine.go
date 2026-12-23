package svgcheck

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// errTransform reports a transform attribute that svgcheck cannot read.
var errTransform = errors.New("svgcheck: unsupported transform")

// affine is the matrix [a c e; b d f; 0 0 1].
type affine struct{ a, b, c, d, e, f float64 }

func identity() affine { return affine{a: 1, d: 1} }

func translate(x, y float64) affine { return affine{a: 1, d: 1, e: x, f: y} }

func (m affine) mul(n affine) affine {
	return affine{
		a: m.a*n.a + m.c*n.b, b: m.b*n.a + m.d*n.b,
		c: m.a*n.c + m.c*n.d, d: m.b*n.c + m.d*n.d,
		e: m.a*n.e + m.c*n.f + m.e, f: m.b*n.e + m.d*n.f + m.f,
	}
}

func (m affine) apply(x, y float64) (px, py float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

// parseTransform reads the translate, rotate and scale lists the renderers
// write; anything else is an error, so a new kind is noticed.
func parseTransform(s string) (affine, error) {
	m := identity()
	s = strings.TrimSpace(s)
	for s != "" {
		open := strings.IndexByte(s, '(')
		end := strings.IndexByte(s, ')')
		if open < 0 || end < open {
			return m, fmt.Errorf("%w: %q", errTransform, s)
		}
		v, err := transformArgs(s[open+1 : end])
		if err != nil {
			return m, fmt.Errorf("%w: %q", errTransform, s)
		}
		t, ok := transformOf(strings.TrimSpace(s[:open]), v)
		if !ok {
			return m, fmt.Errorf("%w: %q", errTransform, s)
		}
		m = m.mul(t)
		s = strings.TrimLeft(s[end+1:], " ,")
	}
	return m, nil
}

// transformArgs reads the numbers between a transform's parentheses.
func transformArgs(s string) ([]float64, error) {
	var v []float64
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		x, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return nil, err
		}
		v = append(v, x)
	}
	return v, nil
}

// transformOf is the matrix of one transform; ok is false for a name or an
// argument count it does not know.
func transformOf(name string, v []float64) (affine, bool) {
	switch {
	case name == "translate" && len(v) == 1:
		return translate(v[0], 0), true
	case name == "translate" && len(v) == 2:
		return translate(v[0], v[1]), true
	case name == "scale" && len(v) == 1:
		return affine{a: v[0], d: v[0]}, true
	case name == "scale" && len(v) == 2:
		return affine{a: v[0], d: v[1]}, true
	case name == "rotate" && (len(v) == 1 || len(v) == 3):
		r := v[0] * math.Pi / 180
		t := affine{a: math.Cos(r), b: math.Sin(r), c: -math.Sin(r), d: math.Cos(r)}
		if len(v) == 3 {
			t = translate(v[1], v[2]).mul(t).mul(translate(-v[1], -v[2]))
		}
		return t, true
	}
	return affine{}, false
}
