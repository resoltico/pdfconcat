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

package validate

import (
	"errors"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// TestOnlineLinkCheckIsNotCompiled verifies default builds refuse online link checks.
func TestOnlineLinkCheckIsNotCompiled(t *testing.T) {
	if _, err := checkLinksOnline(t.Context(), &model.Context{}, []int{1}); !errors.Is(err, model.ErrNetworkDisabled) {
		t.Fatalf("online link check: %v", err)
	}
}
