package theme

import (
	"fmt"
	"math"

	"github.com/zkrebbekx/go-mermaid/internal/cssval"
)

// Mix returns the color a fraction t of the way from a to b, as #rrggbb,
// or fallback when either is not a color.
func Mix(a, b string, t float64, fallback string) string {
	ca, ok1 := cssval.RGB(a)
	cb, ok2 := cssval.RGB(b)
	if !ok1 || !ok2 {
		return fallback
	}
	c := func(x, y uint8) int { return int(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return fmt.Sprintf("#%02x%02x%02x", c(ca.R, cb.R), c(ca.G, cb.G), c(ca.B, cb.B))
}

// Luminance returns the relative luminance of c (0 for black, 1 for white),
// and false when c is not a color.
func Luminance(c string) (float64, bool) {
	ch, ok := cssval.RGB(c)
	if !ok {
		return 0, false
	}
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(ch.R) + 0.7152*lin(ch.G) + 0.0722*lin(ch.B), true
}

// Contrast returns the contrast ratio of two colors, from 1 to 21, or 21
// when either is not a color (so callers keep what they have).
func Contrast(a, b string) float64 {
	la, ok1 := Luminance(a)
	lb, ok2 := Luminance(b)
	if !ok1 || !ok2 {
		return 21
	}
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TextOn returns the color to write text in on fill: text when it reads
// well there, else whichever of dark and light contrasts more with fill. A
// diagram's style line may set a fill without a text color; this keeps the
// theme's text readable on it.
func TextOn(fill, text string) string {
	if Contrast(text, fill) >= 3 {
		return text
	}
	dark, light := For("default").Text, For("dark").Text
	if Contrast(dark, fill) >= Contrast(light, fill) {
		return dark
	}
	return light
}

// Node returns the fill, stroke and text colors of a shape whose source
// may have styled it: each color given, else the palette's node colors.
// Text not given is the palette's text, or a contrasting color when a fill
// the source chose would hide it.
func (p Palette) Node(fill, stroke, text string) (f, s, t string) {
	f, s, t = p.NodeFill, p.NodeStroke, p.Text
	if fill != "" {
		f = fill
		t = TextOn(fill, p.Text)
	}
	if stroke != "" {
		s = stroke
	}
	if text != "" {
		t = text
	}
	return f, s, t
}

// BackdropOpacity is the opacity for a fill the source chose behind text
// of color text: 1 when the text reads on it, else low enough that the
// color only tints the page. A source written for a light page asks for
// pale fills, which would hide a dark theme's light text.
func BackdropOpacity(fill, text string) float64 {
	if Contrast(text, fill) >= 3 {
		return 1
	}
	return 0.3
}
