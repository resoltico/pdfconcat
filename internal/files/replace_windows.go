// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"io/fs"
	"os"

	"golang.org/x/sys/windows"
)

// replaceable reports whether replacing the existing destination is already
// known to fail: the read-only attribute refuses replacement, and a program
// holding the file open without delete sharing refuses DELETE access. The
// probe itself shares everything, so it never blocks another program.
func replaceable(path string, info fs.FileInfo) error {
	if info.Mode().Perm()&0o200 == 0 {
		return &os.PathError{Op: "replace", Path: path, Err: windows.ERROR_ACCESS_DENIED}
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return &os.PathError{Op: "replace", Path: path, Err: err}
	}
	handle, err := windows.CreateFile(name, windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return &os.PathError{Op: "replace", Path: path, Err: err}
	}
	return windows.CloseHandle(handle)
}
