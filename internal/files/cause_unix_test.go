// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

//go:build linux || darwin

package files

import (
	"errors"
	"os"
	"testing"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"golang.org/x/sys/unix"
)

func TestPOSIXNativeCauses(t *testing.T) {
	for errno, want := range map[unix.Errno]diag.PathCause{
		unix.ENOENT:       diag.PathNotFound,
		unix.EACCES:       diag.PathAccessDenied,
		unix.EPERM:        diag.PathAccessDenied,
		unix.EROFS:        diag.PathAccessDenied,
		unix.ENAMETOOLONG: diag.PathTooLong,
		unix.EINVAL:       diag.PathInvalidCharacter,
		unix.ETXTBSY:      diag.PathInUse,
		unix.ENOTDIR:      diag.PathNotDirectory,
		unix.ENOSPC:       diag.PathCauseUnknown,
		unix.EIO:          diag.PathCauseUnknown,
	} {
		var path *diag.PathError
		got := diag.PathCauseUnknown
		if errors.As(Classify(&os.PathError{Op: "open", Path: "x", Err: errno}), &path) {
			got = path.Cause
		}
		if got != want {
			t.Errorf("%v classified %d, want %d", errno, got, want)
		}
	}
}
