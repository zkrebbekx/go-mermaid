// Package zenuml renders ZenUML sequence diagrams. It reads the ZenUML
// syntax (method calls, blocks in braces, if/while/try fragments) and
// builds a sequence diagram from it, which the sequence package lays out
// and draws.
package zenuml

import "strings"

// tokKind is what a token is.
type tokKind int

const (
	tokStmt    tokKind = iota // a statement, without its { or line break
	tokOpen                   // {
	tokClose                  // }
	tokComment                // // text
)

// token is one piece of the source.
type token struct {
	kind tokKind
	text string
	line int
}

// scanner splits source into tokens.
type scanner struct {
	src   string
	i     int
	line  int
	cur   strings.Builder
	start int // the line the current statement started on
	out   []token
	depth int // the depth of ( )
}

// scan splits src into statements, braces and comments. A statement ends
// at a line break, a ';', or a brace outside parentheses and quotes. The
// text of an async message (after "->" and ":") runs to the end of its
// line, so braces in it stay text.
func scan(src string) []token {
	s := &scanner{src: src, line: 1, start: 1}
	for s.i < len(s.src) {
		s.step()
	}
	s.flush()
	return s.out
}

// step reads one character, or one construct that starts there.
func (s *scanner) step() {
	c := s.src[s.i]
	switch {
	case c == '\n':
		s.flush()
		s.line++
		s.i++
	case c == '"':
		s.quoted()
	case c == '(':
		s.depth++
		s.keep(c)
	case c == ')':
		s.depth = max(0, s.depth-1)
		s.keep(c)
	case s.depth > 0:
		s.keep(c)
	case c == '/' && strings.HasPrefix(s.src[s.i:], "//"):
		s.flush()
		s.out = append(s.out, token{kind: tokComment, text: strings.TrimSpace(s.restOfLine()[2:]), line: s.line})
	case c == ':' && strings.Contains(s.cur.String(), "->"):
		s.cur.WriteString(s.restOfLine())
		s.flush()
	case c == ';':
		s.flush()
		s.i++
	case c == '{' || c == '}':
		s.flush()
		kind := tokOpen
		if c == '}' {
			kind = tokClose
		}
		s.out = append(s.out, token{kind: kind, line: s.line})
		s.i++
	default:
		s.keep(c)
	}
}

// keep adds c to the current statement.
func (s *scanner) keep(c byte) {
	if strings.TrimSpace(s.cur.String()) == "" {
		s.start = s.line
	}
	s.cur.WriteByte(c)
	s.i++
}

// quoted adds a "…" string, which may hold any character but a line break.
func (s *scanner) quoted() {
	end := strings.IndexAny(s.src[s.i+1:], "\"\n")
	if end < 0 || s.src[s.i+1+end] == '\n' {
		s.keep('"')
		return
	}
	if strings.TrimSpace(s.cur.String()) == "" {
		s.start = s.line
	}
	s.cur.WriteString(s.src[s.i : s.i+end+2])
	s.i += end + 2
}

// restOfLine returns the source up to the next line break and moves past
// it, but not past the break.
func (s *scanner) restOfLine() string {
	end := strings.IndexByte(s.src[s.i:], '\n')
	if end < 0 {
		end = len(s.src) - s.i
	}
	text := s.src[s.i : s.i+end]
	s.i += end
	return text
}

// flush ends the current statement.
func (s *scanner) flush() {
	if text := strings.TrimSpace(s.cur.String()); text != "" {
		s.out = append(s.out, token{kind: tokStmt, text: text, line: s.start})
	}
	s.cur.Reset()
	s.depth = 0
}
