// Package fuzztest holds the render fuzz target that every diagram package
// shares, so each package states only its seeds.
package fuzztest

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

// RenderFunc is the Render function of a diagram package.
type RenderFunc func(src string, o diagram.Options) ([]byte, error)

// Options returns the options the root package passes for the default
// theme.
func Options() diagram.Options {
	return diagram.Options{Palette: theme.For("default"), FontFace: "sans-serif", FontSize: 14, Padding: 16}
}

// Render fuzzes render. The corpus starts with the named fixtures of the
// root testdata/golden folder and with seeds. Each input is cleaned as the
// root Render cleans it. An input may fail to parse, but it must not panic
// or hang, and an SVG it gives must be well-formed XML. Call it from a
// package two folders below the module root.
func Render(f *testing.F, render RenderFunc, golden []string, seeds ...string) {
	f.Helper()
	root, err := os.OpenRoot(filepath.Join("..", "..", "testdata", "golden"))
	if err != nil {
		f.Fatalf("opening the golden fixtures: %v", err)
	}
	defer func() { _ = root.Close() }()
	for _, name := range golden {
		src, err := root.ReadFile(name)
		if err != nil {
			f.Fatalf("reading %s: %v", name, err)
		}
		f.Add(string(src))
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		out, err := render(syntax.Clean(src), Options())
		if err != nil {
			return
		}
		if werr := WellFormed(out); werr != nil {
			t.Fatalf("malformed SVG for %q: %v", src, werr)
		}
	})
}

// WellFormed returns an error when svg is not well-formed XML.
func WellFormed(svg []byte) error {
	d := xml.NewDecoder(strings.NewReader(string(svg)))
	for {
		_, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("well-formed: %w", err)
		}
	}
}
