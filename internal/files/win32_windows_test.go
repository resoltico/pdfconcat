// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

// The product declares these Win32 values itself so it does not link
// x/sys/windows; tests may, and check every value against it.
func TestWin32ValuesMatchXSys(t *testing.T) {
	for name, pair := range map[string][2]syscall.Errno{
		"ERROR_INVALID_DRIVE":        {errInvalidDrive, windows.ERROR_INVALID_DRIVE},
		"ERROR_WRITE_PROTECT":        {errWriteProtect, windows.ERROR_WRITE_PROTECT},
		"ERROR_SHARING_VIOLATION":    {errSharingViolation, windows.ERROR_SHARING_VIOLATION},
		"ERROR_LOCK_VIOLATION":       {errLockViolation, windows.ERROR_LOCK_VIOLATION},
		"ERROR_NOT_SUPPORTED":        {errNotSupported, windows.ERROR_NOT_SUPPORTED},
		"ERROR_BAD_NETPATH":          {errBadNetPath, windows.ERROR_BAD_NETPATH},
		"ERROR_BAD_NET_NAME":         {errBadNetName, windows.ERROR_BAD_NET_NAME},
		"ERROR_INVALID_PARAMETER":    {errInvalidParameter, windows.ERROR_INVALID_PARAMETER},
		"ERROR_CALL_NOT_IMPLEMENTED": {errCallNotImplemented, windows.ERROR_CALL_NOT_IMPLEMENTED},
		"ERROR_INVALID_NAME":         {errInvalidName, windows.ERROR_INVALID_NAME},
		"ERROR_BAD_PATHNAME":         {errBadPathName, windows.ERROR_BAD_PATHNAME},
		"ERROR_FILENAME_EXCED_RANGE": {errFilenameExceedsRange, windows.ERROR_FILENAME_EXCED_RANGE},
		"ERROR_DIRECTORY":            {errNotDirectory, windows.ERROR_DIRECTORY},
		"ERROR_USER_MAPPED_FILE":     {errUserMappedFile, windows.ERROR_USER_MAPPED_FILE},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, x/sys/windows has %d", name, pair[0], pair[1])
		}
	}
	if accessDelete != windows.DELETE || fileAttributeTemporary != windows.FILE_ATTRIBUTE_TEMPORARY {
		t.Errorf("DELETE %#x/%#x, FILE_ATTRIBUTE_TEMPORARY %#x/%#x", accessDelete, windows.DELETE, fileAttributeTemporary, windows.FILE_ATTRIBUTE_TEMPORARY)
	}
}

// renameNoReplace must refuse an existing target, which the no-replace
// publication relies on.
func TestRenameNoReplaceRefusesAnExistingTarget(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "from"), filepath.Join(dir, "to")
	for _, name := range []string{from, to} {
		if err := os.WriteFile(name, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := renameNoReplace(from, to); !errors.Is(err, syscall.ERROR_ALREADY_EXISTS) && !errors.Is(err, syscall.ERROR_FILE_EXISTS) {
		t.Fatalf("rename onto an existing file: %v", err)
	}
	if err := renameNoReplace(from, filepath.Join(dir, "fresh")); err != nil {
		t.Fatalf("rename to a free name: %v", err)
	}
}
