package sequence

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

	Convey("Given the sequence golden inputs", t, func() {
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

func TestHostile(t *testing.T) {
	inj := `"><script>alert(1)</script><g onload="alert(2)`
	src := strings.Join([]string{
		"sequenceDiagram",
		"title " + inj,
		"autonumber",
		"box " + inj,
		"participant P1 as " + inj,
		"end",
		"box red " + inj,
		"actor P2 as " + inj,
		"end",
		"box rgb(1,2,3);fill:url(javascript:x) " + inj,
		"participant P3",
		"end",
		"create participant P4 as " + inj,
		"P1->>P4: " + inj,
		"link P1: " + inj + " @ javascript:alert(1)",
		"links P1: {\"x\": \"" + inj + "\"}",
		"rect " + inj,
		"P1->>+P2: " + inj,
		"end",
		"rect rgb(0,0,0\"><a)",
		"Note right of P1: " + inj,
		"end",
		"rect #12345g",
		"Note over P1,P2: " + inj,
		"end",
		"loop " + inj,
		"P2-->>-P1: " + inj + "<br>" + inj,
		"end",
		"alt " + inj,
		"P1-xP2: " + inj,
		"else " + inj,
		"P1--)P2: " + inj,
		"end",
		"critical " + inj,
		"P1->>P1: " + inj,
		"option " + inj,
		"P2->>P2: #34;#60;#62;" + inj,
		"end",
		"destroy P4",
		"P4->>P1: " + inj,
		"Note left of P2: " + inj,
	}, "\n")

	Convey("Given an injection payload in every name, label, box, frame and note", t, func() {
		Convey("When it is rendered", func() {
			out, err := renderDefault(src)

			Convey("Then the output is well-formed and carries no payload or bad color", func() {
				So(err, ShouldBeNil)
				So(wellFormed(out), ShouldBeNil)
				s := string(out)
				So(s, ShouldNotContainSubstring, "<script")
				So(s, ShouldNotContainSubstring, `onload="`)
				for _, bad := range []string{`fill="#12345g"`, `fill="rgb(0,0,0`, `fill="rgb(1,2,3);`, `<a `} {
					So(s, ShouldNotContainSubstring, bad)
				}
			})
		})
	})

	Convey("Given a font face that carries a payload", t, func() {
		o := defaultOptions()
		o.FontFace = inj

		Convey("When a diagram is rendered with it", func() {
			out, err := Render("sequenceDiagram\nA->>B: x", o)

			Convey("Then the face is escaped", func() {
				So(err, ShouldBeNil)
				So(wellFormed(out), ShouldBeNil)
				So(string(out), ShouldNotContainSubstring, "<script")
			})
		})
	})
}

func TestUnclosedAndDeepNesting(t *testing.T) {
	Convey("Given 500 nested loops, none closed, each with an activation", t, func() {
		var b strings.Builder
		b.WriteString("sequenceDiagram\n")
		for range 500 {
			b.WriteString("loop x\nA->>+B: y\n")
		}

		Convey("When it is rendered", func() {
			got, err := renderDefault(b.String())

			Convey("Then it renders well-formed SVG", func() {
				So(err, ShouldBeNil)
				So(wellFormed(got), ShouldBeNil)
			})
		})
	})
}
