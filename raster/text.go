package raster

import (
	_ "embed"
	"encoding/hex"
	xhtml "html"
	"image"
	"image/color"
	"math"
	"regexp"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"

	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

// oksvg does not render <text>, so we draw labels ourselves. We control the
// SVG format, so a light regex pass over <text>/<tspan> elements is enough.

var (
	textRe   = regexp.MustCompile(`(?s)<text\b([^>]*)>(.*?)</text>`)
	tspanRe  = regexp.MustCompile(`(?s)<tspan\b([^>]*)>(.*?)</tspan>`)
	attrRe   = regexp.MustCompile(`([\w-]+)="([^"]*)"`)
	groupRe  = regexp.MustCompile(`<g transform="translate\(([0-9.-]+),([0-9.-]+)\)">`)
	rotateRe = regexp.MustCompile(`rotate\(\s*(-?[0-9.]+)(?:[ ,]+(-?[0-9.]+)[ ,]+(-?[0-9.]+))?\s*\)`)
)

// Arimo has the advance widths of Helvetica and Arial, which layout measures
// with (svgutil.TextWidth). Text in the PNG then fills exactly the room that
// layout reserved, as in a browser. See fonts/OFL.txt for its licence.
var (
	//go:embed fonts/Arimo-Regular.ttf
	arimoRegular []byte
	//go:embed fonts/Arimo-Bold.ttf
	arimoBold []byte
)

// fonts holds the parsed embedded faces for one rasterization. A face that
// fails to parse stays nil, and text in it is skipped.
type fonts struct {
	regular, bold *opentype.Font
}

func loadFonts() fonts {
	var f fonts
	if fnt, err := opentype.Parse(arimoRegular); err == nil {
		f.regular = fnt
	}
	if fnt, err := opentype.Parse(arimoBold); err == nil {
		f.bold = fnt
	}
	return f
}

// forWeight returns the face for an SVG font-weight value.
func (f fonts) forWeight(weight string) *opentype.Font {
	if weight == "bold" {
		return f.bold
	}
	return f.regular
}

// textStyle is how one text element is drawn.
type textStyle struct {
	font   *opentype.Font
	fill   color.Color
	anchor string // SVG text-anchor: "", "middle" or "end"
	size   float64
	scale  float64
}

// point is a position in SVG user units, before scaling.
type point struct{ x, y float64 }

// drawText overlays the SVG's text elements onto img at the given scale.
// Text inside the content group inherits that group's translate; text before
// it (e.g. the title) does not.
func drawText(img *image.RGBA, svg string, scale, rootSize float64) {
	faces := loadFonts()
	gx, gy, gIdx := 0.0, 0.0, -1
	if loc := groupRe.FindStringSubmatchIndex(svg); loc != nil {
		gx = numAttr(svg[loc[2]:loc[3]], "0")
		gy = numAttr(svg[loc[4]:loc[5]], "0")
		gIdx = loc[0]
	}
	for _, loc := range textRe.FindAllStringSubmatchIndex(svg, -1) {
		ox, oy := 0.0, 0.0
		if gIdx >= 0 && loc[0] > gIdx {
			ox, oy = gx, gy
		}
		attrs := parseAttrs(svg[loc[2]:loc[3]])
		inner := svg[loc[4]:loc[5]]
		st := textStyle{
			font:   faces.forWeight(attrs["font-weight"]),
			fill:   colorOf(attrs["fill"]),
			anchor: attrs["text-anchor"],
			size:   sizeOf(attrs["font-size"], rootSize),
			scale:  scale,
		}
		dy := numAttr(attrs["dy"], "0") // baseline shift, e.g. dy="-2" on labels

		if strings.Contains(inner, "<tspan") {
			for _, ts := range tspanRe.FindAllStringSubmatch(inner, -1) {
				ta := parseAttrs(ts[1])
				x := numAttr(ta["x"], attrs["x"])
				y := numAttr(ta["y"], attrs["y"]) + numAttr(ta["dy"], "0") + dy
				drawString(img, xhtml.UnescapeString(ts[2]), point{x + ox, y + oy}, st)
			}
			continue
		}
		x := numAttr(attrs["x"], "0")
		y := numAttr(attrs["y"], "0") + dy
		if m := rotateRe.FindStringSubmatch(attrs["transform"]); m != nil {
			ang, _ := strconv.ParseFloat(m[1], 64)
			cx, cy := x, y
			if m[2] != "" {
				cx, _ = strconv.ParseFloat(m[2], 64)
				cy, _ = strconv.ParseFloat(m[3], 64)
			}
			drawRotated(img, xhtml.UnescapeString(inner), point{x + ox, y + oy}, point{cx + ox, cy + oy}, ang, st)
			continue
		}
		drawString(img, xhtml.UnescapeString(inner), point{x + ox, y + oy}, st)
	}
}

// buildFace returns a font face sized to px and the advance width of s. The
// embedded font has the widths layout measures, so text normally fits as is.
// For a character that layout measures with a fallback width, the face is
// shrunk to the width layout reserved, so glyphs stay in place.
func buildFace(s string, st textStyle) (face font.Face, advance float64) {
	if st.font == nil {
		return nil, 0
	}
	size, scale := st.size, st.scale
	px := size * scale
	face, err := opentype.NewFace(st.font, &opentype.FaceOptions{Size: px, DPI: 72})
	if err != nil {
		return nil, 0
	}
	adv := float64(font.MeasureString(face, s)) / 64
	// Advances round to 1/64 px, so allow half a pixel before shrinking.
	if reserved := svgutil.TextWidth(s, size) * scale; reserved > 0 && adv > reserved+0.5 {
		_ = face.Close()
		px *= reserved / adv
		face, err = opentype.NewFace(st.font, &opentype.FaceOptions{Size: px, DPI: 72})
		if err != nil {
			return nil, 0
		}
		adv = float64(font.MeasureString(face, s)) / 64
	}
	return face, adv
}

// drawRotated renders s horizontally to a temp image, then rotates it by ang
// degrees about pivot onto img. oksvg ignores text transforms, so the
// rotation is applied here (used for vertical axis labels).
func drawRotated(img *image.RGBA, s string, at, pivot point, ang float64, st textStyle) {
	if strings.TrimSpace(s) == "" {
		return
	}
	x, y, size, scale := at.x, at.y, st.size, st.scale
	px, py := pivot.x*scale, pivot.y*scale
	face, adv := buildFace(s, st)
	if face == nil {
		return
	}
	defer func() { _ = face.Close() }()

	startX := x * scale
	switch st.anchor {
	case "middle":
		startX -= adv / 2
	case "end":
		startX -= adv
	}
	ascent := size * scale * 0.8
	descent := size * scale * 0.3
	topY := y*scale - ascent
	tw := int(math.Ceil(adv)) + 2
	th := int(math.Ceil(ascent+descent)) + 2
	if tw <= 0 || th <= 0 {
		return
	}
	tmp := image.NewRGBA(image.Rect(0, 0, tw, th))
	d := &font.Drawer{Dst: tmp, Src: image.NewUniform(st.fill), Face: face}
	d.Dot = fixed.Point26_6{X: 0, Y: fixed.Int26_6(ascent * 64)}
	d.DrawString(s)

	rad := ang * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	s2d := f64.Aff3{
		cos, -sin, cos*(startX-px) - sin*(topY-py) + px,
		sin, cos, sin*(startX-px) + cos*(topY-py) + py,
	}
	xdraw.BiLinear.Transform(img, s2d, tmp, tmp.Bounds(), xdraw.Over, nil)
}

func drawString(img *image.RGBA, s string, at point, st textStyle) {
	if strings.TrimSpace(s) == "" {
		return
	}
	face, adv := buildFace(s, st)
	if face == nil {
		return
	}
	defer func() { _ = face.Close() }()

	d := &font.Drawer{Dst: img, Src: image.NewUniform(st.fill), Face: face}
	dx := at.x * st.scale
	switch st.anchor {
	case "middle":
		dx -= adv / 2
	case "end":
		dx -= adv
	}
	d.Dot = fixed.Point26_6{X: fixed.Int26_6(dx * 64), Y: fixed.Int26_6(at.y * st.scale * 64)}
	d.DrawString(s)
}

func parseAttrs(s string) map[string]string {
	m := map[string]string{}
	for _, a := range attrRe.FindAllStringSubmatch(s, -1) {
		m[a[1]] = a[2]
	}
	return m
}

func numAttr(v, fallback string) float64 {
	if v == "" {
		v = fallback
	}
	f, _ := strconv.ParseFloat(v, 64)
	return f
}

func sizeOf(v string, root float64) float64 {
	if v == "" {
		if root > 0 {
			return root
		}
		return 14
	}
	f, _ := strconv.ParseFloat(v, 64)
	if f <= 0 {
		return 14
	}
	return f
}

// colorOf parses #rgb/#rrggbb (defaulting to black). "none" stays transparent.
func colorOf(s string) color.Color {
	s = strings.TrimSpace(s)
	if s == "" {
		return color.Black
	}
	if !strings.HasPrefix(s, "#") {
		return color.Black
	}
	digits := s[1:]
	if len(digits) == 3 {
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	}
	rgb, err := hex.DecodeString(digits)
	if err != nil || len(rgb) != 3 {
		return color.Black
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
}
