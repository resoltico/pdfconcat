// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

//go:build linux || darwin

package files

import (
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// replaceable reports whether replacing the existing destination is already
// known to fail: replacement renames into the parent, which must be writable
// and searchable. Open files do not block replacement here.
func replaceable(path string, _ fs.FileInfo) error {
	parent := filepath.Dir(path)
	if err := unix.Access(parent, unix.W_OK|unix.X_OK); err != nil {
		return &os.PathError{Op: "replace", Path: parent, Err: err}
	}
	return nil
}
