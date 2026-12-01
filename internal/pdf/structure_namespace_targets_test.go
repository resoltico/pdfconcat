// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	packet "github.com/resoltico/pdfconcat/internal/core"
)

func TestNamespaceMapTargetsDoNotRequireElementMembership(t *testing.T) {
	for _, tc := range []struct {
		name, listed, element, target, detail string
	}{
		{"listed control", "11 0 R 12 0 R 13 0 R", "MyInline", "[/Bridge 12 0 R]", ""},
		{"mapping targets only", "11 0 R", "MyInline", "[/Bridge 12 0 R]", ""},
		{"unlisted element NS", "12 0 R 13 0 R", "MyInline", "[/Bridge 12 0 R]", "absent from Namespaces"},
		{"target generation differs", "11 0 R", "MyInline", "[/Bridge 12 1 R]", ""},
		{"target role absent", "11 0 R", "MyInline", "[/Unknown 13 0 R]", "has no binding"},
		{"target namespace cycle", "11 0 R", "MyInline", "[/MyInline 11 0 R]", "cyclic namespace role mapping"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := structureMapFixture(tc.element, "urn:fixture:custom")
			doc.Objs[5] = bytes.Replace(doc.Objs[5], []byte("/Namespaces [11 0 R]"), []byte("/Namespaces ["+tc.listed+"]"), 1)
			admissionEntry(doc, 6, "/RoleMap << /Local /Quote >>")
			admissionEntry(doc, 11, "/RoleMapNS << /MyInline "+tc.target+" >>")
			doc.Objs = append(doc.Objs,
				[]byte("<< /NS (urn:fixture:bridge) /RoleMapNS << /Bridge [/Strong 13 0 R] /Spare /Local >> >>"),
				[]byte("<< /NS ("+pdf20StructureNamespace+") >>"),
			)
			data := doc.Bytes()
			_, _, findings, sourceErr := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
			outputErr := Verify(t.Context(), data, 1)
			if tc.detail != "" || tc.name == "target generation differs" {
				for _, err := range []error{sourceErr, outputErr} {
					if err == nil || tc.detail != "" && !strings.Contains(verificationDetail(err), tc.detail) {
						t.Fatalf("malformed namespace: %v (%s)", err, verificationDetail(err))
					}
				}
				return
			}
			if sourceErr != nil || outputErr != nil || len(findings) != 0 {
				t.Fatalf("source %v (%s), output %v (%s), findings %v", sourceErr, verificationDetail(sourceErr), outputErr, verificationDetail(outputErr), findings)
			}
			if tc.name == "mapping targets only" {
				path, findings := selectedPacket(t, doc, []packet.Item{&packet.SourceItem{Ref: "first", Path: "source"}}, nil)
				if path == "" || len(findings) != 0 {
					t.Fatalf("composition: %v", findings)
				}
				s, err := readOutput(t.Context(), readPDF(t, path))
				if err != nil {
					t.Fatal(err)
				}
				root, err := structureRoot(s)
				if err != nil {
					t.Fatal(err)
				}
				list, err := s.DereferenceArray(root["Namespaces"])
				if err != nil || len(list) != 1 {
					t.Fatalf("serialized element namespace list: %v %v", list, err)
				}
				start, err := s.DereferenceDict(list[0])
				if err != nil {
					t.Fatal(err)
				}
				startMap, err := s.DereferenceDict(start["RoleMapNS"])
				if err != nil {
					t.Fatal(err)
				}
				link, err := s.DereferenceArray(startMap["MyInline"])
				if err != nil || len(link) != 2 || link[0] != types.Name("Bridge") {
					t.Fatalf("serialized mapping link: %v %v", link, err)
				}
				bridge, err := s.DereferenceDict(link[1])
				if err != nil {
					t.Fatal(err)
				}
				bridgeMap, err := s.DereferenceDict(bridge["RoleMapNS"])
				if err != nil || bridgeMap["Spare"] != types.Name("PC1_Local") {
					t.Fatalf("unlisted namespace map lost its renamed binding: %v %v", bridgeMap, err)
				}
			}
		})
	}
}
