package raster_test

import (
	"bytes"
	"image/png"
	"regexp"
	"strconv"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	mermaid "github.com/zkrebbekx/go-mermaid"
	"github.com/zkrebbekx/go-mermaid/raster"
)

func TestPageBackground(t *testing.T) {
	for _, theme := range []mermaid.Theme{mermaid.Default, mermaid.Dark} {
		Convey("Given a flowchart in the "+string(theme)+" theme", t, func() {
			svg, err := mermaid.Render("flowchart LR\nA --> B", mermaid.WithTheme(theme))
			So(err, ShouldBeNil)
			want := pageColor(string(svg))

			Convey("When it is rasterized", func() {
				out, err := raster.RasterizeSVG(svg, 2)
				So(err, ShouldBeNil)
				img, err := png.Decode(bytes.NewReader(out))
				So(err, ShouldBeNil)

				Convey("Then the page outside the shapes has the theme background", func() {
					r, g, b, a := img.At(1, 1).RGBA()
					So(a>>8, ShouldEqual, 0xff)
					So([3]uint32{r >> 8, g >> 8, b >> 8}, ShouldResemble, want)
					if theme == mermaid.Default {
						So(want, ShouldResemble, [3]uint32{0xff, 0xff, 0xff})
					}
				})
			})
		})
	}

	Convey("Given an SVG whose page rect has no colour fill", t, func() {
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">` +
			`<rect width="100%" height="100%" fill="none"/></svg>`

		Convey("When it is rasterized", func() {
			out, err := raster.RasterizeSVG([]byte(svg), 1)
			So(err, ShouldBeNil)
			img, err := png.Decode(bytes.NewReader(out))
			So(err, ShouldBeNil)

			Convey("Then the page stays clear", func() {
				So(alpha(img, img.Bounds().Min), ShouldEqual, 0)
			})
		})
	})
}

var pageFillRe = regexp.MustCompile(`<rect width="100%" height="100%" fill="#([0-9a-fA-F]{6})"`)

// pageColor reads the page rect colour that a renderer wrote into svg.
func pageColor(svg string) [3]uint32 {
	m := pageFillRe.FindStringSubmatch(svg)
	if m == nil {
		return [3]uint32{}
	}
	v, _ := strconv.ParseUint(m[1], 16, 32)
	return [3]uint32{uint32(v >> 16 & 0xff), uint32(v >> 8 & 0xff), uint32(v & 0xff)}
}
