package svgcheck

import (
	"regexp"
	"strconv"
	"unicode"

	"github.com/zkrebbekx/go-mermaid/internal/curve"
	"github.com/zkrebbekx/go-mermaid/internal/domain"
)

var pathTok = regexp.MustCompile(`[A-Za-z]|[-0-9.]+`)

// pathReader samples a path one command at a time.
type pathReader struct {
	m    affine
	pts  []domain.Point
	cmd  string
	nums []float64
}

// pathPoints samples a path of one M followed by L, Q and C commands; any
// other path (a second M, an arc) yields nothing.
func pathPoints(d string, m affine) []domain.Point {
	p := &pathReader{m: m}
	for _, tk := range pathTok.FindAllString(d, -1) {
		if !unicode.IsLetter(rune(tk[0])) {
			v, err := strconv.ParseFloat(tk, 64)
			if err != nil {
				return nil
			}
			p.nums = append(p.nums, v)
			continue
		}
		if tk != "M" && tk != "L" && tk != "C" && tk != "Q" {
			return nil
		}
		if p.cmd != "" && !p.flush() {
			return nil
		}
		p.cmd, p.nums = tk, nil
	}
	if p.cmd == "" || !p.flush() {
		return nil
	}
	return p.pts
}

func (p *pathReader) pt(i int) domain.Point {
	x, y := p.m.apply(p.nums[i], p.nums[i+1])
	return domain.Point{X: x, Y: y}
}

// flush samples the command read so far; false means the path is not one
// svgcheck reads.
func (p *pathReader) flush() bool {
	if p.cmd != "M" && len(p.pts) == 0 {
		return false
	}
	switch p.cmd {
	case "M":
		if len(p.pts) > 0 || len(p.nums) < 2 {
			return false
		}
		p.line()
	case "L":
		p.line()
	case "C":
		for i := 0; i+5 < len(p.nums); i += 6 {
			p.pts = append(p.pts, curve.Bezier(p.pts[len(p.pts)-1], p.pt(i), p.pt(i+2), p.pt(i+4))[1:]...)
		}
	case "Q":
		for i := 0; i+3 < len(p.nums); i += 4 {
			a, c, z := p.pts[len(p.pts)-1], p.pt(i), p.pt(i+2)
			// The cubic through the same curve as the quadratic a-c-z.
			c1 := domain.Point{X: a.X + 2*(c.X-a.X)/3, Y: a.Y + 2*(c.Y-a.Y)/3}
			c2 := domain.Point{X: z.X + 2*(c.X-z.X)/3, Y: z.Y + 2*(c.Y-z.Y)/3}
			p.pts = append(p.pts, curve.Bezier(a, c1, c2, z)[1:]...)
		}
	}
	return true
}

// line adds each coordinate pair of the command as a point.
func (p *pathReader) line() {
	for i := 0; i+1 < len(p.nums); i += 2 {
		p.pts = append(p.pts, p.pt(i))
	}
}
