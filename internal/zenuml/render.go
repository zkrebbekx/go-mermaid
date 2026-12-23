package zenuml

import (
	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/sequence"
)

// Render parses ZenUML source and renders it to SVG.
func Render(src string, o diagram.Options) ([]byte, error) {
	d, err := Parse(src)
	if err != nil {
		return nil, err
	}
	return sequence.RenderDiagram(d, o), nil
}
