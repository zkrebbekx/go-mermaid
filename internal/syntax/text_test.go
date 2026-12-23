package syntax

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestStripComment(t *testing.T) {
	Convey("Given lines with and without a %% comment", t, func() {
		for in, want := range map[string]string{"a --> b %% note": "a --> b ", "%% all": "", "plain": "plain"} {
			Convey("When the comment is stripped from "+in, func() {
				got := StripComment(in)

				Convey("Then the text before it stays", func() {
					So(got, ShouldEqual, want)
				})
			})
		}
	})
}

func TestFirstWord(t *testing.T) {
	Convey("Given lines with spaces, tabs, one word and none", t, func() {
		for in, want := range map[string]string{"title A b": "title", "x\ty": "x", "one": "one", "": ""} {
			Convey("When the first word of "+in+" is read", func() {
				got := FirstWord(in)

				Convey("Then it is the text up to the first blank", func() {
					So(got, ShouldEqual, want)
				})
			})
		}
	})
}
