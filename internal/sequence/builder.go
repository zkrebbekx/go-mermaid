package sequence

import "github.com/zkrebbekx/go-mermaid/internal/diagram"

// Builder assembles a Diagram one statement at a time, for a front end
// other than Parse, such as ZenUML. It fills the same statement list that
// Parse fills, so the layout and the renderer cannot tell the two apart.
type Builder struct {
	d      *Diagram
	frames []*Frame // the open frames, outermost first
}

// NewBuilder starts an empty diagram with title.
func NewBuilder(title string) *Builder {
	return &Builder{d: &Diagram{Title: title, index: map[string]int{}}}
}

// Participant declares id, drawn with label as kind, and returns it. A
// second call for an id returns the first participant unchanged.
func (b *Builder) Participant(id, label string, kind Kind) *Participant {
	if p := b.d.participant(id); p != nil {
		return p
	}
	p := &Participant{ID: id, Label: label, Kind: kind}
	b.d.index[id] = len(b.d.Participants)
	b.d.Participants = append(b.d.Participants, p)
	return p
}

// Has reports whether id is declared.
func (b *Builder) Has(id string) bool { return b.d.participant(id) != nil }

// Message adds m. Its ends that are not declared yet are declared with
// their ids as labels. When m.Creates names a participant, that
// participant's header is drawn at m.
func (b *Builder) Message(m *Message) {
	b.Participant(m.From, m.From, KindParticipant)
	b.Participant(m.To, m.To, KindParticipant)
	if m.Creates != "" {
		b.d.participant(m.Creates).Created = true
	}
	b.d.Messages = append(b.d.Messages, m)
	b.d.items = append(b.d.items, item{kind: itMessage, msg: m})
}

// Note adds n. Each participant it names must be declared.
func (b *Builder) Note(n *Note) {
	b.d.Notes = append(b.d.Notes, n)
	b.d.items = append(b.d.items, item{kind: itNote, note: n})
}

// Activate starts an activation bar on id's lifeline.
func (b *Builder) Activate(id string) {
	b.d.items = append(b.d.items, item{kind: itActivate, who: id})
}

// Deactivate ends the innermost activation bar on id's lifeline.
func (b *Builder) Deactivate(id string) {
	b.d.items = append(b.d.items, item{kind: itDeactivate, who: id})
}

// OpenFrame starts a frame whose tab reads kind, with label as its
// condition.
func (b *Builder) OpenFrame(kind, label string) {
	f := &Frame{Kind: kind, Label: label}
	b.d.Frames = append(b.d.Frames, f)
	b.frames = append(b.frames, f)
	b.d.items = append(b.d.items, item{kind: itFrameStart, frame: f})
}

// Section divides the innermost open frame, above a part labeled label.
// It does nothing when no frame is open.
func (b *Builder) Section(label string) {
	if len(b.frames) == 0 {
		return
	}
	f := b.frames[len(b.frames)-1]
	s := &Section{Label: label}
	f.Sections = append(f.Sections, s)
	b.d.items = append(b.d.items, item{kind: itSection, frame: f, section: s})
}

// CloseFrame ends the innermost open frame. It does nothing when no frame
// is open.
func (b *Builder) CloseFrame() {
	if len(b.frames) == 0 {
		return
	}
	f := b.frames[len(b.frames)-1]
	b.frames = b.frames[:len(b.frames)-1]
	b.d.items = append(b.d.items, item{kind: itFrameEnd, frame: f})
}

// Diagram closes any open frame and returns the diagram.
func (b *Builder) Diagram() *Diagram {
	for len(b.frames) > 0 {
		b.CloseFrame()
	}
	return b.d
}

// RenderDiagram lays out and renders a diagram that a Builder made.
func RenderDiagram(d *Diagram, o diagram.Options) []byte {
	if o.FontSize <= 0 {
		o.FontSize = 14
	}
	if o.Title == "" {
		o.Title = d.Title
	}
	lay := Compute(d, Options{FontSize: o.FontSize, Padding: o.Padding, FontFace: o.FontFace})
	return svg(lay, o)
}
