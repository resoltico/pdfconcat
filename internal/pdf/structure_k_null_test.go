// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"strings"
	"testing"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func structureChildSlotFixture(root bool, form string) *pdffixture.Doc {
	doc := structureMapFixture("Span", "")
	doc.Version = "2.0"
	object := 11
	if root {
		object = 6
		doc.Objs[2] = bytes.ReplaceAll(doc.Objs[2], []byte("/StructParents 0"), nil)
		doc.Objs[3] = admissionStream("", "/Artifact BMC 0 0 10 10 re f EMC")
		doc.Objs[5] = []byte("<< /Type /StructTreeRoot >>")
		doc.Objs = doc.Objs[:6]
	} else {
		doc.Objs[6] = bytes.ReplaceAll(doc.Objs[6], []byte("/K 9 0 R"), []byte("/K [9 0 R 11 0 R]"))
		doc.Objs = append(doc.Objs, []byte("<< /Type /StructElem /S /Div /P 7 0 R >>"))
	}
	switch form {
	case "literal array":
		admissionEntry(doc, object, "/K [null]")
	case "indirect array":
		admissionEntry(doc, object, "/K ["+structureNullValue(doc, "indirect")+"]")
	case "omitted":
	default:
		admissionEntry(doc, object, "/K "+structureNullValue(doc, form))
	}
	return doc
}

func TestStructureChildSlotsRefuseDeclaredNullInEffectivePDF20(t *testing.T) {
	for _, owner := range []struct {
		name, path string
		object     int
		root       bool
	}{
		{"root", "StructTreeRoot.K", 6, true},
		{"element", "StructTreeRoot.K.K", 11, false},
	} {
		for _, version := range []string{"1.7", "2.0", "catalog 2.0"} {
			for _, form := range []string{"omitted", "literal", "indirect", "literal array", "indirect array"} {
				t.Run(owner.name+"/"+version+"/"+form, func(t *testing.T) {
					doc := structureChildSlotFixture(owner.root, form)
					doc.Version = version
					if version == "catalog 2.0" {
						doc.Version = "1.7"
						admissionEntry(doc, 1, "/Version /2.0")
					}
					data := doc.Bytes()
					_, _, findings, sourceErr := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
					outputErr := Verify(t.Context(), data, 1)
					if form == "omitted" || version == "1.7" && !strings.HasSuffix(form, "array") {
						if sourceErr != nil || len(findings) != 0 || outputErr != nil {
							t.Fatalf("valid control: source %v %v, output %v (%s)", sourceErr, findings, outputErr, verificationDetail(outputErr))
						}
						return
					}
					path := owner.path
					if strings.HasSuffix(form, "array") {
						path += "[0]"
					}
					for _, outcome := range []struct {
						err  error
						code diag.Code
					}{{sourceErr, diag.SourceInvalid}, {outputErr, diag.OutputInvalid}} {
						if outcome.err == nil {
							t.Errorf("%s unexpectedly accepted declared null", outcome.code)
							continue
						}
						diagnostic := Diagnostic(outcome.err)
						loc := diagnostic.PDFLocation
						if diagnostic.Code != outcome.code || loc == nil || loc.Object != owner.object || loc.Path != path {
							t.Errorf("%s: wrong diagnostic: %s (%s) at %+v", outcome.code, diagnostic.Code, diagnostic.Detail, loc)
						}
					}
					_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{Structure: packet.StructureDiscard})
					if err != nil {
						t.Fatalf("explicit discard: %v (%s)", err, verificationDetail(err))
					}
					admissionFinding(t, findings, diag.SourceStructureRemoved)
				})
			}
		}
	}
}

func TestPDF20StructureParentTreeStillPermitsNullHoles(t *testing.T) {
	for _, form := range []string{"literal", "indirect"} {
		t.Run(form, func(t *testing.T) {
			doc := structureMapFixture("Span", "")
			doc.Version = "2.0"
			value := structureNullValue(doc, form)
			doc.Objs[7] = []byte("<< /Nums [0 [10 0 R " + value + "]] >>")
			data := doc.Bytes()
			_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
			if err != nil || len(findings) != 0 {
				t.Fatalf("source ParentTree hole: %v %v", err, findings)
			}
			if err = Verify(t.Context(), data, 1); err != nil {
				t.Fatalf("strict ParentTree hole: %v (%s)", err, verificationDetail(err))
			}
		})
	}
}
