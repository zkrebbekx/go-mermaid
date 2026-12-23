package treemap

import (
	"math"
	"slices"
)

// Rect is an axis-aligned rectangle.
type Rect struct{ X, Y, W, H float64 }

// inset returns r shrunk by left, top, right and bottom; a side that would
// go negative is zero.
func (r Rect) inset(left, top, right, bottom float64) Rect {
	return Rect{X: r.X + left, Y: r.Y + top, W: math.Max(0, r.W-left-right), H: math.Max(0, r.H-top-bottom)}
}

// squarify tiles r with one rectangle per value, each with an area in
// proportion to its value, keeping the rectangles as close to square as it
// can (Bruls, Huizing and van Wijk, "Squarified Treemaps", 2000). It
// returns the rectangles in the order of values; a value of 0 or less gets
// an empty rectangle.
func squarify(values []float64, r Rect) []Rect {
	out := make([]Rect, len(values))
	total := 0.0
	var order []int
	for i, v := range values {
		if v > 0 {
			total += v
			order = append(order, i)
		}
	}
	if total <= 0 || r.W <= 0 || r.H <= 0 {
		return out
	}
	// Larger values first: the algorithm places them while the free space
	// is still wide, which keeps the ratios low.
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case values[a] > values[b]:
			return -1
		case values[a] < values[b]:
			return 1
		}
		return 0
	})
	scale := r.W * r.H / total
	free := r
	for len(order) > 0 {
		n := rowLength(order, values, scale, math.Min(free.W, free.H))
		free = layRow(order[:n], values, scale, free, out)
		order = order[n:]
	}
	return out
}

// rowLength is how many of the next values go in one row along a side of
// length side: values are added while the worst aspect ratio in the row
// does not get worse.
func rowLength(order []int, values []float64, scale, side float64) int {
	sum, lo, hi := 0.0, math.Inf(1), 0.0
	best := math.Inf(1)
	for n, i := range order {
		a := values[i] * scale
		s, l, h := sum+a, math.Min(lo, a), math.Max(hi, a)
		w := worst(s, l, h, side)
		if n > 0 && w > best {
			return n
		}
		sum, lo, hi, best = s, l, h, w
	}
	return len(order)
}

// worst is the largest aspect ratio in a row of areas summing to s, with
// smallest area lo and largest hi, laid along a side of length side.
func worst(s, lo, hi, side float64) float64 {
	s2, w2 := s*s, side*side
	return math.Max(w2*hi/s2, s2/(w2*lo))
}

// layRow places one row of rectangles along the shorter side of free, in
// out, and returns the space left after it.
func layRow(row []int, values []float64, scale float64, free Rect, out []Rect) Rect {
	s := 0.0
	for _, i := range row {
		s += values[i] * scale
	}
	if free.W >= free.H {
		// A column on the left, as wide as its area needs.
		colW := s / free.H
		y := free.Y
		for _, i := range row {
			h := values[i] * scale / colW
			out[i] = Rect{X: free.X, Y: y, W: colW, H: h}
			y += h
		}
		return Rect{X: free.X + colW, Y: free.Y, W: math.Max(0, free.W-colW), H: free.H}
	}
	rowH := s / free.W
	x := free.X
	for _, i := range row {
		w := values[i] * scale / rowH
		out[i] = Rect{X: x, Y: free.Y, W: w, H: rowH}
		x += w
	}
	return Rect{X: free.X, Y: free.Y + rowH, W: free.W, H: math.Max(0, free.H-rowH)}
}
