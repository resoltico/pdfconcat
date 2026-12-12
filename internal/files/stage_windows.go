// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import "golang.org/x/sys/windows"

func setAttributes(path string, attributes uint32) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.SetFileAttributes(name, attributes)
}

// hideStage marks a stage hidden and temporary, so Explorer does not show a
// stage that a forced termination leaves behind (dot names are not hidden on
// Windows). It reports whether the marks were applied: a filesystem that
// refuses them still stages correctly, only visibly. The stage is new and its
// name random, so the path names the file the stage owns.
func hideStage(path string) bool {
	return setAttributes(path, windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_TEMPORARY) == nil
}

// revealStage gives a stage the attributes of an ordinary new file before
// publication, so the published output is neither hidden nor temporary.
func revealStage(path string) error {
	return setAttributes(path, windows.FILE_ATTRIBUTE_ARCHIVE)
}
