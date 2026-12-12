/*
Copyright 2025 The pdfcpu Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package model

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

// TrustedCertDir is the location for installed trusted certificates.
var TrustedCertDir string

var certificateStoreRevision atomic.Uint64

// CertificateStoreRevision returns the current trusted-certificate store revision.
func CertificateStoreRevision() uint64 {
	return certificateStoreRevision.Load()
}

// MarkCertificateStoreChanged advances the trusted-certificate store revision.
func MarkCertificateStoreChanged() {
	certificateStoreRevision.Add(1)
}

// IsPEM reports whether fname has a PEM file extension.
func IsPEM(fname string) bool {
	return strings.HasSuffix(strings.ToLower(fname), ".pem")
}

// IsP7C reports whether fname is p7c.
func IsP7C(fname string) bool {
	return strings.HasSuffix(strings.ToLower(fname), ".p7c")
}

// ResetCertificates resets installed trusted certificates to the build defaults.
func ResetCertificates() error {
	if TrustedCertDir == "" {
		path, err := os.UserConfigDir()
		if err != nil {
			path = os.TempDir()
		}
		if err := EnsureDefaultConfigAt(path, false); err != nil {
			return err
		}
	}
	if err := resetCertificatesDir(); err != nil {
		return err
	}
	MarkCertificateStoreChanged()
	return installDefaultCertificates(TrustedCertDir)
}

func resetCertificatesDir() error {
	files, err := os.ReadDir(TrustedCertDir)
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := os.RemoveAll(filepath.Join(TrustedCertDir, file.Name())); err != nil {
			return err
		}
	}
	return nil
}
