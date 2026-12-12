// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package main

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/oracle"
	exchange "github.com/resoltico/pdfconcat/internal/wire"
)

func TestChromeAsideAdmission(t *testing.T) {
	for _, tc := range []struct {
		name             string
		object, emphasis int
		accepted         bool
	}{
		{"minimal", 11, 0, true},
		{"block", 17, 2, true},
		{"inline", 11, 0, false},
		{"inline-shadow-map", 18, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, err := filepath.Abs(filepath.Join("testdata", "chrome-aside", tc.name+".pdf"))
			if err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "packet.pdf")
			sentinel := []byte("existing destination")
			if err := os.WriteFile(target, sentinel, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, operation := range []string{"check", "build"} {
				args := []string{operation, source}
				if operation == "build" {
					args = append(args, "-o", target, "--overwrite")
				}
				result, exit, _ := invokeJSON(t, args, "")
				if tc.accepted {
					assertChromeAsideFinding(t, result, exit, tc.object, tc.emphasis, 1)
					continue
				}
				if exit != 2 || result.Status != "invalid" || len(result.Diagnostics) != 1 {
					t.Fatalf("inline aside: %d %v", exit, result.Diagnostics)
				}
				finding := result.Diagnostics[0]
				if finding.Code != diag.SourceInvalid || finding.PDFLocation == nil || finding.PDFLocation.Object != tc.object ||
					finding.PDFLocation.Path != "StructTreeRoot.K.S" || !strings.Contains(finding.Detail, "ordinary grouping parent") {
					t.Fatalf("inline aside diagnostic: %+v", finding)
				}
				if data, err := os.ReadFile(target); err != nil || !bytes.Equal(data, sentinel) {
					t.Fatalf("inline refusal changed the destination: %v", err)
				}
			}
			if !tc.accepted {
				return
			}
			t.Run("independent rendered fidelity", func(t *testing.T) {
				checkChromeAsideFidelity(t, source, target)
			})
			if tc.name == "block" {
				testChromeAsideRepeatedAndFitted(t, source, tc.object, tc.emphasis)
			}
		})
	}
}

func assertChromeAsideFinding(t *testing.T, result exchange.Result, exit, object, emphasis, occurrences int) {
	t.Helper()
	if exit != 0 || result.Status != "ok" {
		t.Fatalf("aside: %d %v", exit, result.Diagnostics)
	}
	asides, existingEmphasis := 0, 0
	for _, finding := range result.Diagnostics {
		switch finding.Code {
		case diag.SourceStructureAsideNormalized:
			asides++
			if finding.PDFLocation == nil || finding.PDFLocation.Object != object || finding.PDFLocation.Path != "StructTreeRoot.K.S" ||
				!strings.Contains(finding.Message, "distinct aside role was lost") || len(finding.Items) != occurrences {
				t.Fatalf("aside warning: %+v", finding)
			}
		case diag.SourceStructureEmphasisNormalized:
			existingEmphasis += finding.Occurrences
		}
	}
	if asides != 1 || existingEmphasis != emphasis {
		t.Fatalf("unexpected structure findings: %v", result.Diagnostics)
	}
}

func testChromeAsideRepeatedAndFitted(t *testing.T, source string, object, emphasis int) {
	t.Helper()
	item := map[string]any{"source": filepath.Base(source), "pages": [][2]int{{1, 1}}}
	plan, err := json.Marshal(map[string]any{"version": 11, "items": []any{item, item}})
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "repeated.pdf")
	for _, operation := range []string{"check", "build"} {
		args := []string{operation, "--plan", "-", "--base-dir", filepath.Dir(source), "--fit-to", "A4"}
		if operation == "build" {
			args = append(args, "-o", target)
		}
		result, exit, _ := invokeJSON(t, args, string(plan))
		assertChromeAsideFinding(t, result, exit, object, emphasis, 2)
		if result.Pages == nil || result.Pages.Total == nil || *result.Pages.Total != 2 {
			t.Fatalf("wrong number of fitted pages: %v", result.Pages)
		}
	}
}

func checkChromeAsideFidelity(t *testing.T, source, output string) {
	t.Helper()
	tools := oracle.RequireTools(t)
	if err := tools.Check(output); err != nil {
		t.Fatal(err)
	}
	for _, reader := range []struct {
		command       string
		before, after []string
	}{
		{tools.PDFToText, []string{"-layout", source, "-"}, []string{"-layout", output, "-"}},
		{tools.PDFToPPM, []string{"-r", "72", "-singlefile", source}, []string{"-r", "72", "-singlefile", output}},
	} {
		before, err := exec.CommandContext(t.Context(), reader.command, reader.before...).Output()
		if err != nil {
			t.Fatal(err)
		}
		after, err := exec.CommandContext(t.Context(), reader.command, reader.after...).Output()
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("%s changed the visible result: %v", filepath.Base(reader.command), err)
		}
	}
}
