// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"errors"
	"os"
	"syscall"
)

// renameNoReplace renames the stage to its sibling target with MoveFileW,
// which refuses an existing target. Its cross-volume copy never applies
// because the stage and the target share a directory.
func renameNoReplace(from, to string) error {
	a, err := syscall.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	b, err := syscall.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	return syscall.MoveFile(a, b)
}
func unsupportedRename(err error) bool {
	return errors.Is(err, errNotSupported) || errors.Is(err, errInvalidParameter) || errors.Is(err, errCallNotImplemented)
}

// unsupportedLink reports a file system without hard links.
func unsupportedLink(err error) bool { return unsupportedRename(err) }

func syncDirectory(*os.Root) error { return nil }
