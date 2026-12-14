// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"errors"

	"syscall"

	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// nativeCause classifies Win32 errors that the portable sentinels miss.
func nativeCause(err error) diag.PathCause {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return diag.PathCauseUnknown
	}
	return nativeCauses[errno]
}

// nativeCauses lists the native errors with a user-path cause; others are
// environment faults.
var nativeCauses = map[syscall.Errno]diag.PathCause{
	errSharingViolation:     diag.PathInUse,
	errLockViolation:        diag.PathInUse,
	errUserMappedFile:       diag.PathInUse,
	errWriteProtect:         diag.PathAccessDenied,
	errInvalidName:          diag.PathInvalidCharacter,
	errBadPathName:          diag.PathInvalidCharacter,
	errFilenameExceedsRange: diag.PathTooLong,
	errBadNetPath:           diag.PathNotFound,
	errBadNetName:           diag.PathNotFound,
	errInvalidDrive:         diag.PathNotFound,
}
