// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package files

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestStagePublicationOnMountedVolume exercises staging on a real filesystem
// named by PDFCONCAT_STAGE_VOLUME. CI mounts exFAT and FAT32 images there
// (issue #81). It covers aborting an empty and a written stage, publication
// without replacement and replacement, and leaves no temporary names.
func TestStagePublicationOnMountedVolume(t *testing.T) {
	volume := os.Getenv("PDFCONCAT_STAGE_VOLUME")
	if volume == "" {
		t.Skip("PDFCONCAT_STAGE_VOLUME names no mounted test volume")
	}
	dir := filepath.Join(volume, "pdfconcat-stage-check")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	const outputName = "out.pdf"
	target := filepath.Join(dir, outputName)
	stage := func(content string) *Staged {
		t.Helper()
		s, err := Create(target)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.WriteString(content); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, content := range []string{"", "%PDF-abandoned"} {
		if err := stage(content).Abort(); err != nil {
			t.Fatalf("abort of a %d-byte stage: %v", len(content), err)
		}
	}
	for _, step := range []struct {
		content   string
		overwrite bool
	}{{"%PDF-first", false}, {"%PDF-replacement", true}} {
		s := stage(step.content)
		if published, err := s.Commit(step.overwrite); err != nil || !published {
			t.Fatalf("commit (overwrite=%t): published=%t err=%v", step.overwrite, published, err)
		}
		if data, err := os.ReadFile(target); err != nil || string(data) != step.content {
			t.Fatalf("published %q, %v", data, err)
		}
	}
	if _, err := Create(filepath.Join(dir, "missing", "out.pdf")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stage in a missing directory: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	foundOutput := false
	for _, entry := range entries {
		name := entry.Name()
		if name == outputName {
			foundOutput = true
			continue
		}
		// macOS can store the output's com.apple.provenance attribute in
		// an AppleDouble companion on FAT32 and exFAT.
		if runtime.GOOS == "darwin" && name == "._"+outputName && entry.Type().IsRegular() &&
			isAppleDouble(filepath.Join(dir, name)) {
			continue
		}
		t.Errorf("unexpected directory entry: %q", name)
	}
	if !foundOutput {
		t.Errorf("directory is missing the published output %q", outputName)
	}
}

func isAppleDouble(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	var header [8]byte
	_, err = io.ReadFull(file, header[:])
	return err == nil && header == [8]byte{0, 5, 0x16, 7, 0, 2, 0, 0}
}
