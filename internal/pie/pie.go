// Package pie parses and renders Mermaid pie charts to SVG.
//
// Syntax:
//
//	pie showData title Pets adopted
//	    "Dogs" : 386
//	    "Cats" : 85
package pie

import (
	"strconv"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/syntax"
)

// Slice is one labeled wedge of the pie.
type Slice struct {
	Label string
	Value float64
}

// Diagram is a parsed pie chart.
type Diagram struct {
	Title  string
	Slices []Slice

	// ShowData asks the legend to include the raw value, set by the
	// `showData` keyword. It was previously stripped and discarded.
	ShowData bool
}

// Total returns the sum of all slice values.
func (d *Diagram) Total() float64 {
	var t float64
	for _, s := range d.Slices {
		t += s.Value
	}
	return t
}

// Parse builds a Diagram from pie chart source.
func Parse(src string) (*Diagram, error) {
	d := &Diagram{}
	headerSeen := false
	for i, raw := range strings.Split(src, "\n") {
		lineNo := i + 1
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		if !headerSeen {
			if err := d.parseHeader(line, lineNo); err != nil {
				return nil, err
			}
			headerSeen = true
			continue
		}
		if err := d.parseStatement(line, lineNo); err != nil {
			return nil, err
		}
	}
	if !headerSeen {
		return nil, syntax.Errorf(1, 1, "expected 'pie' header")
	}
	return d, nil
}

// parseHeader reads the `pie [showData] [title ...]` line.
func (d *Diagram) parseHeader(line string, lineNo int) error {
	if firstWord(line) != "pie" {
		return syntax.Errorf(lineNo, 1, "expected 'pie' header")
	}
	rest := strings.TrimSpace(strings.TrimPrefix(line, "pie"))
	if r, ok := strings.CutPrefix(rest, "showData"); ok {
		d.ShowData = true
		rest = strings.TrimSpace(r)
	}
	if t, ok := strings.CutPrefix(rest, "title "); ok {
		d.Title = strings.TrimSpace(t)
	}
	return nil
}

// parseStatement reads one line after the header.
func (d *Diagram) parseStatement(line string, lineNo int) error {
	// Mermaid also allows `title` on its own line after the header.
	if t, ok := strings.CutPrefix(line, "title "); ok {
		d.Title = strings.TrimSpace(t)
		return nil
	}
	if strings.EqualFold(line, "showData") {
		d.ShowData = true
		return nil
	}
	return d.parseSlice(line, lineNo)
}

func (d *Diagram) parseSlice(line string, lineNo int) error {
	idx := strings.LastIndexByte(line, ':')
	if idx < 0 {
		return syntax.Errorf(lineNo, 1, "expected \"label\" : value")
	}
	label := strings.Trim(strings.TrimSpace(line[:idx]), `"`)
	v, err := strconv.ParseFloat(strings.TrimSpace(line[idx+1:]), 64)
	if err != nil {
		return syntax.Errorf(lineNo, 1, "invalid slice value")
	}
	if v < 0 {
		return syntax.Errorf(lineNo, 1, "slice value must not be negative")
	}
	d.Slices = append(d.Slices, Slice{Label: label, Value: v})
	return nil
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
