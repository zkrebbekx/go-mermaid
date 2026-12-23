package cssval

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestRGB(t *testing.T) {
	tests := []struct {
		in      string
		r, g, b uint8
		ok      bool
	}{
		{"#fff", 255, 255, 255, true},
		{"#336699cc", 0x33, 0x66, 0x99, true},
		{"rgb(10, 20, 30)", 10, 20, 30, true},
		{"rgba(100%, 0%, 50%, 0.5)", 255, 0, 128, true},
		{"hsl(120, 100%, 25%)", 0, 128, 0, true},
		{"RebeccaPurple", 0x66, 0x33, 0x99, true},
		{"transparent", 0, 0, 0, false},
		{"none", 0, 0, 0, false},
		{"#12", 0, 0, 0, false},
		{"url(#x)", 0, 0, 0, false},
	}

	Convey("Given colors in each CSS form, and values that are not colors", t, func() {
		for _, tc := range tests {
			Convey("When "+tc.in+" is converted to RGB", func() {
				c, ok := RGB(tc.in)

				Convey("Then the channels and the result are as expected", func() {
					So(ok, ShouldEqual, tc.ok)
					So(c, ShouldResemble, Channels{R: tc.r, G: tc.g, B: tc.b})
				})
			})
		}
	})
}

func TestNamedRGB(t *testing.T) {
	cases := []struct {
		name string
		want uint32
		ok   bool
	}{
		{"aliceblue", 0xf0f8ff, true},
		{"aqua", 0x00ffff, true},
		{"aquamarine", 0x7fffd4, true},
		{"red", 0xff0000, true},
		{"darkred", 0x8b0000, true},
		{"yellowgreen", 0x9acd32, true},
		{"re", 0, false},
		{"", 0, false},
		{"red=ff0000 blue", 0, false},
	}

	Convey("Given colour names, names inside other names, and names that are not colours", t, func() {
		for _, c := range cases {
			Convey("When "+c.name+" is looked up", func() {
				got, ok := namedRGB(c.name)

				Convey("Then only a whole name matches, with its own value", func() {
					So(ok, ShouldEqual, c.ok)
					So(got, ShouldEqual, c.want)
				})
			})
		}
	})
}
