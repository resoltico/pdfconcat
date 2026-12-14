// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import "syscall"

// The Win32 values this package needs that package syscall does not declare.
// golang.org/x/sys/windows declares them but links package net, which the
// product must not link; win32_windows_test.go checks each value against it.
const (
	errInvalidDrive         syscall.Errno = 15
	errWriteProtect         syscall.Errno = 19
	errSharingViolation     syscall.Errno = 32
	errLockViolation        syscall.Errno = 33
	errNotSupported         syscall.Errno = 50
	errBadNetPath           syscall.Errno = 53
	errBadNetName           syscall.Errno = 67
	errInvalidParameter     syscall.Errno = 87
	errCallNotImplemented   syscall.Errno = 120
	errInvalidName          syscall.Errno = 123
	errBadPathName          syscall.Errno = 161
	errFilenameExceedsRange syscall.Errno = 206
	errNotDirectory         syscall.Errno = 267
	errUserMappedFile       syscall.Errno = 1224
	accessDelete                          = 0x00010000
	fileAttributeTemporary                = 0x00000100
)
