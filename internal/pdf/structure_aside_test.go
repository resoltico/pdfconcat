// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func asideStructureFixture() *pdffixture.Doc {
	doc := structureMapFixture("P", "")
	doc.Objs[3] = admissionStream("", "/H2 <</MCID 0>> BDC 0 0 10 10 re f EMC /P <</MCID 1>> BDC 0 20 10 10 re f EMC")
	doc.Objs[7] = []byte("<< /Nums [0 [12 0 R 10 0 R]] >>")
	doc.Objs[8] = []byte("<< /Type /StructElem /S /Art /P 7 0 R /K 11 0 R >>")
	doc.Objs[9] = []byte("<< /Type /StructElem /S /P /P 11 0 R /Pg 3 0 R /K 1 >>")
	doc.Objs = append(doc.Objs,
		[]byte("<< /Type /StructElem /S /Aside /P 9 0 R /Lang (en-GB) /K [12 0 R 10 0 R] >>"),
		[]byte("<< /Type /StructElem /S /H2 /P 11 0 R /Pg 3 0 R /K 0 >>"),
	)
	return doc
}

func TestAsideFallbackPreservesOriginalGroupingAndBindings(t *testing.T) {
	doc := asideStructureFixture()
	doc.Objs[8] = bytes.ReplaceAll(doc.Objs[8], []byte("/S /Art"), []byte("/S /Article"))
	doc.Objs[9] = bytes.ReplaceAll(doc.Objs[9], []byte("/S /P"), []byte("/S /BodyText"))
	doc.Objs = append(doc.Objs, []byte("null"))
	admissionEntry(doc, 6, "/RoleMap << /Article /Art /BodyText /P /Aside 13 0 R >>")
	admissionEntry(doc, 11, "/NS 13 0 R")
	data := doc.Bytes()
	s, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{})
	if err != nil || len(findings) != 1 || findings[0].Code != diag.SourceStructureAsideNormalized {
		t.Fatalf("admission: %v, %v", err, findings)
	}
	where := findings[0].PDFLocation
	if where == nil || where.Object != 11 || where.Path != "StructTreeRoot.K.S" || !strings.Contains(findings[0].Message, "role was lost") {
		t.Fatalf("incorrect aside warning: %+v", findings[0])
	}
	aside, err := s.DereferenceDict(*types.NewIndirectRef(11, 0))
	if err != nil || aside["S"] != types.Name("Div") || aside["P"] != *types.NewIndirectRef(9, 0) || aside["Lang"] != types.StringLiteral("en-GB") {
		t.Fatalf("aside: %v %v", aside, err)
	}
	kids, err := s.DereferenceArray(aside["K"])
	if err != nil || len(kids) != 2 || kids[0] != *types.NewIndirectRef(12, 0) || kids[1] != *types.NewIndirectRef(10, 0) {
		t.Fatalf("aside children: %v %v", kids, err)
	}
	root, err := structureRoot(s)
	if err != nil {
		t.Fatal(err)
	}
	roles, err := readRoleMap(t.Context(), s, root["RoleMap"], diag.PDFLocation{})
	if err != nil || len(roles) != 2 || roles["Div"] != nil || roles["Aside"] != nil {
		t.Fatalf("fallback added a global role binding: %v %v", roles, err)
	}
	if err = Verify(t.Context(), data, 1); err == nil || !strings.Contains(verificationDetail(err), "has no binding") {
		t.Fatalf("strict verification should refuse the unrepaired source: %v (%s)", err, verificationDetail(err))
	}
	_, _, findings, err = readSourceReader(t.Context(), bytes.NewReader(data), SourcePolicies{Structure: packet.StructureDiscard})
	if err != nil || len(findings) != 1 || findings[0].Code != diag.SourceStructureRemoved {
		t.Fatalf("explicit discard: %v %v", err, findings)
	}
}

func TestAsideFallbackLeavesValidBindingsInForce(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		doc := asideStructureFixture()
		if explicit {
			doc.Version = "2.0"
			doc.Objs[8] = bytes.ReplaceAll(doc.Objs[8], []byte("/S /Art"), []byte("/S /Sect"))
			doc.Objs = append(doc.Objs, []byte("<< /NS ("+pdf20StructureNamespace+") >>"))
			admissionEntry(doc, 6, "/Namespaces [13 0 R]")
			for _, number := range []int{7, 9, 10, 11, 12} {
				admissionEntry(doc, number, "/NS 13 0 R")
			}
		} else {
			admissionEntry(doc, 6, "/RoleMap << /Aside /Div >>")
		}
		s, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
		if err != nil || len(findings) != 0 {
			t.Fatalf("valid aside binding: %v %v", err, findings)
		}
		aside, err := s.DereferenceDict(*types.NewIndirectRef(11, 0))
		if err != nil || aside["S"] != types.Name("Aside") {
			t.Fatalf("valid Aside changed: %v %v", aside, err)
		}
		if err = Verify(t.Context(), doc.Bytes(), 1); err != nil {
			t.Fatalf("strict control: %v (%s)", err, verificationDetail(err))
		}
		path, findings := selectedPacket(t, doc, []packet.Item{&packet.SourceItem{Ref: "source", Path: "source"}}, nil)
		if path == "" || len(findings) != 0 {
			t.Fatalf("composition: %v", findings)
		}
		out, err := readOutput(t.Context(), readPDF(t, path))
		if err != nil {
			t.Fatal(err)
		}
		root, err := structureRoot(out)
		if err != nil {
			t.Fatal(err)
		}
		wantRole := types.Name("PC1_Aside")
		if explicit {
			wantRole = "Aside"
		} else {
			roles, err := out.DereferenceDict(root["RoleMap"])
			if err != nil || roles["PC1_Aside"] != types.Name("Div") {
				t.Fatalf("serialized explicit map: %v %v", roles, err)
			}
		}
		count := 0
		err = structureElements(t.Context(), out, root["K"], nil, func(element types.Dict, _ types.Object) error {
			if element["S"] == wantRole {
				count++
				if (element["NS"] != nil) != explicit {
					t.Fatalf("composed Aside changed namespace: %v", element)
				}
			}
			return nil
		}, 0)
		if err != nil || count != 1 {
			t.Fatalf("composed Aside count: %d %v", count, err)
		}
	}
}

func TestAsideFallbackRefusesUnsupportedSourceShapes(t *testing.T) {
	for _, tc := range []struct {
		name, detail string
		change       func(*pdffixture.Doc)
	}{
		{"inline parent", "ordinary grouping parent", func(d *pdffixture.Doc) {
			d.Objs[8] = bytes.ReplaceAll(d.Objs[8], []byte("/S /Art"), []byte("/S /P"))
		}},
		{"parent alias to inline", "ordinary grouping parent", func(d *pdffixture.Doc) {
			d.Objs[8] = bytes.ReplaceAll(d.Objs[8], []byte("/S /Art"), []byte("/S /Article"))
			admissionEntry(d, 6, "/RoleMap << /Article /P >>")
		}},
		{"unsupported child", "only paragraph or heading children", func(d *pdffixture.Doc) {
			d.Objs[9] = bytes.ReplaceAll(d.Objs[9], []byte("/S /P"), []byte("/S /NonStruct"))
		}},
		{"direct MCID", "indirect structure elements", func(d *pdffixture.Doc) {
			d.Objs[10] = bytes.ReplaceAll(d.Objs[10], []byte("/K [12 0 R 10 0 R]"), []byte("/Pg 3 0 R /K [0 10 0 R]"))
			d.Objs[7] = []byte("<< /Nums [0 [11 0 R 10 0 R]] >>")
		}},
		{"direct MCR", "indirect structure elements", func(d *pdffixture.Doc) {
			d.Objs[10] = bytes.ReplaceAll(d.Objs[10], []byte("/K [12 0 R 10 0 R]"), []byte("/K [<< /Type /MCR /Pg 3 0 R /MCID 0 >> 10 0 R]"))
			d.Objs[7] = []byte("<< /Nums [0 [11 0 R 10 0 R]] >>")
		}},
		{"direct OBJR", "aside grouping requires structure elements", func(d *pdffixture.Doc) {
			d.Objs[10] = bytes.ReplaceAll(d.Objs[10], []byte("/K [12 0 R 10 0 R]"), []byte("/K [13 0 R 12 0 R 10 0 R]"))
			d.Objs[7] = []byte("<< /Nums [0 [12 0 R 10 0 R] 1 11 0 R] >>")
			admissionEntry(d, 3, "/Annots [14 0 R]")
			d.Objs = append(d.Objs,
				[]byte("<< /Type /OBJR /Pg 3 0 R /Obj 14 0 R >>"),
				[]byte("<< /Type /Annot /Subtype /Link /Rect [20 20 30 30] /StructParent 1 /Dest [3 0 R /Fit] >>"))
		}},
		{"empty group", "must have paragraph or heading children", func(d *pdffixture.Doc) {
			d.Objs[10] = bytes.ReplaceAll(d.Objs[10], []byte("/K [12 0 R 10 0 R]"), []byte("/K []"))
			d.Objs[3] = admissionStream("", "/Artifact BMC 0 0 10 10 re f EMC")
			d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/StructParents 0"), nil)
			d.Objs[5] = bytes.ReplaceAll(d.Objs[5], []byte("/ParentTree 8 0 R"), nil)
		}},
		{"alias beside eligible aside", "has no binding", func(d *pdffixture.Doc) {
			admissionEntry(d, 6, "/RoleMap << /Alias /Aside >>")
			d.Objs[8] = bytes.ReplaceAll(d.Objs[8], []byte("/K 11 0 R"), []byte("/K [11 0 R 13 0 R]"))
			d.Objs = append(d.Objs, []byte("<< /Type /StructElem /S /Alias /P 9 0 R >>"))
		}},
		{"malformed role map", "role map target must be a name", func(d *pdffixture.Doc) {
			admissionEntry(d, 6, "/RoleMap << /Aside 42 >>")
		}},
		{"cyclic role map", "cyclic structure role map", func(d *pdffixture.Doc) {
			admissionEntry(d, 6, "/RoleMap << /Aside /Alias /Alias /Aside >>")
		}},
		{"remapped Div", "Div is remapped", func(d *pdffixture.Doc) {
			admissionEntry(d, 6, "/RoleMap << /Div /Sect >>")
		}},
		{"indirect Aside name", "has no binding", func(d *pdffixture.Doc) {
			d.Objs[10] = bytes.ReplaceAll(d.Objs[10], []byte("/S /Aside"), []byte("/S 13 0 R"))
			d.Objs = append(d.Objs, []byte("/Aside"))
		}},
		{"PDF 1.3", "has no binding", func(d *pdffixture.Doc) { d.Version = "1.3" }},
		{"PDF 1.7", "has no binding", func(d *pdffixture.Doc) { d.Version = "1.7" }},
		{"PDF 2.0 default namespace", "has no binding", func(d *pdffixture.Doc) { d.Version = "2.0" }},
		{"effective PDF 1.7", "has no binding", func(d *pdffixture.Doc) {
			admissionEntry(d, 1, "/Version /1.7")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := asideStructureFixture()
			tc.change(doc)
			_, _, findings, err := readSourceReader(t.Context(), bytes.NewReader(doc.Bytes()), SourcePolicies{})
			if err == nil || !strings.Contains(verificationDetail(err), tc.detail) {
				t.Fatalf("unexpected admission outcome: %v (%s)", err, verificationDetail(err))
			}
			if len(findings) != 0 {
				t.Fatalf("refused source reported a repair: %v", findings)
			}
		})
	}
}

func TestAsideFallbackChecksOriginalOwnershipBeforeSelection(t *testing.T) {
	doc := asideStructureFixture()
	doc.Objs[1] = []byte("<< /Type /Pages /Kids [3 0 R 13 0 R] /Count 2 >>")
	ownedPage := bytes.Clone(doc.Objs[2])
	ownedPage = bytes.ReplaceAll(ownedPage, []byte("/Contents 4 0 R"), []byte("/Contents 14 0 R"))
	ownedProgram := bytes.Clone(doc.Objs[3])
	doc.Objs = append(doc.Objs, ownedPage, ownedProgram)
	doc.Objs[2] = bytes.ReplaceAll(doc.Objs[2], []byte("/StructParents 0"), nil)
	doc.Objs[3] = admissionStream("", "/Artifact BMC 0 0 5 5 re f EMC")
	doc.Objs[9] = bytes.ReplaceAll(doc.Objs[9], []byte("/Pg 3 0 R"), []byte("/Pg 13 0 R"))
	doc.Objs[11] = bytes.ReplaceAll(doc.Objs[11], []byte("/Pg 3 0 R"), []byte("/Pg 13 0 R"))
	doc.Objs[7] = []byte("<< /Nums [0 [10 0 R 12 0 R]] >>")
	_, _, findings := Inspect(t.Context(), doc.Bytes(), packet.StructurePreserve,
		[]SelectionRequest{{Item: "selected", Pages: []packet.PageRange{{First: 1, Last: 1}}}})
	if len(findings) != 1 || findings[0].Code != diag.SourceInvalid || !strings.Contains(findings[0].Detail, "parent tree disagrees") {
		t.Fatalf("omitted-page ownership fault: %v", findings)
	}
}
