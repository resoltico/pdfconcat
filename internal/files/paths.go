// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"errors"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf16"

	"github.com/resoltico/pdfconcat/internal/core/diag"
)

func pathError(cause diag.PathCause, reason string) error {
	return &diag.PathError{Cause: cause, Err: errors.New(reason)}
}

// ValidatePath applies the path grammar every role shares: no empty or NUL
// path and, on Windows, no ambiguous drive forms, characters Win32 refuses
// in names, or stream syntax, which names no separate file.
func ValidatePath(name string) error {
	if name == "" || strings.ContainsRune(name, 0) {
		return pathError(diag.PathEmpty, "path must be nonempty and contain no NUL")
	}
	if runtime.GOOS != "windows" {
		return nil
	}
	volume := filepath.VolumeName(name)
	if volume != "" && !filepath.IsAbs(name) {
		return pathError(diag.PathDriveRelative, "drive-relative path")
	}
	if volume == "" && (strings.HasPrefix(name, `\`) || strings.HasPrefix(name, "/")) {
		return pathError(diag.PathRootedWithoutDrive, "rooted path without a drive")
	}
	for _, r := range name[len(volume):] {
		switch {
		case r == ':':
			return pathError(diag.PathStreamSyntax, "colon after the volume selects a data stream")
		case r < 0x20 || strings.ContainsRune(`<>"|?*`, r):
			return pathError(diag.PathInvalidCharacter, "character not allowed in Windows names")
		}
	}
	// Windows reports an overlong name as invalid syntax, which reads like
	// a bad character; the grammar says it is too long instead.
	for part := range strings.FieldsFuncSeq(name[len(volume):], func(r rune) bool { return r == '\\' || r == '/' }) {
		if len(utf16.Encode([]rune(part))) > maxNameUnits {
			return pathError(diag.PathTooLong, "name longer than 255 UTF-16 code units")
		}
	}
	return nil
}

// maxNameUnits is the longest file or directory name NTFS, ReFS, exFAT and
// FAT long names hold, in UTF-16 code units.
const maxNameUnits = 255

// ValidateDestination adds the forms Win32 would silently change when
// creating a file: names ending in a dot or space and device names. An
// output named like that would be published under another name or reach a
// device while the result claims the requested path.
func ValidateDestination(name string) error {
	if err := ValidatePath(name); err != nil || runtime.GOOS != "windows" {
		return err
	}
	for part := range strings.FieldsFuncSeq(name[len(filepath.VolumeName(name)):], func(r rune) bool { return r == '\\' || r == '/' }) {
		if part == "." || part == ".." {
			continue
		}
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return pathError(diag.PathAlteredName, "name ends with a dot or space")
		}
		if reservedDeviceName(part) {
			return pathError(diag.PathReservedName, "reserved device name")
		}
	}
	return nil
}

// reservedDeviceName matches Win32 device names, with or without extension
// and trailing spaces before it, including the superscript-digit ports.
func reservedDeviceName(part string) bool {
	stem, _, _ := strings.Cut(part, ".")
	stem = strings.ToUpper(strings.TrimRight(stem, " "))
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(stem) < 4 || stem[:3] != "COM" && stem[:3] != "LPT" {
		return false
	}
	switch stem[3:] {
	case "1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³":
		return true
	}
	return false
}

// Path resolves lexically, following the host's path conventions.
func Path(base, name string) (string, error) {
	if err := ValidatePath(name); err != nil {
		return "", err
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(base, name)
	}
	if !filepath.IsAbs(base) {
		return "", errors.New("path base must be absolute")
	}
	return filepath.Clean(name), nil
}

// Classify attaches the cause of a native path failure, leaving environment
// faults unclassified. An already classified error is returned unchanged.
func Classify(err error) error {
	var classified *diag.PathError
	if err == nil || errors.As(err, &classified) {
		return err
	}
	cause := nativeCause(err)
	switch {
	case cause != diag.PathCauseUnknown:
	case errors.Is(err, ErrNotRegular):
		cause = diag.PathNotRegular
	case errors.Is(err, errNotDirectory):
		cause = diag.PathNotDirectory
	case errors.Is(err, fs.ErrNotExist):
		cause = diag.PathNotFound
	case errors.Is(err, fs.ErrPermission):
		cause = diag.PathAccessDenied
	default:
		return err
	}
	return &diag.PathError{Cause: cause, Err: err}
}
