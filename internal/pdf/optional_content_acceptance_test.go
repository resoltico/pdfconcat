// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/resoltico/pdfconcat/internal/app"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/oracle"
	"github.com/resoltico/pdfconcat/internal/pdf"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

func layerStream(entries, program string) []byte {
	return fmt.Appendf(nil, "<< %s /Length %d >>\nstream\n%s\nendstream", entries, len(program), program)
}

func layerFixture(properties, group, program string) *pdffixture.Doc {
	d := pdffixture.Plain("VISIBLE TEXT")
	if properties != "" {
		insertEntry(d, 1, "/OCProperties "+properties)
	}
	d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/Font << /F1 5 0 R >>"), []byte("/Font << /F1 5 0 R >> /XObject << /Art 6 0 R >>"))
	d.Objs[3] = layerStream("", "BT /F1 14 Tf 80 500 Td (VISIBLE TEXT) Tj ET /Art Do")
	d.Objs = append(d.Objs,
		layerStream("/Type /XObject /Subtype /Form /BBox [0 0 600 700] /Resources << >> /OC 7 0 R", program),
		[]byte(group),
	)
	return d
}

func runLayerRequest(t *testing.T, dir string, op app.Operation, policy packet.OptionalContentPolicy, items ...packet.Item) app.Result {
	t.Helper()
	return app.Execute(t.Context(), app.Request{
		Operation: op, WorkingDir: dir, InspectionWorkers: 1, Overwrite: true,
		Output: filepath.Join(dir, "packet.pdf"), Report: filepath.Join(dir, string(op)+".json"),
		Input: app.Declared{Declaration: packet.Declaration{OptionalContent: policy, Items: items}},
	})
}

const layerGroup = "<< /Type /OCG /Name (Visible graphics) >>"
const layerColor = "1 0 0 rg 40 50 150 100 re f"
const layerCatalog = "<< /OCGs [7 0 R] /D << >> >>"

func TestReachableOrphanOptionalContentAtBothBoundaries(t *testing.T) {
	dir := t.TempDir()
	d := layerFixture("", layerGroup, layerColor)
	// Keep the affected page out of the selection. Admission still sees it.
	d.Objs[1] = []byte("<< /Type /Pages /Count 2 /Kids [3 0 R 8 0 R] >>")
	d.Objs = append(d.Objs, []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << >> >>"))
	source := filepath.Join(dir, "layers.pdf")
	if err := d.WriteFile(source); err != nil {
		t.Fatal(err)
	}
	qpdfCheck(t, source)
	if err := os.WriteFile(filepath.Join(dir, "packet.pdf"), []byte("sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
		for _, op := range []app.Operation{app.Check, app.Build} {
			result := runLayerRequest(t, dir, op, policy, &packet.SourceItem{Path: source, Selection: []packet.PageRange{{First: 2, Last: 2}}})
			if result.Status != "invalid" || result.Output.Published || !codePresent(result.Diagnostics, diag.SourceOptionalContent) {
				t.Fatal(result.Diagnostics)
			}
			for _, d := range result.Diagnostics {
				if d.Code == diag.SourceOptionalContent && strings.Contains(d.Message, "flatten-visible-content") {
					t.Fatal(d)
				}
			}
			if got := readPDF(t, filepath.Join(dir, "packet.pdf")); string(got) != "sentinel" {
				t.Fatal("source refusal replaced the existing destination")
			}
			if report := readPDF(t, filepath.Join(dir, string(op)+".json")); !bytes.Contains(report, []byte("source_optional_content")) {
				t.Fatal(string(report))
			}
		}
	}
	if err := pdf.Verify(t.Context(), d.Bytes(), 2); err == nil || pdf.Diagnostic(err).Code != diag.OutputInvalid || pdf.Diagnostic(err).PDFLocation == nil {
		t.Fatalf("reopened verifier allowed a catalog-free layer: %v", err)
	}
	// Retain an unreachable OCG and harmless names/text in an otherwise verified PDF.
	form := strings.Replace(string(d.Objs[5]), " /OC 7 0 R", " /Private << /OC (OCG) >>", 1)
	d.Objs[5] = []byte(form)
	if err := pdf.Verify(t.Context(), d.Bytes(), 2); err != nil {
		t.Fatalf("independent control without the visibility edge: %v", err)
	}
}

func TestVisibleFormLayerAdmissionProfile(t *testing.T) {
	const usage = "/Usage << /View << /ViewState /ON >> /Print << /PrintState /ON >> /Export << /ExportState /ON >> /PageElement << /Subtype /BG >> >>"
	const applications = "/AS [<< /Event /View /Category [/View] /OCGs [7 0 R] >> << /Event /Print /Category [/Print] /OCGs [7 0 R] >> << /Event /Export /Category [/Export] /OCGs [7 0 R] >>]"
	for _, test := range []struct {
		name, config, usage, program string
		admit                        bool
	}{
		{"base-on-default", "", "", "", true},
		{"base-on-explicit", "/BaseState /ON /ON [7 0 R]", "", "", true},
		{"base-off-with-override", "/BaseState /OFF /ON [7 0 R]", "", "", false},
		{"empty-arrays", "/ON [] /OFF [] /Order [] /RBGroups [] /AS []", "", "", true},
		{"redundant-usage-applications", applications, "", "", true},
		{"stamp-background", applications, usage, "", true},
		{"invisible-base", "/BaseState /OFF", "", "", false},
		{"previous-state", "/BaseState /Unchanged", "", "", false},
		{"contradictory-off", "/ON [7 0 R] /OFF [7 0 R]", "", "", false},
		{"duplicate-on", "/ON [7 0 R 7 0 R]", "", "", false},
		{"order", "/Order [7 0 R]", "", "", false},
		{"radio", "/RBGroups [[7 0 R]]", "", "", false},
		{"unknown-configuration", "/Private true", "", "", false},
		{"unknown-usage", applications, strings.Replace(usage, "/View <<", "/Zoom << /min 2 >> /View <<", 1), "", false},
		{"different-print-state", applications, strings.Replace(usage, "/PrintState /ON", "/PrintState /OFF", 1), "", false},
		{"wrong-application", strings.Replace(applications, "/Category [/View]", "/Category [/Print]", 1), "", "", false},
		{"wrong-generation", "/ON [7 1 R]", "", "", false},
		{"optional-marked-content", "", "", "/OC /Name BDC " + layerColor + " EMC", false},
		{"malformed-marked-content", "", "", "/Span (not a property) BDC " + layerColor + " EMC", false},
		{"opaque-string-comment-and-image", "", "", "% /OC /Missing BDC\n/Span << /ActualText (/OC BDC) >> BDC " + layerColor + " EMC\nBI /W 7 /H 1 /BPC 8 /CS /G ID /OC BDC EI", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			properties := "<< /OCGs [7 0 R] /D << " + test.config + " >> >>"
			group := "<< /Type /OCG /Name (Visible graphics) " + test.usage + " >>"
			program := layerColor
			if test.program != "" {
				program = test.program
			}
			dir := t.TempDir()
			source := filepath.Join(dir, "layer.pdf")
			d := layerFixture(properties, group, program)
			if err := d.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			// The default hint requires the same drawing proof as the opt-in.
			hint := test.admit
			preview := runLayerRequest(t, dir, app.Check, packet.OptionalContentRefuse, &packet.SourceItem{Path: source})
			if len(preview.Diagnostics) != 1 || preview.Diagnostics[0].Code != diag.SourceOptionalContent ||
				strings.Contains(preview.Diagnostics[0].Message, "flatten-visible-content") != hint {
				t.Fatal(preview.Diagnostics)
			}
			result := runLayerRequest(t, dir, app.Check, packet.OptionalContentFlattenVisibleContent, &packet.SourceItem{Path: source})
			if test.admit {
				if result.Status != "ok" || !codePresent(result.Diagnostics, diag.SourceOptionalContentFlattened) {
					t.Fatal(result.Diagnostics)
				}
				return
			}
			if result.Status != "invalid" || !codePresent(result.Diagnostics, diag.SourceOptionalContent) {
				t.Fatal(result.Diagnostics)
			}
			for _, d := range result.Diagnostics {
				if d.Code == diag.SourceOptionalContent && strings.Contains(d.Message, "flatten-visible-content") {
					t.Fatal(d)
				}
			}
		})
	}
}

func TestDefaultLayerRefusalWithholdsHintForUnsupportedStaticProfile(t *testing.T) {
	for _, tc := range []struct {
		name, properties, group string
	}{
		{"empty", "<< /OCGs [] /D << >> >>", layerGroup},
		{"non-array", "<< /OCGs 17 /D << >> >>", layerGroup},
		{"multiple", "<< /OCGs [7 0 R 8 0 R] /D << >> >>", layerGroup},
		{"wrong-group-type", layerCatalog, "<< /Type /Other /Name (Wrong type) >>"},
		{"alternate-configuration", "<< /OCGs [7 0 R] /D << >> /Configs [<< /BaseState /OFF >>] >>", layerGroup},
		{"missing-default", "<< /OCGs [7 0 R] >>", layerGroup},
		{"missing-name", layerCatalog, "<< /Type /OCG >>"},
		{"non-text-name", layerCatalog, "<< /Type /OCG /Name 42 >>"},
		{"oversized-applications", "<< /OCGs [7 0 R] /D << /AS [" + strings.Repeat("null ", 4096) + "] >> >>", layerGroup},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "layers.pdf")
			doc := layerFixture(tc.properties, tc.group, layerColor)
			doc.Objs = append(doc.Objs, []byte("<< /Type /OCG /Name (Other group) >>"))
			if err := doc.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
				result := runLayerRequest(t, dir, app.Check, policy, &packet.SourceItem{Path: source})
				if result.Status != "invalid" || len(result.Diagnostics) != 1 ||
					result.Diagnostics[0].Code != diag.SourceOptionalContent || strings.Contains(result.Diagnostics[0].Message, "flatten-visible-content") {
					t.Fatal(result.Diagnostics)
				}
				if policy == packet.OptionalContentRefuse && (!strings.Contains(result.Diagnostics[0].Message, "visibility layers") ||
					!strings.Contains(result.Diagnostics[0].Message, "original separately")) {
					t.Fatal(result.Diagnostics)
				}
			}
		})
	}
}

func TestVisibleFormLayerRefusesOtherReachableUses(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*pdffixture.Doc)
	}{
		{"extra-group-same-name", func(d *pdffixture.Doc) {
			d.Objs[0] = bytes.ReplaceAll(d.Objs[0], []byte("[7 0 R]"), []byte("[7 0 R 8 0 R]"))
			d.Objs = append(d.Objs, []byte(layerGroup))
		}},
		{"alternate-config", func(d *pdffixture.Doc) {
			d.Objs[0] = bytes.ReplaceAll(d.Objs[0], []byte("/D <<"), []byte("/Configs [<< /BaseState /OFF >>] /D <<"))
		}},
		{"typed-membership-expression", func(d *pdffixture.Doc) {
			insertEntry(d, 3, "/Other << /Type /OCMD /OCGs [7 0 R] /VE [/Not 7 0 R] >>")
		}},
		{"property-list", func(d *pdffixture.Doc) {
			d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/XObject"), []byte("/Properties << /Layer 7 0 R >> /XObject"))
		}},
		{"annotation", func(d *pdffixture.Doc) {
			insertEntry(d, 3, "/Annots [8 0 R]")
			d.Objs = append(d.Objs, []byte("<< /Subtype /Link /Rect [10 20 30 40] /OC 7 0 R >>"))
		}},
		{"alternate-image", func(d *pdffixture.Doc) {
			d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/Art 6 0 R"), []byte("/Art 6 0 R /Image 8 0 R"))
			d.Objs = append(d.Objs, layerStream("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Alternates [<< /Image 9 0 R /OC 7 0 R >>]", "G"), layerStream("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8", "X"))
		}},
		{"state-action-chain", func(d *pdffixture.Doc) {
			insertEntry(d, 1, "/OpenAction << /S /Named /N /FirstPage /Next << /S /SetOCGState /State [/Toggle 7 0 R] >> >>")
		}},
		{"javascript", func(d *pdffixture.Doc) {
			insertEntry(d, 1, "/Names << /JavaScript << /Names [(script) << /S /JavaScript /JS (app.alert\\(1\\)) >>] >> >>")
		}},
		{"reference-xobject", func(d *pdffixture.Doc) {
			d.Objs[5] = bytes.ReplaceAll(d.Objs[5], []byte("/OC"), []byte("/Ref << /F (external.pdf) /Page 0 >> /OC"))
		}},
		{"unclassified-form-reference", func(d *pdffixture.Doc) {
			insertEntry(d, 3, "/Private 6 0 R")
		}},
		{"marked-content-across-streams", func(d *pdffixture.Doc) {
			d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/Contents 4 0 R"), []byte("/Contents [4 0 R 8 0 R]"))
			d.Objs[3] = layerStream("", "/OC")
			d.Objs = append(d.Objs, layerStream("", "/Hidden BDC /Art Do EMC"))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			d := layerFixture(layerCatalog, layerGroup, layerColor)
			test.mutate(d)
			dir := t.TempDir()
			source := filepath.Join(dir, "layer.pdf")
			if err := d.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			result := runLayerRequest(t, dir, app.Build, packet.OptionalContentFlattenVisibleContent, &packet.SourceItem{Path: source})
			if result.Status != "invalid" || result.Output.Published || !codePresent(result.Diagnostics, diag.SourceOptionalContent) {
				t.Fatal(result.Diagnostics)
			}
		})
	}
}

func TestPdfcpuStampFlattensWithVisibleArtworkAndRepeatedSources(t *testing.T) {
	dir := t.TempDir()
	input, source := filepath.Join(dir, "input.pdf"), filepath.Join(dir, "stamp.pdf")
	if err := pdffixture.Tagged("TAGGED SOURCE").WriteFile(input); err != nil {
		t.Fatal(err)
	}
	if err := api.AddTextWatermarksFile(t.Context(), input, source, nil, true, "SAMPLE", "pos:c, rot:0", model.NewStatelessConfiguration()); err != nil {
		t.Fatal(err)
	}
	qpdfCheck(t, source)
	original := sha256.Sum256(readPDF(t, source))
	first := &packet.SourceItem{Ref: "first", Path: source}
	last := &packet.SourceItem{Ref: "last", Path: source, Selection: []packet.PageRange{{First: 1, Last: 1}}}
	defaultPolicy := runLayerRequest(t, dir, app.Check, packet.OptionalContentRefuse, first)
	if len(defaultPolicy.Diagnostics) != 1 || defaultPolicy.Diagnostics[0].Code != diag.SourceOptionalContent ||
		!strings.Contains(defaultPolicy.Diagnostics[0].Message, `"optional_content": "flatten-visible-content"`) ||
		!strings.Contains(defaultPolicy.Diagnostics[0].Message, "This source qualifies") ||
		!strings.Contains(defaultPolicy.Diagnostics[0].Message, "Deliver the original separately") {
		t.Fatal(defaultPolicy.Diagnostics)
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := runLayerRequest(t, dir, op, packet.OptionalContentFlattenVisibleContent, first, &packet.PageItem{Count: 1}, last)
		if result.Status != "ok" || result.Output.Published != (op == app.Build) || len(result.Parts) != 3 {
			t.Fatal(result.Diagnostics)
		}
		warnings := 0
		for _, d := range result.Diagnostics {
			if d.Code == diag.SourceOptionalContentFlattened {
				warnings++
				if len(d.Items) != 2 || d.PDFLocation == nil || d.PDFLocation.Object == 0 ||
					!strings.Contains(d.Detail, "Watermark") || !strings.Contains(d.Message, "composition plan") {
					t.Fatal(d)
				}
			}
		}
		if warnings != 1 || result.Parts[0].SHA256 != hex.EncodeToString(original[:]) {
			t.Fatal("expected a warning per source and the original digest", result)
		}
	}
	out := filepath.Join(dir, "packet.pdf")
	qpdfCheck(t, out)
	tools := oracle.RequireTools(t)
	before, err := oracle.Load(tools, source)
	if err != nil {
		t.Fatal(err)
	}
	after, err := oracle.Load(tools, out)
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []int{1, 3} {
		delta, e := after.AppearanceDifference(page, before, 1, 0)
		if e != nil || delta != 0 {
			t.Fatal("stamp or original artwork shifted", delta, e)
		}
		text := string(run(t, "pdftotext", "-f", strconv.Itoa(page), "-l", strconv.Itoa(page), out, "-"))
		if !strings.Contains(text, "SAMPLE") || !strings.Contains(text, "TAGGED SOURCE") {
			t.Fatal(text)
		}
	}
	for _, d := range qpdfDictionaries(t, out) {
		if d["/OC"] != nil || d["/OCProperties"] != nil || d["/Type"] == "/OCG" {
			t.Fatal("flattened layer survived", d)
		}
	}
	if got := sha256.Sum256(readPDF(t, source)); got != original {
		t.Fatal("source bytes changed")
	}
}

func TestLayerAndDestinationFindingsDescribePlansWhenBuildCannotPublish(t *testing.T) {
	dir := t.TempDir()
	layer, nav := filepath.Join(dir, "layer.pdf"), filepath.Join(dir, "nav.pdf")
	if err := layerFixture(layerCatalog, layerGroup, layerColor).WriteFile(layer); err != nil {
		t.Fatal(err)
	}
	if err := landscapeDestination("/XYZ 40 300 0", 0, false).WriteFile(nav); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "output.pdf")
	var preview map[diag.Code]diag.Diagnostic
	for _, op := range []app.Operation{app.Check, app.Build} {
		items := []packet.Item{
			&packet.SourceItem{Ref: "layer", Path: layer},
			&packet.SourceItem{Ref: "nav", Path: nav},
		}
		if op == app.Build {
			if err := os.WriteFile(out, []byte("existing output"), 0600); err != nil {
				t.Fatal(err)
			}
			style := packet.Defaults()
			style.Text.Value = packet.Setting[string]{Present: true, Value: strings.Repeat("W", 200)}
			style.Text.Width = packet.Setting[float64]{Present: true, Value: 40}
			items = append(items, &packet.PageItem{Count: 1, Style: style})
		}
		result := app.Execute(t.Context(), app.Request{Operation: op, WorkingDir: dir, Output: out,
			InspectionWorkers: 1, Overwrite: true, Fitting: packet.DefaultFitPolicy(packet.Size{Width: 400, Height: 600}),
			Input: app.Declared{Declaration: packet.Declaration{OptionalContent: packet.OptionalContentFlattenVisibleContent, Items: items}}})
		if result.Output.Published || op == app.Check && result.Status != "ok" ||
			op == app.Build && (result.Status != "invalid" || !codePresent(result.Diagnostics, diag.TextOverflow)) {
			t.Fatal(result)
		}
		findings := make(map[diag.Code]diag.Diagnostic)
		for _, d := range result.Diagnostics {
			switch d.Code {
			case diag.SourceOptionalContentFlattened, diag.FitDestinationMapped:
				findings[d.Code] = d
			}
		}
		for code, source := range map[diag.Code]string{diag.SourceOptionalContentFlattened: layer, diag.FitDestinationMapped: nav} {
			d := findings[code]
			if d.File != source || d.PDFLocation == nil || d.Detail == "" || !strings.Contains(d.Message, " plan ") {
				t.Fatal(d)
			}
			if op == app.Build && (d.Message != preview[code].Message || d.Detail != preview[code].Detail) {
				t.Fatal(d, preview[code])
			}
		}
		if op == app.Check {
			preview = findings
		} else if string(readPDF(t, out)) != "existing output" {
			t.Fatal("later refusal replaced the existing output")
		}
	}
}

func TestLayerWarningQualifiesArtworkByPageSelection(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "two-pages.pdf")
	doc := layerFixture(layerCatalog, layerGroup, layerColor)
	doc.Objs[1] = []byte("<< /Type /Pages /Count 2 /Kids [3 0 R 8 0 R] >>")
	doc.Objs = append(doc.Objs, doc.Objs[2], layerStream("", "20 20 10 10 re f"))
	doc.Objs[2] = []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << >> /Contents 9 0 R >>")
	if err := doc.WriteFile(source); err != nil {
		t.Fatal(err)
	}
	for _, page := range []int{1, 2} {
		item := &packet.SourceItem{Path: source, Selection: []packet.PageRange{{First: page, Last: page}}}
		for _, op := range []app.Operation{app.Check, app.Build} {
			result := runLayerRequest(t, dir, op, packet.OptionalContentFlattenVisibleContent, item)
			if result.Status != "ok" || result.Output.Published != (op == app.Build) {
				t.Fatal(result.Diagnostics)
			}
			warnings := 0
			for _, d := range result.Diagnostics {
				if d.Code == diag.SourceOptionalContentFlattened {
					warnings++
					if d.File != source || d.PDFLocation == nil || d.PDFLocation.Object != 7 ||
						!strings.Contains(d.Detail, "Visible graphics") || !strings.Contains(d.Message, "retained after page selection") {
						t.Fatal(d)
					}
				}
			}
			if warnings != 1 {
				t.Fatal(result.Diagnostics)
			}
		}
		output := filepath.Join(dir, "packet.pdf")
		if pages := qpdfCheck(t, output); pages != 1 {
			t.Fatal(pages)
		}
		qdf := run(t, qpdfTool, "--qdf", "--object-streams=disable", output, "-")
		if bytes.Contains(qdf, []byte(layerColor)) != (page == 2) {
			t.Fatalf("unexpected Form artwork when selecting page %d", page)
		}
	}
}

func TestLayerPolicyKeepsSignatureAndDamageRefusals(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*pdffixture.Doc)
		code diag.Code
	}{
		{"signature", func(d *pdffixture.Doc) {
			insertEntry(d, 1, "/Perms << /DocMDP 7 0 R >>")
			d.Objs = append(d.Objs, []byte("<< /Type /Sig >>"))
		}, diag.SourceSigned},
		{"wrong-content-generation", func(d *pdffixture.Doc) {
			d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/Contents 4 0 R"), []byte("/Contents 4 1 R"))
		}, diag.SourceDamaged},
	} {
		t.Run(test.name, func(t *testing.T) {
			d := unusedLayerFixture(true)
			d.Version = "1.4"
			test.edit(d)
			dir := t.TempDir()
			src := filepath.Join(dir, "source.pdf")
			if err := d.WriteFile(src); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "packet.pdf")
			if err := os.WriteFile(out, []byte("sentinel"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
				for _, op := range []app.Operation{app.Check, app.Build} {
					result := runLayerRequest(t, dir, op, policy, &packet.SourceItem{Path: src})
					if result.Status != "invalid" || result.Output.Published || len(result.Diagnostics) != 1 ||
						result.Diagnostics[0].Code != test.code || string(readPDF(t, out)) != "sentinel" {
						t.Fatal(result.Diagnostics)
					}
				}
			}
		})
	}
}

func TestNullOptionalContentSlotsAreAbsent(t *testing.T) {
	for _, value := range []string{"null", "7 0 R"} {
		t.Run(value, func(t *testing.T) {
			d := layerFixture("", "null", layerColor)
			insertEntry(d, 1, "/OCProperties "+value)
			d.Objs[5] = bytes.ReplaceAll(d.Objs[5], []byte("/OC 7 0 R"), []byte("/OC "+value))
			d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/Art 6 0 R"), []byte("/Art 6 0 R /Image 8 0 R"))
			insertEntry(d, 3, "/Annots [9 0 R]")
			const image = "/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8"
			d.Objs = append(d.Objs,
				layerStream(image+" /OC "+value, "G"),
				[]byte("<< /Type /Annot /Subtype /Link /Rect [10 20 30 40] /OC "+value+" >>"),
			)
			if err := pdf.Verify(t.Context(), d.Bytes(), 1); err != nil {
				t.Fatalf("reopened output with absent slots: %+v", pdf.Diagnostic(err))
			}
			dir := t.TempDir()
			source := filepath.Join(dir, "layer.pdf")
			if err := d.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
				for _, op := range []app.Operation{app.Check, app.Build} {
					result := runLayerRequest(t, dir, op, policy, &packet.SourceItem{Path: source})
					if result.Status != "ok" || result.Output.Published != (op == app.Build) ||
						codePresent(result.Diagnostics, diag.SourceOptionalContentFlattened) {
						t.Fatal(result.Diagnostics)
					}
				}
			}
			qpdfCheck(t, filepath.Join(dir, "packet.pdf"))
		})
	}
}

func TestNullSlotsDuringVisibleLayerFlattening(t *testing.T) {
	d := layerFixture("<< /OCGs [7 0 R] /D << /BaseState 8 0 R /ON 8 0 R >> >>", layerGroup, layerColor)
	d.Objs = append(d.Objs, []byte("null"), []byte("<< /Type /Annot /Subtype /Link /Rect [10 20 30 40] /OC 8 0 R >>"))
	insertEntry(d, 3, "/Annots [9 0 R]")
	dir := t.TempDir()
	source := filepath.Join(dir, "layer.pdf")
	if err := d.WriteFile(source); err != nil {
		t.Fatal(err)
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := runLayerRequest(t, dir, op, packet.OptionalContentFlattenVisibleContent, &packet.SourceItem{Path: source})
		if result.Status != "ok" || !codePresent(result.Diagnostics, diag.SourceOptionalContentFlattened) {
			t.Fatal(result.Diagnostics)
		}
	}
}

func TestLayerNullHandlingPreservesReferenceIntegrity(t *testing.T) {
	for _, bad := range []string{"7 1 R", "8 0 R", "true", "<< >>"} {
		for _, role := range []string{"catalog", "form"} {
			t.Run(role+"/"+bad, func(t *testing.T) {
				d := layerFixture("", "null", layerColor)
				if role == "catalog" {
					insertEntry(d, 1, "/OCProperties "+bad)
					d.Objs[5] = bytes.ReplaceAll(d.Objs[5], []byte("/OC 7 0 R"), nil)
				} else {
					d.Objs[5] = bytes.ReplaceAll(d.Objs[5], []byte("/OC 7 0 R"), []byte("/OC "+bad))
				}
				_, _, ds := pdf.Inspect(t.Context(), d.Bytes(), "", nil)
				if !codePresent(ds, diag.SourceOptionalContent) {
					t.Fatal(ds)
				}
				if err := pdf.Verify(t.Context(), d.Bytes(), 1); err == nil || pdf.Diagnostic(err).Code != diag.OutputInvalid {
					t.Fatalf("output guard accepted malformed layer value: %v", err)
				}
			})
		}
	}
}

func TestAlternateImageNullDoesNotTriggerLayerRefusal(t *testing.T) {
	for _, value := range []string{"null", "7 0 R"} {
		t.Run(value, func(t *testing.T) {
			d := layerFixture("", "null", layerColor)
			d.Objs[5] = bytes.ReplaceAll(d.Objs[5], []byte("/OC 7 0 R"), nil)
			d.Objs[2] = bytes.ReplaceAll(d.Objs[2], []byte("/Art 6 0 R"), []byte("/Art 6 0 R /Image 8 0 R"))
			const image = "/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8"
			d.Objs = append(d.Objs,
				layerStream(image+" /Alternates [<< /Image 9 0 R /OC "+value+" >>]", "G"),
				layerStream(image, "X"),
			)
			// The pinned validator handles the alternate-image dictionary
			// after the raw layer boundary. Its separate policy still applies.
			_, _, ds := pdf.Inspect(t.Context(), d.Bytes(), "", nil)
			if codePresent(ds, diag.SourceOptionalContent) {
				t.Fatal(ds)
			}
		})
	}
}

func TestOptionalContentWrappersWithSelectionFittingAndRepeatedSources(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "wrapped.pdf")
	doc := pdffixture.Plain("WRAPPED SOURCE")
	doc.Objs[1] = []byte("<< /Type /Pages /Count 2 /Kids [3 0 R 6 0 R] /Resources << /Font << /F1 5 0 R >> /Properties << /Pr12 8 0 R >> >> >>")
	doc.Objs[2] = bytes.ReplaceAll(doc.Objs[2], []byte(" /Resources << /Font << /F1 5 0 R >> >>"), nil)
	doc.Objs[3] = layerStream("", "/OC /Pr12 BDC\nBT /F1 14 Tf 80 500 Td (WRAPPED SOURCE) Tj ET\n"+layerColor+"\nEMC")
	doc.Objs = append(doc.Objs, []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 7 0 R >>"),
		layerStream("", "BT /F1 14 Tf 80 500 Td (ORDINARY SOURCE) Tj ET"), []byte(layerGroup))
	if err := doc.WriteFile(source); err != nil {
		t.Fatal(err)
	}
	qpdfCheck(t, source)
	original := sha256.Sum256(readPDF(t, source))
	formSource := filepath.Join(dir, "form.pdf")
	if err := layerFixture(layerCatalog, layerGroup, layerColor).WriteFile(formSource); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "output.pdf")
	selectPage := func(ref packet.Ref, page int) *packet.SourceItem {
		return &packet.SourceItem{Ref: ref, Path: source, Selection: []packet.PageRange{{First: page, Last: page}}}
	}
	items := []packet.Item{
		selectPage("omit", 2), &packet.PageItem{Count: 1},
		selectPage("first", 1), &packet.SourceItem{Path: formSource}, selectPage("repeat", 1),
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := app.Execute(t.Context(), app.Request{Operation: op, WorkingDir: dir, Output: out,
			InspectionWorkers: 1, Overwrite: true, Fitting: packet.DefaultFitPolicy(packet.Size{Width: 400, Height: 600}),
			Input: app.Declared{Declaration: packet.Declaration{OptionalContent: packet.OptionalContentFlattenVisibleContent, Items: items}}})
		if result.Status != "ok" || result.Output.Published != (op == app.Build) || len(result.Parts) != 5 {
			t.Fatal(result.Diagnostics)
		}
		found := 0
		for _, d := range result.Diagnostics {
			if d.Code == diag.SourceOptionalContentWrappersRemoved {
				found++
				if d.File != source || d.PDFLocation == nil || d.PDFLocation.Page != 1 || len(d.Items) != 3 ||
					!strings.Contains(d.Message, "pages retained after selection") {
					t.Fatalf("warning %v, location %+v, source %q", d, d.PDFLocation, source)
				}
			}
		}
		if found != 1 || !codePresent(result.Diagnostics, diag.SourceOptionalContentFlattened) {
			t.Fatal(result.Diagnostics)
		}
		for _, i := range []int{0, 2, 4} {
			if result.Parts[i].SHA256 != hex.EncodeToString(original[:]) {
				t.Fatal("expected original source digest for occurrence", i, result.Parts[i])
			}
		}
	}
	if current := sha256.Sum256(readPDF(t, source)); current != original {
		t.Fatal("source file changed")
	}
	qpdfCheck(t, out)
	tools := oracle.RequireTools(t)
	if tools.PDFToText != "" {
		for page, marker := range map[int]string{1: "ORDINARY SOURCE", 3: "WRAPPED SOURCE", 4: "VISIBLE TEXT", 5: "WRAPPED SOURCE"} {
			got, err := exec.CommandContext(t.Context(), tools.PDFToText, "-f", strconv.Itoa(page), "-l", strconv.Itoa(page), out, "-").Output()
			if err != nil || !strings.Contains(string(got), marker) {
				t.Fatalf("page %d: %q, %v", page, got, err)
			}
		}
	}
}

func TestOptionalContentWrapperPreservesTaggedContent(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "tagged.pdf")
	doc := pdffixture.Tagged("TAGGED WRAPPER")
	doc.Objs[2] = bytes.ReplaceAll(doc.Objs[2], []byte("/Font << /F1 5 0 R >>"), []byte("/Font << /F1 5 0 R >> /Properties << /Layer "+layerGroup+" >>"))
	start := bytes.Index(doc.Objs[3], []byte("stream\n")) + len("stream\n")
	end := bytes.LastIndex(doc.Objs[3], []byte("\nendstream"))
	doc.Objs[3] = layerStream("", "/OC /Layer BDC\n"+string(doc.Objs[3][start:end])+"\nEMC")
	if err := doc.WriteFile(source); err != nil {
		t.Fatal(err)
	}
	result := runLayerRequest(t, dir, app.Build, packet.OptionalContentFlattenVisibleContent, &packet.SourceItem{Path: source})
	if result.Status != "ok" || !result.Output.Published || !codePresent(result.Diagnostics, diag.SourceOptionalContentWrappersRemoved) {
		t.Fatal(result.Diagnostics)
	}
	out := filepath.Join(dir, "packet.pdf")
	qpdfCheck(t, out)
	s, err := api.ReadContextFile(t.Context(), out)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := s.Catalog()
	if err != nil || cat["StructTreeRoot"] == nil || cat["MarkInfo"] == nil {
		t.Fatalf("tagged structure did not survive: %v", err)
	}
	page, _, _, err := s.PageDict(t.Context(), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := s.PageContent(page, 1)
	if err != nil || !bytes.Contains(decoded, []byte("/MCID 0")) || !bytes.Contains(decoded, []byte("TAGGED WRAPPER")) {
		t.Fatalf("tagged marked content: %q, %v", decoded, err)
	}
}

func TestEmptyOptionalContentCompressedConfigKeepsExplicitNullEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, config, catalogExtra string
		want                       diag.Code
	}{
		{"empty", "<< >>", "", diag.SourceOptionalContentEmptyRemoved},
		{"null array", "<< /ON null >>", "", diag.SourceOptionalContent},
		{"alias through object stream", "<< >>", "/Private 5 0 R", diag.SourceOptionalContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := &pdffixture.Doc{Version: "1.7", Objs: [][]byte{
				fmt.Appendf(nil, "<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [] /D 7 0 R >> %s >>", tc.catalogExtra),
				[]byte("<< /Type /Pages /Count 1 /Kids [3 0 R] >>"),
				[]byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Resources << >> /Contents 4 0 R >>"),
				layerStream("", layerColor),
				layerStream("/Type /ObjStm /N 1 /First 4 /Private 7 0 R", "7 0 "+tc.config),
			}}
			raw := objectStreamXRefFixture(t, doc, 0)
			_, _, findings := pdf.Inspect(t.Context(), raw, "", nil)
			if len(findings) < 1 || findings[0].Code != tc.want {
				t.Fatal(findings)
			}
		})
	}
}

func TestOptionalContentOrdinaryMarkedContentBuildsUnderBothPolicies(t *testing.T) {
	for _, mark := range []string{
		"/OC BMC",
		"/OC << /ActualText (ordinary properties) >> BDC",
		"/Span << /VE (ordinary property text) >> BDC",
		"/OC /Normal BDC",
		"/OC << /ActualText (ordinary point) >> DP",
		"/OC /Normal DP",
	} {
		t.Run(mark, func(t *testing.T) {
			for _, wrapped := range []bool{false, true} {
				dir := t.TempDir()
				doc := pdffixture.Plain("ordinary marks")
				properties := "/Properties << /Normal 6 0 R"
				ordinary := mark + "\n" + layerColor
				if !strings.HasSuffix(mark, " DP") {
					ordinary += "\nEMC"
				}
				program := ordinary
				if wrapped {
					properties += " /Layer " + layerGroup
					program = "/OC /Layer BDC\n" + program + "\nEMC"
				}
				doc.Objs[2] = bytes.Replace(doc.Objs[2], []byte("/Font"), []byte(properties+" >> /Font"), 1)
				doc.Objs[3] = layerStream("", program)
				doc.Objs = append(doc.Objs, []byte("<< /ActualText (Named ordinary properties) /VE (private text) >>"))
				input := filepath.Join(dir, "marks.pdf")
				if err := doc.WriteFile(input); err != nil {
					t.Fatal(err)
				}
				for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
					if wrapped && policy == packet.OptionalContentRefuse {
						continue
					}
					for _, op := range []app.Operation{app.Check, app.Build} {
						result := runLayerRequest(t, dir, op, policy, &packet.SourceItem{Path: input})
						if result.Status != "ok" || result.Output.Published != (op == app.Build) {
							t.Fatalf("%s, %s, wrapped=%t: %v", op, policy, wrapped, result.Diagnostics)
						}
					}
					output := filepath.Join(dir, "packet.pdf")
					qpdfCheck(t, output)
					s, err := api.ReadContextFile(t.Context(), output)
					if err != nil {
						t.Fatal(err)
					}
					page, _, _, err := s.PageDict(t.Context(), 1, false)
					if err != nil {
						t.Fatal(err)
					}
					data, err := s.PageContent(page, 1)
					if err != nil || !bytes.Contains(data, []byte(ordinary)) {
						t.Fatalf("ordinary marked bytes changed in composed output: %q, %v", data, err)
					}
				}
			}
		})
	}
}

func TestOptionalContentOrdinaryNamedFormProperties(t *testing.T) {
	for _, tc := range []struct {
		name, pageProperties, formResources string
		allowed, nested                     bool
	}{
		{"inherited scope", "/Properties << /Note << /ActualText (ordinary) >> >>", "", true, false},
		{"nested page scope", "/Properties << /Note << /ActualText (ordinary) >> >>", "", true, true},
		{"explicit local scope", "", "/Resources << /Properties << /Note << /ActualText (ordinary) >> >> >>", true, false},
		{"explicit unresolved", "", "/Resources << >>", false, false},
		{"nested with truly missing page property", "", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "form.pdf")
			doc := pdffixture.Plain("ordinary named Form")
			doc.Objs[2] = bytes.Replace(doc.Objs[2], []byte("/Font"), []byte("/XObject << /Fig 6 0 R >> "+tc.pageProperties+" /Font"), 1)
			doc.Objs[3] = layerStream("", "/Fig Do")
			const form = "/Type /XObject /Subtype /Form /BBox [0 0 612 792] "
			if tc.nested {
				doc.Objs = append(doc.Objs, layerStream(form+"/Resources << /XObject << /Inner 7 0 R >> >>", "/Inner Do"))
			}
			doc.Objs = append(doc.Objs, layerStream(form+tc.formResources,
				"/OC /Note BDC "+layerColor+" EMC"))
			if err := doc.WriteFile(source); err != nil {
				t.Fatal(err)
			}
			for _, policy := range []packet.OptionalContentPolicy{packet.OptionalContentRefuse, packet.OptionalContentFlattenVisibleContent} {
				for _, op := range []app.Operation{app.Check, app.Build} {
					result := runLayerRequest(t, dir, op, policy, &packet.SourceItem{Path: source})
					if tc.allowed {
						if result.Status != "ok" || result.Output.Published != (op == app.Build) {
							t.Fatalf("%s %s: %v", op, policy, result.Diagnostics)
						}
						if op == app.Build {
							assertRetainedNamedFormProperty(t, filepath.Join(dir, "packet.pdf"), tc.nested)
						}
					} else {
						code := diag.SourceOptionalContent
						if tc.nested {
							code = diag.SourceInvalid
						}
						if result.Status != "invalid" || result.Output.Published || !codePresent(result.Diagnostics, code) {
							t.Fatalf("%s %s: %v", op, policy, result.Diagnostics)
						}
					}
				}
			}
		})
	}
}

func assertRetainedNamedFormProperty(t *testing.T, path string, nested bool) {
	t.Helper()
	s, err := api.ReadContextFile(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	_, _, attrs, err := s.PageDict(t.Context(), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	xobjects, err := s.DereferenceDict(attrs.Resources["XObject"])
	if err != nil {
		t.Fatal(err)
	}
	value, err := s.Dereference(xobjects["Fig"])
	form, ok := value.(types.StreamDict)
	if err != nil || !ok {
		t.Fatalf("Form missing: %T, %v", value, err)
	}
	if nested {
		outer, err := s.DereferenceDict(form.Dict["Resources"])
		if err != nil {
			t.Fatal(err)
		}
		children, err := s.DereferenceDict(outer["XObject"])
		if err != nil {
			t.Fatal(err)
		}
		value, err := s.Dereference(children["Inner"])
		inner, ok := value.(types.StreamDict)
		if err != nil || !ok {
			t.Fatalf("nested Form missing: %T, %v", value, err)
		}
		form = inner
	}
	if err := s.DecodeStream(&form); err != nil || !bytes.Contains(form.Content, []byte("/OC /Note BDC")) {
		t.Fatalf("borrowed named mark missing: %q, %v", form.Content, err)
	}
	resources, err := s.DereferenceDict(form.Dict["Resources"])
	if err != nil {
		t.Fatal(err)
	}
	if resources == nil {
		resources = attrs.Resources
	}
	props, err := s.DereferenceDict(resources["Properties"])
	if err != nil {
		t.Fatal(err)
	}
	note, err := s.DereferenceDict(props["Note"])
	if err != nil || note["ActualText"] != types.StringLiteral("ordinary") {
		t.Fatalf("required property missing in effective output scope: %v, %v", note, err)
	}
}

func TestOptionalContentPreludeAndDiscardedZeroOffsetsBuildTogether(t *testing.T) {
	dir := t.TempDir()
	source, output := filepath.Join(dir, "source.pdf"), filepath.Join(dir, "packet.pdf")
	doc := pdffixture.Plain("combined proofs")
	insertEntry(doc, 1, "/StructTreeRoot 6 0 R /MarkInfo << /Marked true >>")
	doc.Objs[2] = bytes.Replace(doc.Objs[2], []byte("/Font"), []byte("/Properties << /Layer "+layerGroup+
		" >> /ExtGState << /GS << /RI /Perceptual >> >> /Font"), 1)
	doc.Objs[3] = layerStream("", "1 0 0 1 0 0 cm\n/GS gs\n/OC /Layer BDC\n"+layerColor+"\nEMC")
	doc.Objs = append(doc.Objs, []byte("<< /Type /StructTreeRoot /ParentTree 7 0 R /IDTree 8 0 R >>"), []byte("null"), []byte("null"))
	input := doc.Bytes()
	for _, number := range []int{7, 8} {
		at := bytes.Index(input, fmt.Appendf(nil, "%d 0 obj\n", number))
		row := fmt.Appendf(nil, "%010d 00000 n ", at)
		if at <= 0 || bytes.Count(input, row) != 1 {
			t.Fatal("missing unique xref fixture row")
		}
		input = bytes.Replace(input, row, []byte("0000000000 00000 n "), 1)
	}
	if err := os.WriteFile(source, input, 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := app.Execute(t.Context(), app.Request{
			Operation: op, WorkingDir: dir, InspectionWorkers: 1, Output: output,
			Fitting: packet.DefaultFitPolicy(packet.Size{Width: 400, Height: 600}),
			Input: app.Declared{Declaration: packet.Declaration{
				Structure: packet.StructureDiscard, OptionalContent: packet.OptionalContentFlattenVisibleContent,
				Items: []packet.Item{&packet.SourceItem{Path: source}},
			}},
		})
		if result.Status != "ok" || result.Output.Published != (op == app.Build) {
			t.Fatal(result.Diagnostics)
		}
		codes := map[diag.Code]int{}
		for _, finding := range result.Diagnostics {
			codes[finding.Code]++
		}
		if codes[diag.SourceOptionalContentWrappersRemoved] != 1 || codes[diag.SourceStructureRemoved] != 1 ||
			codes[diag.SourceXRefStructureReferenceDiscarded] != 2 || codes[diag.SourceXRefEntryIgnored] != 0 {
			t.Fatal(result.Diagnostics)
		}
	}
	if !bytes.Equal(input, readPDF(t, source)) {
		t.Fatal("source bytes changed")
	}
	qpdfCheck(t, output)
	s, err := api.ReadContextFile(t.Context(), output)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := s.Catalog()
	if err != nil || catalog["OCProperties"] != nil || catalog["StructTreeRoot"] != nil {
		t.Fatalf("discarded catalog edges survived: %v", err)
	}
}
