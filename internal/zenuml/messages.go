package zenuml

import (
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/sequence"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// reply is the arrow of a return: dashed, with a filled head.
func replyArrow() sequence.Arrow { return sequence.Arrow{Dashed: true, Head: sequence.HeadArrow} }

// sender is who sends a message written without a sender in the body of
// callee: callee, or at the top level the starter.
func sender(callee string) string {
	if callee == "" {
		return starterID
	}
	return callee
}

// ensure declares id when it is not declared yet.
func (p *parser) ensure(id string) {
	if id == starterID {
		p.b.Participant(starterID, "", sequence.KindActor)
		return
	}
	p.b.Participant(id, id, sequence.KindParticipant)
}

// emit adds m, under a note that holds the comment lines above it.
func (p *parser) emit(m *sequence.Message) {
	p.ensure(m.From)
	p.ensure(m.To)
	if len(p.comment) > 0 {
		of := []string{m.From}
		if m.To != m.From {
			of = append(of, m.To)
		}
		p.b.Note(&sequence.Note{Pos: sequence.NoteOver, Of: of, Text: plain(strings.Join(p.comment, "<br>"))})
	}
	p.comment, p.reply = nil, false
	p.b.Message(m)
}

// plain drops the Markdown emphasis and code marks that ZenUML allows in a
// comment.
func plain(s string) string {
	return strings.NewReplacer("**", "", "__", "", "`", "").Replace(s)
}

// async reads "From->To: text". With no From, the sender is callee.
func (p *parser) async(fromText, rest, callee string) {
	to, text, _ := strings.Cut(rest, ":")
	from := unquote(fromText)
	if from == "" {
		from = sender(callee)
	}
	m := &sequence.Message{From: from, To: unquote(to), Text: strings.TrimSpace(text), Arrow: sequence.Arrow{Head: sequence.HeadOpen}}
	if p.reply {
		m.Arrow, m.Deactivate = replyArrow(), true
	}
	if m.To == "" {
		m.To = from
	}
	p.emit(m)
}

// ret reads "return value" in the body of callee: a reply to caller.
func (p *parser) ret(value, callee, caller string) {
	if callee == "" {
		p.comment = nil
		return
	}
	p.emit(&sequence.Message{From: callee, To: caller, Text: value, Arrow: replyArrow(), Deactivate: true})
}

// call reads a sync call, "[Type] [var =] [From->]Target.method(args)",
// or a creation, "[var =] new Target(args)", with the block after it.
func (p *parser) call(text, callee string, line int) error {
	variable, rhs := "", text
	if eq := index(text, "="); eq >= 0 && !strings.ContainsAny(text[:eq], "(.") {
		lhs := strings.Fields(text[:eq])
		if len(lhs) > 0 {
			variable = lhs[len(lhs)-1]
		}
		rhs = strings.TrimSpace(text[eq+1:])
	}
	from := sender(callee)
	if arrow := index(rhs, "->"); arrow >= 0 {
		from = unquote(rhs[:arrow])
		rhs = strings.TrimSpace(rhs[arrow+2:])
	}
	t, err := p.callee(rhs, line)
	if err != nil {
		return err
	}
	block := p.opensBlock()
	activate := block || variable != ""
	m := &sequence.Message{From: from, To: t.id, Text: t.label, Arrow: sequence.Arrow{Head: sequence.HeadArrow}, Activate: activate}
	if t.creates {
		m.Creates = t.id
	}
	p.emit(m)
	returned := false
	if block {
		if returned, err = p.block(t.id, from); err != nil {
			return err
		}
		p.skipClose()
	}
	switch {
	case returned || !activate:
	case variable != "":
		p.emit(&sequence.Message{From: t.id, To: from, Text: variable, Arrow: replyArrow(), Deactivate: true})
	default:
		p.b.Deactivate(t.id)
	}
	return nil
}

// target is the receiver of a call, its message text, and whether the
// call creates it.
type target struct {
	id, label string
	creates   bool
}

// callee reads "Target.method(args)" or "new Target(args)".
func (p *parser) callee(rhs string, line int) (target, error) {
	if rest, ok := strings.CutPrefix(rhs, "new "); ok {
		return p.creation(strings.TrimSpace(rest), line)
	}
	dot := index(rhs, ".")
	if dot <= 0 {
		return target{}, syntax.Errorf(line, 1, "expected Participant.method in %q", clip(rhs))
	}
	return target{id: unquote(rhs[:dot]), label: strings.TrimSpace(rhs[dot+1:])}, nil
}

// creation reads "Target(args)" after "new". It creates Target unless
// Target is already in the diagram.
func (p *parser) creation(rest string, line int) (target, error) {
	name, _, _ := strings.Cut(rest, "(")
	t := target{id: unquote(name), label: "«create»"}
	if t.id == "" {
		return target{}, syntax.Errorf(line, 1, "new needs a participant")
	}
	if args := condition(rest); args != "" {
		t.label += "(" + args + ")"
	}
	t.creates = !p.b.Has(t.id)
	return t, nil
}

// declare reads a participant: "[@Annotator] [<<stereotype>>] Name [as
// Label] [#color]". @Actor draws a stick figure; any other annotator and a
// stereotype show above the name.
func (p *parser) declare(text string, line int) error {
	p.comment = nil
	kind := sequence.KindParticipant
	var tags []string
	fields := splitFields(text)
	for len(fields) > 0 {
		f := fields[0]
		switch {
		case strings.EqualFold(f, "@Actor"):
			kind = sequence.KindActor
		case strings.HasPrefix(f, "@") && len(f) > 1:
			tags = append(tags, f[1:])
		case strings.HasPrefix(f, "<<") && strings.HasSuffix(f, ">>") && len(f) > 4:
			tags = append(tags, f[2:len(f)-2])
		default:
			return p.name(fields, kind, tags, line)
		}
		fields = fields[1:]
	}
	return syntax.Errorf(line, 1, "a participant needs a name")
}

// name reads "Name [as Label] [#color]" after the annotators.
func (p *parser) name(fields []string, kind sequence.Kind, tags []string, line int) error {
	id := unquote(fields[0])
	if !isName(id) {
		return syntax.Errorf(line, 1, "unknown statement %q", clip(strings.Join(fields, " ")))
	}
	label := id
	rest := fields[1:]
	if len(rest) >= 2 && rest[0] == "as" {
		label = unquote(rest[1])
		rest = rest[2:]
	}
	for _, f := range rest {
		if !strings.HasPrefix(f, "#") && !isNumber(f) {
			return syntax.Errorf(line, 1, "unexpected %q after participant %q", clip(f), clip(id))
		}
	}
	for _, t := range tags {
		label = "«" + t + "»<br>" + label
	}
	p.b.Participant(id, label, kind)
	return nil
}

// isName reports whether s can name a participant: not empty, and free of
// the characters that mark other statements.
func isName(s string) bool {
	return s != "" && !strings.ContainsAny(s, "(){}=:;<>")
}

// isNumber reports whether s is all digits (a participant width).
func isNumber(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// splitFields splits text at blanks outside double quotes.
func splitFields(text string) []string {
	var out []string
	var cur strings.Builder
	quoted := false
	for _, r := range text {
		switch {
		case r == '"':
			quoted = !quoted
			cur.WriteRune(r)
		case !quoted && (r == ' ' || r == '\t'):
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// unquote trims s and strips one pair of double quotes.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func clip(s string) string {
	r := []rune(s)
	if len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return s
}
