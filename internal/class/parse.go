package class

import (
	"regexp"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/cssval"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

const maxClasses = 5000

// namePat matches a class name: a backquoted name, or letters, digits and
// the punctuation Mermaid allows, with ~T~ generics.
const namePat = "(`[^`]+`|[\\p{L}\\p{N}_~.,\\-]+?)"

var (
	relRe     = regexp.MustCompile(`^` + namePat + `\s*(?:"([^"]*)")?\s*(<\||\*|o|<|\(\))?(--|\.\.)(\|>|\*|o|>|\(\))?\s*(?:"([^"]*)")?\s*` + namePat + `\s*$`)
	classRe   = regexp.MustCompile(`^class\s+` + namePat + `\s*(?:\["([^"]*)"\])?\s*(?::::([\w-]+))?\s*(\{)?\s*(\})?$`)
	annotRe   = regexp.MustCompile(`^<<\s*([^<>]+?)\s*>>\s*` + namePat + `$`)
	noteForRe = regexp.MustCompile(`^note\s+for\s+` + namePat + `\s+"(.*)"$`)
	noteRe    = regexp.MustCompile(`^note\s+"(.*)"$`)
	nsRe      = regexp.MustCompile(`^namespace\s+([\p{L}\p{N}_.\-]+)\s*\{$`)
)

// parser holds the state of one Parse: the diagram so far, the line it is
// on, and the style and cssClass lines, which apply once every class is
// known.
type parser struct {
	d          *Diagram
	lines      []string
	i          int
	ns         string // the enclosing namespace block, empty at the top level
	styleLines [][2]string
	classLines [][2]string
}

// Parse builds a Diagram from class diagram source.
func Parse(src string) (*Diagram, error) {
	p := &parser{d: &Diagram{ClassDefs: map[string]Style{}}, lines: strings.Split(src, "\n")}
	if err := p.header(); err != nil {
		return nil, err
	}
	for p.i++; p.i < len(p.lines); p.i++ {
		line := strings.TrimSpace(syntax.StripComment(p.lines[p.i]))
		if line == "" {
			continue
		}
		if len(p.d.Classes) > maxClasses {
			return nil, syntax.Errorf(p.i+1, 1, "too many classes")
		}
		if err := p.statement(line); err != nil {
			return nil, err
		}
	}
	p.applyStyles()
	return p.d, nil
}

// header moves to the first line that is not blank and checks that it
// starts the diagram.
func (p *parser) header() error {
	for ; p.i < len(p.lines); p.i++ {
		line := strings.TrimSpace(syntax.StripComment(p.lines[p.i]))
		if line == "" {
			continue
		}
		if w := syntax.FirstWord(line); w != "classDiagram" && w != "classDiagram-v2" {
			return syntax.Errorf(p.i+1, 1, "expected 'classDiagram' header")
		}
		return nil
	}
	return syntax.Errorf(1, 1, "expected 'classDiagram' header")
}

// statement reads one line after the header.
func (p *parser) statement(line string) error {
	kw := syntax.FirstWord(line)
	rest := strings.TrimSpace(line[len(kw):])
	switch {
	case line == "}":
		p.ns = ""
	case nsRe.MatchString(line):
		p.ns = nsRe.FindStringSubmatch(line)[1]
		if p.d.namespace(p.ns) == nil {
			p.d.Namespaces = append(p.d.Namespaces, &Namespace{Name: p.ns})
		}
	case kw == "direction":
		p.d.Direction = strings.ToUpper(rest)
	case kw == "class":
		return p.class(line)
	case strings.HasPrefix(line, "<<"):
		m := annotRe.FindStringSubmatch(line)
		if m == nil {
			return syntax.Errorf(p.i+1, 1, "invalid annotation %q", clip(line))
		}
		p.d.declare(m[2], p.ns).Annotation = m[1]
	case kw == "note":
		return p.note(line)
	case kw == "style":
		id := syntax.FirstWord(rest)
		p.styleLines = append(p.styleLines, [2]string{id, strings.TrimSpace(rest[len(id):])})
	case kw == "classDef":
		p.classDef(rest)
	case kw == "cssClass":
		// cssClass "A,B" name
		ids := syntax.FirstWord(rest)
		p.classLines = append(p.classLines, [2]string{strings.Trim(ids, `"`), strings.TrimSpace(rest[len(ids):])})
	case kw == "click" || kw == "link" || kw == "callback":
		// Interactive bindings: a static picture has nothing to bind.
	default:
		return p.relationOrMember(line)
	}
	return nil
}

// class reads a class declaration, with its member block when the block
// opens on the same line.
func (p *parser) class(line string) error {
	m := classRe.FindStringSubmatch(line)
	if m == nil {
		return syntax.Errorf(p.i+1, 1, "invalid class declaration %q", clip(line))
	}
	c := p.d.declare(m[1], p.ns)
	if m[2] != "" {
		c.Display = m[2]
	}
	if m[3] != "" {
		c.Classes = append(c.Classes, m[3])
	}
	if m[4] != "" && m[5] == "" {
		p.i = consumeBlock(c, p.lines, p.i+1)
	}
	return nil
}

// note reads a note for a class, or a free note.
func (p *parser) note(line string) error {
	if m := noteForRe.FindStringSubmatch(line); m != nil {
		c := p.d.declare(m[1], p.ns)
		p.d.Notes = append(p.d.Notes, &Note{For: c.Name, Text: m[2]})
		return nil
	}
	if m := noteRe.FindStringSubmatch(line); m != nil {
		p.d.Notes = append(p.d.Notes, &Note{Text: m[1]})
		return nil
	}
	return syntax.Errorf(p.i+1, 1, "invalid note %q", clip(line))
}

// classDef defines a style under each of its comma-separated names.
func (p *parser) classDef(rest string) {
	names := syntax.FirstWord(rest)
	st := cssval.Parse(strings.TrimSpace(rest[len(names):]))
	for one := range strings.SplitSeq(names, ",") {
		if one = strings.TrimSpace(one); one != "" {
			p.d.ClassDefs[one] = st
		}
	}
}

// relationOrMember reads a relationship, or a "Class : member" line.
func (p *parser) relationOrMember(line string) error {
	core, label := line, ""
	if c := labelColon(line); c >= 0 {
		core, label = strings.TrimSpace(line[:c]), strings.TrimSpace(line[c+1:])
	}
	if m := relRe.FindStringSubmatch(core); m != nil {
		p.d.addRelation(m, label)
		return nil
	}
	if label != "" && !strings.ContainsAny(core, " \t") {
		p.d.declare(core, p.ns).addMember(label)
		return nil
	}
	return syntax.Errorf(p.i+1, 1, "unrecognized statement %q", clip(line))
}

// applyStyles applies the style and cssClass lines to the classes they
// name, now that every class is declared.
func (p *parser) applyStyles() {
	for _, s := range p.styleLines {
		if c := p.d.class(className(s[0])); c != nil {
			c.Style = cssval.Parse(s[1]).Over(c.Style)
		}
	}
	for _, cl := range p.classLines {
		if cl[1] == "" {
			continue
		}
		for id := range strings.SplitSeq(cl[0], ",") {
			if c := p.d.class(className(id)); c != nil {
				c.Classes = append(c.Classes, cl[1])
			}
		}
	}
}

// labelColon is the index of the colon that starts a relation's label or
// a member, skipping colons inside quoted multiplicities; -1 if none.
func labelColon(line string) int {
	quoted := false
	for i, r := range line {
		switch {
		case r == '"':
			quoted = !quoted
		case r == ':' && !quoted:
			return i
		}
	}
	return -1
}

func (d *Diagram) addRelation(m []string, label string) {
	leftName, leftCard, lh, line, rh, rightCard, rightName := m[1], m[2], m[3], m[4], m[5], m[6], m[7]
	from := d.declare(leftName, "").Name
	to := d.declare(rightName, "").Name
	d.Relations = append(d.Relations, &Relation{
		From: from, To: to, Label: label,
		Dashed:    line == "..",
		Left:      head(lh),
		Right:     head(rh),
		LeftCard:  leftCard,
		RightCard: rightCard,
	})
}

func head(s string) headKind {
	switch s {
	case "<|", "|>":
		return headTriangle
	case "*":
		return headDiamondFilled
	case "o":
		return headDiamondHollow
	case "<", ">":
		return headArrow
	case "()":
		return headLollipop
	}
	return headNone
}

// consumeBlock reads member lines until a closing "}" and returns the index of
// that closing line so the caller's loop continues after it.
func consumeBlock(c *Class, lines []string, start int) int {
	for j := start; j < len(lines); j++ {
		line := strings.TrimSpace(syntax.StripComment(lines[j]))
		if line == "" {
			continue
		}
		if line == "}" {
			return j
		}
		c.addMember(line)
	}
	return len(lines) - 1
}

// declare registers a class written as `Box~T~`, keeping the generic
// parameters for display while using the bare name as the identity.
func (d *Diagram) declare(raw, ns string) *Class {
	raw = strings.Trim(strings.TrimSpace(raw), "`")
	c := d.ensureClass(className(raw))
	if strings.ContainsRune(raw, '~') && c.Display == "" {
		c.Display = raw
	}
	if ns != "" && c.Namespace == "" {
		c.Namespace = ns
		if n := d.namespace(ns); n != nil {
			n.Members = append(n.Members, c.Name)
		}
	}
	return c
}

// addMember classifies a member as a method (contains "("), an annotation
// written as <<interface>>, or an attribute.
func (c *Class) addMember(m string) {
	if m == "" {
		return
	}
	if strings.HasPrefix(m, "<<") && strings.HasSuffix(m, ">>") {
		c.Annotation = strings.TrimSpace(m[2 : len(m)-2])
		return
	}
	if strings.Contains(m, "(") {
		c.Methods = append(c.Methods, m)
	} else {
		c.Attributes = append(c.Attributes, m)
	}
}

// className strips a generic suffix like "List~T~" down to "List".
func className(s string) string {
	s = strings.Trim(strings.TrimSpace(s), "`")
	if before, _, ok := strings.Cut(s, "~"); ok {
		return strings.TrimSpace(before)
	}
	return s
}

// generics writes Mermaid's ~T~ generic markers as angle brackets:
// List~List~int~~ becomes List<List<int>>. A ~ between two word
// characters opens a parameter list; any other closes one.
func generics(s string) string {
	if !strings.ContainsRune(s, '~') {
		return s
	}
	r := []rune(s)
	var b strings.Builder
	depth := 0
	for i, c := range r {
		switch {
		case c != '~':
			b.WriteRune(c)
		case depth == 0 || wordAt(r, i-1) && (wordAt(r, i+1) || i+1 < len(r) && r[i+1] == '['):
			b.WriteByte('<')
			depth++
		default:
			b.WriteByte('>')
			depth--
		}
	}
	return b.String()
}

// wordAt reports whether r[i] is a word character; false outside r.
func wordAt(r []rune, i int) bool {
	if i < 0 || i >= len(r) {
		return false
	}
	c := r[i]
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c > 127
}

// member is a class member formatted the way Mermaid draws it.
type member struct {
	text      string
	italic    bool // abstract (*)
	underline bool // static ($)
}

// formatAttribute turns "count$" into an underlined "count", and
// "shape*" into an italic "shape".
func formatAttribute(m string) member {
	var out member
	m = strings.TrimSpace(m)
	if t, ok := strings.CutSuffix(m, "$"); ok {
		m, out.underline = t, true
	} else if t, ok := strings.CutSuffix(m, "*"); ok {
		m, out.italic = t, true
	}
	out.text = generics(m)
	return out
}

// formatMethod turns "+move(int d)* bool" into "+move(int d) : bool",
// marked italic; a $ marks it underlined.
func formatMethod(m string) member {
	var out member
	m = strings.TrimSpace(m)
	end := strings.LastIndexByte(m, ')')
	if end < 0 {
		out.text = generics(m)
		return out
	}
	sig, ret := m[:end+1], strings.TrimSpace(m[end+1:])
	for _, mark := range []string{"*", "$"} {
		if !strings.HasPrefix(ret, mark) && !strings.HasSuffix(ret, mark) {
			continue
		}
		ret = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(ret, mark), mark))
		if mark == "*" {
			out.italic = true
		} else {
			out.underline = true
		}
	}
	out.text = generics(sig)
	if ret != "" {
		out.text += " : " + generics(ret)
	}
	return out
}

func clip(s string) string {
	r := []rune(s)
	if len(r) > 30 {
		return string(r[:30]) + "…"
	}
	return s
}
