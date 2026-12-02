// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package model

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func TestStrictSourceDuplicateSyntax(t *testing.T) {
	t.Run("header evidence", func(t *testing.T) {
		for _, tc := range []struct {
			name, prefix, header string
			recovered            bool
		}{
			{"exact", "", "6 1 obj\n", false},
			{"prefixed whitespace", "\x00\t\r\n ", "6 1 obj\n", false},
			{"prefixed comment", "% producer note\n\t", "6 1 obj\n", false},
			{"PDF token separators", "", "6\t1\r\nobj\n", false},
			{"comment separators", "", "6% first separator\n1% second separator\nobj", false},
			{"digits in separator comment", "", "6% separator 9\n1 obj\n", false},
			{"keyword in separator comment", "", "6% object note\n1 obj\n", false},
			{"shortened keyword", "", "6 1 bj\n", true},
			{"junk in object number", "", "6x 1 obj\n", true},
			{"junk in generation", "", "6 1x obj\n", true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				line := tc.prefix + tc.header + "<< >>"
				number, generation, evidence, err := ParseObjectAttributesWithEvidence(&line)
				if err != nil || number == nil || generation == nil || *number != 6 || *generation != 1 ||
					evidence.Offset != len(tc.prefix) || evidence.RecoveredSyntax != tc.recovered {
					t.Fatalf("unexpected object identity or header evidence: %v %v %+v %v", number, generation, evidence, err)
				}
				line = tc.prefix + tc.header + "<< >>"
				number, generation, err = ParseObjectAttributes(&line)
				if err != nil || number == nil || generation == nil || *number != 6 || *generation != 1 {
					t.Fatalf("ordinary header parsing disagrees: %v %v %v", number, generation, err)
				}
			})
		}
	})
	const entry = "/Type /ExtGState /Ty#70e /Ext#47State"
	base := "<< " + entry + " /Private << " + entry + " >> >>"
	line := base
	result, offsets, err := ParseSourceObjectWithRedundantExtGStateType(t.Context(), &line)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := result.Object.(types.Dict)
	if !ok || d.NameEntry("Type") == nil || *d.NameEntry("Type") != "ExtGState" {
		t.Fatalf("expected one canonical Type entry: %v", result.Object)
	}
	slices.Sort(offsets)
	if !slices.Equal(offsets, []int{0, strings.Index(base, "<< "+entry+" >>")}) {
		t.Fatalf("dictionary offsets: %v", offsets)
	}
	line = "<< /Private << " + entry + " >> /Root 1 0 R /Root 1 0 R >>"
	if _, offsets, err := ParseSourceObjectWithRedundantExtGStateType(t.Context(), &line); !errors.Is(err, errDictionaryDuplicateKey) || len(offsets) != 0 {
		t.Fatalf("unsuccessful parse exposed its earlier finding: %v, %v", offsets, err)
	}

	line = "<< /Info 5 0 R /In#66o 5 0 R /Info 6 1 R /Root 1 0 R >>"
	result, refs, err := ParseClassicSourceTrailerWithRepeatedInfo(t.Context(), &line)
	if err != nil {
		t.Fatal(err)
	}
	d, ok = result.Object.(types.Dict)
	if !ok || d["Info"] != nil || !slices.Equal(refs, types.Array{*types.NewIndirectRef(5, 0), *types.NewIndirectRef(5, 0), *types.NewIndirectRef(6, 1)}) {
		t.Fatalf("trailer dictionary %v, original edges %v", result.Object, refs)
	}
	line = "<< /Info 5 0 R /Info 6 0 R /Root 1 0 R /Root 1 0 R >>"
	if _, refs, err := ParseClassicSourceTrailerWithRepeatedInfo(t.Context(), &line); !errors.Is(err, errDictionaryDuplicateKey) || len(refs) != 0 {
		t.Fatalf("unsuccessful trailer parse exposed its earlier edges: %v, %v", refs, err)
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	line = base
	if _, offsets, err := ParseSourceObjectWithRedundantExtGStateType(cancelled, &line); !errors.Is(err, context.Canceled) || len(offsets) != 0 {
		t.Fatalf("cancelled parse returned %v, %v", offsets, err)
	}
}
