// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/resoltico/pdfconcat/internal/pdffixture"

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
			{"literal null", "null", false, false},
			{"literal null in indirect map", "null", true, false},
			{"indirect null", "ref", false, false},
			{"indirect null in indirect map", "ref", true, false},
			{"invalid number", "42", false, true},
			{"invalid string", "(Quote)", true, true},
			{"wrong reference generation", "badref", true, true},
		} {
			t.Run(scope.name+"/"+tc.name, func(t *testing.T) {
				doc := structureMapFixture(scope.role, scope.namespace)
				target, owner := tc.target, scope.owner
				switch target {
				case "ref":
					doc.Objs = append(doc.Objs, []byte("null"))
					target = fmt.Sprintf("%d 0 R", len(doc.Objs))
				case "badref":
					doc.Objs = append(doc.Objs, []byte("null"))
					target = fmt.Sprintf("%d 1 R", len(doc.Objs))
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
					if sourceErr != nil || outputErr != nil || len(findings) != 0 {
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
					if finding.Code != result.code || finding.PDFLocation == nil ||
						(tc.target != "badref" || result.code != diag.OutputInvalid) && *finding.PDFLocation != want {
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

func structureMapFixture(role, namespace string) *pdffixture.Doc {
	doc := emphasisFixture(role, namespace)
	doc.Objs[2] = bytes.ReplaceAll(doc.Objs[2], []byte("/Font << /F1 5 0 R >>"), nil)
	doc.Objs[3] = admissionStream("", "/Span <</MCID 0>> BDC 0 0 10 10 re f EMC")
	if namespace == "" {
		doc.Version = "1.4"
	}
	return doc
}

func TestOptionalStructureNamespaceType(t *testing.T) {
	for _, tc := range []struct {
		name, entry, object string
		valid               bool
	}{
		{"present", "/Type /Namespace", "", true},
		{"omitted", "", "", true},
		{"literal null", "/Type null", "", true},
		{"indirect null", "/Type 12 0 R", "null", true},
		{"indirect name", "/Type 12 0 R", "/Namespace", true},
		{"wrong name", "/Type /SomethingElse", "", false},
		{"numeric type", "/Type 12", "", false},
		{"string type", "/Type (Namespace)", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := structureMapFixture("Strong", pdf20StructureNamespace)
			doc.Objs[10] = []byte("<< /NS (" + pdf20StructureNamespace + ") " + tc.entry + " >>")
			if tc.object != "" {
				doc.Objs = append(doc.Objs, []byte(tc.object))
			}
			data := doc.Bytes()
			_, _, findings, sourceErr := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
			outputErr := Verify(t.Context(), data, 1)
			if tc.valid {
				if sourceErr != nil || outputErr != nil || len(findings) != 0 {
					t.Fatalf("source: %v, %v, output: %v (%s)", sourceErr, findings, outputErr, verificationDetail(outputErr))
				}
				return
			}
			for _, err := range []error{sourceErr, outputErr} {
				if err == nil {
					t.Fatal("invalid namespace Type passed")
				}
				where := Diagnostic(err).PDFLocation
				if where == nil || where.Object != 11 || !strings.HasSuffix(where.Path, ".Type") {
					t.Fatalf("incorrect namespace Type location: %+v", where)
				}
			}
		})
	}
}

func TestNullStructureRoleMappingsComposeAsOmitted(t *testing.T) {
	for _, scope := range []struct {
		name, role, namespace string
		owner                 int
	}{
		{"global", "Span", "", 6},
		{"namespace", "Strong", pdf20StructureNamespace, 11},
	} {
		for _, tc := range []struct {
			name, entry string
			indirect    bool
		}{
			{"omitted entry", "", false},
			{"omitted entry in indirect map", "", true},
			{"literal null", "null", false},
			{"literal null in indirect map", "null", true},
			{"indirect null", "ref", false},
			{"indirect null in indirect map", "ref", true},
		} {
			t.Run(scope.name+"/"+tc.name, func(t *testing.T) {
				doc := structureMapFixture(scope.role, scope.namespace)
				mapKey, entries := "RoleMap", "/Named /Quote"
				if scope.namespace != "" {
					// Qualify namespace import without the optional Type key,
					// with a map binding that must follow each renamed global role.
					doc.Objs[10] = []byte("<< /NS (" + scope.namespace + ") >>")
					admissionEntry(doc, 6, "/RoleMap << /Named /Quote >>")
					mapKey, entries = "RoleMapNS", "/Local /Named /AliasOfStrong [/Strong 11 0 R]"
				}
				target := tc.entry
				if target == "ref" {
					doc.Objs = append(doc.Objs, []byte("null"))
					target = fmt.Sprintf("%d 0 R", len(doc.Objs))
				}
				if target != "" {
					entries += " /" + scope.role + " " + target
				}
				mapping := "<< " + entries + " >>"
				if tc.indirect {
					doc.Objs = append(doc.Objs, []byte(mapping))
					mapping = fmt.Sprintf("%d 0 R", len(doc.Objs))
				}
				admissionEntry(doc, scope.owner, "/"+mapKey+" "+mapping)
				output, findings := selectedPacket(t, doc, []packet.Item{
					&packet.SourceItem{Ref: "first", Path: "source"},
					&packet.SourceItem{Ref: "second", Path: "source"},
				}, nil)
				if len(findings) != 0 {
					t.Fatal(findings)
				}
				out, err := readOutput(t.Context(), readPDF(t, output))
				if err != nil {
					t.Fatal(err)
				}
				root, err := structureRoot(out)
				if err != nil {
					t.Fatal(err)
				}
				roles, err := out.DereferenceDict(root["RoleMap"])
				if err != nil || len(roles) != 2 || roles["PC1_Named"] != types.Name("Quote") || roles["PC2_Named"] != types.Name("Quote") {
					t.Fatalf("serialized global role map: %v, %v", roles, err)
				}
				spaces, err := out.DereferenceArray(root["Namespaces"])
				if err != nil {
					t.Fatal(err)
				}
				if scope.namespace != "" {
					if len(spaces) != 2 {
						t.Fatalf("serialized namespaces: %v", spaces)
					}
					for i, ref := range spaces {
						space, err := out.DereferenceDict(ref)
						if err != nil {
							t.Fatal(err)
						}
						mapping, err := out.DereferenceDict(space["RoleMapNS"])
						if err != nil || len(mapping) != 2 || mapping["Local"] != types.Name(fmt.Sprintf("PC%d_Named", i+1)) {
							t.Fatalf("serialized namespace role map: %v, %v", mapping, err)
						}
						alias, err := out.DereferenceArray(mapping["AliasOfStrong"])
						if err != nil || len(alias) != 2 || alias[0] != types.Name("Strong") || alias[1] != ref {
							t.Fatalf("serialized namespace alias: %v, %v", alias, err)
						}
					}
				}
				rolesRetained := 0
				err = structureElements(t.Context(), out, root["K"], nil, func(d types.Dict, _ types.Object) error {
					if d["S"] == types.Name(scope.role) {
						if (d["NS"] != nil) != (scope.namespace != "") {
							t.Fatalf("role changed namespace: %v", d)
						}
						rolesRetained++
					}
					return nil
				}, 0)
				if err != nil || rolesRetained != 2 {
					t.Fatalf("retained roles: %d, %v", rolesRetained, err)
				}
			})
		}
	}
}

func TestNullDefaultRoleMappingKeepsEmphasisRepairSourceOnly(t *testing.T) {
	doc := structureMapFixture("Strong", "")
	admissionEntry(doc, 6, "/RoleMap << /Strong 11 0 R >>")
	doc.Objs = append(doc.Objs, []byte("null"))
	data := doc.Bytes()
	_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
	if err != nil || len(findings) != 1 || findings[0].Code != diag.SourceStructureEmphasisNormalized {
		t.Fatalf("source emphasis normalization: %v, %v", err, findings)
	}
	err = Verify(t.Context(), data, 1)
	if err == nil || !strings.Contains(Diagnostic(err).Detail, "has no binding") {
		t.Fatalf("strict verification normalized an unbound role: %v", err)
	}
}
