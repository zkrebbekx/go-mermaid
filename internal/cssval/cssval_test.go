package cssval

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestColor(t *testing.T) {
	Convey("Given valid CSS colors", t, func() {
		good := map[string]string{"none": "none", "Transparent": "transparent", "#FFF": "#fff", "#ff000080": "#ff000080", "Red": "red", " rgb(1, 2, 3) ": "rgb(1, 2, 3)", "hsl(120deg 50% 50%)": "hsl(120deg 50% 50%)"}

		for in, want := range good {
			Convey("When "+in+" is read", func() {
				got, ok := Color(in)

				Convey("Then it is accepted as "+want, func() {
					So(ok, ShouldBeTrue)
					So(got, ShouldEqual, want)
				})
			})
		}
	})

	Convey("Given values that are not plain colors", t, func() {
		for _, in := range []string{"", "#ggg", "red;x", `red" onload="x`, "url(#a)", "expression(1)", "#12345", "rgb(1,2,3);fill:red"} {
			Convey("When "+in+" is read", func() {
				_, ok := Color(in)

				Convey("Then it is refused", func() {
					So(ok, ShouldBeFalse)
				})
			})
		}
	})
}

func TestLengthsAndDashes(t *testing.T) {
	Convey("Given lengths and dash patterns", t, func() {
		Convey("When a length and a length with a trailing declaration are read", func() {
			v, ok := Length("2px")
			_, badOK := Length("2px;x")

			Convey("Then only the plain length is accepted", func() {
				So(ok, ShouldBeTrue)
				So(v, ShouldEqual, "2px")
				So(badOK, ShouldBeFalse)
			})
		})

		Convey("When a comma-separated dash and a dash with a quote are read", func() {
			v, ok := Dash("5, 5")
			_, badOK := Dash(`5 "x`)

			Convey("Then the dash is normalised and the quote is refused", func() {
				So(ok, ShouldBeTrue)
				So(v, ShouldEqual, "5 5")
				So(badOK, ShouldBeFalse)
			})
		})

		Convey("When pixel values inside and over the limit are read", func() {
			v, ok := Pixels("10px", 100)
			_, overOK := Pixels("1e9", 100)

			Convey("Then only the value inside the limit is accepted", func() {
				So(ok, ShouldBeTrue)
				So(v, ShouldEqual, 10)
				So(overOK, ShouldBeFalse)
			})
		})
	})
}
