// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf_test

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/resoltico/pdfconcat/internal/app"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/oracle"
	"github.com/resoltico/pdfconcat/internal/pdf"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func unusedLayerFixture(declaration bool) *pdffixture.Doc {
	doc := pdffixture.Plain("DECLARATION ONLY")
	doc.Objs[3] = layerStream("", layerColor+"\nBT /F1 14 Tf 80 500 Td (DECLARATION ONLY) Tj ET")
	if declaration {
		insertEntry(doc, 1, "/OCProperties << /OCGs [6 0 R] /D << /ON [6 0 R] >> >>")
		doc.Objs = append(doc.Objs, []byte(layerGroup))
	}
	return doc
}

func TestUnusedLayerDeclarationAcrossOperationsAndFitting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "source.pdf")
	doc := unusedLayerFixture(true)
	doc.Version = "1.4"
	if err := doc.WriteFile(path); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(readPDF(t, path))
	source := func(ref packet.Ref) *packet.SourceItem {
		return &packet.SourceItem{Ref: ref, Path: path, Selection: []packet.PageRange{{First: 1, Last: 1}}}
	}
	out := filepath.Join(dir, "packet.pdf")
	if err := os.WriteFile(out, []byte("sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := runLayerRequest(t, dir, op, packet.OptionalContentRefuse, source("first"))
		if result.Status != "invalid" || result.Output.Published || len(result.Diagnostics) != 1 ||
			result.Diagnostics[0].Code != diag.SourceOptionalContent ||
			!strings.Contains(result.Diagnostics[0].Message, "flatten-visible-content") ||
			string(readPDF(t, out)) != "sentinel" {
			t.Fatal(result.Diagnostics)
		}
	}
	fit := packet.DefaultFitPolicy(packet.Size{Width: 400, Height: 600})
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := app.Execute(t.Context(), app.Request{Operation: op, WorkingDir: dir, Output: out,
			InspectionWorkers: 1, Overwrite: true, Fitting: fit,
			Input: app.Declared{Declaration: packet.Declaration{OptionalContent: packet.OptionalContentFlattenVisibleContent,
				Items: []packet.Item{source("first"), source("repeat")}}}})
		if result.Status != "ok" || result.Output.Published != (op == app.Build) {
			t.Fatal(result.Diagnostics)
		}
		var warnings []diag.Diagnostic
		for _, d := range result.Diagnostics {
			if d.Code == diag.SourceOptionalContentDeclarationRemoved {
				warnings = append(warnings, d)
			}
		}
		if len(warnings) != 1 {
			t.Fatal(result.Diagnostics)
		}
		warning := warnings[0]
		if warning.File != path || !slices.Equal(warning.Items, []string{"first", "repeat"}) ||
			warning.PDFLocation == nil || warning.PDFLocation.Object != 1 || warning.PDFLocation.Path != "Catalog.OCProperties" {
			t.Fatalf("declaration warning: %+v", warning)
		}
	}
	if digest != sha256.Sum256(readPDF(t, path)) {
		t.Fatal("source bytes changed")
	}
	if err := pdf.Verify(t.Context(), readPDF(t, out), 2); err != nil {
		t.Fatal(err)
	}
	qpdfCheck(t, out)
	control := filepath.Join(dir, "control.pdf")
	controlDoc := unusedLayerFixture(false)
	controlDoc.Version = doc.Version
	if err := controlDoc.WriteFile(control); err != nil {
		t.Fatal(err)
	}
	controlOut := filepath.Join(dir, "control-packet.pdf")
	if result := app.Execute(t.Context(), app.Request{Operation: app.Build, WorkingDir: dir, Output: controlOut,
		InspectionWorkers: 1, Fitting: fit, Input: app.Declared{Declaration: packet.Declaration{
			Items: []packet.Item{&packet.SourceItem{Path: control}, &packet.SourceItem{Path: control}}}}}); result.Status != "ok" {
		t.Fatal(result.Diagnostics)
	}
	tools := oracle.RequireTools(t)
	if tools.PDFToPPM != "" {
		a := renderLayerPacket(t, tools.PDFToPPM, out)
		b := renderLayerPacket(t, tools.PDFToPPM, controlOut)
		if len(a) < 2 || !bytes.Equal(a[0], b[0]) || !bytes.Equal(a[1], b[1]) {
			t.Fatal("declaration and declaration-free control render differently")
		}
	}
}

func renderLayerPacket(t *testing.T, renderer, path string) [][]byte {
	t.Helper()
	prefix := filepath.Join(t.TempDir(), "render")
	if output, err := exec.CommandContext(t.Context(), renderer, "-r", "72", path, prefix).CombinedOutput(); err != nil {
		t.Fatalf("pdftoppm: %v: %s", err, output)
	}
	names, err := filepath.Glob(prefix + "-*.ppm")
	if err != nil || len(names) != 2 {
		t.Fatalf("pdftoppm pages: %v %v", names, err)
	}
	return [][]byte{readPDF(t, names[0]), readPDF(t, names[1])}
}

func TestUnusedLayerDeclarationRefusesSurvivingUses(t *testing.T) {
	for _, test := range []struct {
		name, path string
		edit       func(*pdffixture.Doc)
	}{
		{"private group alias", "Type", func(d *pdffixture.Doc) { insertEntry(d, 1, "/Private 6 0 R") }},
		{"private settings alias", "Type", func(d *pdffixture.Doc) {
			d.Objs[0] = []byte("<< /Type /Catalog /Pages 2 0 R /OCProperties 7 0 R /Private [7 0 R] >>")
			d.Objs = append(d.Objs, []byte("<< /OCGs [6 0 R] /D << /ON [6 0 R] >> >>"))
		}},
		{"trailer configuration alias", "Private", func(d *pdffixture.Doc) {
			d.Objs[0] = []byte("<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [6 0 R] /D 7 0 R >> >>")
			d.Objs = append(d.Objs, []byte("<< >>"))
			d.Info = "<< /Private 7 0 R >>"
		}},
		{"transitive value alias", "Private", func(d *pdffixture.Doc) {
			d.Objs[0] = []byte("<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [6 0 R] /D << /ON 7 0 R >> >> /Private 8 0 R >>")
			d.Objs = append(d.Objs, []byte("[6 0 R]"), []byte("(group label)"))
			d.Objs[5] = []byte("<< /Type /OCG /Name 8 0 R >>")
		}},
		{"hidden group", "BaseState", func(d *pdffixture.Doc) {
			d.Objs[0] = bytes.Replace(d.Objs[0], []byte("/ON"), []byte("/BaseState /OFF /ON"), 1)
		}},
		{"action", ".S", func(d *pdffixture.Doc) {
			insertEntry(d, 1, "/OpenAction << /S /SetOCGState /State [/Toggle 6 0 R] >>")
		}},
		{"visibility operator", "Contents", func(d *pdffixture.Doc) {
			d.Objs[3] = layerStream("", "/OC /Hidden BDC "+layerColor+" EMC")
		}},
		{"omitted page resource", "Type", func(d *pdffixture.Doc) {
			d.Objs[1] = []byte("<< /Type /Pages /Kids [3 0 R 7 0 R] /Count 2 >>")
			d.Objs = append(d.Objs, []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Properties << /Hidden 6 0 R >> >> >>"))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			doc := unusedLayerFixture(true)
			doc.Version = "1.4"
			test.edit(doc)
			source := filepath.Join(dir, "source.pdf")
			if err := doc.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "packet.pdf")
			if err := os.WriteFile(out, []byte("sentinel"), 0600); err != nil {
				t.Fatal(err)
			}
			digest := sha256.Sum256(readPDF(t, source))
			for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
				for _, op := range []app.Operation{app.Check, app.Build} {
					result := runLayerRequest(t, dir, op, policy,
						&packet.SourceItem{Path: source, Selection: []packet.PageRange{{First: 1, Last: 1}}})
					if result.Status != "invalid" || result.Output.Published || len(result.Diagnostics) != 1 || string(readPDF(t, out)) != "sentinel" {
						t.Fatal(result.Diagnostics)
					}
					finding := result.Diagnostics[0]
					wantPath := test.path
					if policy == packet.OptionalContentRefuse && test.name == "hidden group" {
						wantPath = "Catalog.OCProperties"
					}
					if finding.Severity != diag.Error || finding.PDFLocation == nil || !strings.Contains(finding.PDFLocation.Path, wantPath) ||
						strings.Contains(finding.Message, "flatten-visible-content") || strings.Contains(finding.Message, "effective PDF version") {
						t.Fatalf("unexpected refusal at %+v: %s (%s)", finding.PDFLocation, finding.Message, finding.Detail)
					}
				}
			}
			if digest != sha256.Sum256(readPDF(t, source)) {
				t.Fatal("source bytes changed")
			}
		})
	}
}

func TestUnusedLayerDeclarationExplainsUndecodablePrograms(t *testing.T) {
	var encoded bytes.Buffer
	compressor := zlib.NewWriter(&encoded)
	if _, err := compressor.Write([]byte(layerColor)); err != nil {
		t.Fatal(err)
	}
	if err := compressor.Close(); err != nil {
		t.Fatal(err)
	}
	// Keep the full drawing program but truncate the zlib checksum.
	truncated := string(encoded.Bytes()[:encoded.Len()-2])
	for _, tc := range []struct {
		name, reason string
		location     diag.PDFLocation
		edit         func(*pdffixture.Doc)
	}{
		{"truncated Contents", "encoded data ended before decoding completed", diag.PDFLocation{Object: 4, Page: 1, Path: "Contents"}, func(d *pdffixture.Doc) {
			d.Objs[3] = layerStream("/Filter /FlateDecode", truncated)
		}},
		{"truncated Form", "encoded data ended before decoding completed", diag.PDFLocation{Object: 7, Page: 1, Path: "Stream"}, func(d *pdffixture.Doc) {
			d.Objs[2] = bytes.Replace(d.Objs[2], []byte("/Font"), []byte("/XObject << /Independent 7 0 R >> /Font"), 1)
			d.Objs = append(d.Objs, layerStream("/Type /XObject /Subtype /Form /BBox [0 0 612 792] /Resources << >> /Filter /FlateDecode", truncated))
		}},
		{"unsupported filter", "uses an unsupported encoding", diag.PDFLocation{Object: 4, Page: 1, Path: "Contents"}, func(d *pdffixture.Doc) {
			d.Objs[3] = layerStream("/Filter /DCTDecode", "opaque")
		}},
		{"invalid encoding", "could not be decoded completely", diag.PDFLocation{Object: 4, Page: 1, Path: "Contents"}, func(d *pdffixture.Doc) {
			d.Objs[3] = layerStream("/Filter /FlateDecode", "not compressed")
		}},
		{"opaque retained stream", "could not be proved independent", diag.PDFLocation{Object: 7, Path: "Stream"}, func(d *pdffixture.Doc) {
			insertEntry(d, 1, "/Private 7 0 R")
			d.Objs = append(d.Objs, layerStream("", "opaque"))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "source.pdf")
			doc := unusedLayerFixture(true)
			doc.Version = "1.4"
			tc.edit(doc)
			if err := doc.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "packet.pdf")
			if err := os.WriteFile(out, []byte("sentinel"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
				for _, op := range []app.Operation{app.Check, app.Build} {
					result := runLayerRequest(t, dir, op, policy, &packet.SourceItem{Path: source})
					if result.Status != diag.StatusInvalid || result.Output.Published || len(result.Diagnostics) != 1 || string(readPDF(t, out)) != "sentinel" {
						t.Fatalf("%s %s: unexpected result %+v", op, policy, result)
					}
					finding := result.Diagnostics[0]
					if finding.Code != diag.SourceOptionalContent || finding.PDFLocation == nil || *finding.PDFLocation != tc.location ||
						!strings.Contains(finding.Message, tc.reason) || strings.Contains(finding.Message, "flatten-visible-content") {
						t.Fatalf("%s %s: unexpected refusal at %+v: %s (%s)", op, policy, finding.PDFLocation, finding.Message, finding.Detail)
					}
				}
			}
		})
	}
}
