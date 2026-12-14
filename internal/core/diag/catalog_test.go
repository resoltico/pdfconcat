// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCatalogEntriesAreWholeAndDistinct(t *testing.T) {
	entries := Catalog()
	if len(entries) < 100 {
		t.Fatalf("catalog unexpectedly small: %d", len(entries))
	}
	seen := map[string]string{}
	for _, e := range entries {
		if !messageID.MatchString(e.ID) {
			t.Errorf("identifier %q", e.ID)
		}
		if !strings.HasSuffix(e.Text, ".") || strings.HasSuffix(e.Text, " .") {
			t.Errorf("%s: text is not a whole sentence: %q", e.ID, e.Text)
		}
		if e.Remedy != "" && !strings.HasSuffix(e.Remedy, ".") {
			t.Errorf("%s: remedy is not a whole sentence: %q", e.ID, e.Remedy)
		}
		key := e.Text + "\x00" + e.Remedy
		if other, ok := seen[key]; ok {
			t.Errorf("%s repeats %s", e.ID, other)
		}
		seen[key] = e.ID
	}
}

func TestTemplatesRequireCompletePluralForms(t *testing.T) {
	for _, source := range []string{
		"{n, plural, other {# pages}}",           // missing one: the negative control
		"{n, plural, one {# page}}",              // missing other
		"{n, plural, one {# page} few {# x}}",    // unknown category
		"{n, select, one {a} other {b}}",         // unsupported selector
		"{n, plural, one {{m}} other {# pages}}", // parameter inside a form
		"unbalanced {n",
		"unbalanced }",
	} {
		if _, err := parseTemplate(source, false); err == nil {
			t.Errorf("accepted %q", source)
		}
	}
	if _, err := parseTemplate("{n, plural, one {# page} other {# pages}}", false); err != nil {
		t.Fatal(err)
	}
}

func TestRenderingAgreesInNumberAndFixesLengthPrecision(t *testing.T) {
	m := &Message{id: "test_render", text: mustTemplate("{n, plural, one {# page} other {# pages}} at {width}, quoted '{literal}'."), remedy: mustTemplate("")}
	for _, tc := range []struct {
		n    int64
		want string
	}{{1, "1 page at 2.50 pt, quoted {literal}."}, {5, "5 pages at 2.50 pt, quoted {literal}."}, {0, "0 pages at 2.50 pt, quoted {literal}."}} {
		if got := m.say(Count("n", tc.n), Length("width", 2.5)).text; got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
	if a, b := m.say(Count("n", 1), Length("width", 2.5)), m.say(Count("n", 2), Length("width", 2.5)); a.identity == b.identity {
		t.Fatal("parameter values do not reach identity")
	}
}

func TestMismatchedArgumentsArePanics(t *testing.T) {
	m := &Message{id: "test_args", text: mustTemplate("{name} and {n, plural, one {# x} other {# xs}}."), remedy: mustTemplate("")}
	for name, call := range map[string]func(){
		"missing":       func() { m.say(Text("name", "a")) },
		"extra":         func() { m.say(Text("name", "a"), Count("n", 1), Text("other", "b")) },
		"duplicate":     func() { m.say(Text("name", "a"), Text("name", "b"), Count("n", 1)) },
		"count as text": func() { m.say(Count("name", 1), Count("n", 1)) },
		"plural number": func() { m.say(Text("name", "a"), Number("n", 1)) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: mismatch accepted", name)
				}
			}()
			call()
		}()
	}
}

// TestSayCallsBindTheirTemplateParameters checks statically that every say call
// on a named catalog message binds exactly the parameters its templates use.
func TestSayCallsBindTheirTemplateParameters(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	templates := map[string][]string{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, value := range spec.Values {
				call, ok := value.(*ast.CallExpr)
				if !ok || len(call.Args) != 3 {
					continue
				}
				if fn, ok := call.Fun.(*ast.Ident); !ok || fn.Name != "message" {
					continue
				}
				var params []string
				literal := true
				for _, arg := range call.Args[1:] {
					lit, ok := arg.(*ast.BasicLit)
					if !ok {
						literal = false
						break
					}
					source, err := strconv.Unquote(lit.Value)
					if err != nil {
						t.Fatal(err)
					}
					params = append(params, (&Message{text: mustTemplate(source)}).parameters()...)
				}
				if literal {
					slices.Sort(params)
					templates[spec.Names[i].Name] = slices.Compact(params)
				}
			}
			return true
		})
	}
	checked := 0
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "say" {
				return true
			}
			receiver, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			want, ok := templates[receiver.Name]
			if !ok {
				return true
			}
			var got []string
			for _, arg := range call.Args {
				bind, ok := arg.(*ast.CallExpr)
				if !ok || len(bind.Args) != 2 {
					return true
				}
				name, ok := bind.Args[0].(*ast.BasicLit)
				if !ok {
					return true
				}
				value, _ := strconv.Unquote(name.Value)
				got = append(got, value)
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("%s: %s.say binds %v, template uses %v", fset.Position(call.Pos()), receiver.Name, got, want)
			}
			checked++
			return true
		})
	}
	if checked < 50 {
		t.Fatalf("static check reached only %d say calls", checked)
	}
}

// commandLineSyntax matches an option or a pdfconcat command line, which only
// the command-line interface may word.
var commandLineSyntax = regexp.MustCompile(`(^|[\s"'(])--?[a-z]|\bpdfconcat [a-z]`)

// The core's wording is shared by every interface, so it names capabilities,
// never one interface's syntax.
func TestCatalogNamesNoCommandLineSyntax(t *testing.T) {
	for _, bad := range []string{"use --overwrite to replace.", "run pdfconcat check --plan FILE.", "Pass -o."} {
		if !commandLineSyntax.MatchString(bad) {
			t.Fatalf("guard misses %q", bad)
		}
	}
	for _, e := range Catalog() {
		for _, text := range []string{e.Text, e.Remedy} {
			if commandLineSyntax.MatchString(text) {
				t.Errorf("%s names command-line syntax: %q", e.ID, text)
			}
		}
	}
}
