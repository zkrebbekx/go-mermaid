// Package svgutil holds small formatting helpers shared by the diagram
// renderers: deterministic number formatting and XML text escaping.
package svgutil

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Num formats a float for SVG output deterministically: rounded to two
// decimals with trailing zeros trimmed (e.g. 12, 12.5, 12.25).
func Num(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

// Esc escapes text for safe inclusion in SVG/XML content and attributes.
func Esc(s string) string {
	if !strings.ContainsAny(s, `&<>"'`) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 16)
	for i := range len(s) {
		switch c := s[i]; c {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// helveticaAdvance holds advance widths (per 1000 em units) for printable
// ASCII 32..126, approximating Helvetica/Arial. Used for label sizing so wide
// glyphs (W, m, @) reserve more room than narrow ones (i, l, .).
func helveticaAdvance(i int) int {
	return [...]int{
		278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, // 32..47
		556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, // 48..63
		1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, // 64..79
		667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, // 80..95
		333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, // 96..111
		556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584, // 112..126
	}[i]
}

// courierAdvance is the advance width of every Courier glyph. Courier is a
// fixed-pitch face, so one value covers the whole set.
const courierAdvance = 600

// timesAdvance holds advance widths (per 1000 em units) for printable ASCII
// 32..126 in Times Roman, the standard serif core font.
func timesAdvance(i int) int {
	return [...]int{
		250, 333, 408, 500, 500, 833, 778, 180, 333, 333, 500, 564, 250, 333, 250, 278, // 32..47
		500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 278, 278, 564, 564, 564, 444, // 48..63
		921, 722, 667, 667, 722, 611, 556, 722, 722, 333, 389, 722, 611, 889, 722, 722, // 64..79
		556, 722, 667, 556, 611, 722, 722, 944, 722, 722, 611, 333, 278, 333, 469, 500, // 80..95
		333, 444, 500, 444, 500, 444, 333, 500, 500, 278, 278, 500, 278, 778, 500, 500, // 96..111
		500, 500, 333, 389, 278, 500, 500, 722, 500, 500, 444, 480, 200, 480, 541, // 112..126
	}[i]
}

// Face selects the metric table used to estimate text width. It mirrors the
// three CSS generic families, because the width table must match the family
// the SVG asks the viewer to render with. Measuring Helvetica while the
// viewer draws Courier makes every box the wrong size.
type Face int

const (
	// FaceSans measures with Helvetica metrics, which Arial also matches.
	FaceSans Face = iota
	// FaceSerif measures with Times Roman metrics.
	FaceSerif
	// FaceMono measures with Courier metrics.
	FaceMono
)

// FaceFor maps a CSS font-family value to the closest metric table. It reads
// the first family in the list and falls back to FaceSans, which is what an
// unknown family most often resolves to.
func FaceFor(family string) Face {
	first := family
	if i := strings.IndexByte(first, ','); i >= 0 {
		first = first[:i]
	}
	first = strings.ToLower(strings.TrimSpace(strings.Trim(strings.TrimSpace(first), `"'`)))
	switch first {
	case "monospace", "courier", "courier new", "consolas", "menlo", "monaco", "ui-monospace":
		return FaceMono
	case "serif", "times", "times new roman", "georgia", "garamond", "ui-serif":
		return FaceSerif
	default:
		return FaceSans
	}
}

// isWide reports whether r is in an East Asian wide range. Such a character
// occupies a full em, not the 0.6 em that a non-ASCII fallback would charge.
func isWide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F,
		r >= 0x2E80 && r <= 0x303E,
		r >= 0x3041 && r <= 0x33FF,
		r >= 0x3400 && r <= 0x4DBF,
		r >= 0x4E00 && r <= 0x9FFF,
		r >= 0xA000 && r <= 0xA4CF,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x20000 && r <= 0x2FFFD,
		r >= 0x30000 && r <= 0x3FFFD:
		return true
	default:
		return false
	}
}

// isEmoji reports whether r is in an emoji range. Emoji render wider than a
// full em in most fonts.
func isEmoji(r rune) bool {
	switch {
	case r >= 0x1F000 && r <= 0x1F0FF,
		r >= 0x1F300 && r <= 0x1F5FF,
		r >= 0x1F600 && r <= 0x1F64F,
		r >= 0x1F680 && r <= 0x1F6FF,
		r >= 0x1F900 && r <= 0x1FAFF:
		return true
	default:
		return false
	}
}

// zeroWidthJoiner combines the emoji on either side of it into one glyph.
const zeroWidthJoiner = 0x200D

// Width estimates the rendered width of s at the given font size.
func (f Face) Width(s string, fontSize float64) float64 {
	if f&boldBit != 0 {
		return f.BoldWidth(s, fontSize)
	}
	var em float64
	joined := false
	for _, r := range s {
		if joined {
			// The previous rune was a zero-width joiner, so this one merges
			// into the glyph before it and adds no width of its own.
			joined = r == zeroWidthJoiner
			continue
		}
		joined = r == zeroWidthJoiner
		em += f.runeWidth(r)
	}
	return em * fontSize
}

// asciiAdvance returns the advance of a printable ASCII rune in 1/1000 em.
func (f Face) asciiAdvance(r rune) int {
	switch f {
	case FaceMono:
		return courierAdvance
	case FaceSerif:
		return timesAdvance(int(r - 32))
	case FaceSans:
		fallthrough
	default:
		return helveticaAdvance(int(r - 32))
	}
}

// runeWidth returns the advance of one rune as a fraction of the font size.
func (f Face) runeWidth(r rune) float64 {
	if r >= 32 && r < 127 {
		return float64(f.asciiAdvance(r)) / 1000
	}
	switch {
	case unicode.Is(unicode.Mn, r), unicode.Is(unicode.Me, r), unicode.Is(unicode.Cf, r):
		// Combining marks, enclosing marks and format controls such as the
		// zero-width joiner and the variation selectors take no room of
		// their own; they modify the glyph beside them.
		return 0
	case r >= 0x1F3FB && r <= 0x1F3FF:
		// Skin tone modifiers merge into the emoji they follow.
		return 0
	case f == FaceMono:
		// A fixed-pitch face still doubles the cell for wide characters.
		if isWide(r) {
			return float64(courierAdvance) / 1000 * 2
		}
		return float64(courierAdvance) / 1000
	case isWide(r):
		return 1.0
	case isEmoji(r):
		return 1.2
	}
	return 0.6
}

// TextWidth estimates the rendered width of s at the given font size using
// sans-serif (Helvetica) metrics. Prefer Face.Width when the font family is
// known; this is the default for callers that have no family to hand.
func TextWidth(s string, fontSize float64) float64 {
	return FaceSans.Width(s, fontSize)
}

// SplitLines splits label text on <br>, <br/>, <br /> and literal or escaped
// newlines, returning at least one line.
func SplitLines(s string) []string {
	for _, sep := range []string{"<br/>", "<br />", "<br>"} {
		s = strings.ReplaceAll(s, sep, "\n")
	}
	s = strings.ReplaceAll(s, "\\n", "\n")
	lines := strings.Split(s, "\n")
	// Decode after the split, so an encoded #lt;br#gt; stays text.
	for i, ln := range lines {
		lines[i] = DecodeEntities(ln)
	}
	return lines
}

var entityRe = regexp.MustCompile(`#(\d+|[A-Za-z][A-Za-z0-9]*);`)

// DecodeEntities decodes Mermaid entity codes: #quot; and other HTML entity
// names, and decimal code points such as #35;. Mermaid has no backslash
// escapes, so #quot; is the only way to put a " in a label. A code that
// names no character stays as written.
func DecodeEntities(s string) string {
	if !strings.Contains(s, "#") {
		return s
	}
	return entityRe.ReplaceAllStringFunc(s, func(m string) string {
		body := m[1 : len(m)-1]
		if body[0] >= '0' && body[0] <= '9' {
			n, err := strconv.Atoi(body)
			if err != nil || n <= 0 || n > unicode.MaxRune || (n >= 0xD800 && n <= 0xDFFF) {
				return m
			}
			return string(rune(n))
		}
		if d := html.UnescapeString("&" + body + ";"); d != "&"+body+";" {
			return d
		}
		return m
	})
}

// LabelBackground writes the background box behind an edge label, so the
// edge line does not run through the text. (x, y) is the label anchor: the
// horizontal centre and the baseline of its last line, with lines split as
// SplitLines does. Layout reserves exactly this box for every edge label.
func LabelBackground(b *strings.Builder, label string, x, y float64, face Face, fontSize float64, fill string) {
	box := LabelBox(label, x, y, face, fontSize)
	fmt.Fprintf(b, `    <rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
		Num(box.X), Num(box.Y), Num(box.W), Num(box.H), fill)
	b.WriteByte('\n')
}

// Box is an axis-aligned rectangle: the top-left corner (X, Y) and the size
// (W, H), in SVG user units.
type Box struct {
	X, Y, W, H float64
}

// LabelBox returns the box that LabelBackground fills for an edge label
// anchored at (x, y).
func LabelBox(label string, x, y float64, face Face, fontSize float64) Box {
	lines := SplitLines(label)
	var w float64
	for _, ln := range lines {
		w = max(w, face.Width(ln, fontSize))
	}
	w += 6
	h := fontSize * float64(len(lines))
	return Box{X: x - w/2, Y: y - h, W: w, H: h + 4}
}

// MultilineText writes a centered <text> element whose lines are vertically
// centered around center. extraAttrs is inserted into the <text> tag (e.g.
// ` font-weight="bold"`).
func MultilineText(b *strings.Builder, lines []string, cx, center, lineH float64, fill, extraAttrs string) {
	n := len(lines)
	if n == 0 {
		return
	}
	fmt.Fprintf(b, `<text fill="%s" text-anchor="middle"%s>`, fill, extraAttrs)
	base := center - lineH*float64(n-1)/2
	for i, ln := range lines {
		fmt.Fprintf(b, `<tspan x="%s" y="%s">%s</tspan>`, Num(cx), Num(base+float64(i)*lineH), Esc(ln))
	}
	b.WriteString("</text>")
}

// TitleHeight is the vertical space reserved for a diagram title, or 0 when
// there is no title.
func TitleHeight(title string, fontSize float64) float64 {
	if title == "" {
		return 0
	}
	return fontSize*1.4 + 12
}

// Bounds accumulates a content bounding box in diagram coordinates. A
// renderer feeds it every drawn extent, then uses Offset to shift the
// drawing so nothing sits at a negative coordinate, and Size for the canvas.
// Without this a box that reaches left of the origin, such as a sequence
// note placed left of the first participant, falls outside the canvas and
// the viewer clips it.
type Bounds struct {
	MinX, MinY, MaxX, MaxY float64
	set                    bool
}

// Add grows the bounds to include the point (x, y).
func (b *Bounds) Add(x, y float64) {
	if !b.set {
		b.MinX, b.MinY, b.MaxX, b.MaxY = x, y, x, y
		b.set = true
		return
	}
	if x < b.MinX {
		b.MinX = x
	}
	if y < b.MinY {
		b.MinY = y
	}
	if x > b.MaxX {
		b.MaxX = x
	}
	if y > b.MaxY {
		b.MaxY = y
	}
}

// AddRect grows the bounds to include the box at (x, y) of size w by h.
func (b *Bounds) AddRect(x, y, w, h float64) {
	b.Add(x, y)
	b.Add(x+w, y+h)
}

// AddBox extends the bounds to cover r.
func (b *Bounds) AddBox(r Box) { b.AddRect(r.X, r.Y, r.W, r.H) }

// Frame returns the box around the bounds with pad on every side and titleH
// more room above the top pad, as a cluster box with a title needs.
func (b *Bounds) Frame(pad, titleH float64) Box {
	return Box{
		X: b.MinX - pad,
		Y: b.MinY - pad - titleH,
		W: b.MaxX - b.MinX + pad*2,
		H: b.MaxY - b.MinY + pad*2 + titleH,
	}
}

// Empty reports whether nothing has been added yet.
func (b *Bounds) Empty() bool { return !b.set }

// Offset returns the shift that moves the content so its top-left corner is
// at the origin. Both values are zero or positive.
func (b *Bounds) Offset() (dx, dy float64) {
	if !b.set {
		return 0, 0
	}
	if b.MinX < 0 {
		dx = -b.MinX
	}
	if b.MinY < 0 {
		dy = -b.MinY
	}
	return dx, dy
}

// Size returns the extent of the content after Offset is applied.
func (b *Bounds) Size() (w, h float64) {
	if !b.set {
		return 0, 0
	}
	dx, dy := b.Offset()
	return b.MaxX + dx, b.MaxY + dy
}

// Open writes the <svg> start tag of a w by h canvas and its background rect.
func Open(b *strings.Builder, w, h float64, fontFace string, fontSize float64, background string) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" font-family="%s" font-size="%s">`,
		Num(w), Num(h), Num(w), Num(h), Esc(fontFace), Num(fontSize))
	b.WriteByte('\n')
	fmt.Fprintf(b, `  <rect width="100%%" height="100%%" fill="%s"/>`, background)
	b.WriteByte('\n')
}

// Title writes a bold title centred on cx with its baseline at y. It writes
// nothing for an empty title.
func Title(b *strings.Builder, title string, cx, y float64, fill string) {
	if title == "" {
		return
	}
	fmt.Fprintf(b, `  <text x="%s" y="%s" fill="%s" text-anchor="middle" font-weight="bold">%s</text>`,
		Num(cx), Num(y), fill, Esc(title))
	b.WriteByte('\n')
}
