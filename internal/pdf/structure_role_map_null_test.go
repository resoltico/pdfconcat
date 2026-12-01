// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"fmt"
	"testing"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

func TestExplicitNullStructureRoleMappings(t *testing.T) {
	for _, scope := range []struct {
		name, role, namespace, mapKey, path string
		owner                               int
	}{
		{"global", "Span", "", "RoleMap", `StructTreeRoot.RoleMap["Span"]`, 6},
		{"standard namespace", "Strong", pdf20StructureNamespace, "RoleMapNS", `Namespace.RoleMapNS["Strong"]`, 11},
	} {
		for _, tc := range []struct {
			name, target string
			indirectMap  bool
			refuse       bool
		}{
			{name: "omitted entry"},
			{name: "valid named mapping", target: "/Quote", indirectMap: true},
			{"literal null", "null", false, true},
			{"literal null in indirect map", "null", true, true},
			{"indirect null", "ref", false, true},
			{"indirect null in indirect map", "ref", true, true},
			{"invalid number", "42", false, true},
		} {
			t.Run(scope.name+"/"+tc.name, func(t *testing.T) {
				doc := emphasisFixture(scope.role, scope.namespace)
				doc.Objs[2] = bytes.ReplaceAll(doc.Objs[2], []byte("/Font << /F1 5 0 R >>"), nil)
				doc.Objs[3] = admissionStream("", "/Span <</MCID 0>> BDC 0 0 10 10 re f EMC")
				if scope.namespace == "" {
					doc.Version = "1.4"
				}
				target, owner := tc.target, scope.owner
				if target == "ref" {
					doc.Objs = append(doc.Objs, []byte("null"))
					target = fmt.Sprintf("%d 0 R", len(doc.Objs))
				}
				entry := ""
				if target != "" {
					entry = "/" + scope.role + " " + target
				}
				mapping := "<< " + entry + " >>"
				if tc.indirectMap {
					doc.Objs = append(doc.Objs, []byte(mapping))
					owner = len(doc.Objs)
					mapping = fmt.Sprintf("%d 0 R", owner)
				}
				admissionEntry(doc, scope.owner, "/"+scope.mapKey+" "+mapping)
				data := doc.Bytes()
				_, _, findings, sourceErr := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
				outputErr := Verify(t.Context(), data, 1)
				if !tc.refuse {
					if sourceErr != nil || outputErr != nil {
						t.Fatalf("valid control: source %v, output %v (%s)", sourceErr, outputErr, verificationDetail(outputErr))
					}
					return
				}
				for _, result := range []struct {
					err  error
					code diag.Code
				}{{sourceErr, diag.SourceInvalid}, {outputErr, diag.OutputInvalid}} {
					if result.err == nil {
						t.Errorf("%s: expected refusal", result.code)
						continue
					}
					finding := Diagnostic(result.err)
					want := diag.PDFLocation{Object: owner, Path: scope.path}
					if finding.Code != result.code || finding.PDFLocation == nil || *finding.PDFLocation != want {
						t.Errorf("%s: got %s at %+v (%s), want %+v", result.code, finding.Code, finding.PDFLocation, finding.Detail, want)
					}
				}
				if len(findings) != 0 {
					t.Errorf("refused source reported a repair: %v", findings)
				}
				_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{Structure: packet.StructureDiscard})
				admissionFinding(t, findings, diag.SourceStructureRemoved)
				if err != nil {
					t.Fatalf("explicit discard: %v", err)
				}
			})
		}
	}
}

func verificationDetail(err error) string {
	if err == nil {
		return ""
	}
	return Diagnostic(err).Detail
}
