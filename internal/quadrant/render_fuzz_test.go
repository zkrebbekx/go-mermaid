package quadrant

import (
	"testing"

	"github.com/zkrebbekx/go-mermaid/internal/fuzztest"
)

// FuzzRender feeds mutated diagrams to the renderer: untrusted source must
// never panic or hang, and an SVG it gives must be well-formed XML.
func FuzzRender(f *testing.F) {
	fuzztest.Render(f, Render, []string{"quadrant.mmd"})
}
