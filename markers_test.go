package mermaid_test

import (
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

func TestMarkersFollowLinkStyle(t *testing.T) {
	Convey("Given links in the theme colour, a thick link and linkStyle colours", t, func() {
		src := "flowchart LR\nA --> B\nC ==> D\nE --> F\nG --x H\nI --o J\n" +
			"linkStyle 2 stroke:#d00,stroke-width:4px\nlinkStyle 3 stroke:#d00\nlinkStyle 4 stroke:#00d"

		Convey("When it is rendered", func() {
			out, err := mermaid.Render(src, mermaid.WithIDPrefix("t"))
			So(err, ShouldBeNil)
			svg := string(out)

			Convey("Then each colour has its own markers", func() {
				So(svg, ShouldContainSubstring, `<marker id="t-arrow-1" `)
				So(svg, ShouldContainSubstring, `<marker id="t-cross-1" `)
				So(svg, ShouldContainSubstring, `<marker id="t-circle-2" `)
				So(svg, ShouldNotContainSubstring, `<marker id="t-arrow-2" `)
				So(svg, ShouldContainSubstring, `fill="#d00"`)
				So(svg, ShouldContainSubstring, `stroke="#d00" stroke-width="2"`)
			})

			Convey("Then each link points to the markers in its own colour", func() {
				So(strings.Count(svg, `marker-end="url(#t-arrow)"`), ShouldEqual, 2)
				So(svg, ShouldContainSubstring, `stroke="#d00" stroke-width="4" marker-end="url(#t-arrow-1)"`)
				So(svg, ShouldContainSubstring, `marker-end="url(#t-cross-1)"`)
				So(svg, ShouldContainSubstring, `marker-end="url(#t-circle-2)"`)
			})

			Convey("Then no marker grows with the line width", func() {
				So(strings.Count(svg, `<marker `), ShouldEqual, strings.Count(svg, `markerUnits="userSpaceOnUse"`))
			})
		})
	})
}
