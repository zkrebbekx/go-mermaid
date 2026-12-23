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
	// Config holds the front-matter config keys as dotted paths, such as
	// "treemap.valueFormat". A renderer reads its own keys and ignores the
	// rest.
	Config map[string]string
}

// Setting returns the config value at key, or def when it is not set.
func (o Options) Setting(key, def string) string {
	if v, ok := o.Config[key]; ok {
		return v
	}
	return def
}
