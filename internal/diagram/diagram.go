// Package diagram holds the options that every self-contained diagram
// renderer takes, so the root package builds them once.
package diagram

import "github.com/zkrebbekx/go-mermaid/internal/theme"

// Options controls the appearance of one rendered diagram.
type Options struct {
	Palette  theme.Palette
	FontFace string
	FontSize float64
	Padding  float64
	Title    string
}
