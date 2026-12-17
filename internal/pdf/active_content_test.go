// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf_test

import (
	"path/filepath"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/resoltico/pdfconcat/internal/app"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

// TestActionsThatRunCodeAreRemovedWithLocatedWarnings covers a Launch link with
// a mixed Next array, page and widget scripts, a chain of more scripts than
// the PDF has xref entries, and an outline Launch action. Safe single
// successors stay, including the URI at the end of the long chain.
func TestActionsThatRunCodeAreRemovedWithLocatedWarnings(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "active.pdf")
	if err := pdffixture.ActiveContent("ACTIVE").WriteFile(source); err != nil {
		t.Fatal(err)
	}
	var located []diag.PDFLocation
	for _, op := range []app.Operation{app.Check, app.Build} {
		r := app.Execute(t.Context(), app.Request{Operation: op, WorkingDir: dir, InspectionWorkers: 1, Overwrite: true,
			Output: filepath.Join(dir, "packet.pdf"), Input: app.Declared{Declaration: packet.Declaration{Items: []packet.Item{&packet.SourceItem{Path: source}}}}})
		if r.Status != "ok" {
			t.Fatalf("%s: %+v", op, r.Diagnostics)
		}
		var found []diag.PDFLocation
		for _, d := range r.Diagnostics {
			if d.Code == diag.SourceActiveContentRemoved {
				if d.PDFLocation == nil || d.File != source {
					t.Fatalf("%s: unlocated removal %+v", op, d)
				}
				found = append(found, *d.PDFLocation)
			}
		}
		if len(found) != 24 {
			t.Fatalf("%s: want 24 located removals, got %d: %+v", op, len(found), r.Diagnostics)
		}
		if located == nil {
			located = found
		} else if len(located) != len(found) {
			t.Fatalf("check and build disagree: %v %v", located, found)
		}
	}
	out := filepath.Join(dir, "packet.pdf")
	qpdfCheck(t, out)
	s, err := api.ReadContextFile(t.Context(), out)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[types.Name]int{}
	chained := false
	links := 0
	for _, entry := range s.Table {
		if entry == nil || entry.Free {
			continue
		}
		for _, d := range dictionaries(entry.Object) {
			if d["Subtype"] == types.Name("Link") {
				links++
			}
			kind, _ := d["S"].(types.Name)
			kinds[kind]++
			if kind == "GoTo" && d["Next"] != nil {
				next, err := s.DereferenceDict(d["Next"])
				if err != nil {
					t.Fatal(err)
				}
				chained = chained || next["S"] == types.Name("URI")
			}
		}
	}
	if kinds["JavaScript"] != 0 || kinds["Launch"] != 0 {
		t.Fatalf("code-running actions survived: %v", kinds)
	}
	if kinds["GoTo"] != 2 || kinds["URI"] != 1 || !chained || links != 1 {
		t.Fatalf("unexpected retained navigation: actions=%v chained=%t links=%d", kinds, chained, links)
	}
}

// dictionaries lists an object's dictionaries, including nested direct ones.
func dictionaries(o types.Object) []types.Dict {
	switch v := o.(type) {
	case types.Dict:
		out := []types.Dict{v}
		for _, child := range v {
			out = append(out, dictionaries(child)...)
		}
		return out
	case types.StreamDict:
		return dictionaries(v.Dict)
	case types.Array:
		var out []types.Dict
		for _, child := range v {
			out = append(out, dictionaries(child)...)
		}
		return out
	default:
		return nil
	}
}
