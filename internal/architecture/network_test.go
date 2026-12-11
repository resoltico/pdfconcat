// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package architecture_test

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// Packages that perform network or process I/O. The product reads and writes
// local files only; their absence is enforced on the linked dependency graph.
var networkPackages = []string{"net/http", "crypto/tls", "os/exec", "net/smtp", "net/rpc", "net/http/httptrace", "golang.org/x/net/http2"}

// Packages allowed to import package net: crypto/x509 uses its address value
// types for certificate names, and x/sys/windows declares socket structures.
// Neither opens connections on PDFConcat's behalf.
var netImporters = []string{"crypto/x509", "golang.org/x/sys/windows"}

// networkViolations lists linked network packages and unexpected importers of
// package net for one target operating system.
func networkViolations(t *testing.T, goos, pkg string) []string {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", pkg)
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list %s for %s: %v\n%s", pkg, goos, err, stderr.String())
	}
	var violations []string
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		if slices.Contains(networkPackages, fields[0]) {
			violations = append(violations, "links "+fields[0])
		}
		if slices.Contains(fields[1:], "net") && !slices.Contains(netImporters, fields[0]) && !strings.HasPrefix(fields[0], "net/") {
			violations = append(violations, fields[0]+" imports net")
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return violations
}

// TestProductLinksNoNetworkStack protects the offline guarantee: the command
// links no HTTP, TLS or process-launching package on any release OS, and only
// value-type users import package net.
func TestProductLinksNoNetworkStack(t *testing.T) {
	if testing.Short() {
		t.Skip("lists the dependency graph with the go command")
	}
	for _, goos := range []string{"linux", "darwin", "windows"} {
		if violations := networkViolations(t, goos, "github.com/resoltico/pdfconcat/cmd/pdfconcat"); len(violations) > 0 {
			t.Errorf("%s: %v", goos, violations)
		}
	}
}

// TestNetworkStackControls proves the check rejects an HTTP client and a
// direct socket import.
func TestNetworkStackControls(t *testing.T) {
	if testing.Short() {
		t.Skip("lists the dependency graph with the go command")
	}
	for _, control := range []struct{ pkg, want string }{
		{"./testdata/httpclient", "links net/http"},
		{"./testdata/rawsocket", "github.com/resoltico/pdfconcat/internal/architecture/testdata/rawsocket imports net"},
	} {
		if violations := networkViolations(t, "linux", control.pkg); !slices.Contains(violations, control.want) {
			t.Errorf("%s: violations %v lack %q", control.pkg, violations, control.want)
		}
	}
}
