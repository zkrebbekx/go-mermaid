package mermaid_test

import (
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
		}
	})
}
