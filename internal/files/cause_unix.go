// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

//go:build linux || darwin

package files

import (
	"errors"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"golang.org/x/sys/unix"
)

// nativeCause classifies POSIX errors that the portable sentinels miss.
func nativeCause(err error) diag.PathCause {
	var errno unix.Errno
	if !errors.As(err, &errno) {
		return diag.PathCauseUnknown
	}
	return nativeCauses[errno]
}

// nativeCauses lists the native errors with a user-path cause; others are
// environment faults.
var nativeCauses = map[unix.Errno]diag.PathCause{
	unix.EROFS:        diag.PathAccessDenied,
	unix.ETXTBSY:      diag.PathInUse,
	unix.ENAMETOOLONG: diag.PathTooLong,
	unix.EINVAL:       diag.PathInvalidCharacter,
	unix.EILSEQ:       diag.PathInvalidCharacter,
	unix.ELOOP:        diag.PathNotRegular,
}
