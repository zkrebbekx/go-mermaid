package architecture

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// FuzzRender feeds mutated diagrams to the renderer: untrusted source must
// never panic or hang, only render or return an error.
func FuzzRender(f *testing.F) {
	root, err := os.OpenRoot("testdata")
	if err != nil {
		f.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	files, _ := filepath.Glob(filepath.Join("testdata", "*.mmd"))
	for _, name := range files {
		if src, err := root.ReadFile(filepath.Base(name)); err == nil {
			f.Add(string(src))
		}
	}
	f.Fuzz(func(t *testing.T, src string) {
		// The root Render cleans the source first; do the same here.
		out, err := Render(syntax.Clean(src), defaultOptions())
		if err == nil {
			if werr := wellFormed(out); werr != nil {
				t.Fatalf("malformed SVG: %v", werr)
			}
		}
	})
}
