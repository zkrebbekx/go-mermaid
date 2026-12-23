package mermaid

import (
	"fmt"
	"hash/fnv"
	"regexp"
)

var (
	// idRefRe matches an id attribute or a url(#…) reference to one. The
	// renderers escape label text, so neither form can come from a label.
	idRefRe = regexp.MustCompile(`\bid="([^"]*)"|url\(#([^)]*)\)`)
	// prefixRe is the form of a prefix that keeps every id a valid XML name.
	prefixRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)
)

// WithIDPrefix puts prefix before every id in the SVG, as in prefix-arrow.
// Without it, the prefix is a hash of the drawing, so two different drawings
// on one page never share an id. Set a prefix when the page needs names it
// can know in advance. The prefix starts with a letter or an underscore and
// holds only letters, digits, '_' and '-'; Render returns ErrOption for any
// other prefix.
func WithIDPrefix(prefix string) Option {
	return func(c *config) { c.idPrefix = &prefix }
}

// prefixIDs puts a prefix before each id that svg defines, and before each
// url(#…) reference to one of those ids. A browser resolves url(#x) to the
// first element with id x in the whole page, so without a prefix a second
// diagram would draw its edges with the first diagram's markers.
func prefixIDs(svg []byte, prefix *string) ([]byte, error) {
	p := ""
	switch {
	case prefix == nil:
		h := fnv.New32a()
		_, _ = h.Write(svg) // A hash.Hash never returns an error.
		p = fmt.Sprintf("m%08x", h.Sum32())
	case prefixRe.MatchString(*prefix):
		p = *prefix
	default:
		return nil, fmt.Errorf("%w: id prefix %q is not a valid XML name", ErrOption, *prefix)
	}

	defined := map[string]bool{}
	for _, m := range idRefRe.FindAllSubmatch(svg, -1) {
		if m[1] != nil {
			defined[string(m[1])] = true
		}
	}
	if len(defined) == 0 {
		return svg, nil
	}
	return idRefRe.ReplaceAllFunc(svg, func(match []byte) []byte {
		m := idRefRe.FindSubmatch(match)
		switch {
		case m[1] != nil && defined[string(m[1])]:
			return fmt.Appendf(nil, `id="%s-%s"`, p, m[1])
		case m[2] != nil && defined[string(m[2])]:
			return fmt.Appendf(nil, `url(#%s-%s)`, p, m[2])
		default:
			return match
		}
	}), nil
}
