package treemap

import (
	"math"
	"strconv"
	"strings"
)

// numFormat is a parsed value format: the subset of d3-format that
// Mermaid's treemap documents. The form is [$][0][width][,][.precision][~]
// [type], where type is one of f, d, %, e, g, s or none.
type numFormat struct {
	currency  bool
	group     bool
	precision int // -1 when not given
	trim      bool
	kind      byte // 0 for none
}

// parseFormat reads spec. "$0,0" is Mermaid's own spelling of a whole
// currency amount; an unreadable spec gives the default, ",".
func parseFormat(spec string) numFormat {
	if spec == "$0,0" {
		spec = "$,.0f"
	}
	f := numFormat{precision: -1}
	s := spec
	if rest, ok := strings.CutPrefix(s, "$"); ok {
		f.currency, s = true, rest
	}
	s = strings.TrimLeft(s, "0123456789") // zero fill and width: no effect here
	if rest, ok := strings.CutPrefix(s, ","); ok {
		f.group, s = true, rest
	}
	if rest, ok := strings.CutPrefix(s, "."); ok {
		digits := len(rest) - len(strings.TrimLeft(rest, "0123456789"))
		n, err := strconv.Atoi(rest[:digits])
		if err != nil || n > 20 {
			return numFormat{group: true, precision: -1}
		}
		f.precision, s = n, rest[digits:]
	}
	if rest, ok := strings.CutPrefix(s, "~"); ok {
		f.trim, s = true, rest
	}
	switch s {
	case "":
	case "f", "d", "%", "e", "g", "s":
		f.kind = s[0]
	default:
		return numFormat{group: true, precision: -1}
	}
	return f
}

// format writes v by f.
func (f numFormat) format(v float64) string {
	prec := f.precision
	if prec < 0 && f.kind != 0 {
		prec = 6
	}
	var num, suffix string
	switch f.kind {
	case 'f':
		num = strconv.FormatFloat(v, 'f', prec, 64)
	case 'd':
		num = strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	case '%':
		num, suffix = strconv.FormatFloat(v*100, 'f', prec, 64), "%"
	case 'e':
		num = strconv.FormatFloat(v, 'e', prec, 64)
	case 'g':
		num = strconv.FormatFloat(v, 'g', max(prec, 1), 64)
	case 's':
		num, suffix = siPrefix(v, max(prec, 1))
	default:
		num = strconv.FormatFloat(v, 'f', -1, 64)
		if f.precision >= 0 {
			num = trimZeros(strconv.FormatFloat(v, 'g', max(f.precision, 1), 64))
		}
	}
	if f.trim {
		num = trimZeros(num)
	}
	if f.group {
		num = groupThousands(num)
	}
	if f.currency {
		num = "$" + num
	}
	return num + suffix
}

// siPrefix writes v with sig significant digits and an SI prefix such as k
// or M.
func siPrefix(v float64, sig int) (num, prefix string) {
	prefixes := []string{"", "k", "M", "G", "T", "P", "E"}
	i := 0
	for math.Abs(v) >= 1000 && i < len(prefixes)-1 {
		v /= 1000
		i++
	}
	digits := 1
	if a := math.Abs(v); a >= 1 {
		digits = int(math.Floor(math.Log10(a))) + 1
	}
	return strconv.FormatFloat(v, 'f', max(sig-digits, 0), 64), prefixes[i]
}

// trimZeros drops trailing zeros after a decimal point, and the point when
// nothing follows it.
func trimZeros(s string) string {
	mant, exp, hasExp := strings.Cut(s, "e")
	if strings.Contains(mant, ".") {
		mant = strings.TrimRight(strings.TrimRight(mant, "0"), ".")
	}
	if hasExp {
		return mant + "e" + exp
	}
	return mant
}

// groupThousands puts a comma between each group of three digits of the
// whole part of s.
func groupThousands(s string) string {
	whole, frac, hasFrac := strings.Cut(s, ".")
	if strings.ContainsAny(whole, "eE") {
		return s
	}
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if hasFrac {
		return b.String() + "." + frac
	}
	return b.String()
}
