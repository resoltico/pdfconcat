// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package oracle

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Tools are the independent QA programs: qpdf for structure, Poppler for text and geometry.
type Tools struct {
	QPDF, PDFToText, PDFInfo, PDFToPPM, PDFFonts, PDFToHTML string
}

// RequireToolsEnv names the environment variable that turns unavailable QA tools from a skip into a failure.
// CI sets it to "1"; a developer without the tools only loses these checks locally.
const RequireToolsEnv = "PDFCONCAT_REQUIRE_ORACLE"

var errQPDFWarnings = errors.New("qpdf --check reported a warning")
var errQPDFVersion = errors.New("unsupported qpdf version")

// qpdfMinimumVersion includes the corrected linearization checker required by the frozen corpus.
//
//go:embed qpdf.version
var qpdfMinimumVersion string

// FindTools locates the QA tools and checks the qpdf prerequisite. Tests
// call it through RequireTools in nearly every helper, so the lookup and the
// qpdf version spawn happen once for each PATH and RequireToolsEnv setting.
func FindTools() (Tools, error) {
	key := os.Getenv("PATH") + "\x00" + os.Getenv(RequireToolsEnv)
	finding.Lock()
	find, ok := found[key]
	if !ok {
		find = sync.OnceValues(findTools)
		found[key] = find
	}
	finding.Unlock()
	return find()
}

var (
	finding sync.Mutex
	found   = map[string]func() (Tools, error){} // by PATH and RequireToolsEnv
)

func findTools() (Tools, error) {
	var tools Tools

	for name, target := range map[string]*string{
		"qpdf": &tools.QPDF, "pdftotext": &tools.PDFToText, "pdfinfo": &tools.PDFInfo, "pdftoppm": &tools.PDFToPPM, "pdffonts": &tools.PDFFonts, "pdftohtml": &tools.PDFToHTML,
	} {
		path, err := lookPath(name)
		if err != nil {
			return Tools{}, err
		}

		*target = path
	}

	stdout, stderr, err := tools.run(tools.QPDF, "--version")
	if err != nil {
		return Tools{}, fmt.Errorf("qpdf --version: %w: %s", err, strings.TrimSpace(stderr))
	}
	if err := checkQPDFVersion(stdout); err != nil {
		return Tools{}, err
	}

	return tools, nil
}

// RequireTools locates the QA tools. When one is unavailable it fails the test if RequireToolsEnv is "1"
// and otherwise skips it.
func RequireTools(tb testing.TB) Tools {
	tb.Helper()

	tools, err := FindTools()
	if err != nil {
		if os.Getenv(RequireToolsEnv) == "1" {
			tb.Fatalf("QA tools are required (%s=1): %v", RequireToolsEnv, err)
		}

		tb.Skipf("QA tools unavailable (%v); install supported qpdf and Poppler, or set %s=1 in CI to make this an error", err, RequireToolsEnv)
	}

	return tools
}

func checkQPDFVersion(output string) error {
	minimum := strings.TrimSpace(qpdfMinimumVersion)
	required, validMinimum := versionNumbers(minimum)
	fields := strings.Fields(output)
	var version string
	if len(fields) >= 3 && fields[0] == "qpdf" && fields[1] == "version" {
		version = fields[2]
	}
	installed, validInstalled := versionNumbers(version)
	if !validMinimum || !validInstalled || slices.Compare(installed[:], required[:]) < 0 {
		return fmt.Errorf("%w: found %q; install qpdf %s or newer for corrected linearization checking", errQPDFVersion, strings.TrimSpace(output), minimum)
	}
	return nil
}

func versionNumbers(version string) ([3]int, bool) {
	var numbers [3]int
	parts := strings.Split(version, ".")
	if len(parts) != len(numbers) {
		return numbers, false
	}
	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 || strconv.Itoa(number) != part {
			return numbers, false
		}
		numbers[i] = number
	}
	return numbers, true
}

// lookPath finds a program on PATH, then in the usual Homebrew prefix, which GUI-launched shells omit.
func lookPath(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err == nil {
		return path, nil
	}
	// Required jobs must prove their declared PATH prerequisites, without a host-local fallback.
	if os.Getenv(RequireToolsEnv) == "1" {
		return "", fmt.Errorf("look up %s: %w", name, err)
	}

	fallback := "/opt/homebrew/bin/" + name
	if _, statErr := os.Stat(fallback); statErr == nil {
		return fallback, nil
	}

	return "", fmt.Errorf("look up %s: %w", name, err)
}

// Check runs qpdf's structural check on path. It fails when qpdf does, and when it succeeds but reports a
// warning, which for a generated fixture or an assembled output is also a defect.
func (t Tools) Check(path string) error {
	stdout, stderr, err := t.run(t.QPDF, "--check", path)
	diagnostics := strings.TrimSpace(stdout + stderr)

	if err != nil {
		return fmt.Errorf("qpdf --check: %w: %s", err, diagnostics)
	}

	if strings.Contains(strings.ToLower(diagnostics), "warning") {
		return fmt.Errorf("%w: %s", errQPDFWarnings, diagnostics)
	}

	return nil
}

// Encrypt rewrites the PDF at path in place with qpdf, using AES-256 with the given user password.
func (t Tools) Encrypt(path, userPassword string) error {
	encrypted := path + ".encrypted"

	_, stderr, err := t.run(t.QPDF, path, "--encrypt", userPassword, "owner-secret", "256", "--", encrypted)
	if err != nil {
		return fmt.Errorf("qpdf encrypt: %w: %s", err, stderr)
	}

	if err = os.Rename(encrypted, path); err != nil {
		return fmt.Errorf("replace with encrypted file: %w", err)
	}

	return nil
}

// exitCode returns the exit status of a failed command, or -1 when err is not an exit failure.
func exitCode(err error) int {
	if exitErr, isExit := errors.AsType[*exec.ExitError](err); isExit {
		return exitErr.ExitCode()
	}

	return -1
}

// CheckLinks asks Poppler to resolve destination byte strings while converting
// links. Decoded qpdf JSON alone cannot distinguish their original encodings.
func (t Tools) CheckLinks(path string) error {
	_, stderr, err := t.run(t.PDFToHTML, "-i", "-stdout", path)
	if err != nil {
		return fmt.Errorf("pdftohtml links: %w: %s", err, stderr)
	}
	if strings.TrimSpace(stderr) != "" {
		return fmt.Errorf("pdftohtml link diagnostics: %s", stderr)
	}
	return nil
}
