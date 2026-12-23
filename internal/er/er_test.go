package er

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

	Convey("Given the ER golden inputs", t, func() {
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

func TestParseRelationsAndAttributes(t *testing.T) {
	Convey("Given relationships, attributes with keys and comments, and aliases", t, func() {
		src := "erDiagram\nCUSTOMER ||--o{ ORDER : places\nCUSTOMER {\nstring name PK, FK \"the name\"\nstring email\n}\n" +
			"A |o..|{ B : \"two words\"\np[Person] }o--|| c[\"A car\"] : owns"

		Convey("When it is parsed", func() {
			d, err := Parse(src)
			So(err, ShouldBeNil)
			r := d.Relationships

			Convey("Then each attribute keeps its type, name, keys and comment", func() {
				c := d.entity("CUSTOMER")
				So(c.Attributes, ShouldHaveLength, 2)
				a := c.Attributes[0]
				So(a.Type, ShouldEqual, "string")
				So(a.Name, ShouldEqual, "name")
				So(a.Keys, ShouldResemble, []string{"PK", "FK"})
				So(a.Comment, ShouldEqual, "the name")
			})

			Convey("Then a solid relationship keeps its ends and label", func() {
				So(r[0].LeftKind, ShouldEqual, CardOne)
				So(r[0].RightKind, ShouldEqual, CardZeroMany)
				So(r[0].Dashed, ShouldBeFalse)
				So(r[0].Label, ShouldEqual, "places")
			})

			Convey("Then a dashed relationship keeps its ends and quoted label", func() {
				So(r[1].LeftKind, ShouldEqual, CardZeroOne)
				So(r[1].RightKind, ShouldEqual, CardOneMany)
				So(r[1].Dashed, ShouldBeTrue)
				So(r[1].Label, ShouldEqual, "two words")
			})

			Convey("Then aliased entities show their alias", func() {
				So(d.entity("p").Label(), ShouldEqual, "Person")
				So(d.entity("c").Label(), ShouldEqual, "A car")
				So(r[2].LeftKind, ShouldEqual, CardZeroMany)
				So(r[2].RightKind, ShouldEqual, CardOne)
			})
		})
	})

	Convey("Given sources that are not valid ER diagrams", t, func() {
		for _, bad := range []string{"CUSTOMER ||--o{ ORDER", "erDiagram\nA ||--x{ B : y", "erDiagram\nA maybe to B : x", "erDiagram\nA ||--o{ B C : x"} {
			Convey("When "+bad+" is parsed", func() {
				_, err := Parse(bad)

				Convey("Then it returns an error", func() {
					So(err, ShouldNotBeNil)
				})
			})
		}
	})
}

func TestWordCardinalities(t *testing.T) {
	Convey("Given relationships written with words and with 1+ and 0+", t, func() {
		src := "erDiagram\nA only one to zero or more B : x\nB one or more optionally to zero or one C : y\nC 1+ to 0+ D : z"

		Convey("When it is parsed", func() {
			d, err := Parse(src)
			So(err, ShouldBeNil)
			r := d.Relationships

			Convey("Then each word form gives the same ends as the symbols", func() {
				So(r, ShouldHaveLength, 3)
				So([]any{r[0].LeftKind, r[0].RightKind, r[0].Dashed}, ShouldResemble, []any{CardOne, CardZeroMany, false})
				So([]any{r[1].LeftKind, r[1].RightKind, r[1].Dashed}, ShouldResemble, []any{CardOneMany, CardZeroOne, true})
				So([]any{r[2].LeftKind, r[2].RightKind, r[2].Dashed}, ShouldResemble, []any{CardOneMany, CardZeroMany, false})
				So(r[2].To, ShouldEqual, "D")
			})
		})
	})
}

func TestHostile(t *testing.T) {
	Convey("Given an injection payload in every name, key, comment, label and style value", t, func() {
		x := `"><script>alert(1)</script><g onload="alert(2)`
		q := strings.ReplaceAll(x, `"`, "'")
		src := strings.Join([]string{
			"erDiagram",
			`A["` + q + `"] ||--o{ B : "` + q + `"`,
			"A {",
			"  " + q + " " + q + ` PK "` + q + `"`,
			"}",
			`"` + q + `" }|..|{ B : ` + x,
			"B ||--o{ B : " + x,
			"classDef c fill:" + x + ",stroke:" + x + ",color:" + x,
			"class A c",
			"style B fill:" + x + ",stroke-width:" + x,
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

func TestSymbolCardinalities(t *testing.T) {
	cases := []struct {
		op          string
		left, right Card
	}{
		{"||--||", CardOne, CardOne},
		{"|o--o|", CardZeroOne, CardZeroOne},
		{"}|--|{", CardOneMany, CardOneMany},
		{"}o..o{", CardZeroMany, CardZeroMany},
	}

	Convey("Given a relationship written with each symbol on each side", t, func() {
		for _, c := range cases {
			Convey("When A "+c.op+" B is parsed", func() {
				d, err := Parse("erDiagram\nA " + c.op + " B : x")
				So(err, ShouldBeNil)

				Convey("Then each side has the cardinality its symbol names", func() {
					So(d.Relationships, ShouldHaveLength, 1)
					So(d.Relationships[0].LeftKind, ShouldEqual, c.left)
					So(d.Relationships[0].RightKind, ShouldEqual, c.right)
				})
			})
		}
	})
}
