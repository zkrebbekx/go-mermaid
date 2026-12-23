package mermaid_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

var (
	idAttrRe = regexp.MustCompile(`\bid="([^"]*)"`)
	urlRefRe = regexp.MustCompile(`url\(#([^)]*)\)`)
)

// markedSources returns one source for each diagram type that draws markers.
func markedSources() map[string]string {
	return map[string]string{
		"flowchart":   "flowchart LR\nA --> B\nC --x D\nE --o F\nlinkStyle 0 stroke:#d00",
		"sequence":    "sequenceDiagram\nAlice->>Bob: Hi",
		"state":       "stateDiagram-v2\n[*] --> Still\nStill --> [*]",
		"c4":          "C4Context\nPerson(a, \"A\")\nSystem(b, \"B\")\nRel(a, b, \"uses\")",
		"requirement": "requirementDiagram\nrequirement r {\nid: 1\ntext: t\n}\nelement e {\ntype: x\n}\ne - satisfies -> r",
	}
}

// ids returns the ids that svg defines and the ids that it references.
func ids(svg []byte) (defined, referenced []string) {
	for _, m := range idAttrRe.FindAllSubmatch(svg, -1) {
		defined = append(defined, string(m[1]))
	}
	for _, m := range urlRefRe.FindAllSubmatch(svg, -1) {
		referenced = append(referenced, string(m[1]))
	}
	return defined, referenced
}

func TestIDPrefix(t *testing.T) {
	Convey("Given each diagram type that draws markers", t, func() {
		for name, src := range markedSources() {
			Convey("When the "+name+" source renders in the default and the dark theme", func() {
				light, err := mermaid.Render(src)
				So(err, ShouldBeNil)
				dark, err := mermaid.Render(src, mermaid.WithTheme(mermaid.Dark))
				So(err, ShouldBeNil)
				lightIDs, lightRefs := ids(light)
				darkIDs, _ := ids(dark)

				Convey("Then the two drawings share no id", func() {
					So(lightIDs, ShouldNotBeEmpty)
					for _, id := range lightIDs {
						So(darkIDs, ShouldNotContain, id)
					}
				})

				Convey("Then every reference names an id that the drawing defines", func() {
					So(lightRefs, ShouldNotBeEmpty)
					for _, ref := range lightRefs {
						So(lightIDs, ShouldContain, ref)
					}
				})

				Convey("Then a second render gives the same ids", func() {
					again, err := mermaid.Render(src)
					So(err, ShouldBeNil)
					So(string(again), ShouldEqual, string(light))
				})
			})
		}
	})

	Convey("Given a flowchart with markers in three colours", t, func() {
		src := markedSources()["flowchart"]

		Convey("When it renders with WithIDPrefix(\"doc_1\")", func() {
			out, err := mermaid.Render(src, mermaid.WithIDPrefix("doc_1"))
			So(err, ShouldBeNil)
			defined, refs := ids(out)

			Convey("Then every id and every reference starts with the prefix", func() {
				So(defined, ShouldNotBeEmpty)
				for _, id := range append(defined, refs...) {
					So(id, ShouldStartWith, "doc_1-")
				}
				So(string(out), ShouldContainSubstring, `<marker id="doc_1-arrow-1" `)
			})
		})

		Convey("When it renders with a prefix that is not an XML name", func() {
			_, err := mermaid.Render(src, mermaid.WithIDPrefix(`x" onload="alert(1)`))

			Convey("Then Render returns ErrOption", func() {
				So(errors.Is(err, mermaid.ErrOption), ShouldBeTrue)
			})
		})

		Convey("When it renders with an empty prefix or one that starts with a digit", func() {
			_, emptyErr := mermaid.Render(src, mermaid.WithIDPrefix(""))
			_, digitErr := mermaid.Render(src, mermaid.WithIDPrefix("1x"))

			Convey("Then Render returns ErrOption for both", func() {
				So(errors.Is(emptyErr, mermaid.ErrOption), ShouldBeTrue)
				So(errors.Is(digitErr, mermaid.ErrOption), ShouldBeTrue)
			})
		})
	})

	Convey("Given a flowchart with a click link to #arrow", t, func() {
		src := "flowchart LR\nA --> B\nclick A \"#arrow\""

		Convey("When it renders with WithIDPrefix(\"p\")", func() {
			out, err := mermaid.Render(src, mermaid.WithIDPrefix("p"))
			So(err, ShouldBeNil)

			Convey("Then the link keeps its target and only the marker id changes", func() {
				So(string(out), ShouldContainSubstring, `href="#arrow"`)
				So(string(out), ShouldContainSubstring, `<marker id="p-arrow" `)
				So(strings.Count(string(out), `url(#p-arrow)`), ShouldEqual, 1)
			})
		})
	})
}
