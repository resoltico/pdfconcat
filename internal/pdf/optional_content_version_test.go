// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf_test

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/resoltico/pdfconcat/internal/app"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdf"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func TestOptionalContentEffectiveVersion(t *testing.T) {
	empty := pdffixture.Plain("EMPTY SETTINGS")
	insertEntry(empty, 1, "/OCProperties << /OCGs [] /D << >> >>")
	unused := unusedLayerFixture(true)
	form := layerFixture(layerCatalog, layerGroup, layerColor)
	uninvoked := layerFixture(layerCatalog, layerGroup, layerColor)
	uninvoked.Objs[3] = layerStream("", layerColor)
	wrapper := pdffixture.Plain("WRAPPED SOURCE")
	// Replace Plain's existing resource dictionary rather than declaring it twice.
	wrapper.Objs[2] = []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Properties << /Layer 6 0 R >> >> /Contents 4 0 R >>")
	wrapper.Objs[3] = layerStream("", "/OC /Layer BDC "+layerColor+" EMC")
	wrapper.Objs = append(wrapper.Objs, []byte(layerGroup))
	aliased := *wrapper
	aliased.Objs = append(slices.Clone(wrapper.Objs), []byte("<< /Layer 6 0 R >>"))
	insertEntry(&aliased, 1, "/Private 7 0 R")
	aliased.Objs[2] = []byte(strings.Replace(string(wrapper.Objs[2]), "<< /Layer 6 0 R >>", "7 0 R", 1))
	reused := *wrapper
	reused.Objs = slices.Clone(wrapper.Objs)
	reused.Objs[3] = layerStream("", "/OC /Layer BDC /Span /Layer DP "+layerColor+" EMC")
	malformed := pdffixture.Plain("MALFORMED SETTINGS")
	insertEntry(malformed, 1, "/OCProperties << /OCGs [] /D << /ON [true] >> >>")

	const catalog = "Catalog.OCProperties"
	for _, tc := range []struct {
		name, header, override string
		doc                    *pdffixture.Doc
		warning                diag.Code
		refusalLocation        diag.PDFLocation
		warningLocation        diag.PDFLocation
		versionRefusal         bool
	}{
		{name: "empty 1.4", header: "1.4", doc: empty, warning: diag.SourceOptionalContentEmptyRemoved, warningLocation: diag.PDFLocation{Object: 1, Path: catalog}},
		{name: "malformed empty 1.4", header: "1.4", doc: malformed, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog + ".D.ON"}},
		{name: "malformed empty 1.7", header: "1.7", doc: malformed, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog + ".D.ON"}},
		{name: "unused 1.4", header: "1.4", doc: unused, warning: diag.SourceOptionalContentDeclarationRemoved, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog}, warningLocation: diag.PDFLocation{Object: 1, Path: catalog}},
		{name: "unused 1.7", header: "1.7", doc: unused, warning: diag.SourceOptionalContentDeclarationRemoved, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog}, warningLocation: diag.PDFLocation{Object: 1, Path: catalog}},
		{name: "unused 1.4 with 1.5 override", header: "1.4", override: "1.5", doc: unused, warning: diag.SourceOptionalContentDeclarationRemoved, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog}, warningLocation: diag.PDFLocation{Object: 1, Path: catalog}},
		{name: "form 1.4", header: "1.4", doc: form, versionRefusal: true, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog}},
		{name: "uninvoked form 1.4", header: "1.4", doc: uninvoked, versionRefusal: true, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog}},
		{name: "form 1.5", header: "1.5", doc: form, warning: diag.SourceOptionalContentFlattened, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog}, warningLocation: diag.PDFLocation{Object: 7, Path: "Name"}},
		{name: "form 1.4 with 1.5 override", header: "1.4", override: "1.5", doc: form, warning: diag.SourceOptionalContentFlattened, refusalLocation: diag.PDFLocation{Object: 1, Path: catalog}, warningLocation: diag.PDFLocation{Object: 7, Path: "Name"}},
		{name: "wrapper 1.4", header: "1.4", doc: wrapper, versionRefusal: true, refusalLocation: diag.PDFLocation{Object: 3, Page: 1, Path: "Contents"}},
		{name: "wrapper 1.5", header: "1.5", doc: wrapper, warning: diag.SourceOptionalContentWrappersRemoved, refusalLocation: diag.PDFLocation{Object: 3, Page: 1, Path: "Contents"}, warningLocation: diag.PDFLocation{Object: 3, Page: 1, Path: "Contents"}},
		{name: "wrapper 1.4 with 1.5 override", header: "1.4", override: "1.5", doc: wrapper, warning: diag.SourceOptionalContentWrappersRemoved, refusalLocation: diag.PDFLocation{Object: 3, Page: 1, Path: "Contents"}, warningLocation: diag.PDFLocation{Object: 3, Page: 1, Path: "Contents"}},
		{name: "wrapper aliased properties 1.4", header: "1.4", doc: &aliased, refusalLocation: diag.PDFLocation{Object: 7}},
		{name: "wrapper aliased properties 1.5", header: "1.5", doc: &aliased, refusalLocation: diag.PDFLocation{Object: 7}},
		{name: "wrapper ordinary property reuse 1.4", header: "1.4", doc: &reused, refusalLocation: diag.PDFLocation{Object: 3, Page: 1, Path: "Contents"}},
		{name: "wrapper ordinary property reuse 1.5", header: "1.5", doc: &reused, refusalLocation: diag.PDFLocation{Object: 3, Page: 1, Path: "Contents"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := *tc.doc
			doc.Version = tc.header
			doc.Objs = append([][]byte(nil), tc.doc.Objs...)
			if tc.override != "" {
				insertEntry(&doc, 1, "/Version /"+tc.override)
			}
			dir := t.TempDir()
			source := filepath.Join(dir, "source.pdf")
			if err := doc.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			digest := sha256.Sum256(readPDF(t, source))
			for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
				t.Run(string(policy), func(t *testing.T) {
					hasWarning := tc.warning != (diag.Code{})
					admitted := hasWarning && (tc.warning == diag.SourceOptionalContentEmptyRemoved || policy == packet.OptionalContentFlattenVisibleContent)
					wantCode, wantLocation := diag.SourceOptionalContent, tc.refusalLocation
					if admitted {
						wantCode, wantLocation = tc.warning, tc.warningLocation
					}
					checkLayerVersionOutcome(t, dir, source, policy, wantCode, wantLocation, admitted, hasWarning && !admitted, tc.versionRefusal)
				})
			}
			if digest != sha256.Sum256(readPDF(t, source)) {
				t.Fatal("source bytes changed")
			}
		})
	}
}

func checkLayerVersionOutcome(t *testing.T, dir, source string, policy packet.OptionalContentPolicy, code diag.Code, location diag.PDFLocation, admitted, hint, versionRefusal bool) {
	t.Helper()
	out := filepath.Join(dir, "packet.pdf")
	if err := os.WriteFile(out, []byte("sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := runLayerRequest(t, dir, op, policy, &packet.SourceItem{Ref: "original", Path: source})
		published := admitted && op == app.Build
		status := diag.StatusInvalid
		if admitted {
			status = diag.OK
		}
		findings := slices.DeleteFunc(result.Diagnostics, func(d diag.Diagnostic) bool { return d.Code == diag.SourceStructurePartial })
		if result.Status != status || result.Output.Published != published || len(findings) != 1 {
			t.Fatalf("%s: status=%q published=%v diagnostics=%+v", op, result.Status, result.Output.Published, result.Diagnostics)
		}
		finding := findings[0]
		if finding.Code != code || finding.PDFLocation == nil || *finding.PDFLocation != location ||
			finding.File != source || len(finding.Items) != 1 || finding.Items[0] != "original" {
			t.Fatalf("%s: unexpected finding %+v at %+v", op, finding, finding.PDFLocation)
		}
		if strings.Contains(finding.Message, "flatten-visible-content") != hint ||
			strings.Contains(finding.Message, "effective PDF version 1.4") != versionRefusal ||
			strings.Contains(finding.Message, "require PDF 1.5 or later") != versionRefusal {
			t.Fatalf("%s: unexpected explanation %q", op, finding.Message)
		}
		if !published && string(readPDF(t, out)) != "sentinel" {
			t.Fatalf("%s changed the destination without publishing", op)
		}
	}
	if admitted {
		if err := pdf.Verify(t.Context(), readPDF(t, out), 1); err != nil {
			t.Fatal(err)
		}
		t.Run("qpdf", func(t *testing.T) { qpdfCheck(t, out) })
	}
}
