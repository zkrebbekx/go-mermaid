package mermaid_test

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

// payload tries to close an attribute and a tag, then open live markup.
const payload = `" onload="alert(1)" x="><script>alert(2)</script><img src=x onerror=alert(3)>`

// liveMarkup returns the first script or img element, or the first
// attribute whose name starts with "on", in svg; "" when it has none.
func liveMarkup(svg []byte) (string, error) {
	d := xml.NewDecoder(strings.NewReader(string(svg)))
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if name := strings.ToLower(el.Name.Local); name == "script" || name == "img" {
			return "<" + name + ">", nil
		}
		for _, a := range el.Attr {
			if strings.HasPrefix(strings.ToLower(a.Name.Local), "on") {
				return a.Name.Local + "=", nil
			}
		}
	}
}

// sq is the payload without a double quote, for a place that is in
// double quotes. It tries a single-quote attribute instead.
const sq = `' onload='alert(1)' x='><script>alert(2)</script><img src=x onerror=alert(3)>`

// hostile returns, for each diagram type, a source with the payload in its
// titles, labels and other free text.
func hostile() map[string]string {
	p := payload
	return map[string]string{
		"flowchart":    "graph TD\nA[\"" + sq + "\"] -->|" + sq + "| B(\"" + sq + "\")\nsubgraph S [\"" + sq + "\"]\nC\nend",
		"sequence":     "sequenceDiagram\ntitle " + p + "\nA->>B: " + p + "\nNote over A: " + p,
		"class":        "classDiagram\nclass A[\"" + sq + "\"]\nA : +" + p + "\nA --> B : " + p,
		"state":        "stateDiagram-v2\n[*] --> A : " + p + "\nA : " + p,
		"er":           "erDiagram\nA ||--o{ B : \"" + sq + "\"\nA {\nstring name \"" + sq + "\"\n}",
		"pie":          "pie title " + p + "\n\"" + sq + "\" : 1",
		"journey":      "journey\ntitle " + p + "\nsection " + p + "\nTask " + "x" + ": 5: " + p,
		"quadrant":     "quadrantChart\ntitle " + p + "\nx-axis " + p + "\nquadrant-1 " + p + "\nPoint: [0.3, 0.6]",
		"gitgraph":     "gitGraph\ncommit id: \"" + sq + "\" tag: \"" + sq + "\"\nbranch dev\ncommit",
		"timeline":     "timeline\ntitle " + p + "\nsection " + p + "\n2024 : " + p,
		"mindmap":      "mindmap\n  root((" + sq + "))\n    " + p,
		"gantt":        "gantt\ntitle " + p + "\ndateFormat YYYY-MM-DD\nsection " + p + "\nTask " + "x" + " : a1, 2024-01-01, 3d",
		"c4":           "C4Context\ntitle " + p + "\nPerson(a, \"" + sq + "\", \"" + sq + "\")\nSystem(b, \"B\")\nRel(a, b, \"" + sq + "\")",
		"requirement":  "requirementDiagram\nrequirement r {\nid: 1\ntext: " + p + "\n}\nelement e {\ntype: " + p + "\n}\ne - satisfies -> r",
		"sankey":       "sankey-beta\n\"" + sq + "\",B,10",
		"xychart":      "xychart-beta\ntitle \"" + sq + "\"\nx-axis [\"" + sq + "\", b]\nbar [1, 2]",
		"block":        "block-beta\ncolumns 2\na[\"" + sq + "\"] b",
		"kanban":       "kanban\nTodo\n  t1[" + sq + "]",
		"packet":       "packet-beta\n0-15: \"" + sq + "\"\n16-31: \"" + sq + "\"",
		"radar":        "radar-beta\ntitle " + p + "\naxis a[\"" + sq + "\"], b, c\ncurve x[\"" + sq + "\"]{1, 2, 3}",
		"treemap":      "treemap\ntitle " + p + "\n\"" + sq + "\": 1",
		"architecture": "architecture-beta\ntitle " + p + "\nservice a(db)[" + sq + "]\nservice b\na:R -[" + sq + "]- L:b",
		"zenuml":       "zenuml\ntitle " + p + "\nA->B: " + p + "\n// " + p + "\nA.m()",
	}
}

// TestInjection renders each diagram type with the payload in its free
// text. The text must come out escaped: no script or img element and no
// event attribute.
func TestInjection(t *testing.T) {
	Convey("Given a hostile source for each diagram type", t, func() {
		for name, src := range hostile() {
			Convey("When rendering the "+name+" source", func() {
				out, err := mermaid.Render(src)

				Convey("Then the "+name+" SVG renders and holds no live markup", func() {
					So(err, ShouldBeNil)
					live, xmlErr := liveMarkup(out)
					So(xmlErr, ShouldBeNil)
					So(live, ShouldEqual, "")
					So(string(out), ShouldContainSubstring, "alert(2)")
				})
			})
		}
	})

	Convey("Given the list of supported types", t, func() {
		Convey("When it is compared with the hostile sources", func() {
			Convey("Then there is one hostile source per type", func() {
				So(len(hostile()), ShouldEqual, len(mermaid.DiagramTypes()))
			})
		})
	})
}
