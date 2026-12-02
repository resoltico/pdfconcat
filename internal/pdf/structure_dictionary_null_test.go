// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func structureNullValue(doc *pdffixture.Doc, form string) string {
	switch form {
	case "literal":
		return "null"
	case "indirect":
		doc.Objs = append(doc.Objs, []byte("null"))
		return fmt.Sprintf("%d 0 R", len(doc.Objs))
	case "wrong generation":
		doc.Objs = append(doc.Objs, []byte("null"))
		return fmt.Sprintf("%d 1 R", len(doc.Objs))
	}
	return form
}

func TestOptionalStructureDictionaryNulls(t *testing.T) {
	for _, key := range []string{"NS", "A", "C", "ID", "Pg", "ClassMap", "Stm", "MCR.Pg", "Ref", "BBox", "BBox without page scope"} {
		for _, form := range []string{"omitted", "literal", "indirect", "wrong generation"} {
			t.Run(key+"/"+form, func(t *testing.T) {
				doc := structureMapFixture("Span", "")
				if key == "NS" || key == "Ref" {
					doc.Version = "2.0"
				}
				if key == "Pg" || key == "BBox without page scope" {
					doc.Objs[9] = bytes.Replace(doc.Objs[9], []byte("/Pg 3 0 R /K 0"), []byte("/K << /Type /MCR /Pg 3 0 R /MCID 0 >>"), 1)
				}
				if key == "Stm" || key == "MCR.Pg" {
					doc.Objs[9] = bytes.Replace(doc.Objs[9], []byte("/K 0"), []byte("/K 11 0 R"), 1)
					doc.Objs = append(doc.Objs, []byte("<< /Type /MCR /MCID 0 >>"))
				}
				if form != "omitted" {
					value := structureNullValue(doc, form)
					switch key {
					case "ClassMap":
						admissionEntry(doc, 6, "/ClassMap << /Unused "+value+" >>")
					case "Stm":
						admissionEntry(doc, 11, "/Stm "+value)
					case "MCR.Pg":
						admissionEntry(doc, 11, "/Pg "+value)
					case "BBox", "BBox without page scope":
						admissionEntry(doc, 10, "/A << /O /Layout /BBox "+value+" >>")
					default:
						admissionEntry(doc, 10, "/"+key+" "+value)
					}
				}
				data := doc.Bytes()
				_, _, findings, sourceErr := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
				outputErr := Verify(t.Context(), data, 1)
				if form == "wrong generation" {
					if sourceErr == nil || outputErr == nil {
						t.Fatalf("invalid identity: source %v, output %v", sourceErr, outputErr)
					}
					return
				}
				if sourceErr != nil || outputErr != nil || len(findings) != 0 {
					t.Fatalf("source %v (%s), output %v (%s), findings %v", sourceErr, verificationDetail(sourceErr), outputErr, verificationDetail(outputErr), findings)
				}
				if form == "indirect" {
					output, findings := selectedPacket(t, doc, []packet.Item{
						&packet.SourceItem{Ref: "first", Path: "source"},
						&packet.SourceItem{Ref: "again", Path: "source"},
					}, packet.DefaultFitPolicy(packet.Size{Width: 400, Height: 600}))
					if output == "" || len(findings) != 0 {
						t.Fatalf("selection/composition: %v", findings)
					}
				}
			})
		}
	}
}

func TestStructureNullEntriesPreserveBindingRequirements(t *testing.T) {
	for _, tc := range []struct {
		name, key, value, detail string
	}{
		{"applied missing class", "C", "/Unused", "no ClassMap binding"},
		{"null K array member", "K", "[0 null]", "child is null"},
		{"null A array member", "A", "[null]", "attribute is null"},
		{"null C array member", "C", "[null]", "structure class must be"},
		{"indirect null K array member", "K", "[0 11 0 R]", "child is null"},
		{"indirect null A array member", "A", "[11 0 R]", "attribute is null"},
		{"indirect null C array member", "C", "[11 0 R]", "structure class must be"},
		{"indirect null Ref array member", "Ref", "[11 0 R]", "outside the structure hierarchy"},
		{"null Ref array member", "Ref", "[null]", "outside the structure hierarchy"},
		{"malformed attribute", "A", "(layout)", "attributes must be"},
		{"malformed ID", "ID", "/bad", "identifier must be"},
		{"missing required page", "Pg", "11 0 R", "absent page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := structureMapFixture("Span", "")
			if tc.key == "Ref" {
				doc.Version = "2.0"
			}
			if tc.key == "Pg" {
				doc.Objs[9] = bytes.ReplaceAll(doc.Objs[9], []byte("/Pg 3 0 R "), nil)
			}
			if tc.key == "K" {
				doc.Objs[9] = bytes.ReplaceAll(doc.Objs[9], []byte("/K 0 "), nil)
			}
			doc.Objs = append(doc.Objs, []byte("null"))
			admissionEntry(doc, 6, "/ClassMap << /Unused 11 0 R >>")
			admissionEntry(doc, 10, "/"+tc.key+" "+tc.value)
			_, _, _, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
			if err == nil || !strings.Contains(Diagnostic(err).Detail, tc.detail) {
				t.Fatalf("source accepted malformed structure or failed for another condition: %v (%s)", err, verificationDetail(err))
			}
			err = Verify(t.Context(), doc.Bytes(), 1)
			if err == nil || Diagnostic(err).Code != diag.OutputInvalid {
				t.Fatalf("strict verification accepted malformed structure: %v", err)
			}
		})
	}
}

func TestNullStructureIDTreeEntryRetainsIndexRules(t *testing.T) {
	for _, form := range []string{"omitted", "literal", "indirect"} {
		t.Run(form, func(t *testing.T) {
			doc := structureMapFixture("Span", "")
			admissionEntry(doc, 10, "/ID (element-id)")
			if form != "omitted" {
				value := structureNullValue(doc, form)
				admissionEntry(doc, 6, "/IDTree "+value)
			}
			data := doc.Bytes()
			_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
			if err != nil {
				t.Fatalf("source IDTree rebuild: %v (%s)", err, verificationDetail(err))
			}
			admissionFinding(t, findings, diag.SourceStructureIndexNormalized)
			err = Verify(t.Context(), data, 1)
			if err == nil || !strings.Contains(verificationDetail(err), "structure IDs and ID tree differ") {
				t.Fatalf("strict verification should require the reverse index: %v (%s)", err, verificationDetail(err))
			}
		})
	}
}
