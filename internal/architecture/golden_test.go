package architecture

import (
	"encoding/xml"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

// TestMain registers -update, which rewrites the golden SVG files from the
// current output instead of comparing against them.
func TestMain(m *testing.M) {
	flag.Bool("update", false, "update golden SVG files")
	m.Run()
}

// updating reports whether the test run was given -update.
func updating() bool {
	f := flag.Lookup("update")
	return f != nil && f.Value.String() == "true"
}

// defaultOptions returns the options Render gets for the default theme.
func defaultOptions() diagram.Options {
	return diagram.Options{Palette: theme.For("default"), FontFace: "sans-serif", FontSize: 14, Padding: 16}
}

func renderDefault(src string) ([]byte, error) { return Render(src, defaultOptions()) }

// wellFormed reports an error when svg is not well-formed XML.
func wellFormed(svg []byte) error {
	d := xml.NewDecoder(strings.NewReader(string(svg)))
	for {
		_, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func TestGolden(t *testing.T) {
	// Golden files are written through a root scoped to their directory, so
	// a fixture name can never address a file outside it.
	root, err := os.OpenRoot("testdata")
	if err != nil {
		t.Fatalf("opening testdata: %v", err)
	}
	t.Cleanup(func() { _ = root.Close() })

	Convey("Given the architecture golden inputs", t, func() {
		inputs, err := filepath.Glob(filepath.Join("testdata", "*.mmd"))
		So(err, ShouldBeNil)
		So(inputs, ShouldNotBeEmpty)

		for _, in := range inputs {
			name := strings.TrimSuffix(filepath.Base(in), ".mmd")

			Convey("When rendering "+name, func() {
				src, readErr := root.ReadFile(name + ".mmd")
				So(readErr, ShouldBeNil)
				got, renderErr := renderDefault(string(src))
				So(renderErr, ShouldBeNil)
				So(wellFormed(got), ShouldBeNil)

				if updating() {
					So(root.WriteFile(name+".svg", got, 0o600), ShouldBeNil)
					return
				}

				Convey("Then it matches the committed golden SVG", func() {
					want, goldErr := root.ReadFile(name + ".svg")
					So(goldErr, ShouldBeNil)
					So(string(got), ShouldEqual, string(want))
				})
			})
		}
	})
}
