package syntax

import (
	"strconv"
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

func TestClean(t *testing.T) {
	Convey("Given source with invalid UTF-8, forbidden controls and allowed text", t, func() {
		cases := []struct{ in, want string }{
			{"pie\n\"a\": 1", "pie\n\"a\": 1"},
			{"a\x83b", "a\uFFFDb"},
			{"a\x00b\x01c\x1fd", "abcd"},
			{"a\tb\r\nc", "a\tb\r\nc"},
			{"a\uFFFEb\uFFFFc", "abc"},
			{"héllo 世界 😀", "héllo 世界 😀"},
		}
		for _, c := range cases {
			Convey("When cleaning "+strconv.Quote(c.in), func() {
				got := Clean(c.in)

				Convey("Then the result is "+strconv.Quote(c.want), func() {
					So(got, ShouldEqual, c.want)
				})
			})
		}
	})
}
