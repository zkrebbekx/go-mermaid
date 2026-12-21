package raster

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

func TestFontMatchesLayout(t *testing.T) {
	Convey("Given labels that layout measures with Helvetica widths", t, func() {
		labels := []string{"get-notifications --wait", "exit 0", "WWWWWW MMMM", "0123456789", "Hello, World!"}
		faces := loadFonts()

		for _, weight := range []string{"regular", "bold"} {
			for _, s := range labels {
				Convey("When the "+weight+" PNG face is built for "+s, func() {
					const size, scale = 14.0, 2.0
					face, adv := buildFace(s, textStyle{font: faces.forWeight(weight), size: size, scale: scale})
					So(face, ShouldNotBeNil)
					defer func() { _ = face.Close() }()

					Convey("Then it keeps the requested size, because the text fits as measured", func() {
						reserved := svgutil.TextWidth(s, size) * scale
						So(adv, ShouldAlmostEqual, reserved, reserved*0.01)
					})
				})
			}
		}
	})
}
