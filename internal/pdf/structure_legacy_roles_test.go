// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"strings"
	"testing"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

func TestLegacyRoleMapChecksDeclarationsAndVersionedVocabulary(t *testing.T) {
	for _, tc := range []struct {
		name, version, role, entries, detail string
	}{
		{"legacy paragraph", "1.3", "P", "/P /Art", ""},
		{"later standard name as an alias", "1.4", "Ruby", "/Ruby /Span", ""},
		{"unbound later standard name", "1.4", "Ruby", "", "has no binding"},
		{"later standard role", "1.5", "Ruby", "", ""},
		{"malformed inactive declaration", "1.4", "P", "/P 42", "role map target must be a name"},
		{"invalid inactive reference", "1.4", "P", "/P 999 0 R", "must refer to a live object"},
		{"cyclic inactive declarations", "1.4", "P", "/P /Art /Art /P", "cyclic structure role map"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := structureMapFixture(tc.role, "")
			doc.Version = tc.version
			if tc.entries != "" {
				admissionEntry(doc, 6, "/RoleMap << "+tc.entries+" >>")
			}
			_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
			if tc.detail == "" {
				if err != nil || len(findings) != 0 {
					t.Fatalf("admission: %v %v", err, findings)
				}
			} else if err == nil || !strings.Contains(verificationDetail(err), tc.detail) {
				t.Fatalf("admission: %v (%s)", err, verificationDetail(err))
			}
		})
	}
}

func TestLegacyTableHeaderBindingsUseEffectiveRoles(t *testing.T) {
	for _, version := range []string{"1.4", "1.5"} {
		t.Run(version, func(t *testing.T) {
			doc := tableHeaderFixture(true, false)
			doc.Version = version
			doc.Objs[9] = bytes.Replace(doc.Objs[9], []byte("/RoleMap << "), []byte("/RoleMap << /TH /TD "), 1)
			_, _, findings := Inspect(t.Context(), doc.Bytes(), packet.StructurePreserve,
				[]SelectionRequest{{Item: "selected", Pages: []packet.PageRange{{First: 1, Last: 1}, {First: 3, Last: 3}}}})
			if version == "1.4" {
				if diag.Outcome(findings) != "ok" {
					t.Fatalf("legacy TH binding ceased to resolve: %v", findings)
				}
			} else if len(findings) != 1 || findings[0].Code != diag.SourceInvalid || !strings.Contains(findings[0].Detail, "does not identify a TH element") {
				t.Fatalf("later remapped TH escaped: %v", findings)
			}
		})
	}
}

func TestAsideFallbackUsesLegacyStandardGroupingRoles(t *testing.T) {
	doc := asideStructureFixture()
	admissionEntry(doc, 6, "/RoleMap << /Art /P /H2 /NonStruct >>")
	_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
	if err != nil || len(findings) != 1 || findings[0].Code != diag.SourceStructureAsideNormalized {
		t.Fatalf("legacy grouping or heading was remapped: %v %v", err, findings)
	}
	err = Verify(t.Context(), doc.Bytes(), 1)
	if err == nil || !strings.Contains(verificationDetail(err), "has no binding") {
		t.Fatalf("strict verification should refuse the unbound Aside: %v (%s)", err, verificationDetail(err))
	}
}
