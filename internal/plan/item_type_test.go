// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package plan_test

import (
	"encoding/json/v2"
	"strings"
	"testing"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/files"
	"github.com/resoltico/pdfconcat/internal/plan"
)

func TestInvalidItemTypeExplainsShapesAtExactLocation(t *testing.T) {
	for _, scope := range []struct {
		name, prefix, suffix, pointer string
		column                        int
	}{
		{"root", "{\"version\":11,\"items\":[\n  ", "]}", "/items/0", 3},
		{"nested", "{\"version\":11,\"items\":[{\"title\":\"Section\",\"items\":[\n\t", "]}]}", "/items/0/items/0", 2},
	} {
		for _, value := range []string{`"source.pdf"`, `7`, `true`, `false`, `[]`} {
			for _, bom := range []string{"", "\ufeff"} {
				t.Run(scope.name+value+bom, func(t *testing.T) {
					prefix := bom + scope.prefix
					_, ds := plan.Decode([]byte(prefix+value+scope.suffix), "packet.json", t.TempDir(), files.Path)
					if len(ds) != 1 || ds[0].Code != diag.PlanType {
						t.Fatalf("wrong item type: %+v", ds)
					}
					d := ds[0]
					if d.Location == nil || d.Location.Ref != scope.pointer || d.Location.Offset != int64(len(prefix)) || d.Location.Line != 2 || d.Location.Column != scope.column || d.File != "packet.json" || len(d.Items) != 1 || d.Items[0] != scope.pointer {
						t.Fatalf("item location changed: %+v", d)
					}
					for _, want := range []string{"source object", "page object", "contents object", "group object", `{"source":"source.pdf"}`} {
						if !strings.Contains(d.Message+" "+d.Remedy, want) {
							t.Fatalf("missing %q in item guidance: %q", want, d.Message)
						}
					}
				})
			}
		}
	}
}

func TestItemBoundaryRetainsNullSyntaxAndMemberErrors(t *testing.T) {
	for _, tc := range []struct {
		input   string
		code    diag.Code
		pointer string
	}{
		{`{"version":11,"items":[null]}`, diag.PlanNull, "/items/0"},
		{`{"version":11,"items":[{"title":"Section","items":[null]}]}`, diag.PlanNull, "/items/0/items/0"},
		{`{"version":11,"items":["unterminated]}`, diag.PlanSyntax, "/items/0"},
		{`{"version":11,"items":[tru]}`, diag.PlanSyntax, "/items/0"},
		{`{"version":11,"items":[nul]}`, diag.PlanSyntax, "/items/0"},
		{`{"version":11,"items":[1e]}`, diag.PlanSyntax, "/items/0"},
		{`{"version":11,"items":[{"source":7}]}`, diag.PlanType, "/items/0/source"},
		{`{"version":11,"items":[{"page":false}]}`, diag.PlanType, "/items/0/page"},
		{`{"version":11,"items":[{}]}`, diag.PlanItemShape, "/items/0"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			_, ds := plan.Decode([]byte(tc.input), "packet.json", t.TempDir(), files.Path)
			if len(ds) != 1 || ds[0].Code != tc.code || ds[0].Location.Ref != tc.pointer {
				t.Fatalf("fault semantics changed: %+v", ds)
			}
			if strings.Contains(ds[0].Message, `{"source":"source.pdf"}`) {
				t.Fatalf("item-type advice obscured a different fault: %+v", ds)
			}
		})
	}
}

func TestCurrentItemShapesRemainAccepted(t *testing.T) {
	input := `{"version":11,"items":[{"source":"source.pdf"},{"page":{"size":"A4"}},{"contents":{}},{"title":"Section","items":[{"source":"appendix.pdf"}]}]}`
	j, ds := plan.Decode([]byte(input), "packet.json", t.TempDir(), files.Path)
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	leaves, sections := j.Leaves(), j.Sections()
	if len(j.Items()) != 4 || len(leaves) != 4 || len(sections) != 1 || leaves[0].Kind != "source" || leaves[1].Kind != "page" || leaves[2].Kind != "contents" || itemAs[*packet.GroupItem](t, j.Items()[3]).Title != "Section" {
		t.Fatalf("current item shapes changed: %+v", j)
	}
	var instance any
	if err := json.Unmarshal([]byte(input), &instance); err != nil {
		t.Fatal(err)
	}
	if err := compileSchema(t).Validate(instance); err != nil {
		t.Fatal(err)
	}
}
