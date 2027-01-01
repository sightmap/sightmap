package main

// Computed-style fields: `get --props style:color` reads a component's computed CSS
// value. What to make of it (is this colour red?) is the caller's judgement.

import (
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

// styleNamesIn collects the CSS properties named by `style:` fields among fields (the
// `--props` of `get`), so they are read from the page for each match.
func styleNamesIn(fields []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range fields {
		if p, ok := styleProp(strings.TrimSpace(f)); ok && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
