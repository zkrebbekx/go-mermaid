package curve

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/internal/domain"
)

func TestEdge(t *testing.T) {
	a, z := domain.Point{X: 0, Y: 0}, domain.Point{X: 100, Y: 100}
	tests := []struct {
		name       string
		pts        []domain.Point
		obstacles  []Box
		wantCurved bool
		wantPrefix string
	}{
		{"a clear two-point line", []domain.Point{a, z}, nil, true, "M0,0 C0,50 100,50 100,100"},
		{
			"a route with a box in the way",
			[]domain.Point{a, {X: 0, Y: 50}, {X: 100, Y: 50}, z},
			[]Box{{X: 30, Y: 30, W: 40, H: 40}},
			false, "M0,0 L0,50 L100,50 L100,100",
		},
		{
			"a weaving route",
			[]domain.Point{a, {X: 0, Y: 20}, {X: 50, Y: 20}, {X: 50, Y: 80}, {X: 100, Y: 80}, z},
			nil, false, "M0,0 L0,20",
		},
	}

	Convey("Given routes from 0,0 to 100,100", t, func() {
		for _, tc := range tests {
			Convey("When "+tc.name+" is drawn with curves on", func() {
				s := Edge(tc.pts, domain.TopBottom, tc.obstacles, 0, 0)

				Convey("Then it is curved only when nothing is in its way, and keeps its tips", func() {
					So(s.Curved, ShouldEqual, tc.wantCurved)
					So(s.D, ShouldStartWith, tc.wantPrefix)
					So(s.Start, ShouldEqual, a)
					So(s.End, ShouldEqual, z)
				})
			})
		}
	})
}

func TestEdgeTrimsTheEnds(t *testing.T) {
	Convey("Given a vertical line from 0,0 to 0,100", t, func() {
		pts := []domain.Point{{X: 0, Y: 0}, {X: 0, Y: 100}}

		Convey("When it is drawn with its ends pulled back 10 and 20", func() {
			s := Edge(pts, domain.TopBottom, nil, 10, 20)

			Convey("Then the path starts at 0,10 and ends at 0,80", func() {
				So(s.D, ShouldStartWith, "M0,10 ")
				So(s.D, ShouldEndWith, " 0,80")
			})
		})
	})
}

func TestUnitTo(t *testing.T) {
	Convey("Given a point p", t, func() {
		p := domain.Point{X: 1, Y: 1}

		Convey("When the direction from p to p is asked, with r below p", func() {
			got := UnitTo(p, p, domain.Point{X: 1, Y: 5})

			Convey("Then it points toward r", func() {
				So(got, ShouldEqual, [2]float64{0, 1})
			})
		})

		Convey("When no point gives a direction", func() {
			got := UnitTo(p, p, p)

			Convey("Then it is zero", func() {
				So(got, ShouldEqual, [2]float64{0, 0})
			})
		})
	})
}

func TestPolyline(t *testing.T) {
	Convey("Given a self-loop's four points below a box", t, func() {
		pts := []domain.Point{{X: 10, Y: 0}, {X: 10, Y: 20}, {X: 30, Y: 20}, {X: 30, Y: 0}}

		Convey("When it is drawn with the end pulled back by 5", func() {
			s := Polyline(pts, 0, 5)

			Convey("Then the line runs through every point, not along the box", func() {
				So(s.Curved, ShouldBeFalse)
				So(s.D, ShouldEqual, "M10,0 L10,20 L30,20 L30,5")
				So(s.End, ShouldResemble, domain.Point{X: 30, Y: 0})
				So(s.EndDir, ShouldResemble, [2]float64{0, 1})
			})
		})
	})
}
