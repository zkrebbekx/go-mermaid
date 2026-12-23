package architecture

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/internal/svgcheck"
)

func TestLabelsOffOtherLines(t *testing.T) {
	Convey("Given the architecture test diagrams", t, func() {
		files, err := filepath.Glob(filepath.Join("testdata", "*.mmd"))
		So(err, ShouldBeNil)
		root, err := os.OpenRoot("testdata")
		So(err, ShouldBeNil)
		defer func() { _ = root.Close() }()

		for _, f := range files {
			name := filepath.Base(f)

			Convey("When "+name+" is rendered", func() {
				src, readErr := root.ReadFile(name)
				So(readErr, ShouldBeNil)
				out, renderErr := renderDefault(string(src))
				So(renderErr, ShouldBeNil)

				Convey("Then in "+name+", no label lies on a line other than its own, or on another label", func() {
					on, over, checkErr := svgcheck.HiddenLabels(out)
					So(checkErr, ShouldBeNil)
					So(on, ShouldEqual, 0)
					So(over, ShouldEqual, 0)
				})
			})
		}
	})
}
