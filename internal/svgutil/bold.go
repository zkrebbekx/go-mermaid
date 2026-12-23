package svgutil

import "strings"

// helveticaBoldAdvance holds Helvetica Bold (Arial Bold) advance widths for
// printable ASCII 32..126, per 1000 em units.
func helveticaBoldAdvance(i int) int {
	return [...]int{
		278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278, // 32..47
		556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611, // 48..63
		975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778, // 64..79
		667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556, // 80..95
		333, 556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611, // 96..111
		611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280, 389, 584, // 112..126
	}[i]
}

// boldBit marks a Face that measures bold text (see Face.Bold). It is an
// untyped bit, not a Face value, so a switch over the faces stays complete.
const boldBit = 8

// Bold returns f measuring text drawn with font-weight bold, for use with
// Width and the other measuring methods.
func (f Face) Bold() Face { return f | boldBit }

// BoldWidth estimates the rendered width of s drawn with font-weight bold.
// Sans text is measured with Helvetica Bold. Courier Bold keeps the regular
// pitch. Serif and non-ASCII text are taken as 6% wider than regular.
func (f Face) BoldWidth(s string, fontSize float64) float64 {
	base := f &^ boldBit
	switch base {
	case FaceMono:
		return base.Width(s, fontSize)
	case FaceSerif:
		return base.Width(s, fontSize) * 1.06
	case FaceSans:
	}
	var em float64
	var rest strings.Builder
	for _, r := range s {
		if r >= 32 && r < 127 {
			em += float64(helveticaBoldAdvance(int(r-32))) / 1000
			continue
		}
		rest.WriteRune(r)
	}
	return em*fontSize + base.Width(rest.String(), fontSize)*1.06
}
