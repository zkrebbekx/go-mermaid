package class

import (
	"flag"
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

func TestGolden(t *testing.T) {
	// Golden files are written through a root scoped to their directory, so
	// a fixture name can never address a file outside it.
	root, err := os.OpenRoot("testdata")
	if err != nil {
		t.Fatalf("opening testdata: %v", err)
	}
	t.Cleanup(func() { _ = root.Close() })

	Convey("Given the class golden inputs", t, func() {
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
	Convey("Given an injection payload in every name, member, label, note and style value", t, func() {
		x := `"><script>alert(1)</script><g onload="alert(2)`
		q := strings.ReplaceAll(x, `"`, "'")
		src := strings.Join([]string{
			"classDiagram",
			"class A {",
			"  <<" + strings.ReplaceAll(q, ">", "") + ">>",
			"  +" + x,
			"  +run(" + x + ") " + x,
			"}",
			`class B["` + q + `"]`,
			`A "` + q + `" --> "` + q + `" B : ` + x,
			"A : " + x,
			`note for A "` + q + `"`,
			`note "` + q + `"`,
			"namespace N {",
			"  class C",
			"}",
			"style A fill:" + x + ",stroke:" + x + ",stroke-width:" + x + ",color:" + x + ",stroke-dasharray:" + x,
			"classDef hot fill:" + x,
			"cssClass \"B\" hot",
		}, "\n")

		Convey("When it is rendered", func() {
			out, err := renderDefault(src)

			Convey("Then no payload is written unescaped", func() {
				So(err, ShouldBeNil)
				So(string(out), ShouldNotContainSubstring, "<script")
				So(string(out), ShouldNotContainSubstring, `onload="`)
				So(string(out), ShouldNotContainSubstring, x)
				So(string(out), ShouldNotContainSubstring, q)
			})
		})
	})
}

func TestNewSyntax(t *testing.T) {
	Convey("Given annotations, notes, two-way and lollipop relationships, a label and a class", t, func() {
		src := "classDiagram\nclass A\n<<interface>> A\nnote for A \"a note\"\nnote \"free\"\nA <|..|> B\nA ()-- C\n" +
			"class D[\"Shown\"]:::hot\nclassDef hot fill:#f00\nclick A href \"x\""

		Convey("When it is parsed", func() {
			d, err := Parse(src)
			So(err, ShouldBeNil)

			Convey("Then the annotation line annotates A", func() {
				So(d.class("A").Annotation, ShouldEqual, "interface")
			})

			Convey("Then one note is for A and one is free", func() {
				So(d.Notes, ShouldHaveLength, 2)
				So(d.Notes[0].For, ShouldEqual, "A")
				So(d.Notes[0].Text, ShouldEqual, "a note")
				So(d.Notes[1].For, ShouldBeEmpty)
			})

			Convey("Then the two-way realization has a triangle at both ends, dashed", func() {
				r := d.Relations[0]
				So(r.Left, ShouldEqual, headTriangle)
				So(r.Right, ShouldEqual, headTriangle)
				So(r.Dashed, ShouldBeTrue)
				So(d.Relations[1].Left, ShouldEqual, headLollipop)
			})

			Convey("Then D shows its label and takes the class hot", func() {
				c := d.class("D")
				So(c.Label(), ShouldEqual, "Shown")
				So(c.Classes, ShouldResemble, []string{"hot"})
				So(d.ClassDefs["hot"].Fill, ShouldEqual, "#f00")
				So(d.class("Duo"), ShouldBeNil)
			})
		})
	})

	Convey("Given a class whose name ends in o, joined by a plain link", t, func() {
		Convey("When it is parsed", func() {
			d, err := Parse("classDiagram\nDuo -- Trio")

			Convey("Then the o is part of the name, not an aggregation", func() {
				So(err, ShouldBeNil)
				So(d.Relations[0].From, ShouldEqual, "Duo")
				So(d.Relations[0].Left, ShouldEqual, headNone)
			})
		})
	})
}

func TestMemberFormat(t *testing.T) {
	cases := []struct {
		in     string
		method bool
		want   member
	}{
		{"+makeSound()* void", true, member{text: "+makeSound() : void", italic: true}},
		{"+move(int distance) bool", true, member{text: "+move(int distance) : bool"}},
		{"+make(T seed)$ Shape~T~", true, member{text: "+make(T seed) : Shape<T>", underline: true}},
		{"+run()", true, member{text: "+run()"}},
		{"+count$", false, member{text: "+count", underline: true}},
		{"+List~List~int~~ points", false, member{text: "+List<List<int>> points"}},
		{"Map~K, V~ m", false, member{text: "Map<K, V> m"}},
	}

	Convey("Given members with return types, classifiers and generics", t, func() {
		for _, c := range cases {
			Convey("When "+c.in+" is formatted", func() {
				format := formatAttribute
				if c.method {
					format = formatMethod
				}
				got := format(c.in)

				Convey("Then it reads as Mermaid shows it", func() {
					So(got, ShouldResemble, c.want)
				})
			})
		}
	})
}
