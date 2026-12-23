package mermaid_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

// TestBadBytes puts invalid UTF-8 and forbidden control characters into
// every label of every golden fixture: the SVG must stay well-formed XML.
func TestBadBytes(t *testing.T) {
	root, err := os.OpenRoot(filepath.Join("testdata", "golden"))
	if err != nil {
		t.Fatalf("opening testdata: %v", err)
	}
	t.Cleanup(func() { _ = root.Close() })

	Convey("Given each golden fixture with bad bytes after every letter a", t, func() {
		inputs, err := filepath.Glob(filepath.Join("testdata", "golden", "*.mmd"))
		So(err, ShouldBeNil)
		So(inputs, ShouldNotBeEmpty)

		for _, in := range inputs {
			name := filepath.Base(in)

			Convey("When rendering "+name, func() {
				src, readErr := root.ReadFile(name)
				So(readErr, ShouldBeNil)
				bad := strings.ReplaceAll(string(src), "a", "a\x83\x01\x00\uFFFE")
				out, renderErr := mermaid.Render(bad)

				Convey("Then in "+name+", the SVG is well-formed when it renders", func() {
					if renderErr == nil {
						So(wellFormed(out), ShouldBeNil)
					}
				})
			})
		}
	})
}
