// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package main

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingTargetWithRecomputedManifestRefused(t *testing.T) {
	expected, err := inventory("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var lines strings.Builder
	for _, name := range names(expected) {
		if name == "pdfconcat_windows_arm64.zip" {
			continue
		}
		lines.WriteString(strings.Repeat("0", 64) + "  " + name + "\n")
	}
	if err = os.WriteFile(filepath.Join(dir, "checksums.txt"), []byte(lines.String()), 0600); err != nil {
		t.Fatal(err)
	}
	if err = verify("../..", dir); err == nil || !strings.Contains(err.Error(), "complete required asset set") {
		t.Fatalf("missing target was not independently detected: %v", err)
	}
}
func TestConfigurationCannotSilentlyDropSupportedTarget(t *testing.T) {
	data, err := os.ReadFile("../../.goreleaser.yml")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	data = []byte(strings.Replace(string(data), "goos: [darwin, linux, windows]", "goos: [darwin, linux]", 1))
	if err = os.WriteFile(filepath.Join(root, ".goreleaser.yml"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = inventory(root); err == nil || !strings.Contains(err.Error(), "six-target support") {
		t.Fatalf("configuration deletion redefined support: %v", err)
	}
}

func TestLinuxExecutableArchitectureAndStaticLinkage(t *testing.T) {
	for _, machine := range []elf.Machine{elf.EM_X86_64, elf.EM_AARCH64} {
		t.Run(machine.String(), func(t *testing.T) {
			// A minimal ELF64 header with one program header isolates the loader check.
			payload := make([]byte, 64+56)
			copy(payload, "\x7fELF\x02\x01\x01")
			binary.LittleEndian.PutUint16(payload[16:], uint16(elf.ET_EXEC))
			binary.LittleEndian.PutUint16(payload[18:], uint16(machine))
			binary.LittleEndian.PutUint32(payload[20:], 1)
			binary.LittleEndian.PutUint64(payload[32:], 64)
			binary.LittleEndian.PutUint16(payload[52:], 64)
			binary.LittleEndian.PutUint16(payload[54:], 56)
			binary.LittleEndian.PutUint16(payload[56:], 1)
			binary.LittleEndian.PutUint32(payload[64:], uint32(elf.PT_LOAD))
			if err := verifyLinuxExecutable(bytes.NewReader(payload), machine); err != nil {
				t.Fatal(err)
			}
			if err := verifyLinuxExecutable(bytes.NewReader(payload), elf.EM_386); err == nil || !strings.Contains(err.Error(), "expected a 64-bit executable") {
				t.Fatalf("wrong architecture was not rejected: %v", err)
			}
			binary.LittleEndian.PutUint32(payload[64:], uint32(elf.PT_INTERP))
			if err := verifyLinuxExecutable(bytes.NewReader(payload), machine); err == nil || !strings.Contains(err.Error(), "dynamic loader") {
				t.Fatalf("dynamic executable was not rejected: %v", err)
			}
		})
	}
}
