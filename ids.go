package mermaid

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"iter"
	"regexp"
)

// prefixRe is the form of a prefix that keeps every id a valid XML name.
var prefixRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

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
	for r := range refs(svg) {
		if !r.isURL {
			defined[string(r.name)] = true
		}
	}
	if len(defined) == 0 {
		return svg, nil
	}
	out := make([]byte, 0, len(svg)+len(defined)*(len(p)+1)*4)
	last := 0
	for r := range refs(svg) {
		if !defined[string(r.name)] {
			continue
		}
		out = append(out, svg[last:r.start]...)
		if r.isURL {
			out = fmt.Appendf(out, `url(#%s-%s)`, p, r.name)
		} else {
			out = fmt.Appendf(out, `id="%s-%s"`, p, r.name)
		}
		last = r.end
	}
	return append(out, svg[last:]...), nil
}

// ref is an id attribute, id="name", or a url(#name) reference, at
// svg[start:end]. The renderers escape label text, so neither form can
// come from a label.
type ref struct {
	start, end int
	name       []byte
	isURL      bool
}

// refs yields each ref in svg in order, without overlap. An id attribute
// must not follow a letter, a digit or '_', so data-id counts and grid does
// not. It finds what the expression \bid="([^"]*)"|url\(#([^)]*)\) finds,
// in linear time: that expression's \b makes Go's matcher slow on a large
// SVG. It keeps the next match of each form, and searches again only for a
// form whose match was used or overlapped.
func refs(svg []byte) iter.Seq[ref] {
	return func(yield func(ref) bool) {
		id, idOK := nextID(svg, 0)
		u, uOK := nextURL(svg, 0)
		for idOK || uOK {
			var r ref
			if idOK && (!uOK || id.start < u.start) {
				r = id
			} else {
				r = u
			}
			if !yield(r) {
				return
			}
			if idOK && id.start < r.end {
				id, idOK = nextID(svg, r.end)
			}
			if uOK && u.start < r.end {
				u, uOK = nextURL(svg, r.end)
			}
		}
	}
}

// nextID returns the first id="name" in svg at or after from.
func nextID(svg []byte, from int) (ref, bool) {
	const open = `id="`
	for from < len(svg) {
		k := bytes.Index(svg[from:], []byte(open))
		if k < 0 {
			return ref{}, false
		}
		k += from
		nameAt := k + len(open)
		end := bytes.IndexByte(svg[nameAt:], '"')
		if end < 0 {
			return ref{}, false
		}
		if k == 0 || !isWordByte(svg[k-1]) {
			return ref{start: k, end: nameAt + end + 1, name: svg[nameAt : nameAt+end]}, true
		}
		from = k + 1
	}
	return ref{}, false
}

// nextURL returns the first url(#name) in svg at or after from.
func nextURL(svg []byte, from int) (ref, bool) {
	const open = `url(#`
	k := bytes.Index(svg[from:], []byte(open))
	if k < 0 {
		return ref{}, false
	}
	k += from
	nameAt := k + len(open)
	end := bytes.IndexByte(svg[nameAt:], ')')
	if end < 0 {
		return ref{}, false
	}
	return ref{start: k, end: nameAt + end + 1, name: svg[nameAt : nameAt+end], isURL: true}, true
}

// isWordByte reports whether b is an ASCII letter, digit or '_', as \w.
func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}
