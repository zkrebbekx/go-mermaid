package curve

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/internal/domain"
)

func line(pts ...float64) Shape {
	var s Shape
	for i := 0; i+1 < len(pts); i += 2 {
		s.Pts = append(s.Pts, domain.Point{X: pts[i], Y: pts[i+1]})
	}
	return s
}

func TestPlaceLabels(t *testing.T) {
	Convey("Given a vertical line from 0,0 to 0,200, crossed at y=100 by a horizontal line", t, func() {
		lines := []Shape{line(0, 0, 0, 200), line(-100, 100, 100, 100)}

		Convey("When a label that starts on the crossing is placed", func() {
			labels := []Label{{Line: 0, W: 60, H: 20, X: 0, Y: 100}}
			PlaceLabels(lines, labels, nil)
			l := labels[0]

			Convey("Then it stays on its line, off the crossing and clear of the ends", func() {
				So(l.X, ShouldEqual, 0)
				So(l.Y-10 >= 100 || l.Y+10 <= 100, ShouldBeTrue)
				So(l.Y-10, ShouldBeGreaterThanOrEqualTo, endRoom)
				So(l.Y+10, ShouldBeLessThanOrEqualTo, 200-endRoom)
			})
		})

		Convey("When a label that is already clear is placed", func() {
			labels := []Label{{Line: 0, W: 60, H: 20, X: 0, Y: 40}}
			PlaceLabels(lines, labels, nil)

			Convey("Then it does not move", func() {
				So(labels[0].X, ShouldEqual, 0)
				So(labels[0].Y, ShouldEqual, 40)
			})
		})

		Convey("When two labels that start at one spot are placed", func() {
			two := []Label{{Line: 0, W: 60, H: 20, X: 0, Y: 100}, {Line: 1, W: 60, H: 20, X: 0, Y: 100}}
			PlaceLabels(lines, two, nil)
			a, b := two[0], two[1]

			Convey("Then they do not overlap", func() {
				overlap := a.X-30 < b.X+30 && b.X-30 < a.X+30 && a.Y-10 < b.Y+10 && b.Y-10 < a.Y+10
				So(overlap, ShouldBeFalse)
			})
		})
	})
}

func TestPlaceLabelsBeside(t *testing.T) {
	Convey("Given a short line with a parallel neighbour 4 px to its right along all of it", t, func() {
		lines := []Shape{line(0, 0, 0, 120), line(4, 0, 4, 120)}

		Convey("When a label on the line is placed", func() {
			labels := []Label{{Line: 0, W: 40, H: 16, X: 0, Y: 60}}
			PlaceLabels(lines, labels, nil)

			Convey("Then no spot on the line is clear, so it goes left, away from the neighbour", func() {
				So(labels[0].X+20, ShouldBeLessThanOrEqualTo, 1)
			})
		})
	})
}

func TestCrosses(t *testing.T) {
	b := Box{X: 0, Y: 0, W: 10, H: 10}
	cases := []struct {
		name string
		pts  []domain.Point
		want bool
	}{
		{"a line through the middle", []domain.Point{{X: -5, Y: 5}, {X: 15, Y: 5}}, true},
		{"a diagonal through the box", []domain.Point{{X: -5, Y: -5}, {X: 15, Y: 15}}, true},
		{"a line below the box", []domain.Point{{X: -5, Y: 20}, {X: 15, Y: 20}}, false},
		{"a line along the edge", []domain.Point{{X: 0.5, Y: -5}, {X: 0.5, Y: 15}}, false},
	}

	Convey("Given a 10 by 10 box at the origin", t, func() {
		for _, c := range cases {
			Convey("When "+c.name+" is checked", func() {
				got := Crosses(c.pts, b)

				Convey("Then it crosses only when it goes through the inside", func() {
					So(got, ShouldEqual, c.want)
				})
			})
		}
	})
}
