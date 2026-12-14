// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package app_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/resoltico/pdfconcat/internal/cli"
	exchange "github.com/resoltico/pdfconcat/internal/wire"

	"github.com/resoltico/pdfconcat/internal/app"
)

func TestPlanBytesLabelIsNotAPhysicalInput(t *testing.T) {
	dir := t.TempDir()
	label := filepath.Join(dir, "virtual.json")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r := app.Execute(ctx, app.Request{InspectionWorkers: 1, Operation: app.Check, Input: app.PlanBytes{Data: []byte(`{"version":11,"items":[{"source":"missing.pdf"}]}`), Label: label}, WorkingDir: dir, Report: label})
	if r.Status != "interrupted" || !r.Report.Written || code(r, "report_is_input") {
		t.Fatal(r)
	}
}

func corpusHiddenPriority(t *testing.T, binary string) {
	dir := t.ArtifactDir()
	var items []app.Item
	args := []string{"check"}
	for n := range 21 {
		name := filepath.Join(dir, fmt.Sprintf("ordinary-%02d.pdf", n))
		if err := os.WriteFile(name, []byte("This is not a PDF.\n"), 0600); err != nil {
			t.Fatal(err)
		}
		args = append(args, name)
		items = append(items, app.SourceItem{Path: name, Ref: fmt.Sprintf("argv:%d", n+1)})
	}
	t.Run("late-report", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("needs a POSIX shell to limit the report's file size")
		}
		reports := t.TempDir()
		for _, format := range []string{"json", "text"} {
			t.Run(format, func(t *testing.T) {
				report := filepath.Join(reports, format+".json")
				commandArgs := append(append([]string{}, args...), "--report", report)
				if format == "json" {
					commandArgs = append(commandArgs, "--json")
				}
				// A one-block file size limit makes writing the report fail with
				// EFBIG, an environment fault rather than a destination the user
				// can fix, so the failure outranks the invalid sources. The Go
				// runtime does not die of SIGXFSZ.
				cmd := exec.CommandContext(t.Context(), "/bin/sh", append([]string{"-c", `ulimit -f 1 && exec "$0" "$@"`, binary}, commandArgs...)...)
				cmd.Dir = dir
				var stdout, stderr bytes.Buffer
				cmd.Stdout = &stdout
				cmd.Stderr = &stderr
				err := cmd.Run()
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 1 || format == "json" && stderr.Len() != 0 {
					t.Fatalf("late failed-class exit: %v %s %s", err, &stdout, &stderr)
				}
				if format == "json" {
					var r exchange.Result
					if err = json.Unmarshal(stdout.Bytes(), &r); err != nil {
						t.Fatal(err)
					}
					if r.Status != "failed" || len(r.Diagnostics) != 20 || r.DiagnosticsOmitted != 2 || r.Report.Written {
						t.Fatal(r)
					}
					if r.Diagnostics[0].Code.String() != "report_write_failed" || r.Diagnostics[0].File != report || r.Diagnostics[0].Detail == "" {
						t.Fatal("late report failure or target context was hidden", r)
					}
					// The native cause, without the JSON encoder's wording (#84).
					if detail := r.Diagnostics[0].Detail; strings.Contains(detail, "jsontext") || !strings.Contains(detail, "file too large") {
						t.Fatal("report write detail is not the native cause:", detail)
					}
					for _, d := range r.Diagnostics[1:] {
						if d.Code.String() != "source_not_pdf" {
							t.Fatal("invalid-source peers changed", r)
						}
					}
				} else if !strings.Contains(stdout.String(), "check failed") || !strings.Contains(stderr.String(), "2 more diagnostics") || !strings.Contains(stderr.String(), "report_write_failed") || strings.Contains(stderr.String(), "use --report") {
					t.Fatal(stdout.String())
				}
				if err = os.WriteFile(filepath.Join(t.ArtifactDir(), "stdout"), stdout.Bytes(), 0600); err != nil {
					t.Fatal(err)
				}
			})
		}
		// A read-only report folder is a destination the user can fix, so it
		// joins the invalid sources instead of failing.
		badReport := filepath.Join(corpusReadOnlyDirectory(t), "app.json")
		full := app.Execute(t.Context(), app.Request{InspectionWorkers: 1, Operation: app.Check, Input: app.Items(items), WorkingDir: dir, Report: badReport})
		if len(full.Diagnostics) != 22 || !code(full, "report_unavailable") || full.Status != "invalid" || cli.ExitCode(full.Status) != 2 {
			t.Fatal(full)
		}
		corpusJSON(t, filepath.Join(dir, "full-unavailable.json"), full)
	})
	goodReport := filepath.Join(t.TempDir(), "report.json")
	good := app.Execute(t.Context(), app.Request{InspectionWorkers: 1, Operation: app.Check, Input: app.Items(items), WorkingDir: dir, Report: goodReport})
	if len(good.Diagnostics) != 21 || good.Status != "invalid" || cli.ExitCode(good.Status) != 2 || !good.Report.Written {
		t.Fatal(good)
	}
	data, err := os.ReadFile(goodReport)
	if err != nil {
		t.Fatal(err)
	}
	var saved exchange.Result
	if err = json.Unmarshal(data, &saved); err != nil || len(saved.Diagnostics) != 21 || saved.DiagnosticsOmitted != 0 {
		t.Fatal("complete report lost diagnostics", err)
	}
	positive := exec.CommandContext(t.Context(), binary, append(append([]string{}, args...), "--report", filepath.Join(t.TempDir(), "cli.json"))...)
	raw, err := positive.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 2 {
		t.Fatalf("safe report positive: %v %s", err, raw)
	}
	corpusJSON(t, filepath.Join(dir, "full-invalid.json"), good)
}

func corpusReadOnlyDirectory(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0700); err != nil {
			t.Error(err)
		}
	})
	probe := filepath.Join(dir, "permission-probe")
	if err := os.WriteFile(probe, nil, 0600); err == nil {
		t.Skip("effective permissions allow writing to a read-only directory")
	} else if !os.IsPermission(err) {
		t.Fatalf("unexpected permission probe failure: %v", err)
	}
	return dir
}
