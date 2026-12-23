package cssval

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		want Style
	}{
		{"fill:#F9F,stroke:#333,stroke-width:4px", Style{Fill: "#f9f", Stroke: "#333", StrokeWidth: "4"}},
		{"background:red; border-color: blue ;color:white !important", Style{Fill: "red", Stroke: "blue", Color: "white"}},
		{"stroke-dasharray: 5 5,font-weight:bold", Style{Dash: "5 5", FontWeight: "bold"}},
		{`fill:"><script>,stroke:url(#x),stroke-width:99,width:3`, Style{}},
		{"", Style{}},
		{"fill:red,fill:url(#x)", Style{Fill: "red"}},
	}

	Convey("Given style declarations, valid and hostile", t, func() {
		for _, tc := range tests {
			Convey("When "+tc.in+" is parsed", func() {
				got := Parse(tc.in)

				Convey("Then only the valid values are kept", func() {
					So(got, ShouldResemble, tc.want)
				})
			})
		}
	})
}
