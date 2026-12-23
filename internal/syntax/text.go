package syntax

import (
	"strings"
	"unicode/utf8"
)

// StripComment returns s without a %% comment and what follows it.
func StripComment(s string) string {
	if before, _, ok := strings.Cut(s, "%%"); ok {
		return before
	}
	return s
}

// FirstWord returns s up to its first space or tab.
func FirstWord(s string) string {
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}

// Clean returns src with every invalid UTF-8 sequence replaced by U+FFFD
// and every character that XML 1.0 forbids removed: the C0 controls except
// tab, newline and carriage return, and U+FFFE and U+FFFF. Each label of a
// diagram goes into the SVG as XML text, so source that holds one of these
// would otherwise give a document that no XML parser reads.
func Clean(src string) string {
	if xmlSafe(src) {
		return src
	}
	src = strings.ToValidUTF8(src, "\uFFFD")
	return strings.Map(func(r rune) rune {
		if xmlChar(r) {
			return r
		}
		return -1
	}, src)
}

// xmlSafe reports whether s is valid UTF-8 with only characters XML allows.
func xmlSafe(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if !xmlChar(r) {
			return false
		}
	}
	return true
}

// xmlChar reports whether XML 1.0 allows r in a document.
func xmlChar(r rune) bool {
	switch {
	case r < 0x20:
		return r == '\t' || r == '\n' || r == '\r'
	case r == 0xFFFE || r == 0xFFFF:
		return false
	}
	return true
}
