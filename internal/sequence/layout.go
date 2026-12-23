package sequence

import (
	"math"
	"strconv"

	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

// Options tunes sequence diagram spacing and metrics.
type Options struct {
	FontSize float64
	Padding  float64
	FontFace string // CSS font-family the SVG will ask for; picks the metrics
}

// metrics are the sizes the layout works in, scaled with the font size so a
// larger font gets proportionally roomier boxes and gaps.
type metrics struct {
	fs, k, lineH float64
	face         svgutil.Face

	actorMinW, actorPadX, actorH, actorGap float64
	figH                                   float64 // stick figure height
	wrapW                                  float64 // width labels wrap at when there is no more room
	msgPad                                 float64 // room either side of a message label
	numR                                   float64 // autonumber badge radius
	loopW, loopH                           float64 // self-message loop
	barW                                   float64 // activation bar width
	noteMargin, notePadX, notePadY         float64
	noteMinW                               float64
	boxPad                                 float64
	frameMargin, tabH                      float64
}

func newMetrics(o Options) metrics {
	fs := o.FontSize
	if fs <= 0 {
		fs = 14
	}
	k := fs / 14
	return metrics{
		fs: fs, k: k, lineH: fs * 1.3, face: svgutil.FaceFor(o.FontFace),
		actorMinW: 130 * k, actorPadX: 14 * k, actorH: 52 * k, actorGap: 44 * k,
		figH:  40 * k,
		wrapW: 210 * k, msgPad: 16 * k, numR: 8 * k,
		loopW: 34 * k, loopH: 20 * k,
		barW:       10 * k,
		noteMargin: 10 * k, notePadX: 10 * k, notePadY: 7 * k, noteMinW: 80 * k,
		boxPad:      10 * k,
		frameMargin: 12 * k, tabH: fs*1.3 + 6*k,
	}
}

// Layout holds computed geometry for rendering.
type Layout struct {
	Diagram *Diagram
	Width   float64
	Height  float64
	// OffsetX shifts the drawing right so content left of the first
	// lifeline (a left note, a frame) stays on the canvas.
	OffsetX float64

	HeadH   float64 // participant header height
	HeadTop float64 // y of the top headers
	BottomY float64 // y of the mirrored bottom headers

	m metrics
}

type constraint struct {
	i, j int
	d    float64
}

// Compute assigns positions to everything in the diagram.
func Compute(d *Diagram, opts Options) *Layout {
	m := newMetrics(opts)
	lay := &Layout{Diagram: d, m: m}
	ps := d.Participants

	lay.HeadH = m.actorH
	for _, p := range ps {
		p.Lines = wrap(p.Label, m.wrapW, m.face, m.fs)
		if len(p.Lines) == 0 {
			p.Lines = []string{""}
		}
		p.Width = max(m.actorMinW, widest(p.Lines, m.face, m.fs)+2*m.actorPadX)
		n := float64(len(p.Lines))
		h := n*m.lineH + 24*m.k
		if p.Kind == KindActor {
			h = m.figH + n*m.lineH + 8*m.k
		}
		lay.HeadH = max(lay.HeadH, h)
	}

	xs := place(d, m, nil)
	cons := measure(d, m, xs)
	for _, b := range d.Boxes {
		if len(b.Members) > 0 {
			b.X0, b.X1 = boxSpan(d, b, m, xs)
			b.grow = boxGrow(b, m)
		}
	}
	xs = place(d, m, cons)
	measure(d, m, xs)
	for i, p := range ps {
		p.X = xs[i]
	}

	boxLabelH := 0.0
	for _, b := range d.Boxes {
		if len(b.Members) == 0 {
			continue
		}
		b.X0, b.X1 = boxSpan(d, b, m, xs)
		g := boxGrow(b, m)
		b.X0, b.X1 = b.X0-g, b.X1+g
		boxLabelH = max(boxLabelH, m.boxPad, float64(len(b.Lines))*m.lineH+10*m.k)
	}
	lay.HeadTop = boxLabelH
	vertical(lay)
	lay.bounds()
	return lay
}

// boxSpan returns the left and right edges of a box around its members at
// the lifeline positions xs.
func boxSpan(d *Diagram, b *Box, m metrics, xs []float64) (x0, x1 float64) {
	x0, x1 = math.Inf(1), math.Inf(-1)
	for _, p := range b.Members {
		x := xs[d.index[p.ID]]
		x0 = min(x0, x-p.Width/2-m.boxPad)
		x1 = max(x1, x+p.Width/2+m.boxPad)
	}
	return x0, x1
}

// boxGrow wraps a box's label to the box's width and returns how far the box
// must grow on each side to hold it: a word wider than the box stays whole.
func boxGrow(b *Box, m metrics) float64 {
	inner := b.X1 - b.X0 - 16*m.k
	b.Lines = wrap(b.Label, inner, m.face, m.fs)
	return max(0, widest(b.Lines, m.face, m.fs)-inner) / 2
}

// place returns lifeline x positions, left to right, honouring the header
// widths and every constraint (a minimum distance between two lifelines).
func place(d *Diagram, m metrics, cons []constraint) []float64 {
	ps := d.Participants
	xs := make([]float64, len(ps))
	byJ := map[int][]constraint{}
	for _, c := range cons {
		byJ[c.j] = append(byJ[c.j], c)
	}
	for j, p := range ps {
		if j == 0 {
			xs[0] = p.Width / 2
			if p.Box != nil {
				xs[0] += m.boxPad + p.Box.grow
			}
			continue
		}
		prev := ps[j-1]
		gap := prev.Width/2 + p.Width/2 + m.actorGap
		if prev.Box != p.Box {
			if prev.Box != nil {
				gap += m.boxPad + prev.Box.grow
			}
			if p.Box != nil {
				gap += m.boxPad + p.Box.grow
			}
		}
		x := xs[j-1] + gap
		for _, c := range byJ[j] {
			x = max(x, xs[c.i]+c.d)
		}
		xs[j] = x
	}
	return xs
}

// measure wraps every message and note label for the lifeline positions xs
// and returns the distances the labels need between lifelines.
func measure(d *Diagram, m metrics, xs []float64) []constraint {
	var cons []constraint
	for _, msg := range d.Messages {
		cons = append(cons, measureMessage(d, m, xs, msg)...)
	}
	for _, note := range d.Notes {
		cons = append(cons, measureNote(d, m, xs, note)...)
	}
	return append(cons, frameConstraints(d, m)...)
}

// measureMessage wraps a message's label for the room between its
// lifelines and returns the distance the label needs.
func measureMessage(d *Diagram, m metrics, xs []float64, msg *Message) []constraint {
	n := len(xs)
	i, j := d.index[msg.From], d.index[msg.To]
	if i == j {
		off := selfLabelOffset(m, msg)
		avail := 0.0
		if i+1 < n {
			avail = xs[i+1] - xs[i] - off - m.msgPad
		}
		msg.Lines = wrap(msg.Text, max(avail, m.wrapW), m.face, m.fs)
		if i+1 >= n {
			return nil
		}
		need := max(off+widest(msg.Lines, m.face, m.fs)+m.msgPad, m.loopW+m.barW+m.msgPad)
		return []constraint{{i, i + 1, need}}
	}
	numW := 0.0
	if msg.Num > 0 {
		numW = numRadius(m, msg.Num) + 4*m.k
	}
	lo, hi := min(i, j), max(i, j)
	avail := xs[hi] - xs[lo] - 2*m.msgPad - 2*numW - m.barW
	msg.Lines = wrap(msg.Text, max(avail, m.wrapW), m.face, m.fs)
	need := widest(msg.Lines, m.face, m.fs) + 2*m.msgPad + 2*numW + m.barW
	if c := d.participant(msg.Creates); c != nil {
		need += c.Width / 2
	}
	return []constraint{{lo, hi, need}}
}

// measureNote wraps a note for the room beside or over its participants
// and returns the distances it needs.
func measureNote(d *Diagram, m metrics, xs []float64, note *Note) []constraint {
	n := len(xs)
	i := d.index[note.Of[0]]
	j := d.index[note.Of[len(note.Of)-1]]
	pad := 2 * m.notePadX
	fit := func(maxW, minW float64) {
		note.Lines = wrap(note.Text, maxW, m.face, m.fs)
		note.W = max(widest(note.Lines, m.face, m.fs)+pad, minW)
	}
	var cons []constraint
	switch {
	case note.Pos == NoteRight:
		avail := 0.0
		if i+1 < n {
			avail = xs[i+1] - xs[i] - 2*m.noteMargin - m.barW
		}
		fit(max(avail, m.wrapW+pad)-pad, m.noteMinW)
		if i+1 < n {
			cons = append(cons, constraint{i, i + 1, note.W + 2*m.noteMargin + m.barW})
		}
	case note.Pos == NoteLeft:
		avail := 0.0
		if i > 0 {
			avail = xs[i] - xs[i-1] - 2*m.noteMargin - m.barW
		}
		fit(max(avail, m.wrapW+pad)-pad, m.noteMinW)
		if i > 0 {
			cons = append(cons, constraint{i - 1, i, note.W + 2*m.noteMargin + m.barW})
		}
	case i == j:
		fit(m.wrapW, m.noteMinW)
		if i > 0 {
			cons = append(cons, constraint{i - 1, i, note.W/2 + m.noteMargin})
		}
		if i+1 < n {
			cons = append(cons, constraint{i, i + 1, note.W/2 + m.noteMargin})
		}
	default:
		lo, hi := min(i, j), max(i, j)
		span := xs[hi] - xs[lo] + 2*overhang(m)
		fit(max(span, 1.5*m.wrapW+pad)-pad, span)
	}
	return cons
}

// frameLines wraps a frame's condition or a section's label. A word too long
// to wrap may widen the frame up to frameWordMax; past that it is cut.
func frameLines(label string, m metrics) []string {
	if label == "" {
		return nil
	}
	var out []string
	for _, l := range wrap("["+label+"]", m.wrapW*1.4, m.face, m.fs) {
		out = append(out, m.face.WrapWithin(l, m.fs, frameWordMax*m.k)...)
	}
	return out
}

// frameWordMax is the widest a frame's label line may be, at 14px.
const frameWordMax = 520.0

// frameSpan is an open frame and the lifelines it encloses so far; lo is
// -1 before it encloses any.
type frameSpan struct {
	f      *Frame
	lo, hi int
}

// frameSpans is the stack of open frames while frameConstraints walks the
// statements.
type frameSpans []frameSpan

// cover widens the innermost open frame to hold lifelines i..j.
func (st frameSpans) cover(i, j int) {
	if len(st) == 0 {
		return
	}
	top := &st[len(st)-1]
	if top.lo < 0 {
		top.lo, top.hi = i, j
		return
	}
	top.lo, top.hi = min(top.lo, i), max(top.hi, j)
}

// frameConstraints keeps every frame wide enough for its labels by moving
// lifelines apart: a frame around several lifelines spreads them, and one
// around a single lifeline pushes the next one clear of its right edge, so
// a frame never reaches over a lifeline it does not enclose.
func frameConstraints(d *Diagram, m metrics) []constraint {
	var stack frameSpans
	var cons []constraint
	for _, it := range d.items {
		switch it.kind {
		case itMessage:
			i, j := d.index[it.msg.From], d.index[it.msg.To]
			stack.cover(min(i, j), max(i, j))
		case itNote:
			i, j := d.index[it.note.Of[0]], d.index[it.note.Of[len(it.note.Of)-1]]
			stack.cover(min(i, j), max(i, j))
		case itFrameStart:
			if it.frame.Kind != kindRect {
				it.frame.Lines = frameLines(it.frame.Label, m)
			}
			stack = append(stack, frameSpan{f: it.frame, lo: -1, hi: -1})
		case itSection:
			it.section.Lines = frameLines(it.section.Label, m)
		case itFrameEnd:
			if len(stack) == 0 || stack[len(stack)-1].f != it.frame {
				continue
			}
			sp := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			cons = append(cons, closeFrame(&sp, len(d.Participants), m)...)
			stack.cover(sp.lo, sp.hi)
		case itActivate, itDeactivate, itDestroy:
		}
	}
	return cons
}

// closeFrame returns the distance a closed frame needs between the
// lifelines it encloses, or between its last one and the next. A frame
// that enclosed nothing spans every lifeline of n.
func closeFrame(sp *frameSpan, n int, m metrics) []constraint {
	if sp.lo < 0 {
		sp.lo, sp.hi = 0, n-1
	}
	w := frameMinWidth(sp.f, m) - 2*m.frameMargin
	if sp.lo < sp.hi {
		return []constraint{{sp.lo, sp.hi, w}}
	}
	if sp.hi+1 < n {
		return []constraint{{sp.hi, sp.hi + 1, w + m.frameMargin + m.barW + m.frameMargin}}
	}
	return nil
}

// overhang is how far a note over several participants reaches past the
// outer lifelines.
func overhang(m metrics) float64 { return 24 * m.k }

// selfLabelOffset is where a self-message's label starts, right of the
// lifeline, clear of the autonumber badge.
func selfLabelOffset(m metrics, msg *Message) float64 {
	off := m.barW + 6*m.k
	if msg.Num > 0 {
		off = max(off, numRadius(m, msg.Num)+6*m.k)
	}
	return off
}

// numRadius is the autonumber badge radius, wide enough for its digits.
func numRadius(m metrics, n int) float64 {
	w := m.face.Width(strconv.Itoa(n), m.fs*0.8)
	return max(m.numR, w/2+4*m.k)
}

// frameExt accumulates the horizontal extent of what a frame encloses.
type frameExt struct {
	lo, hi float64
	set    bool
}

func (e *frameExt) add(lo, hi float64) {
	if !e.set {
		e.lo, e.hi, e.set = lo, hi, true
		return
	}
	e.lo, e.hi = min(e.lo, lo), max(e.hi, hi)
}

// walker places the statements top to bottom, each below the last. cursor
// is the top of the free space; lastY is the y of the last line drawn, where
// an activate or deactivate statement takes effect.
type walker struct {
	lay           *Layout
	d             *Diagram
	m             metrics
	cursor, lastY float64
	stacks        map[string][]float64 // activation start ys, per participant
	frames        []*Frame             // open frames, innermost last
	exts          []frameExt           // what each open frame encloses
}

// vertical walks the statements top to bottom, placing each below the last.
func vertical(lay *Layout) {
	d, m := lay.Diagram, lay.m
	for _, p := range d.Participants {
		p.TopY = lay.HeadTop
		p.LifeStart = lay.headBottom(p)
		p.LifeEnd = -1
	}
	w := &walker{lay: lay, d: d, m: m, stacks: map[string][]float64{}}
	w.cursor = lay.HeadTop + lay.HeadH + 8*m.k
	w.lastY = w.cursor
	for _, it := range d.items {
		w.item(it)
	}
	w.finish()
}

// item places one statement.
func (w *walker) item(it item) {
	k := w.m.k
	switch it.kind {
	case itMessage:
		w.message(it.msg)
	case itNote:
		w.note(it.note)
	case itFrameStart:
		w.frameStart(it.frame)
	case itSection:
		s := it.section
		s.Y = w.cursor + 8*k
		s.Lines = frameLines(s.Label, w.m)
		w.cursor = s.Y + float64(len(s.Lines))*w.m.lineH + 4*k
	case itFrameEnd:
		w.frameEnd(it.frame)
	case itActivate:
		if p := w.d.participant(it.who); p != nil {
			w.push(p.ID, w.lastY)
		}
	case itDeactivate:
		w.pop(it.who, w.lastY)
	case itDestroy:
		if p := w.d.participant(it.who); p != nil {
			p.LifeEnd = w.cursor + 6*k
			w.cursor += 14 * k
		}
	}
}

// finish ends every lifeline and closes every activation still open, below
// the last statement.
func (w *walker) finish() {
	lay, d, k := w.lay, w.d, w.m.k
	end := w.cursor + 12*k
	for _, p := range d.Participants {
		if p.LifeEnd < 0 {
			p.LifeEnd = end
		}
	}
	for _, p := range d.Participants {
		for len(w.stacks[p.ID]) > 0 {
			w.pop(p.ID, end-6*k)
		}
	}
	lay.BottomY = end
	lay.Height = end + lay.HeadH
	if len(d.Boxes) > 0 {
		lay.Height += w.m.boxPad
	}
}

// addExt widens the innermost open frame to hold lo..hi.
func (w *walker) addExt(lo, hi float64) {
	if n := len(w.exts); n > 0 {
		w.exts[n-1].add(lo, hi)
	}
}

// edge is where a line meets participant p's lifeline or its top
// activation bar, on the side facing x.
func (w *walker) edge(p *Participant, x float64) float64 {
	depth := len(w.stacks[p.ID])
	if depth == 0 {
		return p.X
	}
	left := p.X - w.m.barW/2 + float64(depth-1)*w.m.barW/2
	if x < p.X {
		return left
	}
	return left + w.m.barW
}

func (w *walker) push(id string, y float64) {
	w.stacks[id] = append(w.stacks[id], y)
}

// pop closes id's top activation at y and records its bar.
func (w *walker) pop(id string, y float64) {
	st := w.stacks[id]
	if len(st) == 0 {
		return
	}
	y1 := st[len(st)-1]
	w.stacks[id] = st[:len(st)-1]
	w.d.Bars = append(w.d.Bars, &Bar{Participant: id, Depth: len(st) - 1, Y1: y1, Y2: max(y, y1+w.m.lineH)})
}

// message places a message, and the participant it creates.
func (w *walker) message(msg *Message) {
	lay, d, m, k := w.lay, w.d, w.m, w.m.k
	from, to := d.participant(msg.From), d.participant(msg.To)
	textH := float64(len(msg.Lines)) * m.lineH
	y := w.cursor + 10*k + textH + 6*k
	if msg.Num > 0 {
		y = max(y, w.cursor+10*k+numRadius(m, msg.Num))
	}
	created := d.participant(msg.Creates)
	if created != nil {
		y = max(y, w.cursor+lay.HeadH/2+6*k)
		created.TopY = y - lay.HeadH/2
		created.LifeStart = lay.headBottom(created)
	}
	msg.Y = y
	if from == to {
		w.selfMessage(msg, from)
		return
	}
	if msg.Activate {
		w.push(to.ID, y)
	}
	msg.X1 = w.edge(from, to.X)
	msg.X2 = w.edge(to, from.X)
	if created == to {
		msg.X2 = to.X - sign(to.X-from.X)*to.Width/2
	}
	if created == from {
		msg.X1 = from.X + sign(to.X-from.X)*from.Width/2
	}
	if msg.Deactivate {
		w.pop(from.ID, y)
	}
	for _, id := range msg.Destroys {
		d.participant(id).LifeEnd = y
	}
	lo, hi := min(from.X, to.X)-m.barW/2, max(from.X, to.X)+m.barW/2
	if msg.Num > 0 {
		r := numRadius(m, msg.Num)
		lo, hi = min(lo, msg.X1-r), max(hi, msg.X1+r)
	}
	w.addExt(lo, hi)
	w.lastY = y
	w.cursor = y + 10*k
	if created != nil {
		w.cursor = max(w.cursor, y+lay.HeadH/2+10*k)
	}
}

// selfMessage places a message from p to itself: a loop right of its
// lifeline.
func (w *walker) selfMessage(msg *Message, p *Participant) {
	m := w.m
	y := msg.Y
	msg.X1 = w.edge(p, p.X+1)
	if msg.Activate {
		w.push(p.ID, y)
	}
	msg.X2 = w.edge(p, p.X+1)
	bottom := y + m.loopH
	labelR := p.X + selfLabelOffset(m, msg) + widest(msg.Lines, m.face, m.fs)
	lo := p.X - m.barW/2
	if msg.Num > 0 {
		lo = min(lo, msg.X1-numRadius(m, msg.Num))
	}
	w.addExt(lo, max(msg.X1+m.loopW, labelR))
	if msg.Deactivate {
		w.pop(p.ID, bottom)
	}
	for _, id := range msg.Destroys {
		w.d.participant(id).LifeEnd = bottom
	}
	w.lastY = bottom
	w.cursor = bottom + 10*m.k
}

// note places a note beside or over its participants.
func (w *walker) note(n *Note) {
	m, k := w.m, w.m.k
	n.H = float64(len(n.Lines))*m.lineH + 2*m.notePadY
	if len(n.Lines) == 0 {
		n.H = m.lineH + 2*m.notePadY
	}
	n.Y = w.cursor + 10*k
	p := w.d.participant(n.Of[0])
	switch n.Pos {
	case NoteRight:
		n.X = w.edge(p, p.X+1) + m.noteMargin
	case NoteLeft:
		n.X = w.edge(p, p.X-1) - m.noteMargin - n.W
	case NoteOver:
		q := w.d.participant(n.Of[len(n.Of)-1])
		n.X = (p.X+q.X)/2 - n.W/2
	}
	w.addExt(n.X, n.X+n.W)
	w.cursor = n.Y + n.H
	w.lastY = w.cursor
}

// frameStart opens a frame: its top and its tab.
func (w *walker) frameStart(f *Frame) {
	k := w.m.k
	f.Depth = len(w.frames)
	w.frames = append(w.frames, f)
	w.exts = append(w.exts, frameExt{})
	if f.Kind == kindRect {
		f.Y0 = w.cursor + 6*k
		w.cursor = f.Y0 + 2*k
		return
	}
	f.Y0 = w.cursor + 10*k
	f.Lines = frameLines(f.Label, w.m)
	w.cursor = f.Y0 + max(w.m.tabH, float64(len(f.Lines))*w.m.lineH+8*k)
}

// frameEnd closes the innermost frame around what it encloses. An end that
// does not match the innermost frame is left alone.
func (w *walker) frameEnd(f *Frame) {
	m, k := w.m, w.m.k
	n := len(w.frames)
	if n == 0 || w.frames[n-1] != f {
		return
	}
	e := w.exts[n-1]
	w.frames, w.exts = w.frames[:n-1], w.exts[:n-1]
	if !e.set {
		e = allSpan(w.d)
	}
	margin, below := m.frameMargin, 10*k
	if f.Kind == kindRect {
		margin, below = 8*k, 6*k
	}
	f.X0, f.X1 = e.lo-margin, e.hi+margin
	if mw := frameMinWidth(f, m); f.X1-f.X0 < mw {
		f.X1 = f.X0 + mw
	}
	f.Y1 = w.cursor + below
	w.cursor = f.Y1
	w.addExt(f.X0, f.X1)
}

// actorInset is how far below the slot top an actor's figure starts in a
// top header: the figure and its name are centred in the header slot.
func (lay *Layout) actorInset(p *Participant) float64 {
	return (lay.HeadH - actorBlockH(p, lay.m)) / 2
}

func actorBlockH(p *Participant, m metrics) float64 {
	return m.figH + float64(len(p.Lines))*m.lineH + 2*m.k
}

// headBottom is where p's lifeline starts below its top header.
func (lay *Layout) headBottom(p *Participant) float64 {
	if p.Kind == KindActor {
		return p.TopY + lay.actorInset(p) + actorBlockH(p, lay.m)
	}
	return p.TopY + lay.HeadH
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// allSpan is the extent of an empty frame: every lifeline.
func allSpan(d *Diagram) frameExt {
	var e frameExt
	for _, p := range d.Participants {
		e.add(p.X, p.X)
	}
	return e
}

// tabWidth is the width of a frame's keyword tab.
func tabWidth(f *Frame, m metrics) float64 {
	return m.face.Width(f.Kind, m.fs) + 20*m.k
}

// frameMinWidth is the narrowest a frame may be and still hold its tab,
// condition and section labels.
func frameMinWidth(f *Frame, m metrics) float64 {
	if f.Kind == kindRect {
		return 0
	}
	textX := tabWidth(f, m) + 8*m.k
	w := textX + widest(f.Lines, m.face, m.fs) + 12*m.k
	for _, s := range f.Sections {
		w = max(w, textX+widest(s.Lines, m.face, m.fs)+12*m.k)
	}
	return w
}

// bounds sizes the canvas to everything drawn and shifts content that
// reaches left of x=0 back onto it.
func (lay *Layout) bounds() {
	d, m := lay.Diagram, lay.m
	var b svgutil.Bounds
	b.Add(0, 0)
	for _, p := range d.Participants {
		b.Add(p.X-p.Width/2, 0)
		b.Add(p.X+p.Width/2, 0)
	}
	for _, x := range d.Boxes {
		if len(x.Members) > 0 {
			b.Add(x.X0, 0)
			b.Add(x.X1, 0)
		}
	}
	for _, n := range d.Notes {
		b.Add(n.X, 0)
		b.Add(n.X+n.W, 0)
	}
	for _, f := range d.Frames {
		if f.X1 > f.X0 {
			b.Add(f.X0, 0)
			b.Add(f.X1, 0)
		}
	}
	for _, msg := range d.Messages {
		w := widest(msg.Lines, m.face, m.fs)
		if msg.From == msg.To {
			p := d.participant(msg.From)
			b.Add(msg.X1+m.loopW+2*m.k, 0)
			b.Add(p.X+selfLabelOffset(m, msg)+w, 0)
			continue
		}
		mid := (msg.X1 + msg.X2) / 2
		b.Add(mid-w/2, 0)
		b.Add(mid+w/2, 0)
		if msg.Num > 0 {
			r := numRadius(m, msg.Num)
			b.Add(msg.X1-r, 0)
			b.Add(msg.X1+r, 0)
		}
	}
	lay.OffsetX, _ = b.Offset()
	lay.Width, _ = b.Size()
}
