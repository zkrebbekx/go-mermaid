// Package theme holds the color palettes shared by all diagram renderers.
// It is a dependency-free leaf so every render stage can use one source of
// truth for colors.
package theme

// Palette holds the colors used to render a diagram.
type Palette struct {
	Background string
	NodeFill   string
	NodeStroke string
	Text       string
	Edge       string
}

const white = "#ffffff"

// Names returns the available theme names in a stable order.
func Names() []string {
	return []string{"default", "dark", "neutral", "forest", "base"}
}

// For returns the built-in palette for name, or the default palette when
// name is not a built-in theme.
func For(name string) Palette {
	switch name {
	case "dark":
		return Palette{
			Background: "#1e1e1e",
			NodeFill:   "#2b2b40",
			NodeStroke: "#8888bb",
			Text:       "#e6e6e6",
			Edge:       "#bbbbbb",
		}
	case "neutral":
		return Palette{
			Background: white,
			NodeFill:   "#eeeeee",
			NodeStroke: "#999999",
			Text:       "#222222",
			Edge:       "#555555",
		}
	case "forest":
		return Palette{
			Background: white,
			NodeFill:   "#cde498",
			NodeStroke: "#13540c",
			Text:       "#13540c",
			Edge:       "#3a7a2a",
		}
	case "base":
		return Palette{
			Background: white,
			NodeFill:   "#e8e8e8",
			NodeStroke: "#666666",
			Text:       "#1a1a1a",
			Edge:       "#444444",
		}
	default:
		return Palette{
			Background: white,
			NodeFill:   "#ECECFF",
			NodeStroke: "#9370DB",
			Text:       "#333333",
			Edge:       "#333333",
		}
	}
}

// Series returns the fill for the i-th series, section or lane. The six
// colors repeat in order.
func Series(i int) string {
	colors := [...]string{"#5B8FF9", "#61DDAA", "#F6BD16", "#7262FD", "#F6903D", "#008685"}
	return colors[i%len(colors)]
}

// Category returns the fill for the i-th category, such as a pie slice or a
// sankey node. The ten colors repeat in order.
func Category(i int) string {
	colors := [...]string{
		"#5B8FF9", "#61DDAA", "#65789B", "#F6BD16", "#7262FD",
		"#78D3F8", "#9661BC", "#F6903D", "#008685", "#F08BB4",
	}
	return colors[i%len(colors)]
}
