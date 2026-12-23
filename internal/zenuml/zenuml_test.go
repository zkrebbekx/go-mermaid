package zenuml

import (
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/internal/sequence"
)

// texts lists the text of each message of d.
func texts(d *sequence.Diagram) []string {
	out := make([]string, 0, len(d.Messages))
	for _, m := range d.Messages {
		out = append(out, m.From+">"+m.To+":"+m.Text)
	}
	return out
}

func TestParse(t *testing.T) {
	Convey("Given participants declared in an order, with annotators and an alias", t, func() {
		src := "zenuml\ntitle T\n// dropped\n@Actor Alice\n@Database Bob #fff 80\n<<BFF>> C as \"Check out\"\nBob\nAlice->Bob: Hi\nBob->C: Go\nC->Alice: done"

		Convey("When parsing", func() {
			d, err := Parse(src)

			Convey("Then the order, kinds and labels follow the declarations", func() {
				So(err, ShouldBeNil)
				So(d.Title, ShouldEqual, "T")
				So(len(d.Participants), ShouldEqual, 3)
				So(d.Participants[0].Kind, ShouldEqual, sequence.KindActor)
				So(d.Participants[1].Label, ShouldEqual, "«Database»<br>Bob")
				So(d.Participants[2].Label, ShouldEqual, "«BFF»<br>Check out")
				So(texts(d), ShouldResemble, []string{"Alice>Bob:Hi", "Bob>C:Go", "C>Alice:done"})
				So(d.Notes, ShouldBeEmpty)
			})
		})
	})

	Convey("Given sync calls with a block, an assignment and an explicit sender", t, func() {
		src := "zenuml\nClient->A.get(id) {\n  r = B.load(id)\n  A.self()\n  return r\n}\nnew C(1)"

		Convey("When parsing", func() {
			d, err := Parse(src)

			Convey("Then calls, replies and the creation are messages in order", func() {
				So(err, ShouldBeNil)
				So(texts(d), ShouldResemble, []string{
					"Client>A:get(id)", "A>B:load(id)", "B>A:r", "A>A:self()", "A>Client:r", "_starter>C:«create»(1)",
				})
				So(d.Messages[0].Activate, ShouldBeTrue)
				So(d.Messages[2].Arrow.Dashed, ShouldBeTrue)
				So(d.Messages[2].Deactivate, ShouldBeTrue)
				So(d.Messages[3].Activate, ShouldBeFalse)
				So(d.Messages[5].Creates, ShouldEqual, "C")
			})
		})
	})

	Convey("Given a creation of a participant that already exists", t, func() {
		Convey("When parsing", func() {
			d, err := Parse("zenuml\nA->B: hi\nnew B")

			Convey("Then the message does not create it again", func() {
				So(err, ShouldBeNil)
				So(d.Messages[1].Creates, ShouldEqual, "")
			})
		})
	})

	Convey("Given every fragment, with comments and an @reply", t, func() {
		src := strings.Join([]string{
			"zenuml",
			"// a **bold** note",
			"if(a) {\nA->B: 1\n} else if(b) {\nA->B: 2\n} else {\nA->B: 3\n}",
			"for(x) {\nA->B: 4\n}",
			"forEach(y) {\nA->B: 5\n}",
			"loop {\nA->B: 6\n}",
			"opt {\nA->B: 7\n}",
			"par {\nA->B: 8\n}",
			"critical(c) {\nA->B: 9\n}",
			"try {\nA->B: 10\n} catch {\nA->B: 11\n} finally {\n@reply\nB->A: 12\n}",
			"{\nA->B: 13\n}",
		}, "\n")

		Convey("When parsing", func() {
			d, err := Parse(src)

			Convey("Then each fragment is a frame with its sections", func() {
				So(err, ShouldBeNil)
				kinds := make([]string, 0, len(d.Frames))
				for _, f := range d.Frames {
					kinds = append(kinds, f.Kind+"["+f.Label+"]")
				}
				So(kinds, ShouldResemble, []string{"alt[a]", "loop[x]", "loop[y]", "loop[]", "opt[]", "par[]", "critical[c]", "try[]"})
				So(d.Frames[0].Sections[0].Label, ShouldEqual, "b")
				So(d.Frames[0].Sections[1].Label, ShouldEqual, "else")
				So(d.Frames[7].Sections[0].Label, ShouldEqual, "catch")
				So(d.Frames[7].Sections[1].Label, ShouldEqual, "finally")
				So(len(d.Messages), ShouldEqual, 13)
				So(d.Messages[11].Arrow.Dashed, ShouldBeTrue)
				So(len(d.Notes), ShouldEqual, 1)
				So(d.Notes[0].Text, ShouldEqual, "a bold note")
			})
		})
	})

	Convey("Given text that only looks like syntax", t, func() {
		src := "zenuml\nA->B: a {brace} and // no comment\nA.m(\"x;y)\", \"{\")\nA->B: done; B->A: ok"

		Convey("When parsing", func() {
			d, err := Parse(src)

			Convey("Then braces, slashes and semicolons in text and strings stay text", func() {
				So(err, ShouldBeNil)
				So(texts(d), ShouldResemble, []string{
					"A>B:a {brace} and // no comment", `_starter>A:m("x;y)", "{")`, "A>B:done; B->A: ok",
				})
			})
		})
	})

	Convey("Given a return and an unclosed block at the top level", t, func() {
		Convey("When parsing", func() {
			d, err := Parse("zenuml\nreturn x\n}\nA.m() {\nB.n()")

			Convey("Then the top-level return and the stray brace are ignored, and the block closes at the end", func() {
				So(err, ShouldBeNil)
				So(texts(d), ShouldResemble, []string{"_starter>A:m()", "A>B:n()"})
			})
		})
	})

	Convey("Given bad source", t, func() {
		cases := map[string]string{
			"no header":        "A->B: hi",
			"empty":            "",
			"other header":     "sequenceDiagram\nA->B: hi",
			"if without block": "zenuml\nif(x)\nA->B: hi",
			"bare call":        "zenuml\nfoo()",
			"new without name": "zenuml\nnew ()",
			"annotator only":   "zenuml\n@Actor",
			"junk after name":  "zenuml\nA B C",
			"bad name":         "zenuml\nA=",
		}
		for name, src := range cases {
			Convey("When parsing the case "+name, func() {
				_, err := Parse(src)

				Convey("Then it returns an error", func() {
					So(err, ShouldNotBeNil)
				})
			})
		}
	})

	Convey("Given blocks nested deeper than the cap", t, func() {
		src := "zenuml\n" + strings.Repeat("opt {\n", maxDepth+1)

		Convey("When parsing", func() {
			_, err := Parse(src)

			Convey("Then it returns an error", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})

	Convey("Given more statements than the cap", t, func() {
		src := "zenuml\n" + strings.Repeat("A->B: x\n", maxTokens)

		Convey("When parsing", func() {
			_, err := Parse(src)

			Convey("Then it returns an error", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}

func TestHostile(t *testing.T) {
	inj := `"><script>alert(1)</script><g onload="alert(2)`
	src := strings.Join([]string{
		"zenuml",
		"title " + inj,
		"@" + inj + " X as \"" + strings.ReplaceAll(inj, `"`, "'") + "\"",
		"// " + inj,
		"X->Y: " + inj,
		"X.m(" + strings.ReplaceAll(inj, ")", "") + ") {",
		"return " + inj,
		"}",
		"if(" + strings.ReplaceAll(inj, ")", "") + ") { X->Y: ok }",
	}, "\n")

	Convey("Given an injection payload in every name, label, comment and condition", t, func() {
		Convey("When it is rendered", func() {
			out, err := renderDefault(src)

			Convey("Then the SVG is well formed and holds no live markup", func() {
				if err == nil {
					So(wellFormed(out), ShouldBeNil)
					So(string(out), ShouldNotContainSubstring, "<script")
					So(string(out), ShouldNotContainSubstring, "<g onload")
				}
			})
		})
	})
}
