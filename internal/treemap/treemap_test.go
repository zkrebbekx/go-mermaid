package treemap

import (
	"math"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestParse(t *testing.T) {
	Convey("Given a treemap with nested sections, a class and a classDef", t, func() {
		src := "treemap\ntitle T\n\"A\"\n    \"A1\": 10\n    \"A2\":::hot\n        \"A21\": 2.5\n        \"A22\": 2.5\n\"B\": 4\n\nclassDef hot fill:#f00,color:#fff;"

		Convey("When parsing", func() {
			d, err := Parse(src)

			Convey("Then indentation sets the nesting and sections sum their children", func() {
				So(err, ShouldBeNil)
				So(d.Title, ShouldEqual, "T")
				So(len(d.Roots), ShouldEqual, 2)
				a := d.Roots[0]
				So(a.Value, ShouldEqual, 15)
				So(len(a.Children), ShouldEqual, 2)
				So(a.Children[1].Class, ShouldEqual, "hot")
				So(a.Children[1].Value, ShouldEqual, 5)
				So(d.Roots[1].Value, ShouldEqual, 4)
				So(d.ClassDefs["hot"].Fill, ShouldEqual, "#f00")
				So(d.ClassDefs["hot"].Color, ShouldEqual, "#fff")
			})
		})
	})

	Convey("Given a leaf with a class after its value", t, func() {
		Convey("When parsing", func() {
			d, err := Parse("treemap\n\"L\": 20:::c1")

			Convey("Then the value and the class are both read", func() {
				So(err, ShouldBeNil)
				So(d.Roots[0].Value, ShouldEqual, 20)
				So(d.Roots[0].Class, ShouldEqual, "c1")
			})
		})
	})

	Convey("Given bad source", t, func() {
		cases := map[string]string{
			"no header":      "\"A\": 1",
			"other header":   "pie\n\"A\": 1",
			"empty":          "",
			"unquoted":       "treemap\nA: 1",
			"unclosed quote": "treemap\n\"A: 1",
			"negative":       "treemap\n\"A\": -1",
			"not a number":   "treemap\n\"A\": x",
			"junk after":     "treemap\n\"A\" x",
			"classDef":       "treemap\nclassDef",
		}
		for name, src := range cases {
			Convey("When parsing the case "+name, func() {
				_, err := Parse(src)

				Convey("Then it returns an error", func() {
					So(err, ShouldNotBeNil)
				})
			})
		}
	})

	Convey("Given more nodes than the cap", t, func() {
		src := "treemap\n" + strings.Repeat("\"A\": 1\n", maxNodes+1)

		Convey("When parsing", func() {
			_, err := Parse(src)

			Convey("Then it returns an error", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}

func TestSquarify(t *testing.T) {
	Convey("Given the six values of the squarified-treemap paper in a 6x4 box", t, func() {
		values := []float64{6, 6, 4, 3, 2, 2, 1}
		box := Rect{W: 6, H: 4}

		Convey("When tiling", func() {
			rects := squarify(values, box)

			Convey("Then each area follows its value and the tiles cover the box", func() {
				total := 0.0
				for i, r := range rects {
					So(r.W*r.H, ShouldAlmostEqual, values[i], 1e-9)
					So(r.X, ShouldBeGreaterThanOrEqualTo, -1e-9)
					So(r.Y, ShouldBeGreaterThanOrEqualTo, -1e-9)
					So(r.X+r.W, ShouldBeLessThanOrEqualTo, 6+1e-9)
					So(r.Y+r.H, ShouldBeLessThanOrEqualTo, 4+1e-9)
					total += r.W * r.H
				}
				So(total, ShouldAlmostEqual, 24, 1e-9)
			})

			Convey("Then the first row is the paper's: 6 and 6 in a column 3 wide", func() {
				So(rects[0], ShouldResemble, Rect{X: 0, Y: 0, W: 3, H: 2})
				So(rects[1], ShouldResemble, Rect{X: 0, Y: 2, W: 3, H: 2})
			})
		})
	})

	Convey("Given zero values and an empty box", t, func() {
		Convey("When tiling", func() {
			zero := squarify([]float64{0, 5}, Rect{W: 10, H: 10})
			empty := squarify([]float64{1}, Rect{})

			Convey("Then a zero value gets an empty tile and an empty box gives empty tiles", func() {
				So(zero[0], ShouldResemble, Rect{})
				So(zero[1].W*zero[1].H, ShouldAlmostEqual, 100, 1e-9)
				So(empty[0], ShouldResemble, Rect{})
			})
		})
	})
}

func TestFormat(t *testing.T) {
	Convey("Given the value formats Mermaid documents", t, func() {
		cases := []struct {
			spec string
			v    float64
			want string
		}{
			{",", 1234567, "1,234,567"},
			{",", 0.35, "0.35"},
			{"$0,0", 700000, "$700,000"},
			{"$", 12.5, "$12.5"},
			{".1f", 3.14159, "3.1"},
			{".1%", 0.35, "35.0%"},
			{"$.2f", 4, "$4.00"},
			{"$,.2f", 1234.5, "$1,234.50"},
			{",.0f", 999.6, "1,000"},
			{"d", 2.6, "3"},
			{".2s", 1500, "1.5k"},
			{"~s", 2000000, "2M"},
			{".3e", 1234, "1.234e+03"},
			{".3g", 1234, "1.23e+03"},
			{".2~f", 1.5, "1.5"},
			{"nonsense", 1234, "1,234"},
			{".99f", 1, "1"},
		}
		for _, c := range cases {
			Convey("When formatting "+c.want+" with "+c.spec, func() {
				got := parseFormat(c.spec).format(c.v)

				Convey("Then the text is "+c.want, func() {
					So(got, ShouldEqual, c.want)
				})
			})
		}
	})
}

func TestRenderOptions(t *testing.T) {
	Convey("Given a treemap and config that hides values and formats money", t, func() {
		src := "treemap\n\"A\"\n  \"B\": 1200\n  \"C\": 800"

		Convey("When rendering with showValues false", func() {
			o := defaultOptions()
			o.Config = map[string]string{"treemap.showValues": "false"}
			out, err := Render(src, o)

			Convey("Then no value is drawn", func() {
				So(err, ShouldBeNil)
				So(string(out), ShouldNotContainSubstring, ">1,200<")
				So(string(out), ShouldContainSubstring, ">B<")
			})
		})

		Convey("When rendering with a currency format and bad numeric settings", func() {
			o := defaultOptions()
			o.Config = map[string]string{"treemap.valueFormat": "$,.2f", "treemap.padding": "x", "treemap.labelFontSize": "-3"}
			out, err := Render(src, o)

			Convey("Then values use the format and bad settings keep their defaults", func() {
				So(err, ShouldBeNil)
				So(string(out), ShouldContainSubstring, ">$1,200.00<")
				So(string(out), ShouldContainSubstring, ">$2,000.00<")
			})
		})
	})
}

func TestHostile(t *testing.T) {
	inj := `"><script>alert(1)</script><g onload="alert(2)`
	src := "treemap\ntitle " + inj + "\n\"" + strings.ReplaceAll(inj, `"`, "'") + "\":::x\n  \"a\": 1:::x\n" +
		"classDef x fill:url(javascript:alert(1));color:" + inj + ";stroke:red\"><script>"

	Convey("Given an injection payload in the title, a name and a classDef", t, func() {
		Convey("When it is rendered", func() {
			out, err := renderDefault(src)

			Convey("Then the SVG is well formed and holds no live markup", func() {
				So(err, ShouldBeNil)
				So(wellFormed(out), ShouldBeNil)
				So(string(out), ShouldNotContainSubstring, "<script")
				So(string(out), ShouldNotContainSubstring, "<g onload")
				So(string(out), ShouldNotContainSubstring, "url(javascript")
			})
		})
	})
}

func TestTileGeometry(t *testing.T) {
	Convey("Given the hierarchy fixture", t, func() {
		Convey("When the leaf values are tiled into their parent", func() {
			v := []float64{50, 30, 20}
			rects := squarify(v, Rect{W: 300, H: 200})

			Convey("Then each tile keeps an aspect ratio of 3 or less", func() {
				for _, r := range rects {
					So(math.Max(r.W/r.H, r.H/r.W), ShouldBeLessThanOrEqualTo, 3)
				}
			})
		})
	})
}
