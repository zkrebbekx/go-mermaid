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

func TestComplete(t *testing.T) {
	Convey("Given a custom palette on a light background with no note or group colors", t, func() {
		p := Palette{Background: "#ffffff", NodeFill: "#eeeeee", NodeStroke: "#000000", Text: "#000000", Edge: "#000000"}

		Convey("When it is completed", func() {
			got := p.Complete()

			Convey("Then the empty roles come from the default palette", func() {
				def := For("default")
				So(got.NoteFill, ShouldEqual, def.NoteFill)
				So(got.ClusterStroke, ShouldEqual, def.ClusterStroke)
				So(got.NodeFill, ShouldEqual, "#eeeeee")
			})
		})
	})

	Convey("Given a custom palette on a dark background that sets only its note fill", t, func() {
		p := Palette{Background: "#101010", Text: "#ffffff", NoteFill: "#223344"}

		Convey("When it is completed", func() {
			got := p.Complete()

			Convey("Then its note fill stays and the other roles come from the dark palette", func() {
				dark := For("dark")
				So(got.NoteFill, ShouldEqual, "#223344")
				So(got.NoteText, ShouldEqual, dark.NoteText)
				So(got.ClusterFill, ShouldEqual, dark.ClusterFill)
			})
		})
	})
}

func TestRelationLabel(t *testing.T) {
	Convey("Given the default palette, white under #333333 text", t, func() {
		p := For("default")

		Convey("When the relationship label color is taken", func() {
			got := p.RelationLabel()

			Convey("Then it is white moved a tenth toward the text", func() {
				So(got, ShouldEqual, "#ebebeb")
			})
		})
	})
}

func TestBackdropOpacity(t *testing.T) {
	Convey("Given light text", t, func() {
		text := "#e6e6e6"

		Convey("When it sits on a dark fill and on a pale fill", func() {
			dark := BackdropOpacity("#202040", text)
			pale := BackdropOpacity("#f0f0ff", text)

			Convey("Then the dark fill is opaque and the pale fill only tints", func() {
				So(dark, ShouldEqual, 1)
				So(pale, ShouldEqual, 0.3)
			})
		})
	})
}

func TestCompleteSequenceRoles(t *testing.T) {
	Convey("Given a custom dark palette with no sequence colors", t, func() {
		p := Palette{Background: "#000000", Text: "#ffffff"}

		Convey("When it is completed", func() {
			got := p.Complete()

			Convey("Then the activation and badge colors come from the dark palette", func() {
				dark := For("dark")
				So(got.ActivationFill, ShouldEqual, dark.ActivationFill)
				So(got.ActivationStroke, ShouldEqual, dark.ActivationStroke)
				So(got.NumberText, ShouldEqual, dark.NumberText)
			})
		})
	})
}
