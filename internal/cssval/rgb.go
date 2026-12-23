package cssval

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	rgbFunc = regexp.MustCompile(`^rgba?\(\s*([0-9.]+%?)\s*[,\s]\s*([0-9.]+%?)\s*[,\s]\s*([0-9.]+%?)\s*(?:[,/]\s*[0-9.]+%?\s*)?\)$`)
	hslFunc = regexp.MustCompile(`^hsla?\(\s*(-?[0-9.]+)(?:deg)?\s*[,\s]\s*([0-9.]+)%\s*[,\s]\s*([0-9.]+)%\s*(?:[,/]\s*[0-9.]+%?\s*)?\)$`)
)

// Channels are the red, green and blue values of a colour, 0 to 255.
type Channels struct{ R, G, B uint8 }

// split returns the channels of a 0xrrggbb value.
func split(v uint32) Channels {
	return Channels{R: uint8(v >> 16 & 0xff), G: uint8(v >> 8 & 0xff), B: uint8(v & 0xff)}
}

// RGB returns the red, green and blue channels of a colour that Color
// accepts: a hex colour, an rgb() or hsl() colour, or a CSS colour name.
// Any alpha is ignored. It reports false for anything else, including
// "transparent" and "none".
func RGB(c string) (Channels, bool) {
	c = strings.ToLower(strings.TrimSpace(c))
	if strings.HasPrefix(c, "#") {
		h := c[1:]
		switch len(h) {
		case 3, 4:
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		case 6, 8:
			h = h[:6]
		default:
			return Channels{}, false
		}
		v, err := strconv.ParseUint(h, 16, 24)
		if err != nil {
			return Channels{}, false
		}
		return split(uint32(v)), true
	}
	if m := rgbFunc.FindStringSubmatch(c); m != nil {
		var ch [3]uint8
		for i, s := range m[1:4] {
			pct := strings.HasSuffix(s, "%")
			f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
			if err != nil {
				return Channels{}, false
			}
			if pct {
				f = f * 255 / 100
			}
			ch[i] = uint8(math.Round(math.Max(0, math.Min(255, f))))
		}
		return Channels{R: ch[0], G: ch[1], B: ch[2]}, true
	}
	if m := hslFunc.FindStringSubmatch(c); m != nil {
		h, err1 := strconv.ParseFloat(m[1], 64)
		s, err2 := strconv.ParseFloat(m[2], 64)
		l, err3 := strconv.ParseFloat(m[3], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			return Channels{}, false
		}
		rf, gf, bf := HSL(h, math.Min(s, 100)/100, math.Min(l, 100)/100)
		return Channels{R: uint8(math.Round(rf * 255)), G: uint8(math.Round(gf * 255)), B: uint8(math.Round(bf * 255))}, true
	}
	if v, ok := namedRGB(c); ok {
		return split(v), true
	}
	return Channels{}, false
}

// HSL converts a hue in degrees, and a saturation and lightness between 0
// and 1, to red, green and blue between 0 and 1.
func HSL(h, s, l float64) (r, g, b float64) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	h /= 360
	if s == 0 {
		return l, l, l
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	return hue(p, q, h+1.0/3), hue(p, q, h), hue(p, q, h-1.0/3)
}

func hue(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 0.5:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	}
	return p
}

// colorNames lists every CSS colour name with its value, as a browser
// computes it, each as " name=rrggbb".
const colorNames = "" +
	" aliceblue=f0f8ff antiquewhite=faebd7 aqua=00ffff aquamarine=7fffd4 azure=f0ffff" +
	" beige=f5f5dc bisque=ffe4c4 black=000000 blanchedalmond=ffebcd blue=0000ff" +
	" blueviolet=8a2be2 brown=a52a2a burlywood=deb887 cadetblue=5f9ea0 chartreuse=7fff00" +
	" chocolate=d2691e coral=ff7f50 cornflowerblue=6495ed cornsilk=fff8dc crimson=dc143c" +
	" cyan=00ffff darkblue=00008b darkcyan=008b8b darkgoldenrod=b8860b darkgray=a9a9a9" +
	" darkgreen=006400 darkgrey=a9a9a9 darkkhaki=bdb76b darkmagenta=8b008b" +
	" darkolivegreen=556b2f darkorange=ff8c00 darkorchid=9932cc darkred=8b0000" +
	" darksalmon=e9967a darkseagreen=8fbc8f darkslateblue=483d8b darkslategray=2f4f4f" +
	" darkslategrey=2f4f4f darkturquoise=00ced1 darkviolet=9400d3 deeppink=ff1493" +
	" deepskyblue=00bfff dimgray=696969 dimgrey=696969 dodgerblue=1e90ff firebrick=b22222" +
	" floralwhite=fffaf0 forestgreen=228b22 fuchsia=ff00ff gainsboro=dcdcdc ghostwhite=f8f8ff" +
	" gold=ffd700 goldenrod=daa520 gray=808080 green=008000 greenyellow=adff2f grey=808080" +
	" honeydew=f0fff0 hotpink=ff69b4 indianred=cd5c5c indigo=4b0082 ivory=fffff0 khaki=f0e68c" +
	" lavender=e6e6fa lavenderblush=fff0f5 lawngreen=7cfc00 lemonchiffon=fffacd" +
	" lightblue=add8e6 lightcoral=f08080 lightcyan=e0ffff lightgoldenrodyellow=fafad2" +
	" lightgray=d3d3d3 lightgreen=90ee90 lightgrey=d3d3d3 lightpink=ffb6c1 lightsalmon=ffa07a" +
	" lightseagreen=20b2aa lightskyblue=87cefa lightslategray=778899 lightslategrey=778899" +
	" lightsteelblue=b0c4de lightyellow=ffffe0 lime=00ff00 limegreen=32cd32 linen=faf0e6" +
	" magenta=ff00ff maroon=800000 mediumaquamarine=66cdaa mediumblue=0000cd" +
	" mediumorchid=ba55d3 mediumpurple=9370db mediumseagreen=3cb371 mediumslateblue=7b68ee" +
	" mediumspringgreen=00fa9a mediumturquoise=48d1cc mediumvioletred=c71585" +
	" midnightblue=191970 mintcream=f5fffa mistyrose=ffe4e1 moccasin=ffe4b5 navajowhite=ffdead" +
	" navy=000080 oldlace=fdf5e6 olive=808000 olivedrab=6b8e23 orange=ffa500 orangered=ff4500" +
	" orchid=da70d6 palegoldenrod=eee8aa palegreen=98fb98 paleturquoise=afeeee" +
	" palevioletred=db7093 papayawhip=ffefd5 peachpuff=ffdab9 peru=cd853f pink=ffc0cb" +
	" plum=dda0dd powderblue=b0e0e6 purple=800080 rebeccapurple=663399 red=ff0000" +
	" rosybrown=bc8f8f royalblue=4169e1 saddlebrown=8b4513 salmon=fa8072 sandybrown=f4a460" +
	" seagreen=2e8b57 seashell=fff5ee sienna=a0522d silver=c0c0c0 skyblue=87ceeb" +
	" slateblue=6a5acd slategray=708090 slategrey=708090 snow=fffafa springgreen=00ff7f" +
	" steelblue=4682b4 tan=d2b48c teal=008080 thistle=d8bfd8 tomato=ff6347 turquoise=40e0d0" +
	" violet=ee82ee wheat=f5deb3 white=ffffff whitesmoke=f5f5f5 yellow=ffff00" +
	" yellowgreen=9acd32"

// namedRGB returns the value of a CSS colour name.
func namedRGB(name string) (uint32, bool) {
	if name == "" || strings.ContainsAny(name, " =") {
		return 0, false
	}
	i := strings.Index(colorNames, " "+name+"=")
	if i < 0 {
		return 0, false
	}
	hex := colorNames[i+len(name)+2:]
	v, err := strconv.ParseUint(hex[:6], 16, 32)
	if err != nil {
		return 0, false
	}
	return uint32(v), true
}
