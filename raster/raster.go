// Package raster rasterizes go-mermaid SVG output to PNG. It is a separate
// package so the core mermaid library stays dependency-free: only programs
// that need PNG pull in the SVG rasterizer.
//
//	png, err := raster.PNG("graph TD\n A --> B", mermaid.WithTheme(mermaid.Dark))
package raster

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

// errNoSize reports an SVG whose view box scales to zero pixels.
var errNoSize = errors.New("rasterize: svg has no size")

// PNG renders Mermaid source to SVG and rasterizes it to a PNG image. The
// scale multiplies the SVG's intrinsic pixel size (1 = same size, 2 = 2x).
func PNG(src string, scale float64, opts ...mermaid.Option) ([]byte, error) {
	svg, err := mermaid.Render(src, opts...)
	if err != nil {
		return nil, err
	}
	return RasterizeSVG(svg, scale)
}

// RasterizeSVG converts an SVG document to PNG bytes at the given scale.
func RasterizeSVG(svg []byte, scale float64) ([]byte, error) {
	if scale <= 0 {
		scale = 1
	}
	icon, err := oksvg.ReadIconStream(bytes.NewReader(defaultStrokeWidth(fillRadii(svg))))
	if err != nil {
		return nil, fmt.Errorf("rasterize: parse svg: %w", err)
	}
	w := int(icon.ViewBox.W * scale)
	h := int(icon.ViewBox.H * scale)
	if w <= 0 || h <= 0 {
		return nil, errNoSize
	}
	// Target the exact scaled size, not the whole-pixel image size. Rounding
	// would make the x and y scales differ slightly, and oksvg then strokes
	// in local space, which scales line widths that scaleStrokes scales too.
	icon.SetTarget(0, 0, icon.ViewBox.W*scale, icon.ViewBox.H*scale)
	scaleStrokes(icon)

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	// oksvg drops the page background, a rect sized 100% by 100%, because it
	// reads a percentage as no size. Paint it first, as a browser does.
	if bg, ok := pageFill(svg); ok {
		draw.Draw(img, img.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	}
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)
	icon.Draw(raster, 1.0)

	// oksvg ignores markers and <text>; draw arrowheads and labels ourselves.
	drawArrows(img, string(svg), scale)
	drawText(img, string(svg), scale, rootFontSize(svg))

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("rasterize: encode png: %w", err)
	}
	return buf.Bytes(), nil
}

var (
	rootTagRe     = regexp.MustCompile(`<svg(?:\s[^>]*)?>`)
	commentRe     = regexp.MustCompile(`(?s)<!--.*?-->`)
	strokeWidthRe = regexp.MustCompile(`(?:^|[\s;"'])stroke-width\s*[=:]`)
)

// defaultStrokeWidth gives the root <svg> the SVG initial stroke-width of 1
// when it sets none. oksvg's own default is 2, which drew every border
// without an explicit width twice as heavy as a browser does.
func defaultStrokeWidth(svg []byte) []byte {
	loc := rootTag(svg)
	if len(loc) < 2 || strokeWidthRe.Match(svg[loc[0]+len("<svg"):loc[1]]) {
		return svg
	}
	at := loc[0] + len("<svg")
	out := make([]byte, 0, len(svg)+len(` stroke-width="1"`))
	out = append(out, svg[:at]...)
	out = append(out, ` stroke-width="1"`...)
	return append(out, svg[at:]...)
}

// rootTag returns the span of the first <svg> tag outside a comment.
func rootTag(svg []byte) []int {
	comments := commentRe.FindAllIndex(svg, -1)
	for _, loc := range rootTagRe.FindAllIndex(svg, -1) {
		inside := false
		for _, c := range comments {
			if loc[0] >= c[0] && loc[0] < c[1] {
				inside = true
				break
			}
		}
		if !inside {
			return loc
		}
	}
	return nil
}

// scaleStrokes widens every stroke and its dash pattern by the icon's
// transform. oksvg scales path geometry but hands line widths and dashes to
// the rasterizer as written, so at scale 2 lines were drawn at half weight.
func scaleStrokes(icon *oksvg.SvgIcon) {
	k := math.Sqrt(math.Abs(icon.Transform.A * icon.Transform.D))
	for i := range icon.SVGPaths {
		p := &icon.SVGPaths[i]
		p.LineWidth *= k
		p.DashOffset *= k
		if p.Dash == nil {
			continue
		}
		// Paths can share one Dash slice, so scale a copy.
		dash := make([]float64, len(p.Dash))
		for j, v := range p.Dash {
			dash[j] = v * k
		}
		p.Dash = dash
	}
}

var (
	rectTagRe = regexp.MustCompile(`<rect\s[^>]*>`)
	radiusRe  = regexp.MustCompile(`\s(rx|ry)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// fillRadii gives every <rect> with only one of rx and ry the other one too.
// SVG defaults the missing radius to the given one, but oksvg defaults it to
// 0 and then draws square corners.
func fillRadii(svg []byte) []byte {
	return rectTagRe.ReplaceAllFunc(svg, func(tag []byte) []byte {
		ms := radiusRe.FindAllSubmatch(tag, -1)
		if len(ms) != 1 {
			return tag
		}
		val := ms[0][2]
		if val == nil {
			val = ms[0][3]
		}
		missing := "ry"
		if string(ms[0][1]) == "ry" {
			missing = "rx"
		}
		if bytes.ContainsRune(val, '"') {
			return tag
		}
		out := []byte(`<rect ` + missing + `="` + string(val) + `"`)
		return append(out, tag[len("<rect"):]...)
	})
}

var pageRectRe = regexp.MustCompile(`<rect\s[^>]*>`)

// pageFill returns the fill of the first rect that covers the whole page,
// that is, with a width and a height of 100%. ok is false if there is none,
// or if its fill is not a hex colour, such as none.
func pageFill(svg []byte) (c color.Color, ok bool) {
	for _, tag := range pageRectRe.FindAll(svg, -1) {
		attrs := parseAttrs(string(tag[len("<rect") : len(tag)-1]))
		if attrs["width"] != "100%" || attrs["height"] != "100%" {
			continue
		}
		// colorOf reads only #rgb and #rrggbb; it gives black for anything
		// else, which must not become the page colour.
		fill := strings.TrimSpace(attrs["fill"])
		if n := len(fill); !strings.HasPrefix(fill, "#") || (n != 4 && n != 7) {
			return nil, false
		}
		return colorOf(fill), true
	}
	return nil, false
}

var rootSizeRe = regexp.MustCompile(`<svg\b[^>]*\bfont-size="([0-9.]+)"`)

// rootFontSize reads the root <svg> font-size, defaulting to 14.
func rootFontSize(svg []byte) float64 {
	if m := rootSizeRe.FindSubmatch(svg); m != nil {
		if v, err := strconv.ParseFloat(string(m[1]), 64); err == nil && v > 0 {
			return v
		}
	}
	return 14
}
