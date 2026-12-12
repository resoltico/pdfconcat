// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package oracle

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Every QA tool call goes through this runner, so that results do not
// depend on the host:
//   - Text output has LF line ends. pdftotext is asked for them with
//     -eol unix; other text output (qpdf and Poppler reports) is normalized
//     from CRLF or CR. Binary output, such as pdftoppm images on standard
//     output or qpdf stream data, is returned as written.
//   - Standard error excludes the tool's baseline: lines the tool writes for
//     any document on this host, such as Poppler on Windows reporting each
//     missing substitute font. The baseline is measured once per tool and run
//     on a clean fixture. Remaining standard error is evidence.

// Run runs program, one of the tools, and returns its standard output and
// the standard error that the baseline does not explain. A failed run's
// error includes that standard error.
func (t Tools) Run(c context.Context, program string, args ...string) (stdout []byte, stderr string, err error) {
	args = t.arguments(program, args)
	command := exec.CommandContext(c, program, args...)
	var out, errOut bytes.Buffer
	command.Stdout, command.Stderr = &out, &errOut
	err = command.Run()
	stdout = out.Bytes()
	if t.textOutput(program, args) {
		stdout = lf(stdout)
	}
	baseline, calibrationErr := t.baseline(program)
	if calibrationErr != nil {
		return stdout, string(lf(errOut.Bytes())), calibrationErr
	}
	stderr = subtract(string(lf(errOut.Bytes())), baseline)
	if err != nil {
		err = fmt.Errorf("%s %s: %w: %s", filepath.Base(program), strings.Join(args, " "), err, strings.TrimSpace(stderr))
	}
	return stdout, stderr, err
}

// Output is Run for callers that need only standard output.
func (t Tools) Output(c context.Context, program string, args ...string) ([]byte, error) {
	stdout, _, err := t.Run(c, program, args...)
	return stdout, err
}

// Combined is standard output followed by the unexplained standard error,
// for callers that treat any diagnostic as evidence.
func (t Tools) Combined(c context.Context, program string, args ...string) ([]byte, error) {
	stdout, stderr, err := t.Run(c, program, args...)
	return append(stdout, stderr...), err
}

// run is Run without a caller context; the oracle's own checks have none.
func (t Tools) run(program string, args ...string) (string, string, error) {
	stdout, stderr, err := t.Run(context.Background(), program, args...)
	return string(stdout), stderr, err
}

func (t Tools) arguments(program string, args []string) []string {
	if program == t.PDFToText && !slices.Contains(args, "-eol") {
		return append([]string{"-eol", "unix"}, args...)
	}
	return args
}

// textOutput reports whether a run writes text to standard output.
func (t Tools) textOutput(program string, args []string) bool {
	switch program {
	case t.PDFToPPM:
		return false
	case t.QPDF:
		return !slices.ContainsFunc(args, func(arg string) bool {
			return arg == "--filtered-stream-data" || arg == "--raw-stream-data"
		})
	default:
		return true
	}
}

func lf(data []byte) []byte {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(data, []byte("\r"), []byte("\n"))
}

// subtract removes the baseline's lines from stderr, each as often as the
// baseline holds it.
func subtract(stderr string, baseline map[string]int) string {
	if len(baseline) == 0 || stderr == "" {
		return stderr
	}
	remaining := make(map[string]int, len(baseline))
	for line, count := range baseline {
		remaining[line] = count
	}
	var kept []string
	for line := range strings.SplitSeq(strings.TrimSuffix(stderr, "\n"), "\n") {
		if remaining[line] > 0 {
			remaining[line]--
			continue
		}
		kept = append(kept, line)
	}
	if len(kept) == 0 {
		return ""
	}
	return strings.Join(kept, "\n") + "\n"
}

// calibrationDocument is pdffixture.Plain("baseline"): one page of text in a
// standard font, which makes Poppler look for its substitute fonts. A test
// keeps the copy equal to the fixture.
//
//go:embed calibration.pdf
var calibrationDocument []byte

var (
	calibrating  sync.Mutex
	calibrations = map[string]func() (map[string]int, error){} // by program path
)

// baseline measures, once per program, the standard error it writes for the
// clean calibration document.
func (t Tools) baseline(program string) (map[string]int, error) {
	calibrating.Lock()
	measure, ok := calibrations[program]
	if !ok {
		measure = sync.OnceValues(func() (map[string]int, error) { return t.calibrate(program) })
		calibrations[program] = measure
	}
	calibrating.Unlock()
	return measure()
}

func (t Tools) calibrate(program string) (map[string]int, error) {
	dir, err := os.MkdirTemp("", "pdfconcat-oracle-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	clean := filepath.Join(dir, "clean.pdf")
	if err := os.WriteFile(clean, calibrationDocument, 0o600); err != nil {
		return nil, err
	}
	var args []string
	switch program {
	case t.QPDF:
		args = []string{"--check", clean}
	case t.PDFToText:
		args = []string{"-eol", "unix", clean, "-"}
	case t.PDFToPPM:
		args = []string{"-r", "10", "-singlefile", clean, filepath.Join(dir, "render")}
	case t.PDFToHTML:
		args = []string{"-i", "-stdout", clean}
	case t.PDFInfo, t.PDFFonts:
		args = []string{clean}
	default:
		return nil, fmt.Errorf("%s is not a QA tool", program)
	}
	var errOut bytes.Buffer
	command := exec.CommandContext(context.Background(), program, args...)
	command.Stdout, command.Stderr = nil, &errOut
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("calibrate %s on a clean document: %w: %s", filepath.Base(program), err, errOut.String())
	}
	lines := map[string]int{}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(lf(errOut.Bytes())), "\n"), "\n") {
		if line != "" {
			lines[line]++
		}
	}
	return lines, nil
}
