package cssval

import (
	"strconv"
	"strings"
)

// Style is what a style or classDef line of a diagram says about a shape,
// each value already validated. An empty field was not given.
type Style struct {
	Fill, Stroke, StrokeWidth, Dash, Color, FontWeight string
}

// Parse reads CSS declarations such as "fill:#f9f,stroke:#333,
// stroke-width:4px", separated by commas or semicolons. It keeps only the
// properties a shape can take, and only values that validate; the rest is
// dropped. background and background-color stand for fill, border-color
// for stroke.
func Parse(decls string) Style {
	var st Style
	for _, part := range strings.FieldsFunc(decls, func(r rune) bool { return r == ',' || r == ';' }) {
		if k, v, ok := strings.Cut(part, ":"); ok {
			st.set(strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "!important")))
		}
	}
	return st
}

// set stores value under the field for property key, when the value
// validates for that field.
func (st *Style) set(key, value string) {
	switch key {
	case "fill", "background", "background-color":
		keep(&st.Fill)(Color(value))
	case "stroke", "border-color":
		keep(&st.Stroke)(Color(value))
	case "color":
		keep(&st.Color)(Color(value))
	case "stroke-width":
		if w, ok := Pixels(value, 20); ok {
			st.StrokeWidth = strconv.FormatFloat(w, 'f', -1, 64)
		}
	case "stroke-dasharray":
		keep(&st.Dash)(Dash(value))
	case "font-weight":
		keep(&st.FontWeight)(FontWeight(value))
	}
}

// keep returns a func that stores a validated value in dst when it is
// valid. An invalid value leaves an earlier valid one in place.
func keep(dst *string) func(string, bool) {
	return func(v string, ok bool) {
		if ok {
			*dst = v
		}
	}
}
