package svgcheck

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestHiddenLabels(t *testing.T) {
	Convey("Given a picture where two lines cross one label plate and two plates overlap", t, func() {
		svg := `<svg xmlns="http://www.w3.org/2000/svg">
  <defs><path d="M0,0 L100,100" fill="none"/></defs>
  <g transform="translate(10,0)">
    <path d="M0,10 L100,10" fill="none"/>
    <path d="M50,0 C50,20 50,40 50,60" fill="none"/>
    <path d="M0,40 Q30,40 60,40" fill="none"/>
    <rect x="40" y="5" width="20" height="10" rx="2" fill-opacity="0.85"/>
    <rect x="200" y="5" width="20" height="10" rx="2" fill-opacity="0.85"/>
    <rect x="210" y="8" width="20" height="10" rx="2" fill-opacity="0.85"/>
  </g>
</svg>`

		Convey("When the hidden labels are counted", func() {
			on, over, err := HiddenLabels([]byte(svg))

			Convey("Then one plate lies on another line and one pair overlaps", func() {
				So(err, ShouldBeNil)
				So(on, ShouldEqual, 1)
				So(over, ShouldEqual, 1)
			})
		})

		Convey("When the drawing is read", func() {
			dr, err := ReadDrawing([]byte(svg))

			Convey("Then lines inside defs are left out and the transform is applied", func() {
				So(err, ShouldBeNil)
				So(dr.Lines, ShouldHaveLength, 3)
				So(dr.Labels[0].X, ShouldEqual, 50)
			})
		})
	})

	Convey("Given paths svgcheck does not read", t, func() {
		Convey("When an arc, a second move or a leading curve is sampled", func() {
			Convey("Then each yields no points", func() {
				So(pathPoints("M0,0 A5,5 0 0 1 10,10", identity()), ShouldBeNil)
				So(pathPoints("M0,0 L1,1 M2,2 L3,3", identity()), ShouldBeNil)
				So(pathPoints("C0,0 1,1 2,2", identity()), ShouldBeNil)
			})
		})
	})
}

func TestParseTransform(t *testing.T) {
	Convey("Given a translate, a scale and a rotate about a point", t, func() {
		m, err := parseTransform("translate(10) scale(2,3) rotate(90 1 1)")

		Convey("When a point is mapped", func() {
			x, y := m.apply(1, 0)

			Convey("Then each transform applies, rightmost first", func() {
				So(err, ShouldBeNil)
				So(x, ShouldAlmostEqual, 14)
				So(y, ShouldAlmostEqual, 3)
			})
		})
	})

	Convey("Given a skew, which svgcheck does not read", t, func() {
		Convey("When it is parsed", func() {
			_, err := parseTransform("skewX(10)")

			Convey("Then it is an error", func() {
				So(err, ShouldWrap, errTransform)
			})
		})
	})
}
