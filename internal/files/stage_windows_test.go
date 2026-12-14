// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func attributes(t *testing.T, path string) uint32 {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	value, err := windows.GetFileAttributes(name)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// A stage left by a forced termination stays out of Explorer's default view,
// and the published output is an ordinary visible file.
func TestStageIsHiddenUntilPublication(t *testing.T) {
	const marks = windows.FILE_ATTRIBUTE_HIDDEN | windows.FILE_ATTRIBUTE_TEMPORARY
	for _, overwrite := range []bool{false, true} {
		target := filepath.Join(t.TempDir(), "output.pdf")
		if overwrite {
			if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		f, err := Create(target)
		if err != nil {
			t.Fatal(err)
		}
		if got := attributes(t, f.Path()); got&marks != marks {
			t.Fatalf("stage attributes %#x", got)
		}
		if _, err = f.WriteString("complete"); err != nil {
			t.Fatal(err)
		}
		if published, err := f.Commit(overwrite); err != nil || !published {
			t.Fatalf("commit %v %v", published, err)
		}
		if got := attributes(t, target); got&marks != 0 {
			t.Fatalf("published attributes %#x", got)
		}
	}
}
