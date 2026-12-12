// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"errors"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"golang.org/x/sys/windows"
)

// nativeCause classifies Win32 errors that the portable sentinels miss.
func nativeCause(err error) diag.PathCause {
	var errno windows.Errno
	if !errors.As(err, &errno) {
		return diag.PathCauseUnknown
	}
	return nativeCauses[errno]
}

// nativeCauses lists the native errors with a user-path cause; others are
// environment faults.
var nativeCauses = map[windows.Errno]diag.PathCause{
	windows.ERROR_SHARING_VIOLATION:    diag.PathInUse,
	windows.ERROR_LOCK_VIOLATION:       diag.PathInUse,
	windows.ERROR_USER_MAPPED_FILE:     diag.PathInUse,
	windows.ERROR_WRITE_PROTECT:        diag.PathAccessDenied,
	windows.ERROR_INVALID_NAME:         diag.PathInvalidCharacter,
	windows.ERROR_BAD_PATHNAME:         diag.PathInvalidCharacter,
	windows.ERROR_FILENAME_EXCED_RANGE: diag.PathTooLong,
	windows.ERROR_BAD_NETPATH:          diag.PathNotFound,
	windows.ERROR_BAD_NET_NAME:         diag.PathNotFound,
	windows.ERROR_INVALID_DRIVE:        diag.PathNotFound,
}
