package domain

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestDirectionOf(t *testing.T) {
	cases := map[string]Direction{
		"TB": TopBottom, "TD": TopBottom, "BT": BottomTop, "LR": LeftRight, "RL": RightLeft, "": TopBottom, "sideways": TopBottom,
	}

	Convey("Given each direction name, an empty one and an unknown one", t, func() {
		for in, want := range cases {
			Convey("When the direction of "+in+" is read", func() {
				got := DirectionOf(in)

				Convey("Then it is the named direction, or top to bottom", func() {
					So(got, ShouldEqual, want)
				})
			})
		}
	})
}
