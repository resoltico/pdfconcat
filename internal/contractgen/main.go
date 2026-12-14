// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

// Command contractgen regenerates checked-in semantic schema/reference fragments.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/resoltico/pdfconcat/internal/cli"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/plan"
)

// Encode class members as JSON escapes so regex engines receive literal code
// points. Encode supplementary characters as JSON surrogate pairs.
func unicodeClass(contains func(rune) bool, negate bool) json.RawMessage {
	var b strings.Builder
	b.WriteString(`"[`)
	if negate {
		b.WriteByte('^')
	}
	write := func(r rune) {
		if r <= 0xffff {
			fmt.Fprintf(&b, "\\u%04x", r)
		} else {
			high, low := utf16.EncodeRune(r)
			fmt.Fprintf(&b, "\\u%04x\\u%04x", high, low)
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !contains(r) {
			continue
		}
		first := r
		for r < unicode.MaxRune && contains(r+1) {
			r++
		}
		write(first)
		if r != first {
			b.WriteByte('-')
			write(r)
		}
	}
	b.WriteString(`]"`)
	return json.RawMessage(b.String())
}

func schema(data []byte, values map[string]any) ([]byte, error) {
	var document map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&document); err != nil {
		return nil, err
	}
	for path, value := range values {
		parts := strings.Split(path, "/")
		node := any(document)
		for _, part := range parts[:len(parts)-1] {
			switch n := node.(type) {
			case map[string]any:
				node = n[part]
			case []any:
				var i int
				if _, err := fmt.Sscan(part, &i); err != nil {
					return nil, err
				}
				node = n[i]
			}
		}
		m, ok := node.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("missing schema owner path %s", path)
		}
		m[parts[len(parts)-1]] = value
	}
	return json.MarshalIndent(document, "", "  ")
}
func generated(root string) (map[string][]byte, error) {
	products := map[string][]byte{}
	path := "internal/plan/plan.schema.json"
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return nil, err
	}
	values := map[string]any{
		"$defs/page/properties/text/properties/anchor/enum":   packet.Anchor("").Values(),
		"$defs/page/properties/text/properties/align/enum":    packet.Align("").Values(),
		"$defs/page/properties/text/properties/wrap/enum":     packet.Wrap("").Values(),
		"$defs/page/properties/text/properties/overflow/enum": packet.Overflow("").Values(),
	}
	values["properties/version/const"] = plan.Version
	values["$defs/paperName/pattern"] = packet.PaperNamePattern()
	values["$defs/paperName/description"] = packet.PaperNamesDescription()
	values["properties/"+packet.SignaturePolicyMember+"/enum"] = packet.SignaturesRefuse.Values()
	values["properties/"+packet.SignaturePolicyMember+"/default"] = packet.SignaturesRefuse
	values["properties/"+packet.SignaturePolicyMember+"/description"] = packet.SignaturesDescription()
	values["properties/optional_content/enum"] = packet.OptionalContentRefuse.Values()
	values["properties/optional_content/default"] = packet.OptionalContentRefuse
	values["properties/optional_content/description"] = packet.OptionalContentDescription()
	values["properties/fitting/description"] = strings.Join([]string{
		packet.FittingDescription(), packet.FittingNavigationDescription(),
		packet.FittingAppearanceDescription(), packet.FittingHitAreaDescription(),
	}, " ")
	values["properties/fitting/properties/tolerance/default"] = packet.DefaultFitTolerance
	values["properties/fitting/properties/tolerance/description"] = packet.FitToleranceDescription()
	numbers := packet.DefaultPageNumbers()
	values["properties/page_numbers/properties/mode/default"] = numbers.Mode
	values["properties/page_numbers/properties/position/default"] = numbers.Position
	values["properties/page_numbers/properties/size/default"] = numbers.Size
	values["properties/page_numbers/properties/start/default"] = numbers.Start
	values["properties/page_numbers/properties/kinds/default"] = numbers.Kinds
	values["properties/page_numbers/properties/start/maximum"] = packet.MaxPageIndex
	values["properties/timestamp/maximum"] = packet.MaxTimestamp
	values["$defs/items/items/oneOf/0/properties/pages/maxItems"] = packet.MaxSelectionPairs
	values["$defs/items/items/oneOf/1/properties/count/maximum"] = packet.MaxGeneratedPages
	for _, field := range []string{"title", "author", "subject", "language"} {
		values["properties/metadata/properties/"+field+"/maxLength"] = packet.MaxAuthoredFieldRunes
	}
	values["$defs/title/maxLength"] = packet.MaxAuthoredFieldRunes
	values["$defs/title/allOf/0/pattern"] = unicodeClass(packet.TitleRuneWhitespace, true)
	values["$defs/title/allOf/1/not/pattern"] = unicodeClass(packet.TitleRuneForbidden, false)
	values["$defs/page/properties/text/properties/value/maxLength"] = packet.MaxAuthoredFieldRunes
	for _, kind := range []string{"length", "nonnegativeLength", "positiveLength"} {
		values["$defs/"+kind+"/oneOf/0/maximum"] = packet.MaxSide
	}
	products[path], err = schema(data, values)
	if err != nil {
		return nil, err
	}
	products[path] = append(products[path], '\n')
	path = "docs/CLI.md"
	data, err = os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return nil, err
	}
	const start = "<!-- BEGIN GENERATED DIAGNOSTICS -->"
	const end = "<!-- END GENERATED DIAGNOSTICS -->"
	before, rest, ok := strings.Cut(string(data), start)
	if !ok {
		return nil, errors.New("missing diagnostics marker")
	}
	_, after, ok := strings.Cut(rest, end)
	if !ok {
		return nil, errors.New("missing diagnostics end")
	}
	var table strings.Builder
	table.WriteString("\n| Code | Severity | Class | Meaning |\n| --- | --- | --- | --- |\n")
	for _, entry := range append(diag.Entries(), cli.InvocationEntries()...) {
		d := entry.Definition
		class := string(d.Class)
		if class == "" {
			class = "—"
		}
		fmt.Fprintf(&table, "| `%s` | %s | %s | %s |\n", entry.Code, d.Severity, class, strings.ReplaceAll(d.Description, "|", " / "))
	}
	document := before + start + table.String() + end + after
	before, rest, ok = strings.Cut(document, messagesStart)
	if !ok {
		return nil, errors.New("missing messages marker")
	}
	_, after, ok = strings.Cut(rest, messagesEnd)
	if !ok {
		return nil, errors.New("missing messages end")
	}
	var messages strings.Builder
	messages.WriteString("\n| Message | Remedy |\n| --- | --- |\n")
	for _, entry := range diag.Catalog() {
		fmt.Fprintf(&messages, "| %s | %s |\n", markdownCell(entry.Text), markdownCell(entry.Remedy))
	}
	products[path] = []byte(before + messagesStart + messages.String() + messagesEnd + after)
	return products, nil
}

const (
	messagesStart = "<!-- BEGIN GENERATED MESSAGES -->"
	messagesEnd   = "<!-- END GENERATED MESSAGES -->"
)

// markdownCell keeps catalog text inside one table cell; an empty remedy is a dash.
func markdownCell(text string) string {
	if text == "" {
		return "—"
	}
	return strings.NewReplacer("|", "\\|", "\n", " ").Replace(text)
}

func run(root string, check bool) error {
	products, err := generated(root)
	if err != nil {
		return err
	}
	for path, data := range products {
		full := filepath.Join(root, path)
		if check {
			old, err := os.ReadFile(full)
			if err != nil {
				return err
			}
			if !bytes.Equal(old, data) {
				return fmt.Errorf("stale generated artifact: %s; run go generate ./internal/plan", path)
			}
		} else if err := os.WriteFile(full, data, 0644); err != nil {
			return err
		}
	}
	return nil
}
func main() {
	root := flag.String("root", ".", "repository root")
	check := flag.Bool("check", false, "refuse stale artifacts")
	flag.Parse()
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
