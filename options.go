package mermaid

import (
	"github.com/zkrebbekx/go-mermaid/internal/layout"
	"github.com/zkrebbekx/go-mermaid/internal/render"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

// Theme selects a built-in color palette for rendering.
type Theme string

const (
	// Default is the light theme used when no theme is set.
	Default Theme = "default"
	// Dark is a dark-background palette.
	Dark Theme = "dark"
	// Neutral is a grayscale palette suitable for print.
	Neutral Theme = "neutral"
	// Forest is a green palette.
	Forest Theme = "forest"
	// Base is a muted neutral palette.
	Base Theme = "base"
)

// Themes returns the names of all built-in themes.
func Themes() []string { return theme.Names() }

// Palette is a custom color set for WithCustomTheme.
type Palette = theme.Palette

// WithCustomTheme selects palette p, under name, for the render it is passed
// to. The palette is not kept between renders: pass the option to each render
// that uses it. A later WithTheme with another name replaces it.
func WithCustomTheme(name string, p Palette) Option {
	return func(c *config) {
		c.theme = Theme(name)
		c.custom = &customTheme{name: Theme(name), palette: p}
	}
}

// customTheme is a palette that WithCustomTheme selected under a name.
type customTheme struct {
	name    Theme
	palette Palette
}

// DiagramTypes returns the diagram header keywords this library can render.
func DiagramTypes() []string {
	return []string{
		"graph / flowchart",
		"sequenceDiagram",
		"classDiagram",
		"stateDiagram-v2",
		"erDiagram",
		"pie",
		"journey",
		"quadrantChart",
		"gitGraph",
		"timeline",
		"mindmap",
		"gantt",
		"C4Context / C4Container",
		"requirementDiagram",
		"sankey-beta",
		"xychart-beta",
		"block-beta",
		"kanban",
		"packet-beta",
		"radar-beta",
		"treemap",
		"architecture-beta",
		"zenuml",
	}
}

// Option configures a Render call. Options are applied in order; later
// options override earlier ones.
type Option func(*config)

// config holds resolved rendering settings. It is unexported; callers
// mutate it only through Option values.
type config struct {
	theme    Theme
	fontFace string
	fontSize float64
	padding  float64
	nodeSep  float64 // horizontal gap between nodes in a rank
	rankSep  float64 // gap between ranks
	curved   bool    // render flowchart edges as smooth curves

	custom        *customTheme // palette set by WithCustomTheme, if any
	bgColor       string       // override background color
	bgTransparent bool         // omit the background rect entirely
	idPrefix      *string      // set by WithIDPrefix; nil means a hash of the drawing
}

func defaultConfig() config {
	return config{
		theme:    Default,
		fontFace: "sans-serif",
		fontSize: 14,
		padding:  16,
		nodeSep:  50,
		rankSep:  50,
	}
}

// palette resolves the selected theme: the custom palette when its name is
// still selected, otherwise a built-in.
func (c config) palette() theme.Palette {
	if c.custom != nil && c.custom.name == c.theme {
		return c.custom.palette.Complete()
	}
	return theme.For(string(c.theme))
}

func (c config) layout() layout.Options {
	return layout.Options{
		NodeSep:  c.nodeSep,
		RankSep:  c.rankSep,
		FontSize: c.fontSize,
		FontFace: c.fontFace,
	}
}

func (c config) render() render.Options {
	return render.Options{
		Palette:  c.palette(),
		FontFace: c.fontFace,
		FontSize: c.fontSize,
		Padding:  c.padding,
		Curved:   c.curved,
	}
}

// WithTheme sets the color palette.
func WithTheme(t Theme) Option {
	return func(c *config) { c.theme = t }
}

// WithFont sets the font family and base size (in pixels) for labels.
func WithFont(face string, size float64) Option {
	return func(c *config) {
		c.fontFace = face
		c.fontSize = size
	}
}

// WithPadding sets the outer padding (in pixels) around the diagram.
func WithPadding(px float64) Option {
	return func(c *config) { c.padding = px }
}

// WithSpacing sets the gap between sibling nodes (nodeSep) and between
// ranks (rankSep), in pixels.
func WithSpacing(nodeSep, rankSep float64) Option {
	return func(c *config) {
		c.nodeSep = nodeSep
		c.rankSep = rankSep
	}
}

// WithCurvedEdges renders flowchart edges as smooth curves instead of
// straight orthogonal segments.
func WithCurvedEdges(on bool) Option {
	return func(c *config) { c.curved = on }
}

// WithBackground overrides the diagram background color (any CSS color).
func WithBackground(color string) Option {
	return func(c *config) { c.bgColor = color; c.bgTransparent = false }
}

// WithTransparentBackground removes the background rect so the diagram blends
// with whatever it is embedded in.
func WithTransparentBackground() Option {
	return func(c *config) { c.bgTransparent = true; c.bgColor = "" }
}
