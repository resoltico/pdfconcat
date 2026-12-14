// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package oracle

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func TestQPDFVersionRequirement(t *testing.T) {
	for _, version := range []string{"12.4.2", "12.4.3", "12.4.10", "12.5.0", "13.0.0"} {
		t.Run(version, func(t *testing.T) {
			if err := checkQPDFVersion("qpdf version " + version + "\nRun qpdf --copyright to see copyright and license information.\n"); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, output := range []string{
		"qpdf version 11.9.0", "qpdf version 12.4.1", "qpdf version 12.3.99",
		"", "other version 12.4.2", "qpdf version", "qpdf version 12.4",
		"qpdf version 12.4.2-dev", "qpdf version 12.4.2.1", "qpdf version -12.4.2",
		"qpdf version 12.+4.2", "qpdf version 12.04.2", "qpdf version 999999999999999999999999.0.0",
	} {
		t.Run(output, func(t *testing.T) {
			err := checkQPDFVersion(output)
			if !errors.Is(err, errQPDFVersion) || !strings.Contains(err.Error(), "install qpdf "+strings.TrimSpace(qpdfMinimumVersion)+" or newer") {
				t.Fatalf("unsupported version must give upgrade advice: %v", err)
			}
		})
	}
}

func TestRunnerNormalizesTextAndSubtractsOnlyTheBaseline(t *testing.T) {
	if got := string(lf([]byte("a\r\nb\rc\n"))); got != "a\nb\nc\n" {
		t.Fatalf("line ends %q", got)
	}
	baseline := map[string]int{"No display font for 'Symbol'": 1}
	if got := subtract("No display font for 'Symbol'\n", baseline); got != "" {
		t.Fatalf("baseline survived: %q", got)
	}
	// A repeated or new line is evidence, not baseline.
	if got := subtract("No display font for 'Symbol'\nNo display font for 'Symbol'\nSyntax Error: bad\n", baseline); got != "No display font for 'Symbol'\nSyntax Error: bad\n" {
		t.Fatalf("evidence lost: %q", got)
	}
	tools := Tools{QPDF: "qpdf", PDFToText: "pdftotext", PDFToPPM: "pdftoppm"}
	if args := tools.arguments("pdftotext", []string{"in.pdf", "-"}); len(args) != 4 || args[0] != "-eol" || args[1] != "unix" {
		t.Fatalf("pdftotext arguments %v", args)
	}
	for _, tc := range []struct {
		program string
		args    []string
		text    bool
	}{
		{"qpdf", []string{"--show-xref", "a.pdf"}, true},
		{"qpdf", []string{"--show-object=5", "--filtered-stream-data", "a.pdf"}, false},
		{"pdftoppm", []string{"-png", "a.pdf"}, false},
		{"pdftotext", []string{"a.pdf", "-"}, true},
	} {
		if got := tools.textOutput(tc.program, tc.args); got != tc.text {
			t.Errorf("%s %v text=%t", tc.program, tc.args, got)
		}
	}
}

func TestRunnerMeasuresThePopplerBaselineOnACleanDocument(t *testing.T) {
	tools := RequireTools(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "clean.pdf")
	if err := pdffixture.Plain("clean").WriteFile(path); err != nil {
		t.Fatal(err)
	}
	for _, program := range []string{tools.PDFToPPM, tools.PDFFonts, tools.PDFToText, tools.QPDF} {
		args := map[string][]string{tools.PDFToPPM: {"-r", "10", "-singlefile", path, filepath.Join(dir, "render")},
			tools.PDFFonts: {path}, tools.PDFToText: {path, "-"}, tools.QPDF: {"--check", path}}[program]
		if _, stderr, err := tools.Run(t.Context(), program, args...); err != nil || stderr != "" {
			t.Errorf("%s left %q, %v", program, stderr, err)
		}
	}
	text, err := tools.Output(t.Context(), tools.PDFToText, path, "-")
	if err != nil || bytes.Contains(text, []byte("\r")) {
		t.Fatalf("pdftotext output %q %v", text, err)
	}
}
