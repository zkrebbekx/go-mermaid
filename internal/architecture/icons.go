package architecture

import (
	"fmt"
	"strings"

	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
)

// iconFill is the background of every icon, as in Mermaid.
const iconFill = "#087ebf"

// glyph returns the white line drawing of a built-in icon, in an 80 by 80
// box, and false for a name it does not know. Mermaid draws an icon pack
// name such as logos:aws-s3 from a registered pack; this renderer has no
// packs, so such a name, like any unknown one, draws as a question mark.
func glyph(name string) (string, bool) {
	const stroke = ` fill="none" stroke="#fff" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"`
	switch name {
	case "server":
		var b strings.Builder
		for _, y := range []int{16, 34, 52} {
			fmt.Fprintf(&b, `<rect x="18" y="%d" width="44" height="12" rx="2"%s/><circle cx="26" cy="%d" r="2" fill="#fff"/>`, y, stroke, y+6)
		}
		return b.String(), true
	case "database":
		return `<ellipse cx="40" cy="22" rx="20" ry="7"` + stroke + `/>` +
			`<path d="M20,22 V58 A20,7 0 0 0 60,58 V22 M20,34 A20,7 0 0 0 60,34 M20,46 A20,7 0 0 0 60,46"` + stroke + `/>`, true
	case "disk":
		return `<rect x="18" y="14" width="44" height="52" rx="4"` + stroke + `/>` +
			`<circle cx="40" cy="36" r="13"` + stroke + `/><circle cx="40" cy="36" r="3" fill="#fff"/>` +
			`<path d="M28,58 H52"` + stroke + `/>`, true
	case "cloud":
		return `<path d="M24,56 H58 A11,11 0 0 0 58,34 A16,16 0 0 0 28,32 A12,12 0 0 0 24,56 Z"` + stroke + `/>`, true
	case "internet":
		return `<circle cx="40" cy="40" r="22"` + stroke + `/><ellipse cx="40" cy="40" rx="10" ry="22"` + stroke + `/>` +
			`<path d="M18,40 H62 M22,29 H58 M22,51 H58"` + stroke + `/>`, true
	}
	return `<path d="M29,30 A11,11 0 1 1 44,40 Q40,43 40,49 V52" fill="none" stroke="#fff" stroke-width="6" stroke-linecap="round"/><circle cx="40" cy="63" r="4" fill="#fff"/>`, false
}

// writeIcon draws the icon called name in an s by s box at (x, y).
func writeIcon(b *strings.Builder, name string, x, y, s float64) {
	body, _ := glyph(name)
	fmt.Fprintf(b, `  <g transform="translate(%s,%s) scale(%s)"><rect width="80" height="80" rx="6" fill="%s"/>%s</g>`+"\n",
		svgutil.Num(x), svgutil.Num(y), svgutil.Num(s/80), iconFill, body)
}
