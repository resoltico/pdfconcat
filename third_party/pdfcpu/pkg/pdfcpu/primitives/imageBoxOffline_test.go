//go:build !pdfcpu_network
// +build !pdfcpu_network

/*
Copyright 2026 The pdfcpu Authors.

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

package primitives

import (
	"errors"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// TestOnlineImageIsNotCompiled verifies default builds refuse remote images
// unless offline mode already skips them.
func TestOnlineImageIsNotCompiled(t *testing.T) {
	pdf := &PDF{}
	ib := &ImageBox{Src: "https://pdfcpu-offline-image.invalid/image.png", pdf: pdf}
	if _, err := ib.resource(); !errors.Is(err, model.ErrNetworkDisabled) {
		t.Fatalf("online image: %v", err)
	}
	pdf.Offline = true
	if reader, err := ib.resource(); reader != nil || err != nil {
		t.Fatalf("offline image: reader=%v, err=%v", reader, err)
	}
}
