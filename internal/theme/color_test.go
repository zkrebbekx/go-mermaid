package theme

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestMix(t *testing.T) {
	Convey("Given white and black", t, func() {
		Convey("When they are mixed a quarter of the way, and with a colour that is not one", func() {
			quarter := Mix("#ffffff", "#000000", 0.25, "x")
			bad := Mix("#ffffff", "url(#a)", 0.25, "#123456")

			Convey("Then the mix is three quarters white, and the fallback stands for a bad colour", func() {
				So(quarter, ShouldEqual, "#bfbfbf")
				So(bad, ShouldEqual, "#123456")
			})
		})
	})
}

func TestContrast(t *testing.T) {
	Convey("Given black, white and a colour that is not one", t, func() {
		Convey("When the contrast of each pair is measured", func() {
			Convey("Then black on white is 21, a colour on itself is 1, and a bad colour counts as full contrast", func() {
				So(Contrast("#000000", "#ffffff"), ShouldAlmostEqual, 21, 0.01)
				So(Contrast("#336699", "#336699"), ShouldAlmostEqual, 1, 0.01)
				So(Contrast("none", "#ffffff"), ShouldEqual, 21)
			})
		})
	})
}

func TestNode(t *testing.T) {
	Convey("Given the default palette", t, func() {
		p := For("default")

		Convey("When a node takes no style", func() {
			f, s, txt := p.Node("", "", "")

			Convey("Then it takes the palette's node colours", func() {
				So([]string{f, s, txt}, ShouldResemble, []string{p.NodeFill, p.NodeStroke, p.Text})
			})
		})

		Convey("When a node takes a dark fill and no text colour", func() {
			f, _, txt := p.Node("#000000", "", "")

			Convey("Then its text changes to the light text that reads on the fill", func() {
				So(f, ShouldEqual, "#000000")
				So(txt, ShouldEqual, For("dark").Text)
			})
		})

		Convey("When a node takes a fill, a stroke and a text colour", func() {
			f, s, txt := p.Node("#ffcc00", "#ff0000", "#0000ff")

			Convey("Then it keeps all three", func() {
				So([]string{f, s, txt}, ShouldResemble, []string{"#ffcc00", "#ff0000", "#0000ff"})
			})
		})
	})
}
