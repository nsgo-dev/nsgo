// Package icumsg parses ICU MessageFormat messages and inspects their
// placeholder uses. It imports only the standard library so the nsgo tool
// and package i18n share one grammar and validation contract without
// linking core or CLDR data.
package icumsg

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Part is one part of a parsed ICU message: Text, Arg, Pound or Choice.
type Part any

// Text is a literal text run in a message.
type Text string

// Arg is {name}, {name, number[, style]}, {name, date[, style]} or {name, time[, style]}.
type Arg struct {
	Name, Kind, Style string
}

// Pound is # in a plural or selectordinal case: the number counted.
type Pound struct{}

// Choice is {name, plural|selectordinal|select, ...}.
type Choice struct {
	Name, Kind string
	Offset     float64
	Cases      []Case
}

// Case is a choice's case: "=0", "one", "female" or "other".
type Case struct {
	Key   string
	Parts []Part
}

type parser struct {
	src string
	pos int
}

// Parse parses an ICU MessageFormat string.
func Parse(src string) ([]Part, error) {
	p := &parser{src: src}
	parts, err := p.parts(false)
	if err != nil {
		return nil, err
	}
	if p.pos < len(src) {
		return nil, p.errorf("unexpected }")
	}
	return parts, nil
}

func (p *parser) errorf(format string, args ...any) error {
	return fmt.Errorf("at %d: %s", p.pos+1, fmt.Sprintf(format, args...))
}

// parts reads text and arguments up to an unmatched } or the end; in a
// plural case # is the number.
func (p *parser) parts(inPlural bool) ([]Part, error) {
	var parts []Part
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			parts = append(parts, Text(text.String()))
			text.Reset()
		}
	}
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '\'':
			p.quoted(&text, inPlural)
		case c == '{':
			flush()
			part, err := p.argument(inPlural)
			if err != nil {
				return nil, err
			}
			parts = append(parts, part)
		case c == '}':
			flush()
			return parts, nil
		case c == '#' && inPlural:
			flush()
			parts = append(parts, Pound{})
			p.pos++
		default:
			text.WriteByte(c)
			p.pos++
		}
	}
	flush()
	return parts, nil
}

// quoted reads an apostrophe: two say one, and one before {, } or a
// plural's # quotes up to the next apostrophe; any other is itself.
func (p *parser) quoted(text *strings.Builder, inPlural bool) {
	p.pos++
	if p.pos < len(p.src) && p.src[p.pos] == '\'' {
		text.WriteByte('\'')
		p.pos++
		return
	}
	if p.pos >= len(p.src) || !(p.src[p.pos] == '{' || p.src[p.pos] == '}' || p.src[p.pos] == '#' && inPlural) {
		text.WriteByte('\'')
		return
	}
	for p.pos < len(p.src) {
		if p.src[p.pos] == '\'' {
			if p.pos+1 < len(p.src) && p.src[p.pos+1] == '\'' {
				text.WriteByte('\'')
				p.pos += 2
				continue
			}
			p.pos++
			return
		}
		text.WriteByte(p.src[p.pos])
		p.pos++
	}
}

func (p *parser) space() {
	for p.pos < len(p.src) && strings.IndexByte(" \t\n\r", p.src[p.pos]) >= 0 {
		p.pos++
	}
}

// word reads a name, a keyword or a case's selector.
func (p *parser) word() string {
	p.space()
	start := p.pos
	for p.pos < len(p.src) && strings.IndexByte("{}, \t\n\r'#", p.src[p.pos]) < 0 {
		p.pos++
	}
	return p.src[start:p.pos]
}

func (p *parser) expect(c byte) error {
	p.space()
	if p.pos >= len(p.src) || p.src[p.pos] != c {
		return p.errorf("want %q", c)
	}
	p.pos++
	return nil
}

func (p *parser) argument(inPlural bool) (Part, error) {
	p.pos++ // {
	name := p.word()
	if !ValidArgName(name) {
		return nil, p.errorf("bad argument name %q", name)
	}
	p.space()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		return Arg{Name: name}, nil
	}
	if err := p.expect(','); err != nil {
		return nil, err
	}
	kind := p.word()
	switch kind {
	case "number":
		style := ""
		p.space()
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			p.pos++
			p.space()
			start := p.pos
			for p.pos < len(p.src) && p.src[p.pos] != '}' {
				p.pos++
			}
			style = strings.TrimSpace(p.src[start:p.pos])
			if err := checkNumberStyle(style); err != nil {
				return nil, p.errorf("%v", err)
			}
		}
		return Arg{Name: name, Kind: kind, Style: style}, p.expect('}')
	case "date", "time":
		style := ""
		p.space()
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			p.pos++
			p.space()
			start := p.pos
			for p.pos < len(p.src) && p.src[p.pos] != '}' {
				p.pos++
			}
			style = strings.TrimSpace(p.src[start:p.pos])
			if err := checkDateStyle(style); err != nil {
				return nil, p.errorf("%v", err)
			}
		}
		return Arg{Name: name, Kind: kind, Style: style}, p.expect('}')
	case "plural", "selectordinal", "select":
		return p.choice(name, kind, inPlural)
	}
	return nil, p.errorf("unknown argument type %q", kind)
}

// checkNumberStyle checks a number argument's style: integer, percent,
// or an ICU skeleton of the stems i18n writes.
func checkNumberStyle(style string) error {
	skel, ok := strings.CutPrefix(style, "::")
	if !ok {
		if style != "integer" && style != "percent" {
			return fmt.Errorf("number style %q is not supported: use integer, percent or a skeleton (::.00)", style)
		}
		return nil
	}
	for stem := range strings.FieldsSeq(skel) {
		switch {
		case stem == "integer", stem == "precision-integer", stem == "percent", stem == "group-off",
			stem == "sign-auto", stem == "sign-always", stem == "sign-except-zero", stem == "sign-never":
		case len(stem) > 1 && stem[0] == '.' && strings.Trim(stem[1:], "0#") == "":
		case isSignificantStem(stem):
		default:
			return fmt.Errorf("number skeleton stem %q is not supported: use percent, integer, .00, .0#, @@@, sign-always or group-off", stem)
		}
	}
	return nil
}

func isSignificantStem(stem string) bool {
	if !strings.HasPrefix(stem, "@") {
		return false
	}
	rest := strings.TrimLeft(stem, "@")
	minSig := len(stem) - len(rest)
	if rest == "+" {
		return minSig >= 1 && minSig <= 21
	}
	return strings.TrimLeft(rest, "#") == "" && len(stem) <= 21
}

// checkDateStyle checks a date or time argument's style: short, medium,
// long, full, or a skeleton of CLDR's date letters (::yMMMd).
func checkDateStyle(style string) error {
	skel, ok := strings.CutPrefix(style, "::")
	if !ok {
		switch style {
		case "short", "medium", "long", "full":
			return nil
		}
		return fmt.Errorf("date style %q is not supported: use short, medium, long, full or a skeleton (::yMMMd)", style)
	}
	skel = strings.TrimSpace(skel)
	if skel == "" || strings.Trim(skel, "yMLdEjhHKkamsz") != "" {
		return fmt.Errorf("date skeleton %q: use the letters y, M, L, d, E, j, h, H, K, k, a, m, s and z", skel)
	}
	return nil
}

func (p *parser) choice(name, kind string, inPlural bool) (Part, error) {
	if err := p.expect(','); err != nil {
		return nil, err
	}
	ch := Choice{Name: name, Kind: kind}
	seen := map[string]bool{}
	for {
		p.space()
		if p.pos < len(p.src) && p.src[p.pos] == '}' {
			p.pos++
			break
		}
		key := p.word()
		if key == "" {
			return nil, p.errorf("want a case")
		}
		if off, ok := strings.CutPrefix(key, "offset:"); ok && kind == "plural" && len(ch.Cases) == 0 {
			if off == "" {
				off = p.word()
			}
			n, err := strconv.ParseFloat(off, 64)
			if err != nil {
				return nil, p.errorf("bad offset %q", off)
			}
			ch.Offset = n
			continue
		}
		if err := checkCase(kind, key); err != nil {
			return nil, p.errorf("%v", err)
		}
		if seen[key] {
			return nil, p.errorf("case %s twice", key)
		}
		seen[key] = true
		if err := p.expect('{'); err != nil {
			return nil, err
		}
		// NSGo binds # to the nearest enclosing plural or selectordinal,
		// through any selects in between; only those cases (or an enclosing
		// one) make it the number.
		parts, err := p.parts(kind != "select" || inPlural)
		if err != nil {
			return nil, err
		}
		if err := p.expect('}'); err != nil {
			return nil, err
		}
		ch.Cases = append(ch.Cases, Case{Key: key, Parts: parts})
	}
	if !seen["other"] {
		return nil, p.errorf("{%s, %s} has no other case", name, kind)
	}
	return ch, nil
}

// PluralKeys are CLDR's plural categories.
var PluralKeys = []string{"zero", "one", "two", "few", "many", "other"}

func checkCase(kind, key string) error {
	if kind == "select" {
		if !ValidArgName(key) {
			return fmt.Errorf("bad case %q", key)
		}
		return nil
	}
	if n, ok := strings.CutPrefix(key, "="); ok {
		if _, err := strconv.ParseFloat(n, 64); err != nil {
			return fmt.Errorf("bad case %q", key)
		}
		return nil
	}
	if slices.Contains(PluralKeys, key) {
		return nil
	}
	return fmt.Errorf("case %q is not a plural category (%s) or =N", key, strings.Join(PluralKeys, ", "))
}

// ValidArgName reports whether s names an argument: an identifier, or a
// position ("0").
func ValidArgName(s string) bool {
	if _, err := strconv.ParseUint(s, 10, 32); err == nil {
		return true
	}
	return ValidIdent(s)
}

// ValidIdent reports whether s is a letter or _, then letters, digits
// and _.
func ValidIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if !(c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || i > 0 && '0' <= c && c <= '9') {
			return false
		}
	}
	return true
}

// ArgUse is how a message uses an argument.
type ArgUse uint8

const (
	UseText    ArgUse = 1 << iota // {name}
	UseNumber                     // {name, number} or counted by plural or selectordinal
	UseSelect                     // {name, select}
	UsePercent                    // {name, number, percent}, a fraction
	UseDate                       // {name, date} or {name, time}
)

func isPercentStyle(style string) bool {
	if style == "percent" {
		return true
	}
	skel, ok := strings.CutPrefix(style, "::")
	if !ok {
		return false
	}
	for stem := range strings.FieldsSeq(skel) {
		if stem == "percent" {
			return true
		}
	}
	return false
}

// Args returns the message's arguments in the order they first appear,
// with how it uses each.
func Args(parts []Part) ([]string, map[string]ArgUse) {
	var order []string
	uses := map[string]ArgUse{}
	var walk func([]Part)
	add := func(name string, u ArgUse) {
		if _, ok := uses[name]; !ok {
			order = append(order, name)
		}
		uses[name] |= u
	}
	walk = func(parts []Part) {
		for _, part := range parts {
			switch part := part.(type) {
			case Arg:
				if part.Kind == "date" || part.Kind == "time" {
					add(part.Name, UseDate)
				} else if part.Kind == "number" && isPercentStyle(part.Style) {
					add(part.Name, UseNumber|UsePercent)
				} else if part.Kind == "number" {
					add(part.Name, UseNumber)
				} else {
					add(part.Name, UseText)
				}
			case Choice:
				if part.Kind == "select" {
					add(part.Name, UseSelect)
				} else {
					add(part.Name, UseNumber)
				}
				for _, c := range part.Cases {
					walk(c.Parts)
				}
			}
		}
	}
	walk(parts)
	return order, uses
}

// CheckUse reports an error if a message uses parameter name (of Go type
// typ: "string", "int", "float64", "time.Time", or "any") in a way typ
// does not support.
func CheckUse(name, typ string, use ArgUse) error {
	switch {
	case use&UseNumber != 0 && use&UseSelect != 0:
		return fmt.Errorf("%s is both counted and selected on", name)
	case use&UseDate != 0 && use&(UseNumber|UseSelect) != 0:
		return fmt.Errorf("%s is both a date and a number or a choice", name)
	case use&UseDate != 0 && typ != "time.Time":
		return fmt.Errorf("%s is a %s, which a date or time cannot write", name, typ)
	case use&(UseNumber|UseSelect) != 0 && typ == "time.Time":
		return fmt.Errorf("%s is a DateTime, which a number or a choice cannot use", name)
	case use&UseNumber != 0 && (typ == "string" || typ == "any"):
		return fmt.Errorf("%s is a %s, which a number or plural cannot count", name, typ)
	case use&UseSelect != 0 && typ != "string":
		return fmt.Errorf("%s is a %s, which select cannot choose by", name, typ)
	}
	return nil
}

// ConstantText returns the joined literal text of parts and reports
// whether every part is literal text (no arguments, choices or #).
func ConstantText(parts []Part) (string, bool) {
	var b strings.Builder
	for _, p := range parts {
		t, ok := p.(Text)
		if !ok {
			return "", false
		}
		b.WriteString(string(t))
	}
	return b.String(), true
}

// PluralChoice holds the category keys, exact numeric selectors and offset
// of one plural or selectordinal choice in a message.
type PluralChoice struct {
	Categories []string
	Exact      []float64
	Offset     float64
}

// PluralCases returns the choices of kind (plural or selectordinal) in parts.
func PluralCases(parts []Part, kind string) []PluralChoice {
	var out []PluralChoice
	var walk func([]Part)
	walk = func(parts []Part) {
		for _, part := range parts {
			if ch, ok := part.(Choice); ok {
				if ch.Kind == kind {
					choice := PluralChoice{Offset: ch.Offset}
					for _, c := range ch.Cases {
						if raw, ok := strings.CutPrefix(c.Key, "="); ok {
							if n, err := strconv.ParseFloat(raw, 64); err == nil {
								choice.Exact = append(choice.Exact, n)
							}
						} else {
							choice.Categories = append(choice.Categories, c.Key)
						}
					}
					out = append(out, choice)
				}
				for _, c := range ch.Cases {
					walk(c.Parts)
				}
			}
		}
	}
	walk(parts)
	return out
}
