// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The message catalog is the single owner of product wording. Each message has
// a stable identifier, a whole-sentence template with named parameters and an
// optional remedy with the same grammar. A finding's identity is the message
// identifier plus its typed parameter values, never rendered text.
//
// Template grammar (English is the source language):
//
//	{name}                                    a parameter of any kind except Count
//	{name, plural, one {...} other {...}}     a Count; # renders the number
//
// Both plural categories of English (one, other) are required. As in ICU
// MessageFormat, an apostrophe directly before a brace starts quoted literal
// text that ends at the next apostrophe: '{"source":"a.pdf"}' renders verbatim.

// Message is one catalog entry.
type Message struct {
	id           string
	text, remedy template
}

// CatalogEntry is the published form of one catalog message.
type CatalogEntry struct {
	ID, Text, Remedy string
}

var catalog []*Message

var messageID = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// message registers a catalog entry. Malformed entries are programming errors.
func message(id, text, remedy string) *Message {
	if !messageID.MatchString(id) {
		panic("invalid message identifier: " + id)
	}
	for _, m := range catalog {
		if m.id == id {
			panic("duplicate message identifier: " + id)
		}
	}
	m := &Message{id: id, text: mustTemplate(text), remedy: mustTemplate(remedy)}
	if len(m.text.parts) == 0 {
		panic("empty message: " + id)
	}
	catalog = append(catalog, m)
	return m
}

// fixed registers a message without parameters and returns its constructor.
func fixed(id, text, remedy string) func() Explanation {
	m := message(id, text, remedy)
	if len(m.parameters()) > 0 {
		panic("fixed message has parameters: " + id)
	}
	return func() Explanation { return m.say() }
}

// Catalog returns the registered messages in registration order.
func Catalog() []CatalogEntry {
	entries := make([]CatalogEntry, len(catalog))
	for i, m := range catalog {
		entries[i] = CatalogEntry{ID: m.id, Text: m.text.source, Remedy: m.remedy.source}
	}
	return entries
}

type argKind uint8

const (
	textKind   argKind = iota + 1 // verbatim text
	countKind                     // a quantity with plural agreement
	numberKind                    // an identifying integer such as an object or page number
	lengthKind                    // a length in PDF points
)

// Arg is one named, typed message parameter.
type Arg struct {
	name  string
	kind  argKind
	text  string
	whole int64
	real  float64
}

// Text binds verbatim text, such as a name or a path.
func Text(name, value string) Arg {
	return Arg{name: name, kind: textKind, text: strings.ToValidUTF8(value, "�")}
}

// Count binds a quantity; templates must give it plural forms.
func Count(name string, value int64) Arg { return Arg{name: name, kind: countKind, whole: value} }

// Number binds an identifying integer that takes no plural agreement.
func Number(name string, value int64) Arg { return Arg{name: name, kind: numberKind, whole: value} }

// Length binds a length in points, rendered with two decimals and its unit.
func Length(name string, points float64) Arg { return Arg{name: name, kind: lengthKind, real: points} }

func (a Arg) render() string {
	switch a.kind {
	case textKind:
		return a.text
	case countKind, numberKind:
		return strconv.FormatInt(a.whole, 10)
	case lengthKind:
		return strconv.FormatFloat(a.real, 'f', 2, 64) + " pt"
	default:
		panic("unbound message argument: " + a.name)
	}
}

// identity encodes the parameter's name, kind and canonical value.
func (a Arg) identity(w interface{ Write([]byte) (int, error) }) {
	var b [8]byte
	field := func(data []byte) {
		binary.BigEndian.PutUint64(b[:], uint64(len(data)))
		_, _ = w.Write(b[:])
		_, _ = w.Write(data)
	}
	field([]byte(a.name))
	field([]byte{byte(a.kind)})
	switch a.kind {
	case textKind:
		field([]byte(a.text))
	case countKind, numberKind:
		field(strconv.AppendInt(nil, a.whole, 10))
	case lengthKind:
		field(binary.BigEndian.AppendUint64(nil, math.Float64bits(a.real)))
	}
}

// say renders the message. Arguments must bind exactly the template's
// parameters; a mismatch is a programming error caught by the catalog tests.
func (m *Message) say(args ...Arg) Explanation {
	bound := make(map[string]Arg, len(args))
	for _, a := range args {
		if _, dup := bound[a.name]; dup {
			panic(fmt.Sprintf("message %s: parameter %s bound twice", m.id, a.name))
		}
		bound[a.name] = a
	}
	want := m.parameters()
	if len(want) != len(bound) {
		panic(fmt.Sprintf("message %s: parameters %v, arguments %d", m.id, want, len(bound)))
	}
	hash := sha256.New()
	for _, name := range want {
		a, ok := bound[name]
		if !ok {
			panic(fmt.Sprintf("message %s: parameter %s is unbound", m.id, name))
		}
		a.identity(hash)
	}
	var fingerprint [32]byte
	copy(fingerprint[:], hash.Sum(nil))
	return Explanation{
		text:     m.text.render(m.id, bound),
		remedy:   m.remedy.render(m.id, bound),
		identity: FindingIdentity{Kind: m.id, Parameters: fingerprint},
	}
}

// parameters lists the sorted parameter names of the text and remedy.
func (m *Message) parameters() []string {
	var names []string
	for _, t := range []template{m.text, m.remedy} {
		for _, p := range t.parts {
			if p.name != "" && !slices.Contains(names, p.name) {
				names = append(names, p.name)
			}
		}
	}
	slices.Sort(names)
	return names
}

type template struct {
	source string
	parts  []templatePart
}

// templatePart is literal text, a plain parameter, or a plural selection.
type templatePart struct {
	literal     string
	name        string
	one, other  *template
	countMarker bool // # inside a plural form
}

func mustTemplate(source string) template {
	t, err := parseTemplate(source, false)
	if err != nil {
		panic(fmt.Sprintf("template %q: %v", source, err))
	}
	return t
}

func parseTemplate(source string, inPlural bool) (template, error) {
	t := template{source: source}
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			t.parts = append(t.parts, templatePart{literal: literal.String()})
			literal.Reset()
		}
	}
	for i := 0; i < len(source); i++ {
		switch c := source[i]; c {
		case '\'':
			end := quotedEnd(source, i)
			if end < 0 {
				literal.WriteByte(c)
				continue
			}
			literal.WriteString(source[i+1 : end])
			i = end
		case '}':
			return template{}, errors.New("unmatched }")
		case '#':
			if !inPlural {
				literal.WriteByte(c)
				continue
			}
			flush()
			t.parts = append(t.parts, templatePart{countMarker: true})
		case '{':
			end := closingBrace(source, i)
			if end < 0 {
				return template{}, errors.New("unclosed {")
			}
			flush()
			part, err := parsePlaceholder(source[i+1 : end])
			if err != nil {
				return template{}, err
			}
			t.parts = append(t.parts, part)
			i = end
		default:
			literal.WriteByte(c)
		}
	}
	flush()
	return t, nil
}

// quotedEnd returns the closing apostrophe of a quoted literal starting at
// open, or -1 when the apostrophe is ordinary text.
func quotedEnd(s string, open int) int {
	if open+1 >= len(s) || s[open+1] != '{' && s[open+1] != '}' {
		return -1
	}
	if end := strings.IndexByte(s[open+1:], '\''); end >= 0 {
		return open + 1 + end
	}
	return -1
}

func closingBrace(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		if end := quotedEnd(s, i); s[i] == '\'' && end >= 0 {
			i = end
			continue
		}
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

var parameterName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func parsePlaceholder(body string) (templatePart, error) {
	name, rest, plural := strings.Cut(body, ",")
	name = strings.TrimSpace(name)
	if !parameterName.MatchString(name) {
		return templatePart{}, fmt.Errorf("invalid parameter name %q", name)
	}
	if !plural {
		return templatePart{name: name}, nil
	}
	kind, forms, ok := strings.Cut(rest, ",")
	if !ok || strings.TrimSpace(kind) != "plural" {
		return templatePart{}, fmt.Errorf("parameter %s: only plural selection is supported", name)
	}
	part := templatePart{name: name}
	forms = strings.TrimSpace(forms)
	for forms != "" {
		category, after, ok := strings.Cut(forms, "{")
		if !ok {
			return templatePart{}, fmt.Errorf("parameter %s: malformed plural forms", name)
		}
		end := closingBrace(forms, len(category))
		if end < 0 {
			return templatePart{}, fmt.Errorf("parameter %s: unclosed plural form", name)
		}
		form, err := parseTemplate(after[:end-len(category)-1], true)
		if err != nil {
			return templatePart{}, err
		}
		for _, p := range form.parts {
			if p.name != "" {
				return templatePart{}, fmt.Errorf("parameter %s: plural forms take only # and text", name)
			}
		}
		switch strings.TrimSpace(category) {
		case "one":
			part.one = &form
		case "other":
			part.other = &form
		default:
			return templatePart{}, fmt.Errorf("parameter %s: unknown plural category %q", name, strings.TrimSpace(category))
		}
		forms = strings.TrimSpace(forms[end+1:])
	}
	if part.one == nil || part.other == nil {
		return templatePart{}, fmt.Errorf("parameter %s: plural selection needs one and other forms", name)
	}
	return part, nil
}

func (t template) render(id string, args map[string]Arg) string {
	var b strings.Builder
	for _, p := range t.parts {
		switch {
		case p.name == "":
			b.WriteString(p.literal)
		case p.one != nil:
			a := args[p.name]
			if a.kind != countKind {
				panic(fmt.Sprintf("message %s: plural parameter %s needs a Count", id, p.name))
			}
			form := p.other
			if a.whole == 1 { // English: one for the integer 1, other otherwise.
				form = p.one
			}
			for _, fp := range form.parts {
				if fp.countMarker {
					b.WriteString(a.render())
				} else {
					b.WriteString(fp.literal)
				}
			}
		default:
			a := args[p.name]
			if a.kind == countKind {
				panic(fmt.Sprintf("message %s: Count %s needs plural forms", id, p.name))
			}
			b.WriteString(a.render())
		}
	}
	return b.String()
}

// combine joins whole-sentence explanations into one finding: texts and
// remedies are concatenated sentences, and the identity covers every part.
func combine(parts ...Explanation) Explanation {
	var texts, remedies []string
	hash := sha256.New()
	for _, part := range parts {
		texts = append(texts, part.text)
		if part.remedy != "" {
			remedies = append(remedies, part.remedy)
		}
		Text("", part.identity.Kind).identity(hash)
		Text("", string(part.identity.Parameters[:])).identity(hash)
	}
	e := Explanation{text: strings.Join(texts, " "), remedy: strings.Join(remedies, " ")}
	e.identity.Kind = parts[0].identity.Kind
	copy(e.identity.Parameters[:], hash.Sum(nil))
	return e
}

// sameCause gives wording variants of one cause a shared identity kind, such
// as sentences that also name the stage which established the cause.
func (e Explanation) sameCause(kind string) Explanation {
	e.identity.Kind = kind
	return e
}
