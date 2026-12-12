// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

//go:build linux || darwin

package files

// A leading dot already hides a stage on macOS and Linux.
func hideStage(string) bool { return false }

func revealStage(string) error { return nil }
