// Package er parses and renders Mermaid entity-relationship diagrams
// (erDiagram) to SVG, reusing the shared layered layout engine. Entities
// are tables of their attributes (type, name, keys, comment); relationships
// carry crow's-foot cardinality glyphs at each end and a label.
package er

import (
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/cssval"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Attribute is one row of an entity: "type name PK, FK "comment"".
type Attribute struct {
	Type, Name string
	Keys       []string
	Comment    string
}

// Entity is a table-like box with attribute rows.
type Entity struct {
	Name       string
	Alias      string // display name from NAME[Alias], or empty
	Attributes []Attribute
	Classes    []string
}

// Label is the name drawn in the entity's header.
func (e *Entity) Label() string {
	if e.Alias != "" {
		return e.Alias
	}
	return e.Name
}

// Card is a crow's-foot cardinality kind.
type Card int

const (
	// CardOne is exactly one (||).
	CardOne Card = iota
	// CardZeroOne is zero or one (|o / o|).
	CardZeroOne
	// CardOneMany is one or more (}| / |{).
	CardOneMany
	// CardZeroMany is zero or more (}o / o{).
	CardZeroMany
)

// Relationship connects two entities with cardinality at each end.
type Relationship struct {
	From      string
	To        string
	Label     string
	LeftKind  Card // crow's-foot kind at the From end
	RightKind Card // ... at the To end
	Dashed    bool // non-identifying relationship
}

// Style is a validated look from a style or classDef line; an empty field
// means "not set".
type Style = cssval.Style

// Diagram is a parsed ER diagram.
type Diagram struct {
	Entities      []*Entity
	Relationships []*Relationship
	ClassDefs     map[string]Style
	Direction     string
}

func (d *Diagram) entity(name string) *Entity {
	for _, e := range d.Entities {
		if e.Name == name {
			return e
		}
	}
	return nil
}

func (d *Diagram) ensureEntity(name string) *Entity {
	if e := d.entity(name); e != nil {
		return e
	}
	e := &Entity{Name: name}
	d.Entities = append(d.Entities, e)
	return e
}

const maxEntities = 5000

// parser holds the state of one Parse: the diagram so far, the source
// lines, and the class lines, which apply once every entity is known.
type parser struct {
	d          *Diagram
	lines      []string
	classLines [][2]string
}

// Parse builds a Diagram from ER diagram source.
func Parse(src string) (*Diagram, error) {
	p := &parser{d: &Diagram{ClassDefs: map[string]Style{}}, lines: strings.Split(src, "\n")}
	start, err := p.header()
	if err != nil {
		return nil, err
	}
	for i := start; i < len(p.lines); i++ {
		line := strings.TrimSpace(syntax.StripComment(p.lines[i]))
		if line == "" {
			continue
		}
		if len(p.d.Entities) > maxEntities {
			return nil, syntax.Errorf(i+1, 1, "too many entities")
		}
		if p.directive(line) {
			continue
		}
		i, err = p.statement(line, i)
		if err != nil {
			return nil, err
		}
	}
	p.applyClasses()
	return p.d, nil
}

// header finds the erDiagram header and returns the index of the line after
// it.
func (p *parser) header() (int, error) {
	for i, raw := range p.lines {
		line := strings.TrimSpace(syntax.StripComment(raw))
		if line == "" {
			continue
		}
		if syntax.FirstWord(line) != "erDiagram" {
			return 0, syntax.Errorf(i+1, 1, "expected 'erDiagram' header")
		}
		return i + 1, nil
	}
	return 0, syntax.Errorf(1, 1, "expected 'erDiagram' header")
}

// directive handles a direction, classDef, class or style line, and
// reports whether line was one.
func (p *parser) directive(line string) bool {
	kw := syntax.FirstWord(line)
	rest := strings.TrimSpace(line[len(kw):])
	switch kw {
	case "direction":
		p.d.Direction = strings.ToUpper(rest)
	case "classDef":
		name := syntax.FirstWord(rest)
		st := cssval.Parse(strings.TrimSpace(rest[len(name):]))
		for n := range strings.SplitSeq(name, ",") {
			if n = strings.TrimSpace(n); n != "" {
				p.d.ClassDefs[n] = st
			}
		}
	case "class":
		ids := syntax.FirstWord(rest)
		p.classLines = append(p.classLines, [2]string{ids, strings.TrimSpace(rest[len(ids):])})
	case "style":
		id := syntax.FirstWord(rest)
		name := "\x00style:" + id
		p.d.ClassDefs[name] = cssval.Parse(strings.TrimSpace(rest[len(id):]))
		p.classLines = append(p.classLines, [2]string{id, name})
	default:
		return false
	}
	return true
}

// statement reads an entity declaration, an attribute block or a
// relationship that starts on line i, and returns the index of its last
// line.
func (p *parser) statement(line string, i int) (int, error) {
	e, n, err := p.d.entityToken(line, i+1)
	if err != nil {
		return i, err
	}
	switch after := strings.TrimSpace(line[n:]); after {
	case "{":
		return p.d.consumeBlock(e, p.lines, i+1), nil
	case "":
		// A bare entity declaration.
		return i, nil
	default:
		return i, p.d.parseRelation(e, after, i+1)
	}
}

// applyClasses gives each entity named on a class or style line its class.
func (p *parser) applyClasses() {
	for _, cl := range p.classLines {
		for id := range strings.SplitSeq(cl[0], ",") {
			if e := p.d.entity(strings.TrimSpace(id)); e != nil && cl[1] != "" {
				e.Classes = append(e.Classes, cl[1])
			}
		}
	}
}

// entityToken reads an entity reference at the start of s: NAME, "Quoted
// name", NAME[Alias] or NAME["Alias"], with an optional :::class. It
// returns the entity and the bytes used.
func (d *Diagram) entityToken(s string, lineNo int) (*Entity, int, error) {
	var name string
	n := 0
	if strings.HasPrefix(s, `"`) {
		end := strings.IndexByte(s[1:], '"')
		if end < 0 {
			return nil, 0, syntax.Errorf(lineNo, 1, "unterminated name")
		}
		name, n = s[1:end+1], end+2
	} else {
		for n < len(s) && isNameByte(s[n]) {
			n++
		}
		name = s[:n]
	}
	if name == "" {
		return nil, 0, syntax.Errorf(lineNo, 1, "expected an entity name at %q", clip(s))
	}
	e := d.ensureEntity(name)
	if strings.HasPrefix(s[n:], "[") {
		end := strings.IndexByte(s[n:], ']')
		if end < 0 {
			return nil, 0, syntax.Errorf(lineNo, 1, "unterminated alias")
		}
		e.Alias = strings.Trim(strings.TrimSpace(s[n+1:n+end]), `"`)
		n += end + 1
	}
	if strings.HasPrefix(s[n:], ":::") {
		m := n + 3
		for m < len(s) && isNameByte(s[m]) {
			m++
		}
		if cls := s[n+3 : m]; cls != "" {
			e.Classes = append(e.Classes, cls)
		}
		n = m
	}
	return e, n, nil
}

func isNameByte(c byte) bool {
	return c == '_' || c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func (d *Diagram) consumeBlock(e *Entity, lines []string, start int) int {
	for j := start; j < len(lines); j++ {
		line := strings.TrimSpace(syntax.StripComment(lines[j]))
		if line == "" {
			continue
		}
		if line == "}" {
			return j
		}
		e.Attributes = append(e.Attributes, parseAttribute(line))
	}
	return len(lines) - 1
}

// parseAttribute reads `type name PK, FK "comment"`.
func parseAttribute(line string) Attribute {
	var a Attribute
	if q := strings.IndexByte(line, '"'); q >= 0 {
		a.Comment = strings.TrimSuffix(line[q+1:], `"`)
		line = strings.TrimSpace(line[:q])
	}
	f := strings.Fields(strings.ReplaceAll(line, ",", " , "))
	if len(f) > 0 {
		a.Type = generics(f[0])
	}
	if len(f) > 1 {
		a.Name = f[1]
	}
	for _, k := range f[min(2, len(f)):] {
		switch u := strings.ToUpper(k); u {
		case "PK", "FK", "UK":
			a.Keys = append(a.Keys, u)
		}
	}
	return a
}

// generics writes ~T~ type parameters in angle brackets.
func generics(s string) string {
	if strings.Count(s, "~") < 2 {
		return s
	}
	var b strings.Builder
	open := true
	for _, r := range s {
		if r != '~' {
			b.WriteRune(r)
			continue
		}
		if open {
			b.WriteByte('<')
		} else {
			b.WriteByte('>')
		}
		open = !open
	}
	return b.String()
}

// leftCard returns the cardinality that sym, the left half of a symbol
// relationship such as ||--o{, names.
func leftCard(sym string) (Card, bool) {
	switch sym {
	case "||":
		return CardOne, true
	case "|o":
		return CardZeroOne, true
	case "}|":
		return CardOneMany, true
	case "}o":
		return CardZeroMany, true
	default:
		return 0, false
	}
}

// rightCard returns the cardinality that sym, the right half of a symbol
// relationship such as ||--o{, names.
func rightCard(sym string) (Card, bool) {
	switch sym {
	case "||":
		return CardOne, true
	case "o|":
		return CardZeroOne, true
	case "|{":
		return CardOneMany, true
	case "o{":
		return CardZeroMany, true
	default:
		return 0, false
	}
}

// cardWords returns each word form of a cardinality, with the cardinality
// it names.
func cardWords() []struct {
	phrase string
	card   Card
} {
	return []struct {
		phrase string
		card   Card
	}{
		{"only one", CardOne},
		{"1", CardOne},
		{"exactly one", CardOne},
		{"zero or one", CardZeroOne},
		{"one or zero", CardZeroOne},
		{"one or more", CardOneMany},
		{"one or many", CardOneMany},
		{"many(1)", CardOneMany},
		{"1+", CardOneMany},
		{"zero or more", CardZeroMany},
		{"zero or many", CardZeroMany},
		{"many(0)", CardZeroMany},
		{"0+", CardZeroMany},
	}
}

// wordCard returns the cardinality that phrase names.
func wordCard(phrase string) (Card, bool) {
	for _, w := range cardWords() {
		if w.phrase == phrase {
			return w.card, true
		}
	}
	return 0, false
}

// parseRelation reads `||--o{ OTHER : label` (or the word form
// `only one to zero or more OTHER : label`) after the first entity.
func (d *Diagram) parseRelation(from *Entity, s string, lineNo int) error {
	r := &Relationship{From: from.Name}
	s, r.Label = splitLabel(s)
	var rest string
	var err error
	if op := syntax.FirstWord(s); len(op) == 6 && (op[2:4] == "--" || op[2:4] == "..") {
		rest, err = r.symbols(op, s, lineNo)
	} else {
		rest, err = r.words(s, lineNo)
	}
	if err != nil {
		return err
	}
	to, n, err := d.entityToken(rest, lineNo)
	if err != nil {
		return err
	}
	if strings.TrimSpace(rest[n:]) != "" {
		return syntax.Errorf(lineNo, 1, "unexpected %q", clip(rest[n:]))
	}
	r.To = to.Name
	d.Relationships = append(d.Relationships, r)
	return nil
}

// splitLabel splits a relationship into the part before its label colon
// and the label, without the quotes around it.
func splitLabel(s string) (rel, label string) {
	c := labelColon(s)
	if c < 0 {
		return s, ""
	}
	label = strings.TrimSpace(s[c+1:])
	if len(label) >= 2 && label[0] == '"' && label[len(label)-1] == '"' {
		label = label[1 : len(label)-1]
	}
	return strings.TrimSpace(s[:c]), label
}

// symbols reads the cardinalities of a symbol relationship op, such as
// ||--o{, and returns the text after op.
func (r *Relationship) symbols(op, s string, lineNo int) (string, error) {
	l, okL := leftCard(op[:2])
	rc, okR := rightCard(op[4:])
	if !okL || !okR {
		return "", syntax.Errorf(lineNo, 1, "unknown cardinality %q", op)
	}
	r.LeftKind, r.RightKind, r.Dashed = l, rc, op[2:4] == ".."
	return strings.TrimSpace(s[len(op):]), nil
}

// words reads the cardinalities of a word relationship, such as
// `only one to zero or more`, and returns the text after them.
func (r *Relationship) words(s string, lineNo int) (string, error) {
	lower := lowerASCII(s)
	sep, dashed := " optionally to ", true
	at := strings.Index(lower, sep)
	if at < 0 {
		sep, dashed = " to ", false
		at = strings.Index(lower, sep)
	}
	if at < 0 {
		return "", syntax.Errorf(lineNo, 1, "invalid relationship %q", clip(s))
	}
	l, ok := wordCard(strings.Join(strings.Fields(lower[:at]), " "))
	if !ok {
		return "", syntax.Errorf(lineNo, 1, "unknown cardinality %q", clip(s[:at]))
	}
	tail := strings.TrimSpace(s[at+len(sep):])
	var rc Card
	best, lt := "", lowerASCII(tail)
	for _, w := range cardWords() {
		if strings.HasPrefix(lt, w.phrase+" ") && len(w.phrase) > len(best) {
			best, rc = w.phrase, w.card
		}
	}
	if best == "" {
		return "", syntax.Errorf(lineNo, 1, "unknown cardinality in %q", clip(tail))
	}
	r.LeftKind, r.RightKind, r.Dashed = l, rc, dashed
	return strings.TrimSpace(tail[len(best):]), nil
}

// lowerASCII lowers ASCII letters only, so indexes into the result are
// indexes into s even when s is not valid UTF-8.
func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// labelColon is the index of the colon that starts a relationship label,
// skipping colons inside quotes, brackets and :::class; -1 if none.
func labelColon(s string) int {
	quoted, depth := false, 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '[':
			depth++
		case c == ']':
			depth--
		case c == ':' && depth <= 0:
			if strings.HasPrefix(s[i:], ":::") {
				i += 2
				continue
			}
			return i
		}
	}
	return -1
}

func clip(s string) string {
	r := []rune(s)
	if len(r) > 30 {
		return string(r[:30]) + "…"
	}
	return s
}
