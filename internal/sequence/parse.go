package sequence

import (
	"slices"
	"strconv"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// arrowToken is a message operator and the arrow it draws.
type arrowToken struct {
	tok   string
	arrow Arrow
}

// arrowTokens returns the message operators, longest first so the longest
// match at a position wins (e.g. "-->>" before "->>").
func arrowTokens() [8]arrowToken {
	return [...]arrowToken{
		{"-->>", Arrow{Dashed: true, Head: HeadArrow}},
		{"-->", Arrow{Dashed: true, Head: HeadNone}},
		{"--x", Arrow{Dashed: true, Head: HeadCross}},
		{"--)", Arrow{Dashed: true, Head: HeadArrow}},
		{"->>", Arrow{Dashed: false, Head: HeadArrow}},
		{"->", Arrow{Dashed: false, Head: HeadNone}},
		{"-x", Arrow{Dashed: false, Head: HeadCross}},
		{"-)", Arrow{Dashed: false, Head: HeadArrow}},
	}
}

// isFrameKeyword reports whether kw opens a grouping frame.
func isFrameKeyword(kw string) bool {
	switch kw {
	case "loop", "alt", "opt", "par", "rect", "critical", "break":
		return true
	default:
		return false
	}
}

// isBlockKeyword reports whether kw opens a block that is not drawn but is
// still closed by `end`.
func isBlockKeyword(kw string) bool {
	return kw == "box"
}

// openBlock is an entry on the block stack. A frame is drawn; a box is not,
// but both are closed by `end`, so both must be tracked or the `end` that
// closes a box would close an enclosing frame instead.
type openBlock struct {
	frame *Frame // nil for a box
}

type parser struct {
	d       *Diagram
	act     map[string][]int // activation start-row stack per participant
	open    []openBlock      // stack of open frames and boxes
	autonum bool             // autonumber active
	msgNum  int              // next autonumber value
	numStep int              // autonumber increment
}

// Parse builds a Diagram from sequence diagram source.
func Parse(src string) (*Diagram, error) {
	p := &parser{d: &Diagram{}, act: map[string][]int{}}
	lines := strings.Split(src, "\n")

	headerSeen := false
	for i, raw := range lines {
		lineNo := i + 1
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		if !headerSeen {
			if firstWord(line) != "sequenceDiagram" {
				return nil, syntax.Errorf(lineNo, 1, "expected 'sequenceDiagram' header")
			}
			headerSeen = true
			continue
		}

		if err := p.statement(line, lineNo); err != nil {
			return nil, err
		}
	}

	if !headerSeen {
		return nil, syntax.Errorf(1, 1, "expected 'sequenceDiagram' header")
	}
	p.closeOpenBars()
	return p.d, nil
}

// statement applies one line after the header.
func (p *parser) statement(line string, lineNo int) error {
	kw := strings.ToLower(firstWord(line))
	switch {
	case kw == "participant" || kw == "actor":
		return p.parseParticipant(line, lineNo)
	case kw == "note":
		return p.parseNote(line, lineNo)
	case kw == "autonumber":
		p.parseAutonumber(strings.TrimSpace(line[len("autonumber"):]))
	case kw == "activate":
		p.activate(strings.TrimSpace(line[len("activate"):]), p.d.rows)
	case kw == "deactivate":
		p.deactivate(strings.TrimSpace(line[len("deactivate"):]), p.d.rows)
	case isFrameKeyword(kw):
		p.openFrame(kw, strings.TrimSpace(line[len(kw):]))
	case kw == "else" || kw == "and":
		if top := p.topFrame(); top != nil {
			// Like the frame's tab, the divider and its label get a row
			// of their own.
			top.Sections = append(top.Sections, &Section{Row: p.nextRow(), Label: strings.TrimSpace(line[len(kw):])})
		}
	case kw == "end":
		p.closeBlock()
	case isBlockKeyword(kw):
		p.open = append(p.open, openBlock{})
	default:
		return p.parseMessage(line, lineNo)
	}
	return nil
}

// openFrame starts a grouping frame such as loop or alt.
func (p *parser) openFrame(kw, operand string) {
	// The frame's label tab gets a row of its own, so it does not
	// overlap the first message inside the frame.
	f := &Frame{Type: kw, StartRow: p.nextRow()}
	// `rect rgb(0,0,255)` gives a background colour, not a label.
	// Without this the colour was drawn as the frame's text.
	if kw == "rect" && isColor(operand) {
		f.Color = operand
	} else {
		f.Label = operand
	}
	p.d.Frames = append(p.d.Frames, f)
	p.open = append(p.open, openBlock{frame: f})
}

// closeBlock ends the innermost open frame or box. A stray `end` does
// nothing.
func (p *parser) closeBlock() {
	n := len(p.open)
	if n == 0 {
		return
	}
	top := p.open[n-1]
	p.open = p.open[:n-1]
	if top.frame != nil {
		top.frame.EndRow = p.d.rows - 1
	}
}

func (p *parser) nextRow() int {
	r := p.d.rows
	p.d.rows++
	return r
}

func (p *parser) parseParticipant(line string, lineNo int) error {
	rest := strings.TrimSpace(line[len(firstWord(line)):])
	if rest == "" {
		return syntax.Errorf(lineNo, 1, "participant requires a name")
	}
	id, label := rest, rest
	if before, after, ok := strings.Cut(rest, " as "); ok {
		id = strings.TrimSpace(before)
		label = strings.TrimSpace(after)
	}
	p.ensureParticipant(id, label)
	return nil
}

func (p *parser) parseMessage(line string, lineNo int) error {
	idx, tok, arrow := findArrow(line)
	if idx < 0 {
		return syntax.Errorf(lineNo, 1, "unrecognized statement %q", line)
	}
	from := strings.TrimSpace(line[:idx])
	rest := line[idx+len(tok):]

	toRaw, text := rest, ""
	if before, after, ok := strings.Cut(rest, ":"); ok {
		toRaw = before
		text = strings.TrimSpace(after)
	}
	toRaw = strings.TrimSpace(toRaw)

	activateTarget, deactivateSender := false, false
	switch {
	case strings.HasPrefix(toRaw, "+"):
		activateTarget, toRaw = true, strings.TrimSpace(toRaw[1:])
	case strings.HasPrefix(toRaw, "-"):
		deactivateSender, toRaw = true, strings.TrimSpace(toRaw[1:])
	}
	to := toRaw

	if from == "" || to == "" {
		return syntax.Errorf(lineNo, 1, "message needs a sender and receiver")
	}
	p.ensureParticipant(from, from)
	p.ensureParticipant(to, to)

	row := p.nextRow()
	num := 0
	if p.autonum {
		num = p.msgNum
		p.msgNum += p.numStep
	}
	p.d.Messages = append(p.d.Messages, &Message{From: from, To: to, Text: text, Arrow: arrow, Row: row, Num: num})
	if activateTarget {
		p.activate(to, row)
	}
	if deactivateSender {
		p.deactivate(from, row)
	}
	return nil
}

func (p *parser) parseNote(line string, lineNo int) error {
	rest := strings.TrimSpace(line[len("note"):])
	var pos NotePos
	switch {
	case strings.HasPrefix(rest, "right of "):
		pos, rest = NoteRight, rest[len("right of "):]
	case strings.HasPrefix(rest, "left of "):
		pos, rest = NoteLeft, rest[len("left of "):]
	case strings.HasPrefix(rest, "over "):
		pos, rest = NoteOver, rest[len("over "):]
	default:
		return syntax.Errorf(lineNo, 1, "note needs 'right of', 'left of', or 'over'")
	}
	who, text := rest, ""
	if before, after, ok := strings.Cut(rest, ":"); ok {
		who = before
		text = strings.TrimSpace(after)
	}
	var of []string
	for w := range strings.SplitSeq(who, ",") {
		if w = strings.TrimSpace(w); w != "" {
			of = append(of, w)
			p.ensureParticipant(w, w)
		}
	}
	if len(of) == 0 {
		return syntax.Errorf(lineNo, 1, "note needs a participant")
	}
	p.d.Notes = append(p.d.Notes, &Note{Pos: pos, Of: of, Text: text, Row: p.nextRow()})
	return nil
}

func (p *parser) activate(name string, row int) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	p.act[name] = append(p.act[name], row)
}

func (p *parser) deactivate(name string, row int) {
	name = strings.TrimSpace(name)
	st := p.act[name]
	if len(st) == 0 {
		return
	}
	start := st[len(st)-1]
	p.act[name] = st[:len(st)-1]
	p.d.Bars = append(p.d.Bars, &Bar{Participant: name, StartRow: start, EndRow: row})
}

// closeOpenBars ends any activations left open at the last row.
func (p *parser) closeOpenBars() {
	end := max(p.d.rows-1, 0)
	for name, st := range p.act {
		for _, start := range st {
			p.d.Bars = append(p.d.Bars, &Bar{Participant: name, StartRow: start, EndRow: end})
		}
	}
}

func (p *parser) ensureParticipant(id, label string) {
	if p.d.participant(id) != nil {
		return
	}
	p.d.Participants = append(p.d.Participants, &Participant{ID: id, Label: label})
}

// findArrow returns the earliest arrow operator in s (longest match wins).
func findArrow(s string) (idx int, tok string, arrow Arrow) {
	for i := 0; i < len(s); i++ {
		for _, at := range arrowTokens() {
			if strings.HasPrefix(s[i:], at.tok) {
				return i, at.tok, at.arrow
			}
		}
	}
	return -1, "", Arrow{}
}

func firstWord(s string) string {
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}

func stripComment(s string) string {
	if before, _, ok := strings.Cut(s, "%%"); ok {
		return before
	}
	return s
}

// topFrame returns the innermost open frame, skipping boxes, or nil.
func (p *parser) topFrame() *Frame {
	for _, ob := range slices.Backward(p.open) {
		if ob.frame != nil {
			return ob.frame
		}
	}
	return nil
}

// parseAutonumber reads the optional start and step operands. `autonumber`
// alone numbers from 1 in steps of 1; `autonumber 10 10` starts at 10 and
// steps by 10. Both operands were previously discarded.
func (p *parser) parseAutonumber(operand string) {
	p.autonum = true
	p.msgNum = 1
	p.numStep = 1
	fields := strings.Fields(operand)
	if len(fields) > 0 && strings.EqualFold(fields[0], "off") {
		p.autonum = false
		return
	}
	if len(fields) > 0 {
		if n, err := strconv.Atoi(fields[0]); err == nil {
			p.msgNum = n
		}
	}
	if len(fields) > 1 {
		if n, err := strconv.Atoi(fields[1]); err == nil && n != 0 {
			p.numStep = n
		}
	}
}

// isColor reports whether an operand is a CSS colour rather than a label.
func isColor(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "rgb(") || strings.HasPrefix(l, "rgba(") || strings.HasPrefix(l, "#")
}
