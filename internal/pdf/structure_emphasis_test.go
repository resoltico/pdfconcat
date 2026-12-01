// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func emphasisFixture(role, namespace string) *pdffixture.Doc {
	doc := pdffixture.Tagged("SAMPLE TEXT")
	doc.Objs[6] = []byte("<< /Type /StructElem /S /Document /P 6 0 R /K 9 0 R >>")
	doc.Objs[7] = []byte("<< /Nums [0 [10 0 R]] >>")
	doc.Objs = append(doc.Objs,
		[]byte("<< /Type /StructElem /S /P /P 7 0 R /K 10 0 R >>"),
		[]byte("<< /Type /StructElem /S /"+role+" /P 9 0 R /Pg 3 0 R /K 0 /Lang (en-GB) >>"))
	if namespace != "" {
		doc.Version = "2.0"
		doc.Objs = append(doc.Objs, []byte("<< /Type /Namespace /NS ("+namespace+") >>"))
		admissionEntry(doc, 6, "/Namespaces [11 0 R]")
		admissionEntry(doc, 10, "/NS 11 0 R")
		if namespace == pdf17StructureNamespace || namespace == pdf20StructureNamespace {
			admissionEntry(doc, 7, "/NS 11 0 R")
			admissionEntry(doc, 9, "/NS 11 0 R")
		}
	}
	return doc
}

func TestStructureEmphasisAdmissionAndReopenedPolicy(t *testing.T) {
	for _, role := range []string{"Strong", "Em"} {
		t.Run(role, func(t *testing.T) {
			doc := emphasisFixture(role, "")
			control := emphasisFixture("Span", "")
			s, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
			if err != nil || len(findings) != 1 {
				t.Fatalf("admission: %v, %v", err, findings)
			}
			finding := findings[0]
			if finding.Code != diag.SourceStructureEmphasisNormalized || !strings.Contains(finding.Message, role) ||
				finding.PDFLocation == nil || finding.PDFLocation.Object != 10 || finding.PDFLocation.Path != "StructTreeRoot.K.S" {
				t.Fatalf("emphasis evidence: %+v", finding)
			}
			element, err := s.DereferenceDict(*types.NewIndirectRef(10, 0))
			if err != nil || element["S"] != types.Name("Span") || element["K"] != types.Integer(0) ||
				element["Lang"] != types.StringLiteral("en-GB") || element["P"] != *types.NewIndirectRef(9, 0) {
				t.Fatalf("retained element: %v %v", element, err)
			}
			root, err := structureRoot(s)
			if err != nil || root["RoleMap"] != nil {
				t.Fatalf("repair installed a global role map: %v %v", root, err)
			}
			if err := Verify(t.Context(), control.Bytes(), 1); err != nil {
				t.Fatalf("strict control: %v", err)
			}
			if err := Verify(t.Context(), doc.Bytes(), 1); err == nil || !strings.Contains(Diagnostic(err).Detail, "has no binding") {
				t.Fatalf("strict reopened boundary admitted %s: %v", role, err)
			}
			_, _, findings, err = readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{Structure: packet.StructureDiscard})
			if err != nil || len(findings) != 1 || findings[0].Code != diag.SourceStructureRemoved {
				t.Fatalf("discard policy: %v %v", err, findings)
			}
		})
	}
}

func TestStructureRoleBindingLocationsAndNamespaces(t *testing.T) {
	for _, tc := range []struct {
		name, role, namespace, roleMap, path string
		object                               int
	}{
		{name: "explicit mapping", role: "Strong", roleMap: "/RoleMap << /Strong /Span >>"},
		{name: "explicit PDF 2 emphasis", role: "Strong", namespace: pdf20StructureNamespace},
		{name: "explicit PDF 1.7 span", role: "Span", namespace: pdf17StructureNamespace},
		{name: "custom namespace", role: "CustomInline", namespace: "urn:fixture:custom"},
		{"unmapped default", "BogusRole", "", "", "StructTreeRoot.K.S", 10},
		{"default alias", "Custom", "", "/RoleMap << /Custom /Strong >>", "StructTreeRoot.K.S", 10},
		{"malformed mapping", "Strong", "", "/RoleMap << /Strong 42 >>", `StructTreeRoot.RoleMap["Strong"]`, 6},
		{"null map does not bind an unknown role", "BogusRole", "", "/RoleMap << /BogusRole null >>", "StructTreeRoot.K.S", 10},
		{"null map does not bind an alias", "Custom", "", "/RoleMap << /Custom /Strong /Strong null >>", "StructTreeRoot.K.S", 10},
		{"cycle", "Strong", "", "/RoleMap << /Strong /Custom /Custom /Strong >>", `StructTreeRoot.RoleMap["Custom"]`, 6},
		{"remapped span", "Strong", "", "/RoleMap << /Span /P >>", "StructTreeRoot.K.S", 10},
		{"unknown PDF 2 role", "BogusRole", pdf20StructureNamespace, "", "StructTreeRoot.K.S", 10},
		{"explicit PDF 1.7 emphasis", "Em", pdf17StructureNamespace, "", "StructTreeRoot.K.S", 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := emphasisFixture(tc.role, tc.namespace)
			if tc.roleMap != "" {
				admissionEntry(doc, 6, tc.roleMap)
			}
			_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
			if tc.path == "" {
				if err != nil || slices.ContainsFunc(findings, emphasisFinding) {
					t.Fatalf("valid role: %v %v", err, findings)
				}
				return
			}
			if err == nil || len(findings) != 0 {
				t.Fatalf("invalid role: %v %v", err, findings)
			}
			finding := Diagnostic(err)
			if finding.PDFLocation == nil || finding.PDFLocation.Object != tc.object || finding.PDFLocation.Path != tc.path {
				t.Fatalf("incorrect location: %v, %+v", err, finding.PDFLocation)
			}
		})
	}
}

func TestStructureRoleMapValidatesTerminalVocabulary(t *testing.T) {
	for _, target := range []string{"Strong", "BogusRole"} {
		t.Run(target, func(t *testing.T) {
			doc := emphasisFixture("CustomInline", "urn:fixture:custom")
			doc.Objs = append(doc.Objs, []byte("<< /Type /Namespace /NS ("+pdf20StructureNamespace+") >>"))
			doc.Objs[5] = bytes.ReplaceAll(doc.Objs[5], []byte("[11 0 R]"), []byte("[11 0 R 12 0 R]"))
			admissionEntry(doc, 11, "/RoleMapNS << /CustomInline [/"+target+" 12 0 R] >>")
			_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
			if target == "Strong" {
				if err != nil || slices.ContainsFunc(findings, emphasisFinding) {
					t.Fatalf("valid terminal: %v %v", err, findings)
				}
			} else if err == nil || Diagnostic(err).PDFLocation == nil ||
				Diagnostic(err).PDFLocation.Path != `Namespace.RoleMapNS["CustomInline"]` {
				t.Fatalf("invalid terminal not located in the map: %v", err)
			}
		})
	}
}

func TestPDF20HeadingNames(t *testing.T) {
	for _, name := range []string{"H", "H1", "H7", "H100000000000000000000000", "THead"} {
		if !standardPDF20Role(name) {
			t.Errorf("refused standard PDF 2 role %q", name)
		}
	}
	for _, name := range []string{"H0", "H-1", "H+1", "H01", "H1x", "H١", "Thead", "Note"} {
		if standardPDF20Role(name) {
			t.Errorf("accepted nonstandard PDF 2 role %q", name)
		}
	}
}

func emphasisFinding(finding diag.Diagnostic) bool {
	return finding.Code == diag.SourceStructureEmphasisNormalized
}
