// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"golang.org/x/sys/windows"
)

func cause(err error) diag.PathCause {
	var path *diag.PathError
	if errors.As(err, &path) {
		return path.Cause
	}
	return diag.PathCauseUnknown
}

func TestWindowsPathGrammarCauses(t *testing.T) {
	for _, tc := range []struct {
		path        string
		input, dest diag.PathCause
	}{
		{`C:x.pdf`, diag.PathDriveRelative, diag.PathDriveRelative},
		{`\x.pdf`, diag.PathRootedWithoutDrive, diag.PathRootedWithoutDrive},
		{`q?.pdf`, diag.PathInvalidCharacter, diag.PathInvalidCharacter},
		{`a|b.pdf`, diag.PathInvalidCharacter, diag.PathInvalidCharacter},
		{"tab\t.pdf", diag.PathInvalidCharacter, diag.PathInvalidCharacter},
		{`ads.pdf:stream`, diag.PathStreamSyntax, diag.PathStreamSyntax},
		{`C:\dir\ads.pdf:stream`, diag.PathStreamSyntax, diag.PathStreamSyntax},
		{`trail. `, diag.PathCauseUnknown, diag.PathAlteredName},
		{`dir.\out.pdf`, diag.PathCauseUnknown, diag.PathAlteredName},
		{`out.pdf.`, diag.PathCauseUnknown, diag.PathAlteredName},
		{`NUL.pdf`, diag.PathCauseUnknown, diag.PathReservedName},
		{`com1`, diag.PathCauseUnknown, diag.PathReservedName},
		{`lpt².txt`, diag.PathCauseUnknown, diag.PathReservedName},
		{`console.pdf`, diag.PathCauseUnknown, diag.PathCauseUnknown},
		{`com10.pdf`, diag.PathCauseUnknown, diag.PathCauseUnknown},
		{`..\out.pdf`, diag.PathCauseUnknown, diag.PathCauseUnknown},
		{`\\?\C:\dir\out.pdf`, diag.PathCauseUnknown, diag.PathCauseUnknown},
		{`\\server\share\out.pdf`, diag.PathCauseUnknown, diag.PathCauseUnknown},
	} {
		if got := cause(ValidatePath(tc.path)); got != tc.input {
			t.Errorf("ValidatePath(%q) = %d, want %d", tc.path, got, tc.input)
		}
		if got := cause(ValidateDestination(tc.path)); got != tc.dest {
			t.Errorf("ValidateDestination(%q) = %d, want %d", tc.path, got, tc.dest)
		}
	}
}

func TestWindowsNativeCauses(t *testing.T) {
	for errno, want := range map[windows.Errno]diag.PathCause{
		windows.ERROR_FILE_NOT_FOUND:       diag.PathNotFound,
		windows.ERROR_PATH_NOT_FOUND:       diag.PathNotFound,
		windows.ERROR_ACCESS_DENIED:        diag.PathAccessDenied,
		windows.ERROR_WRITE_PROTECT:        diag.PathAccessDenied,
		windows.ERROR_SHARING_VIOLATION:    diag.PathInUse,
		windows.ERROR_LOCK_VIOLATION:       diag.PathInUse,
		windows.ERROR_INVALID_NAME:         diag.PathInvalidCharacter,
		windows.ERROR_FILENAME_EXCED_RANGE: diag.PathTooLong,
		windows.ERROR_DIRECTORY:            diag.PathNotDirectory,
		windows.ERROR_DISK_FULL:            diag.PathCauseUnknown,
	} {
		if got := cause(Classify(&os.PathError{Op: "open", Path: "x", Err: errno})); got != want {
			t.Errorf("%v classified %d, want %d", errno, got, want)
		}
	}
}

// Windows answers an overlong name with ERROR_INVALID_NAME, so the grammar
// decides first: a name over 255 UTF-16 code units is too long.
func TestWindowsOverlongNamesAreTooLong(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		want diag.PathCause
	}{
		{strings.Repeat("x", 251) + ".pdf", diag.PathCauseUnknown},
		{strings.Repeat("x", 252) + ".pdf", diag.PathTooLong},
		{strings.Repeat("\U0001F600", 128), diag.PathTooLong}, // 256 code units
		{strings.Repeat("\U0001F600", 127), diag.PathCauseUnknown},
	} {
		path := filepath.Join(dir, tc.name)
		if got := cause(ValidatePath(path)); got != tc.want {
			t.Errorf("%d-rune name: cause %d, want %d", len([]rune(tc.name)), got, tc.want)
		}
		if got := cause(ValidatePath(filepath.Join(path, "child.pdf"))); got != tc.want {
			t.Errorf("%d-rune directory: cause %d, want %d", len([]rune(tc.name)), got, tc.want)
		}
	}
}

func TestWindowsReplaceabilityPreflight(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.pdf")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := replaceable(path, info); err != nil {
		t.Fatalf("ordinary file refused: %v", err)
	}
	// A program that opens the file without delete sharing blocks replacement.
	name, _ := windows.UTF16PtrFromString(path)
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := cause(Classify(replaceable(path, info))); got != diag.PathInUse {
		t.Errorf("locked file classified %d", got)
	}
	if err := windows.CloseHandle(handle); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
	if info, err = os.Lstat(path); err != nil {
		t.Fatal(err)
	}
	if got := cause(Classify(replaceable(path, info))); got != diag.PathAccessDenied {
		t.Errorf("read-only file classified %d", got)
	}
	roles := Roles{Output: path, Overwrite: true, InputsKnown: true}
	if ds := roles.Check(); len(ds) != 1 || ds[0].Code != diag.OutputUnavailable || diag.Outcome(ds) != "invalid" {
		t.Fatalf("read-only output not refused before the work: %+v", ds)
	}
	for _, bad := range []string{filepath.Join(dir, "trail. "), filepath.Join(dir, "ads.pdf:stream"), filepath.Join(dir, "q?.pdf")} {
		if ds := (Roles{Output: bad}).Check(); len(ds) != 1 || ds[0].Code != diag.PathInvalid {
			t.Errorf("%q: %+v", bad, ds)
		}
	}
}
