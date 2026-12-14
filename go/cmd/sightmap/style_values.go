package main

// Computed-style values, compared the way the author means them. A page's
// computed colour is rgb(...) however it was written, and a check is written in
// whatever form is handy (red, #f00, rgb(255 0 0)), so both sides are brought to
// one form before they are compared; numbers and font-weight keywords likewise.

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// styleKey is the prefix of the built-in computed-style properties:
// `style:color`, `style:font-weight`.
const styleKey = "style:"

// styleProp returns the CSS property of a `style:NAME` property name, in
// kebab-case (a camelCase fontWeight is accepted), and whether name is one.
func styleProp(name string) (string, bool) {
	p, ok := strings.CutPrefix(name, styleKey)
	if !ok || p == "" {
		return "", false
	}
	if strings.HasPrefix(p, "--") {
		return p, true // a custom property keeps its spelling
	}
	var b strings.Builder
	for _, r := range p {
		if unicode.IsUpper(r) {
			b.WriteByte('-')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String(), true
}

// styleNamesIn collects the CSS properties named by `style:` fields among
// specs, which are `--props` fields or `--prop NAME<op>VALUE` conditions: the
// name runs to the first operator character, which no CSS property name has. A
// list condition's NAME may give alternatives (`text|style:color`), so each is
// read.
func styleNamesIn(specs []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range specs {
		if i := strings.IndexAny(s, "=!^*<>"); i >= 0 {
			s = s[:i]
		}
		for _, alt := range strings.Split(s, "|") {
			if p, ok := styleProp(strings.TrimSpace(alt)); ok && !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// styleValuesEqual reports whether two computed-style values mean the same for
// property prop (a CSS name): equal colours, equal numbers (0.50 and 0.5; 16,
// 16px and 16.0px), equal font weights (bold and 700), else equal text.
func styleValuesEqual(prop, a, b string) bool {
	return normalizeStyle(prop, a) == normalizeStyle(prop, b)
}

// keywordRE is one CSS keyword (italic, line-through, sans-serif).
var keywordRE = regexp.MustCompile(`^-?[A-Za-z][A-Za-z-]*$`)

// allKeywords reports whether every word of v is a bare CSS keyword, as in
// `underline solid`: such a value has no case-sensitive part.
func allKeywords(v string) bool {
	words := strings.Fields(v)
	for _, w := range words {
		if !keywordRE.MatchString(w) {
			return false
		}
	}
	return len(words) > 0
}

// normalizeStyle is the canonical form of a computed-style value. Only syntax
// CSS reads case-insensitively is folded to lower case: colours (names, hex,
// functions), the units of a number, and a standard property's keywords.
// Any other text keeps its case: a custom property's tokens (`Ready`) and the
// path in a url(...) are case-sensitive, so `Ready` is not `ready`.
func normalizeStyle(prop, v string) string {
	v = strings.TrimSpace(v)
	if c, ok := parseColor(v); ok {
		return c
	}
	lv := strings.ToLower(v)
	if prop == "font-weight" {
		switch lv {
		case "normal":
			return "400"
		case "bold":
			return "700"
		}
	}
	if n, unit, ok := splitNumber(lv); ok {
		if unit == "px" {
			unit = "" // a computed length is always px, so 20 and 20px are one value
		}
		return formatNumber(n) + unit
	}
	if !strings.HasPrefix(prop, "--") && allKeywords(v) {
		return strings.Join(strings.Fields(lv), " ")
	}
	return strings.Join(strings.Fields(v), " ")
}

var numberRE = regexp.MustCompile(`^([+-]?(?:\d+\.?\d*|\.\d+))(px|em|rem|%|s|ms|deg)?$`)

// splitNumber reads a number with an optional unit (16px, 0.5, 120%).
func splitNumber(s string) (n float64, unit string, ok bool) {
	m := numberRE.FindStringSubmatch(s)
	if m == nil {
		return 0, "", false
	}
	n, err := strconv.ParseFloat(m[1], 64)
	return n, m[2], err == nil
}

func formatNumber(n float64) string {
	return strconv.FormatFloat(math.Round(n*1000)/1000, 'f', -1, 64)
}

// styleNumber reads a computed length or number for the numeric --prop forms:
// 16px and 16 are both 16.
func styleNumber(s string) (float64, bool) {
	n, unit, ok := splitNumber(strings.ToLower(strings.TrimSpace(s)))
	return n, ok && (unit == "" || unit == "px")
}

// parseColor reads a colour written as rgb()/rgba(), hsl()/hsla(), #hex or a
// CSS colour name, and returns it as rgb(r, g, b) or rgba(r, g, b, a), with a
// at the 8-bit precision a browser keeps. It does not read colours outside sRGB
// (oklch, color(display-p3 ...)): those compare as text.
func parseColor(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	var r, g, b, a float64 = 0, 0, 0, 1
	switch {
	case s == "transparent":
		a = 0
	case strings.HasPrefix(s, "#"):
		h := s[1:]
		if len(h) == 3 || len(h) == 4 {
			var e strings.Builder
			for _, c := range h {
				e.WriteRune(c)
				e.WriteRune(c)
			}
			h = e.String()
		}
		if len(h) != 6 && len(h) != 8 {
			return "", false
		}
		v, err := strconv.ParseUint(h, 16, 32)
		if err != nil {
			return "", false
		}
		if len(h) == 8 {
			a = float64(v&0xff) / 255
			v >>= 8
		}
		r, g, b = float64(v>>16&0xff), float64(v>>8&0xff), float64(v&0xff)
	case strings.HasPrefix(s, "rgb"), strings.HasPrefix(s, "hsl"):
		args, ok := colorArgs(s)
		if !ok {
			return "", false
		}
		if len(args) == 4 {
			a = args[3]
		}
		if strings.HasPrefix(s, "rgb") {
			r, g, b = args[0], args[1], args[2]
		} else {
			r, g, b = hslToRGB(args[0], args[1], args[2])
		}
	default:
		hex, ok := namedColors[s]
		if !ok {
			return "", false
		}
		r, g, b = float64(hex>>16&0xff), float64(hex>>8&0xff), float64(hex&0xff)
	}
	clamp := func(x float64) int { return int(math.Round(math.Max(0, math.Min(255, x)))) }
	// Alpha is held to the 8 bits a browser stores, so the 0.996 Chrome writes
	// for #ff0000fe equals that hex (and 0.5 equals #ff000080), while #ff0000fe
	// is not the opaque red: two alphas are the same only within half of 1/255.
	qa := clamp(a * 255)
	if qa == 255 {
		return fmt.Sprintf("rgb(%d, %d, %d)", clamp(r), clamp(g), clamp(b)), true
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", clamp(r), clamp(g), clamp(b), formatNumber(float64(qa)/255)), true
}

// colorArgs reads the arguments of rgb(...) or hsl(...), in the comma or the
// space (and "/ alpha") syntax: three or four numbers. A percentage is read as
// its share of 255 for rgb's channels and of 1 for alpha; hsl's s and l stay
// 0-100 and its hue may carry deg.
func colorArgs(s string) ([]float64, bool) {
	open, end := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if open < 0 || end < open {
		return nil, false
	}
	hsl := strings.HasPrefix(s, "hsl")
	fields := strings.FieldsFunc(s[open+1:end], func(r rune) bool { return r == ',' || r == '/' || r == ' ' })
	if len(fields) != 3 && len(fields) != 4 {
		return nil, false
	}
	out := make([]float64, len(fields))
	for i, f := range fields {
		pct := strings.HasSuffix(f, "%")
		f = strings.TrimSuffix(strings.TrimSuffix(f, "%"), "deg")
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return nil, false
		}
		switch {
		case i == 3 && pct:
			v /= 100
		case !hsl && i < 3 && pct:
			v = v / 100 * 255
		}
		out[i] = v
	}
	return out, true
}

// hslToRGB converts hue (degrees), saturation and lightness (0-100) to 0-255 channels.
func hslToRGB(h, s, l float64) (r, g, b float64) {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 360
	s, l = s/100, l/100
	if s == 0 {
		return l * 255, l * 255, l * 255
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	hue := func(t float64) float64 {
		t = math.Mod(t+1, 1)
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
	return hue(h+1.0/3) * 255, hue(h) * 255, hue(h-1.0/3) * 255
}

// namedColors are the CSS named colours as 0xRRGGBB.
var namedColors = map[string]uint32{
	"aliceblue": 0xf0f8ff, "antiquewhite": 0xfaebd7, "aqua": 0x00ffff, "aquamarine": 0x7fffd4,
	"azure": 0xf0ffff, "beige": 0xf5f5dc, "bisque": 0xffe4c4, "black": 0x000000,
	"blanchedalmond": 0xffebcd, "blue": 0x0000ff, "blueviolet": 0x8a2be2, "brown": 0xa52a2a,
	"burlywood": 0xdeb887, "cadetblue": 0x5f9ea0, "chartreuse": 0x7fff00, "chocolate": 0xd2691e,
	"coral": 0xff7f50, "cornflowerblue": 0x6495ed, "cornsilk": 0xfff8dc, "crimson": 0xdc143c,
	"cyan": 0x00ffff, "darkblue": 0x00008b, "darkcyan": 0x008b8b, "darkgoldenrod": 0xb8860b,
	"darkgray": 0xa9a9a9, "darkgreen": 0x006400, "darkgrey": 0xa9a9a9, "darkkhaki": 0xbdb76b,
	"darkmagenta": 0x8b008b, "darkolivegreen": 0x556b2f, "darkorange": 0xff8c00, "darkorchid": 0x9932cc,
	"darkred": 0x8b0000, "darksalmon": 0xe9967a, "darkseagreen": 0x8fbc8f, "darkslateblue": 0x483d8b,
	"darkslategray": 0x2f4f4f, "darkslategrey": 0x2f4f4f, "darkturquoise": 0x00ced1, "darkviolet": 0x9400d3,
	"deeppink": 0xff1493, "deepskyblue": 0x00bfff, "dimgray": 0x696969, "dimgrey": 0x696969,
	"dodgerblue": 0x1e90ff, "firebrick": 0xb22222, "floralwhite": 0xfffaf0, "forestgreen": 0x228b22,
	"fuchsia": 0xff00ff, "gainsboro": 0xdcdcdc, "ghostwhite": 0xf8f8ff, "gold": 0xffd700,
	"goldenrod": 0xdaa520, "gray": 0x808080, "green": 0x008000, "greenyellow": 0xadff2f,
	"grey": 0x808080, "honeydew": 0xf0fff0, "hotpink": 0xff69b4, "indianred": 0xcd5c5c,
	"indigo": 0x4b0082, "ivory": 0xfffff0, "khaki": 0xf0e68c, "lavender": 0xe6e6fa,
	"lavenderblush": 0xfff0f5, "lawngreen": 0x7cfc00, "lemonchiffon": 0xfffacd, "lightblue": 0xadd8e6,
	"lightcoral": 0xf08080, "lightcyan": 0xe0ffff, "lightgoldenrodyellow": 0xfafad2, "lightgray": 0xd3d3d3,
	"lightgreen": 0x90ee90, "lightgrey": 0xd3d3d3, "lightpink": 0xffb6c1, "lightsalmon": 0xffa07a,
	"lightseagreen": 0x20b2aa, "lightskyblue": 0x87cefa, "lightslategray": 0x778899, "lightslategrey": 0x778899,
	"lightsteelblue": 0xb0c4de, "lightyellow": 0xffffe0, "lime": 0x00ff00, "limegreen": 0x32cd32,
	"linen": 0xfaf0e6, "magenta": 0xff00ff, "maroon": 0x800000, "mediumaquamarine": 0x66cdaa,
	"mediumblue": 0x0000cd, "mediumorchid": 0xba55d3, "mediumpurple": 0x9370db, "mediumseagreen": 0x3cb371,
	"mediumslateblue": 0x7b68ee, "mediumspringgreen": 0x00fa9a, "mediumturquoise": 0x48d1cc, "mediumvioletred": 0xc71585,
	"midnightblue": 0x191970, "mintcream": 0xf5fffa, "mistyrose": 0xffe4e1, "moccasin": 0xffe4b5,
	"navajowhite": 0xffdead, "navy": 0x000080, "oldlace": 0xfdf5e6, "olive": 0x808000,
	"olivedrab": 0x6b8e23, "orange": 0xffa500, "orangered": 0xff4500, "orchid": 0xda70d6,
	"palegoldenrod": 0xeee8aa, "palegreen": 0x98fb98, "paleturquoise": 0xafeeee, "palevioletred": 0xdb7093,
	"papayawhip": 0xffefd5, "peachpuff": 0xffdab9, "peru": 0xcd853f, "pink": 0xffc0cb,
	"plum": 0xdda0dd, "powderblue": 0xb0e0e6, "purple": 0x800080, "rebeccapurple": 0x663399,
	"red": 0xff0000, "rosybrown": 0xbc8f8f, "royalblue": 0x4169e1, "saddlebrown": 0x8b4513,
	"salmon": 0xfa8072, "sandybrown": 0xf4a460, "seagreen": 0x2e8b57, "seashell": 0xfff5ee,
	"sienna": 0xa0522d, "silver": 0xc0c0c0, "skyblue": 0x87ceeb, "slateblue": 0x6a5acd,
	"slategray": 0x708090, "slategrey": 0x708090, "snow": 0xfffafa, "springgreen": 0x00ff7f,
	"steelblue": 0x4682b4, "tan": 0xd2b48c, "teal": 0x008080, "thistle": 0xd8bfd8,
	"tomato": 0xff6347, "turquoise": 0x40e0d0, "violet": 0xee82ee, "wheat": 0xf5deb3,
	"white": 0xffffff, "whitesmoke": 0xf5f5f5, "yellow": 0xffff00, "yellowgreen": 0x9acd32,
}
