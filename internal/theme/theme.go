// Package theme holds the color palettes shared by all diagram renderers.
// It is a dependency-free leaf so every render stage can use one source of
// truth for colors.
package theme

// Palette holds the colors used to render a diagram. The first five are
// what every diagram type uses. The rest are roles that only some types
// have. A custom palette may leave them empty: Complete fills them in.
type Palette struct {
	Background string
	NodeFill   string
	NodeStroke string
	Text       string
	Edge       string

	// ClusterFill and ClusterStroke color a group's box, such as a class
	// namespace.
	ClusterFill, ClusterStroke string
	// NoteFill, NoteStroke and NoteText draw a note.
	NoteFill, NoteStroke, NoteText string
	// ActivationFill and ActivationStroke draw a sequence activation bar.
	ActivationFill, ActivationStroke string
	// NumberText is the text of a sequence autonumber badge, which is
	// filled with the line color.
	NumberText string
}

const (
	white = "#ffffff"
	// ink is Mermaid's default text and line color, also its note text.
	ink = "#333333"
	// lightNoteFill and lightNoteStroke draw a note on every light theme.
	lightNoteFill   = "#fff5ad"
	lightNoteStroke = "#aaaa33"
	// lightBarFill and lightBarStroke draw an activation bar on every
	// light theme.
	lightBarFill   = "#f4f4f4"
	lightBarStroke = "#666666"
)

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

			ClusterFill: "#2a2a33", ClusterStroke: "#77775a",
			NoteFill: "#4a4630", NoteStroke: "#8a8350", NoteText: "#eeeadc",
			ActivationFill: "#3a3a4e", ActivationStroke: "#8888bb", NumberText: "#1e1e1e",
		}
	case "neutral":
		return Palette{
			Background: white,
			NodeFill:   "#eeeeee",
			NodeStroke: "#999999",
			Text:       "#222222",
			Edge:       "#555555",

			ClusterFill: "#f4f4f4", ClusterStroke: "#999999",
			NoteFill: lightNoteFill, NoteStroke: lightNoteStroke, NoteText: ink,
			ActivationFill: lightBarFill, ActivationStroke: lightBarStroke, NumberText: white,
		}
	case "forest":
		return Palette{
			Background: white,
			NodeFill:   "#cde498",
			NodeStroke: "#13540c",
			Text:       "#13540c",
			Edge:       "#3a7a2a",

			ClusterFill: "#f2f9e8", ClusterStroke: "#6eaa49",
			NoteFill: lightNoteFill, NoteStroke: lightNoteStroke, NoteText: ink,
			ActivationFill: lightBarFill, ActivationStroke: lightBarStroke, NumberText: white,
		}
	case "base":
		return Palette{
			Background: white,
			NodeFill:   "#e8e8e8",
			NodeStroke: "#666666",
			Text:       "#1a1a1a",
			Edge:       "#444444",

			ClusterFill: "#f4f4f4", ClusterStroke: "#888888",
			NoteFill: lightNoteFill, NoteStroke: lightNoteStroke, NoteText: ink,
			ActivationFill: lightBarFill, ActivationStroke: lightBarStroke, NumberText: white,
		}
	default:
		return Palette{
			Background: white,
			NodeFill:   "#ECECFF",
			NodeStroke: "#9370DB",
			Text:       ink,
			Edge:       ink,

			ClusterFill: "#ffffde", ClusterStroke: lightNoteStroke,
			NoteFill: lightNoteFill, NoteStroke: lightNoteStroke, NoteText: ink,
			ActivationFill: lightBarFill, ActivationStroke: lightBarStroke, NumberText: white,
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

// Complete returns p with each role color it leaves empty taken from the
// built-in palette that suits its background: dark when the background is
// dark, else default.
func (p Palette) Complete() Palette {
	base := For("default")
	if l, ok := Luminance(p.Background); ok && l < 0.18 {
		base = For("dark")
	}
	for _, f := range [][2]*string{
		{&p.ClusterFill, &base.ClusterFill},
		{&p.ClusterStroke, &base.ClusterStroke},
		{&p.NoteFill, &base.NoteFill},
		{&p.NoteStroke, &base.NoteStroke},
		{&p.NoteText, &base.NoteText},
		{&p.ActivationFill, &base.ActivationFill},
		{&p.ActivationStroke, &base.ActivationStroke},
		{&p.NumberText, &base.NumberText},
	} {
		if *f[0] == "" {
			*f[0] = *f[1]
		}
	}
	return p
}

// RelationLabel is the color of the box behind a relationship label: the
// background, tinted a tenth of the way toward the text.
func (p Palette) RelationLabel() string {
	return Mix(p.Background, p.Text, 0.1, p.Background)
}
