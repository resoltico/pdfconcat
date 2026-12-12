// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package app_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/resoltico/pdfconcat/internal/app"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

// TestUserPathCausesAreInvalidInEveryRole proves the exit class: a path the
// user can correct selects status invalid (exit 2), whatever its role.
func TestUserPathCausesAreInvalidInEveryRole(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.pdf")
	if err := pdffixture.Plain("SOURCE").WriteFile(source); err != nil {
		t.Fatal(err)
	}
	plan := func(t *testing.T, recipe map[string]any) app.Input {
		return app.PlanFile{Path: packetPlan(t, dir, recipe)}
	}
	items := app.Items{app.SourceItem{Path: "source.pdf", Ref: "item"}}
	type request struct {
		input          func(*testing.T) app.Input
		output, report string
	}
	cases := map[string]struct {
		request
		code diag.Code
	}{
		"missing source":   {request{input: func(*testing.T) app.Input { return app.Items{app.SourceItem{Path: "absent.pdf", Ref: "item"}} }, output: "out.pdf"}, diag.SourceInputInvalid},
		"directory source": {request{input: func(*testing.T) app.Input { return app.Items{app.SourceItem{Path: ".", Ref: "item"}} }, output: "out.pdf"}, diag.SourceInputInvalid},
		"missing plan":     {request{input: func(*testing.T) app.Input { return app.PlanFile{Path: "absent.json"} }}, diag.PlanInputInvalid},
		"missing font": {request{input: func(t *testing.T) app.Input {
			page := map[string]any{"size": "A4", "text": map[string]any{"value": "x", "font": map[string]any{"file": "absent.ttf"}}}
			return plan(t, map[string]any{"version": 11, "output": "out.pdf", "items": []any{map[string]any{"page": page}}})
		}}, diag.FontInputInvalid},
		"output parent": {request{input: func(*testing.T) app.Input { return items }, output: filepath.Join("absent", "out.pdf")}, diag.OutputParentInvalid},
		"report parent": {request{input: func(*testing.T) app.Input { return items }, output: "out.pdf", report: filepath.Join("absent", "r.json")}, diag.ReportParentInvalid},
	}
	if runtime.GOOS == "windows" {
		cases["source grammar"] = struct {
			request
			code diag.Code
		}{request{input: func(*testing.T) app.Input { return app.Items{app.SourceItem{Path: "q?.pdf", Ref: "item"}} }, output: "out.pdf"}, diag.PathInvalid}
		cases["output stream"] = struct {
			request
			code diag.Code
		}{request{input: func(*testing.T) app.Input { return items }, output: "ads.pdf:stream"}, diag.PathInvalid}
		cases["output altered"] = struct {
			request
			code diag.Code
		}{request{input: func(*testing.T) app.Input { return items }, output: "trail. "}, diag.PathInvalid}
		cases["report reserved"] = struct {
			request
			code diag.Code
		}{request{input: func(*testing.T) app.Input { return items }, output: "out.pdf", report: "NUL.json"}, diag.PathInvalid}
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			report := tc.report
			if report != "" {
				report = filepath.Join(dir, report)
			}
			output := tc.output
			if output != "" {
				output = filepath.Join(dir, output)
			}
			r := app.Execute(t.Context(), app.Request{InspectionWorkers: 1, Operation: app.Build, Input: tc.input(t), WorkingDir: dir, Output: output, Report: report})
			if r.Status != "invalid" || r.Output != nil && r.Output.Published {
				t.Fatalf("status %s: %+v", r.Status, r.Diagnostics)
			}
			found := false
			for _, d := range r.Diagnostics {
				found = found || d.Code == tc.code
			}
			if !found {
				t.Fatalf("want %s: %+v", tc.code, r.Diagnostics)
			}
			if _, err := os.Stat(filepath.Join(dir, "out.pdf")); err == nil {
				t.Fatal("published despite refusal")
			}
		})
	}
}
