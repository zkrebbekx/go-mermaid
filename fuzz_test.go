package mermaid_test

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

// FuzzRender checks that Render never panics on arbitrary input and that a
// nil error always comes with non-empty output.
func FuzzRender(f *testing.F) {
	seeds := []string{
		"graph TD\nA[Start] --> B{ok?}\nB -->|yes| C\nB -->|no| A",
		"flowchart LR\nA --> A",
		"sequenceDiagram\nA->>+B: hi\nNote over A,B: x\nB-->>-A: bye",
		"pie title P\n\"a\" : 1\n\"b\" : 2",
		"classDiagram\nclass A{\n+int x\n}\nA <|-- B",
		"stateDiagram-v2\n[*] --> A\nA --> [*]",
		"erDiagram\nA ||--o{ B : has\nA{\nstring n\n}",
		"---\ntitle: T\n---\ngraph TD\nA-->B",
		"journey\ntitle D\nsection S\nTea: 5: Me",
		"quadrantChart\nquadrant-1 Q\nA: [0.3, 0.6]",
		"gitGraph\ncommit\nbranch dev\ncommit\ncheckout main\nmerge dev",
		"timeline\ntitle T\n2002 : LinkedIn : Friendster",
		"mindmap\n  root((R))\n    A\n      B",
		"gantt\ndateFormat YYYY-MM-DD\nsection S\nA : a1, 2024-01-01, 10d\nB : after a1, 2w",
		"graph TD\nA[[x]] --> B[(y)] --> C{{z}}\nA:::cls\nclassDef cls fill:#f00",
		"graph TD\nsubgraph one\nA-->B\nend",
		"flowchart LR\nA x--o B\nC <-.-> D\nx --x o\nE o==\nF --- G --> H",
		"flowchart LR\nA -- \"quoted (label)\" --> B\nC -. \"open --> D",
		"sequenceDiagram\nautonumber\nloop x\nA->>B: hi\nend",
		"",
		"graph",
		"pie\n: :",
		"classDiagram\n<|--",
		"C4Context\nPerson(a, \"A\")\nSystem(b, \"B\")\nRel(a, b, \"uses\")",
		"requirementDiagram\nrequirement r {\nid: 1\ntext: t\n}\nelement e {\ntype: x\n}\ne - satisfies -> r",
		"sankey-beta\nA,B,10\nB,C,5",
		"xychart-beta\nx-axis [a, b]\nbar [1, 2]\nline [2, 1]",
		"block-beta\ncolumns 2\na b c",
		"kanban\nTodo\n  t1[Task]",
		"packet-beta\n0-15: \"Src\"\n16-31: \"Dst\"",
		"radar-beta\naxis a, b, c\ncurve x{1, 2, 3}",
		"pie\n\"\x83\x00\": 1",
		"zenuml\ntitle Z\n@Actor A\n// c\nx = A->B.m(1) {\n  if(c) {\n    return y\n  } else {\n    B->C: z\n  }\n}\ntry {\nnew D\n} catch {\n@return\nD->A: e\n}",
		"architecture-beta\ngroup g(cloud)[G]\nservice a(db)[A] in g\nservice b\njunction j\na{group}:R <-[x]-> L:b\nb:B -- T:j\nalign row a b",
		"---\nconfig:\n  treemap:\n    valueFormat: '$,.2f'\n---\ntreemap\n\"A\"\n  \"B\": 1:::c\nclassDef c fill:#f00",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		out, err := mermaid.Render(src)
		if err == nil {
			if len(out) == 0 {
				t.Fatalf("nil output without error for %q", src)
			}
			if !strings.HasPrefix(string(out), "<svg") {
				t.Fatalf("output is not SVG for %q", src)
			}
			if werr := wellFormed(out); werr != nil {
				t.Fatalf("malformed SVG for %q: %v", src, werr)
			}
		}
	})
}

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
