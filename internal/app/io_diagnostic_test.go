// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package app

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/files"
)

func TestIODiagnosticSeparatesPublicTargetFromNativeStagingDetail(t *testing.T) {
	const public = "/chosen/report.json"
	const staged = "/chosen/.report.json.RANDOM-STAGING.tmp"
	for _, cause := range []error{
		&fs.PathError{Op: "open", Path: staged, Err: fs.ErrNotExist},
		&os.LinkError{Op: "rename", Old: staged, New: public, Err: fs.ErrClosed},
	} {
		d := ioDiagnostic(diag.ReportWriteFailed, cause, public)
		if d.File != public || d.Message != "Writing or publishing the report failed." || !strings.Contains(d.Detail, staged) {
			t.Fatalf("public context or native evidence lost: %+v", d)
		}
		if !strings.Contains(d.Detail, "does not exist") && !strings.Contains(d.Detail, "file already closed") {
			t.Fatalf("native cause hidden: %+v", d)
		}
	}
	// A destination the user can fix is invalid input in every role; an
	// unclassified fault stays a failure.
	for code, want := range map[diag.Code]diag.Code{
		diag.OutputPublishFailed: diag.OutputUnavailable,
		diag.OutputWriteFailed:   diag.OutputUnavailable,
		diag.ReportWriteFailed:   diag.ReportUnavailable,
		diag.SourceUnreadable:    diag.SourceInputInvalid,
		diag.PlanUnreadable:      diag.PlanInputInvalid,
		diag.FontUnreadable:      diag.FontInputInvalid,
	} {
		d := ioDiagnostic(code, &fs.PathError{Op: "open", Path: "/chosen", Err: fs.ErrPermission}, "/chosen/x")
		if d.Code != want || d.Message != "Access is denied, or the file or its folder is read-only." || diag.Outcome([]diag.Diagnostic{d}) != "invalid" {
			t.Fatal(code, d)
		}
	}
	if d := ioDiagnostic(diag.OutputPublishFailed, &fs.PathError{Op: "sync", Path: "/chosen", Err: fs.ErrClosed}, "/chosen/packet.pdf"); d.Message != "Publishing the output PDF failed." {
		t.Fatal("unclassified publication error", d)
	}
	if d := ioDiagnostic(diag.PlanUnreadable, errors.New("reader failed"), "<stdin>"); d.File != "" || d.Message != "Cannot read the plan." || d.Detail != "reader failed" {
		t.Fatal(d)
	}
	if d := ioDiagnostic(diag.SourceUnreadable, context.Canceled, "/source.pdf"); d.Code != diag.Interrupted || d.File != "/source.pdf" {
		t.Fatal(d)
	}
}

func TestPublicationDiagnosesLateDestinationCollision(t *testing.T) {
	for _, tc := range []struct {
		name             string
		role             packet.DestinationRole
		overwrite, known bool
		code, failure    diag.Code
	}{
		{"output", packet.OutputDestination, false, true, diag.OutputExists, diag.OutputPublishFailed},
		{"report", packet.ReportDestination, false, true, diag.ReportExists, diag.ReportWriteFailed},
		{"report-unknown-inputs", packet.ReportDestination, true, false, diag.ReportExists, diag.ReportWriteFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "destination")
			facts := packet.DestinationFacts{Role: tc.role, Path: path, InputsKnown: tc.known, Overwrite: tc.overwrite}
			if ds := packet.CheckDestination(facts); len(ds) != 0 {
				t.Fatal(ds)
			}
			staged, err := files.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := staged.Abort(); err != nil {
					t.Error(err)
				}
			})
			if err := os.WriteFile(path, []byte("winner"), 0600); err != nil {
				t.Fatal(err)
			}
			published, err := staged.Commit(packet.MayReplace(tc.role, tc.overwrite, tc.known))
			if published || !errors.Is(err, files.ErrDestinationExists) {
				t.Fatalf("commit = %t, %v", published, err)
			}
			d := publicationDiagnostic(tc.role, path, tc.known, published, err)
			facts.Exists, facts.Regular = true, true
			preflight := packet.CheckDestination(facts)
			if d.Code != tc.code || diag.Outcome([]diag.Diagnostic{d}) != "invalid" || len(preflight) != 1 ||
				preflight[0].Code != d.Code || d.File != path || strings.Contains(d.Remedy, "authorize replacement") {
				t.Fatal(d, preflight)
			}
			if tc.known {
				if !strings.Contains(d.Remedy, "Choose a new path") || !strings.Contains(preflight[0].Remedy, "authorize replacement") {
					t.Fatal(d, preflight)
				}
			} else if d.Message != preflight[0].Message || !strings.Contains(d.Message, "plan inputs are unknown") {
				t.Fatal(d, preflight)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != "winner" {
				t.Fatalf("destination = %q, %v", data, err)
			}
			for _, technical := range []struct {
				published bool
				err       error
			}{{false, fs.ErrClosed}, {false, fs.ErrExist}, {true, fs.ErrExist}} {
				if d := publicationDiagnostic(tc.role, path, tc.known, technical.published, technical.err); d.Code != tc.failure {
					t.Fatal(d)
				}
			}
		})
	}
}
