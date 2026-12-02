// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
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

func extGStateSource(t *testing.T, shape, state string) []byte {
	t.Helper()
	doc := opaqueReferenceFixture("Audit", "null")
	ref := "<< " + state + " >>"
	if shape == "ordinary" || shape == "compressed" || shape == "xref" {
		ref = "5 0 R"
		if shape == "compressed" {
			ref = "7 0 R"
		}
	}
	doc.Objs[2] = bytes.Replace(doc.Objs[2], []byte("/Resources << >>"), fmt.Appendf(nil, "/Resources << /ExtGState << /G %s >> >>", ref), 1)
	doc.Objs[3] = layerStream("", "/G gs 1 0 0 rg 10 10 50 50 re f")
	switch shape {
	case "compressed":
		doc.Objs = append(doc.Objs, layerStream("/Type /ObjStm /N 1 /First 4", "7 0 << "+state+" >>"))
		return objectStreamXRefFixture(t, doc, 0)
	case "ordinary", "xref":
		doc.Objs = append(doc.Objs, fmt.Appendf(nil, "<< %s >>", state))
		if shape == "xref" {
			return objectStreamXRefFixture(t, doc)
		}
	}
	return doc.Bytes()
}

func TestSourceRedundantExtGStateType(t *testing.T) {
	const single = "/Type /ExtGState /ca 0.5"
	const repeated = single + " /Ty#70e /ExtG#53tate /Type /ExtGState"
	for _, test := range []struct {
		shape  string
		object int
		page   int
		path   string
	}{
		{"ordinary", 5, 0, "Object.Type"},
		{"nested", 3, 1, "Object@84.Type"},
		{"compressed", 7, 0, "Object.Type"},
	} {
		t.Run(test.shape, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "source.pdf")
			control := filepath.Join(dir, "control.pdf")
			raw := extGStateSource(t, test.shape, repeated)
			clean := extGStateSource(t, test.shape, single)
			for path, data := range map[string][]byte{control: clean, source: raw} {
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			digest := sha256.Sum256(raw)
			output := filepath.Join(dir, "output.pdf")
			for _, op := range []app.Operation{app.Check, app.Build} {
				result := sourceReferenceRequest(t, dir, op,
					&packet.SourceItem{Path: source, Ref: "first"}, &packet.SourceItem{Path: source, Ref: "second"})
				if result.Status != "ok" || result.Output.Published != (op == app.Build) {
					t.Fatal(result.Diagnostics)
				}
				assertDuplicateSourceWarning(t, result, diag.SourceRedundantExtGStateType, diag.PDFLocation{Object: test.object, Page: test.page, Path: test.path})
			}
			if sha256.Sum256(readPDF(t, source)) != digest {
				t.Fatal("source bytes changed")
			}
			if err := pdf.Verify(t.Context(), clean, 1); err != nil {
				t.Fatalf("clean verification control: %v", err)
			}
			assertStrictDuplicateRefusal(t, raw, "Type")
			verifyDuplicateOutput(t, dir, control, output)
		})
	}
}

func assertDuplicateSourceWarning(t *testing.T, result app.Result, code diag.Code, loc diag.PDFLocation) {
	t.Helper()
	var count int
	for _, finding := range result.Diagnostics {
		if finding.Code == code {
			count++
			if finding.PDFLocation == nil || *finding.PDFLocation != loc || !slices.Equal(finding.Items, []string{"first", "second"}) {
				t.Fatalf("unexpected finding location or items: %+v at %+v", finding, finding.PDFLocation)
			}
		}
	}
	if count != 1 {
		t.Fatalf("want one located warning, got %v", result.Diagnostics)
	}
}

func assertStrictDuplicateRefusal(t *testing.T, raw []byte, key string) {
	t.Helper()
	err := pdf.Verify(t.Context(), raw, 1)
	if err == nil || !strings.Contains(pdf.Diagnostic(err).Detail, fmt.Sprintf("duplicate key: %q", key)) {
		t.Fatalf("strict verification should refuse duplicate %s: %v", key, err)
	}
}

func verifyDuplicateOutput(t *testing.T, dir, control, output string) {
	t.Helper()
	controlResult := app.Execute(t.Context(), app.Request{Operation: app.Build, WorkingDir: dir, InspectionWorkers: 1,
		Input: app.Declared{Declaration: packet.Declaration{Items: []packet.Item{
			&packet.SourceItem{Path: control}, &packet.SourceItem{Path: control},
		}}}, Output: filepath.Join(dir, "control-packet.pdf")})
	if controlResult.Status != "ok" || !controlResult.Output.Published {
		t.Fatal(controlResult.Diagnostics)
	}
	t.Run("independent output", func(t *testing.T) {
		tools := oracle.RequireTools(t)
		if got := qpdfCheck(t, output); got != 2 {
			t.Fatalf("published page count = %d, want 2", got)
		}
		got := renderLayerPacket(t, tools.PDFToPPM, output)
		want := renderLayerPacket(t, tools.PDFToPPM, filepath.Join(dir, "control-packet.pdf"))
		for i := range want {
			if !bytes.Equal(got[i], want[i]) {
				t.Fatalf("published page %d differs from the control", i+1)
			}
		}
	})
}

func TestSourceConflictingDuplicateKeysRefuse(t *testing.T) {
	for _, tc := range []struct{ name, shape, syntax, key string }{
		{"conflicting third Type", "ordinary", "/Type /ExtGState /Type /ExtGState /Ty#70e /Other", "Type"},
		{"conflicting compressed Type", "compressed", "/Type /ExtGState /Type /ExtGState /Type null", "Type"},
		{"unrelated escaped key", "nested", "/Type /ExtGState /ca 0.5 /c#61 0.5", "ca"},
		{"unrelated equal Type name", "ordinary", "/Type /Other /Type /Other", "Type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := extGStateSource(t, tc.shape, tc.syntax)
			assertSourceDuplicateRefusal(t, raw, fmt.Sprintf("duplicate key: %q", tc.key))
		})
	}
}

func assertSourceDuplicateRefusal(t *testing.T, raw []byte, detail string) {
	t.Helper()
	assertDuplicateProfileRefusal(t, raw, "", diag.SourceInvalid, "", detail, diag.PDFLocation{})
}

func assertDuplicateProfileRefusal(t *testing.T, raw []byte, signatures packet.SignaturePolicy, code diag.Code, message, detail string, location diag.PDFLocation) {
	t.Helper()
	dir := t.TempDir()
	source, output := filepath.Join(dir, "source.pdf"), filepath.Join(dir, "output.pdf")
	for path, data := range map[string][]byte{source: raw, output: []byte("sentinel")} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := app.Execute(t.Context(), app.Request{Operation: op, WorkingDir: dir, InspectionWorkers: 1,
			Input:  app.Declared{Declaration: packet.Declaration{Signatures: signatures, Items: []packet.Item{&packet.SourceItem{Path: source}}}},
			Output: output, Overwrite: true})
		if result.Status != "invalid" || result.Output.Published || len(result.Diagnostics) != 1 ||
			string(readPDF(t, output)) != "sentinel" {
			t.Fatalf("%s: unexpected result %+v", op, result)
		}
		finding := result.Diagnostics[0]
		if finding.Code != code || !strings.Contains(finding.Message, message) || !strings.Contains(finding.Detail, detail) {
			t.Fatalf("%s: unexpected finding at %+v: %s (%s)", op, finding.PDFLocation, finding.Message, finding.Detail)
		}
		if location != (diag.PDFLocation{}) {
			got := finding.PDFLocation
			if got == nil || location.Object != 0 && got.Object != location.Object || location.Path != "" && got.Path != location.Path {
				t.Fatalf("%s: unexpected location %+v, want %+v", op, got, location)
			}
		}
	}
	if !bytes.Equal(readPDF(t, source), raw) {
		t.Fatal("source bytes changed")
	}
}

func addClassicTrailerEntries(raw []byte, entries string) []byte {
	return bytes.Replace(raw, []byte(" >>\nstartxref"), []byte(" "+entries+" >>\nstartxref"), 1)
}

func repeatedInfoFixture() *pdffixture.Doc {
	return opaqueReferenceFixture("Audit", "null",
		"<< /Type /Action /S /URI /URI (https://example.invalid/audit-only) >>",
		"<< /Type /Catalog /Pages 2 0 R >>",
		string(layerStream("/Type /Metadata /Subtype /XML", "<audit/>")),
		"<< /Title (AUDIT-INFO-ONLY) >>")
}

func TestSourceRepeatedClassicTrailerInfo(t *testing.T) {
	dir := t.TempDir()
	doc := repeatedInfoFixture()
	controlBytes := doc.Bytes()
	raw := addClassicTrailerEntries(controlBytes, "/Info 5 0 R /In#66o 6 0 R /Info 7 0 R /Info 8 0 R /Info 5 0 R")
	configuration := model.NewStatelessConfiguration()
	configuration.ValidationMode = model.ValidationStrict
	configuration.AllowRepeatedClassicTrailerInfo = true
	s, err := api.ReadContext(t.Context(), bytes.NewReader(raw), configuration)
	if err != nil {
		t.Fatal(err)
	}
	want := types.Array{*types.NewIndirectRef(5, 0), *types.NewIndirectRef(6, 0), *types.NewIndirectRef(7, 0), *types.NewIndirectRef(8, 0), *types.NewIndirectRef(5, 0)}
	if !slices.Equal(s.Read.DiscardedTrailerInfo, want) || s.Info != nil || s.OriginalTrailer["Info"] != nil {
		t.Fatal("original occurrences were lost or reintroduced into the effective trailer")
	}
	configuration.ValidationMode = model.ValidationRelaxed
	relaxed, err := api.ReadContext(t.Context(), bytes.NewReader(raw), configuration)
	if err != nil || relaxed.Info == nil || relaxed.Info.ObjectNumber != 5 || len(relaxed.Read.DiscardedTrailerInfo) != 0 {
		t.Fatalf("ordinary relaxed interpretation changed: %v", err)
	}
	source, control, output := filepath.Join(dir, "source.pdf"), filepath.Join(dir, "control.pdf"), filepath.Join(dir, "output.pdf")
	for path, data := range map[string][]byte{control: controlBytes, source: raw} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	digest := sha256.Sum256(raw)
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := sourceReferenceRequest(t, dir, op,
			&packet.SourceItem{Path: source, Ref: "first"}, &packet.SourceItem{Path: source, Ref: "second"})
		if result.Status != "ok" || result.Output.Published != (op == app.Build) {
			t.Fatal(result.Diagnostics)
		}
		assertDuplicateSourceWarning(t, result, diag.SourceRepeatedTrailerInfoRemoved, diag.PDFLocation{Path: "Trailer.Info"})
	}
	if sha256.Sum256(readPDF(t, source)) != digest {
		t.Fatal("source bytes changed")
	}
	if err := pdf.Verify(t.Context(), controlBytes, 1); err != nil {
		t.Fatalf("clean verification control: %v", err)
	}
	assertStrictDuplicateRefusal(t, raw, "Info")
	verifyDuplicateOutput(t, dir, control, output)
	t.Run("discarded objects absent from serialized packet", func(t *testing.T) {
		oracle.RequireTools(t)
		dump := run(t, qpdfTool, "--json", output)
		if bytes.Contains(dump, []byte("AUDIT-INFO-ONLY")) || bytes.Contains(dump, []byte("example.invalid/audit-only")) {
			t.Fatal("an object reached only through discarded Info was serialized")
		}
	})
}

func TestSourceRepeatedTrailerInfoGuards(t *testing.T) {
	const repeats = "/Info 5 0 R /Info 6 0 R"
	doc := repeatedInfoFixture()
	raw := doc.Bytes()
	for _, tc := range []struct {
		name, entries, detail string
	}{
		{"duplicate Root", repeats + " /Root 1 0 R", `duplicate key: "Root"`},
		{"duplicate Prev", repeats + " /Prev 10 /Prev 10", `duplicate key: "Prev"`},
		{"Prev marker", repeats + " /Prev null", "without Prev or XRefStm"},
		{"hybrid marker", repeats + " /XRefStm 123", "without Prev or XRefStm"},
		{"direct first Info", "/Info << >> /Info 6 0 R", "requires an indirect reference at every occurrence"},
		{"direct last Info", repeats + " /Info null", "requires an indirect reference at every occurrence"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertSourceDuplicateRefusal(t, addClassicTrailerEntries(raw, tc.entries), tc.detail)
		})
	}
	t.Run("nested trailer Info", func(t *testing.T) {
		assertSourceDuplicateRefusal(t, addClassicTrailerEntries(raw, "/Private << "+repeats+" >>"), `duplicate key: "Info"`)
	})
	t.Run("object dictionary Info", func(t *testing.T) {
		nested := repeatedInfoFixture()
		insertEntry(nested, 1, repeats)
		assertSourceDuplicateRefusal(t, nested.Bytes(), `duplicate key: "Info"`)
	})
	t.Run("xref stream Info", func(t *testing.T) {
		stream := opaqueReferenceFixture("Audit", "null", string(layerStream("/Type /ObjStm /N 1 /First 4", "7 0 << >>")))
		xref := objectStreamXRefFixture(t, stream, 0)
		xref = bytes.Replace(xref, []byte("/Type /XRef /Size"), []byte("/Type /XRef "+repeats+" /Size"), 1)
		assertSourceDuplicateRefusal(t, xref, `duplicate key: "Info"`)
	})
	t.Run("xref recovery syntax", func(t *testing.T) {
		repaired := bytes.Replace(raw, []byte("\nxref\n0 "), []byte("\nxref 0 "), 1)
		assertSourceDuplicateRefusal(t, addClassicTrailerEntries(repaired, repeats), `duplicate key: "Info"`)
	})
	t.Run("earlier revision", func(t *testing.T) {
		older := addClassicTrailerEntries(raw, repeats)
		previous := bytes.Index(older, []byte("\nxref\n")) + 1
		newXRef := len(older)
		revised := fmt.Appendf(bytes.Clone(older), "xref\n0 1\n0000000000 65535 f \ntrailer\n<< /Size 9 /Root 1 0 R /Prev %d >>\nstartxref\n%d\n%%%%EOF\n", previous, newXRef)
		assertSourceDuplicateRefusal(t, revised, `duplicate key: "Info"`)
	})
	t.Run("wrong generation of first Info", func(t *testing.T) {
		assertDuplicateProfileRefusal(t, addClassicTrailerEntries(raw, "/Info 5 1 R /Info 6 0 R"), "", diag.SourceInvalid, "undefined PDF object 5 1", "", diag.PDFLocation{Path: "Trailer.Info[0]"})
	})
	t.Run("undefined first Info", func(t *testing.T) {
		assertDuplicateProfileRefusal(t, addClassicTrailerEntries(raw, "/Info 9 0 R /Info 6 0 R"), "", diag.SourceInvalid, "undefined PDF object 9 0", "", diag.PDFLocation{Path: "Trailer.Info[0]"})
	})
	t.Run("mismatched header of first Info", func(t *testing.T) {
		mismatch := bytes.Replace(raw, []byte("\n5 0 obj\n"), []byte("\n9 0 obj\n"), 1)
		assertDuplicateProfileRefusal(t, addClassicTrailerEntries(mismatch, repeats), "", diag.SourceInvalid, "", "xref identity 5 0 R points to physical object 9 0 R", diag.PDFLocation{Path: "Trailer.Info[0]"})
	})
	t.Run("zero offset of first Info", func(t *testing.T) {
		lines := bytes.Split(raw, []byte{'\n'})
		for i, line := range lines {
			if bytes.Equal(line, []byte("xref")) {
				lines[i+2+5] = []byte("0000000000 00000 n ")
				break
			}
		}
		assertSourceDuplicateRefusal(t, addClassicTrailerEntries(bytes.Join(lines, []byte{'\n'}), repeats), "original reference to zero-offset object 5")
	})
	t.Run("first Info exposes optional-content action", func(t *testing.T) {
		layered := repeatedInfoFixture()
		layered.Objs[4] = []byte("<< /Type /Action /S /SetOCGState /State [/ON] >>")
		assertDuplicateProfileRefusal(t, addClassicTrailerEntries(layered.Bytes(), repeats), "", diag.SourceOptionalContent, "outside the composition policy", "", diag.PDFLocation{Path: "S"})
	})
	t.Run("first Info aliases signature value", func(t *testing.T) {
		signed := pdffixture.SignatureArtwork()
		signed.Objs = append(signed.Objs, []byte("<< /Title (discarded metadata) >>"))
		candidate := addClassicTrailerEntries(signed.Bytes(), "/Info 7 0 R /Info 9 0 R")
		assertDuplicateProfileRefusal(t, candidate, "", diag.SourceSigned, "signature", "", diag.PDFLocation{})
		assertDuplicateProfileRefusal(t, candidate, packet.SignaturesDiscard, diag.SourceSignatureDiscardUnsupported, "unproved or conflicting owner", "", diag.PDFLocation{Path: "Trailer.Info[0]"})
	})
	t.Run("replacement xref recovery after trailer parse", func(t *testing.T) {
		broken := bytes.Replace(raw, []byte("\n5 0 obj\n"), []byte("\nx y obj\n"), 1)
		assertSourceDuplicateRefusal(t, addClassicTrailerEntries(broken, repeats), "repeated trailer Info cannot be omitted during xref recovery")
	})
	t.Run("extra xref row absorbed by ordinary reader", func(t *testing.T) {
		repaired := bytes.Replace(raw, []byte("\nxref\n0 9\n"), []byte("\nxref\n0 8\n"), 1)
		assertSourceDuplicateRefusal(t, addClassicTrailerEntries(repaired, repeats), `duplicate key: "Info"`)
	})
}

func TestSourceDuplicateExceptionsRespectXRefRecovery(t *testing.T) {
	const state = "/Type /ExtGState /ca 0.5"
	plain := extGStateSource(t, "ordinary", state)
	profiles := []struct {
		name string
		raw  []byte
		code diag.Code
		loc  diag.PDFLocation
	}{
		{"Type", extGStateSource(t, "ordinary", state+" /Type /ExtGState"), diag.SourceRedundantExtGStateType, diag.PDFLocation{Object: 5, Path: "Object.Type"}},
		{"Info", addClassicTrailerEntries(plain, "/Info 5 0 R /Info 5 0 R"), diag.SourceRepeatedTrailerInfoRemoved, diag.PDFLocation{Path: "Trailer.Info"}},
	}
	for _, tc := range []struct {
		name, from, to string
		recovered      bool
	}{
		{"subsection header on xref line", "\nxref\n0 6\n", "\nxref 0 6\n", true},
		{"extra xref row", "\nxref\n0 6\n", "\nxref\n0 5\n", true},
		{"startxref on blank line", "\nxref\n", "\n\nxref\n", true},
		{"startxref on leading space", "\nxref\n", "\n xref\n", true},
		{"inaccurate Size", "/Size 6 /Root", "/Size 5 /Root", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edit := func(raw []byte) []byte {
				t.Helper()
				if !bytes.Contains(raw, []byte(tc.from)) {
					t.Fatal("xref control did not match the fixture")
				}
				return bytes.Replace(raw, []byte(tc.from), []byte(tc.to), 1)
			}
			assertDuplicateProfileAdmitted(t, edit(plain), diag.Code{}, diag.PDFLocation{})
			for _, profile := range profiles {
				t.Run(profile.name, func(t *testing.T) {
					raw := edit(profile.raw)
					if tc.recovered {
						assertSourceDuplicateRefusal(t, raw, fmt.Sprintf("duplicate key: %q", profile.name))
					} else {
						assertDuplicateProfileAdmitted(t, raw, profile.code, profile.loc)
					}
				})
			}
		})
	}
}

func assertDuplicateProfileAdmitted(t *testing.T, raw []byte, code diag.Code, loc diag.PDFLocation) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "source.pdf")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []app.Operation{app.Check, app.Build} {
		result := sourceReferenceRequest(t, dir, op,
			&packet.SourceItem{Path: path, Ref: "first"}, &packet.SourceItem{Path: path, Ref: "second"})
		if result.Status != "ok" || result.Output.Published != (op == app.Build) {
			t.Fatalf("%s: ordinary xref interpretation changed: %v", op, result.Diagnostics)
		}
		if code != (diag.Code{}) {
			assertDuplicateSourceWarning(t, result, code, loc)
		} else if codePresent(result.Diagnostics, diag.SourceRedundantExtGStateType) ||
			codePresent(result.Diagnostics, diag.SourceRepeatedTrailerInfoRemoved) {
			t.Fatalf("%s: plain control got a duplicate warning: %v", op, result.Diagnostics)
		}
	}
	if !bytes.Equal(readPDF(t, path), raw) {
		t.Fatal("source bytes changed")
	}
}

func sourceXRefStreamHeaderFixture(t *testing.T, state, objectHeader, prefix string, skipped int, hybrid bool) []byte {
	t.Helper()
	const originalHeader = "6 0 obj\n"
	raw := extGStateSource(t, "xref", state)
	header := bytes.Index(raw, []byte("\n"+originalHeader)) + 1
	footer := bytes.LastIndex(raw, []byte("startxref\n"))
	if header == 0 || footer < header || skipped < 0 || skipped > len(prefix) {
		t.Fatal("invalid displaced xref fixture")
	}
	data := append(bytes.Clone(raw[:header]), prefix...)
	data = append(data, objectHeader...)
	data = append(data, raw[header+len(originalHeader):footer]...)
	physical := header + len(prefix)
	payload := bytes.Index(data[physical:], []byte("\nstream\n"))
	if payload < 0 || physical < 0 || physical > math.MaxUint32 {
		t.Fatal("invalid xref stream body")
		return nil
	}
	selfOffset := physical + payload + len("\nstream\n") + 5*7 + 1
	binary.BigEndian.PutUint32(data[selfOffset:selfOffset+4], uint32(physical))
	declared := physical - skipped
	startXRef := declared
	if hybrid {
		startXRef = len(data)
		data = fmt.Appendf(data, "xref\n6 1\n%010d 00000 n \ntrailer\n<< /Size 7 /Root 1 0 R /XRefStm %d >>\n", physical, declared)
	}
	return fmt.Appendf(data, "startxref\n%d\n%%%%EOF\n", startXRef)
}

func TestSourceDuplicateExceptionRequiresExactXRefStreamHeader(t *testing.T) {
	const state = "/Type /ExtGState /ca 0.5"
	const repeated = state + " /Type /ExtGState"
	for _, hybrid := range []bool{false, true} {
		t.Run(fmt.Sprintf("hybrid=%t", hybrid), func(t *testing.T) {
			for _, tc := range []struct {
				name, header, prefix string
				skipped              int
				refuseDuplicate      bool
			}{
				{"exact", "6 0 obj\n", "\n  \t", 0, false},
				{"blank line", "6 0 obj\n", "\n  \t", 4, true},
				{"mid whitespace", "6 0 obj\n", "\n  \t", 2, true},
				{"PDF whitespace between tokens", "6\t0\r\nobj\n", "", 0, false},
				{"digits in separator comment", "6% separator 9\n0 obj\n", "", 0, false},
				{"keyword in separator comment", "6% object note\n0 obj\n", "", 0, false},
				{"shortened keyword", "6 0 bj\n", "", 0, true},
				{"junk in object number", "6x 0 obj\n", "", 0, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					plain := sourceXRefStreamHeaderFixture(t, state, tc.header, tc.prefix, tc.skipped, hybrid)
					if !tc.refuseDuplicate {
						t.Run("qpdf plain control", func(t *testing.T) {
							oracle.RequireTools(t)
							path := filepath.Join(t.TempDir(), "plain.pdf")
							if err := os.WriteFile(path, plain, 0600); err != nil {
								t.Fatal(err)
							}
							if qpdfCheck(t, path) != 1 {
								t.Fatal("expected a one-page plain control")
							}
						})
					}
					assertDuplicateProfileAdmitted(t, plain, diag.Code{}, diag.PDFLocation{})
					duplicate := sourceXRefStreamHeaderFixture(t, repeated, tc.header, tc.prefix, tc.skipped, hybrid)
					if tc.refuseDuplicate {
						assertSourceDuplicateRefusal(t, duplicate, `duplicate key: "Type"`)
					} else {
						assertDuplicateProfileAdmitted(t, duplicate, diag.SourceRedundantExtGStateType, diag.PDFLocation{Object: 5, Path: "Object.Type"})
					}
				})
			}
		})
	}
}

func TestDisplacedXRefStreamHeaderRetainsPhysicalIdentity(t *testing.T) {
	for _, hybrid := range []bool{false, true} {
		t.Run(fmt.Sprintf("hybrid=%t", hybrid), func(t *testing.T) {
			control := sourceXRefStreamHeaderFixture(t, "/Type /ExtGState", "6 0 obj\n", "\n  \t", 2, hybrid)
			if err := pdf.Verify(t.Context(), control, 1); err != nil {
				t.Fatalf("displaced control should reopen: %v", err)
			}
			mismatched := bytes.Replace(control, []byte(" \t6 0 obj\n"), []byte(" \t6 1 obj\n"), 1)
			const detail = "xref identity 6 0 R points to physical object 6 1 R"
			assertDuplicateProfileRefusal(t, mismatched, "", diag.SourceInvalid, "", detail, diag.PDFLocation{Path: "XRef[6]"})
			err := pdf.Verify(t.Context(), mismatched, 1)
			if err == nil {
				t.Fatal("strict output reopening accepted a mismatched physical xref stream header")
			}
			assertPhysicalIdentityFinding(t, pdf.Diagnostic(err), diag.OutputInvalid, "XRef[6]", detail)
		})
	}
}

func TestSourceOrdinaryObjectHeaderComments(t *testing.T) {
	const state = "/Type /ExtGState /Type /ExtGState"
	for _, tc := range []struct{ name, header string }{
		{"digits in separator comment", "5% separator 9\n0 obj\n"},
		{"keyword in separator comment", "5% object note\n0 obj\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Object 5 is last, so only the classic xref offset moves.
			raw := extGStateSource(t, "ordinary", state)
			raw = bytes.Replace(raw, []byte("\n5 0 obj\n"), []byte("\n"+tc.header), 1)
			xref := bytes.Index(raw, []byte("\nxref\n")) + 1
			footer := bytes.LastIndex(raw, []byte("startxref\n"))
			if xref == 0 || footer <= xref {
				t.Fatal("invalid ordinary object fixture")
			}
			raw = fmt.Appendf(raw[:footer], "startxref\n%d\n%%%%EOF\n", xref)
			assertDuplicateProfileAdmitted(t, raw, diag.SourceRedundantExtGStateType, diag.PDFLocation{Object: 5, Path: "Object.Type"})
		})
	}
}

// Keep every xref offset unchanged, including the offsets of later objects.
func substituteObjectHeader(t *testing.T, raw []byte, number int, replacement string) []byte {
	t.Helper()
	before := fmt.Appendf(nil, "\n%d 0 obj\n", number)
	after := []byte("\n" + replacement)
	if len(before) != len(after) || !bytes.Contains(raw, before) {
		t.Fatal("invalid header substitution")
	}
	return bytes.Replace(raw, before, after, 1)
}

func TestSourceRedundantExtGStateTypeRequiresLiteralCarrier(t *testing.T) {
	const state = "/Type /ExtGState /ca 0.5"
	const repeated = state + " /Type /ExtGState"
	for _, shape := range []struct {
		name    string
		carrier int
		warning diag.PDFLocation
	}{
		{"ordinary", 5, diag.PDFLocation{Object: 5, Path: "Object.Type"}},
		{"nested", 3, diag.PDFLocation{Object: 3, Page: 1, Path: "Object@84.Type"}},
		{"compressed", 5, diag.PDFLocation{Object: 7, Path: "Object.Type"}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			plain := extGStateSource(t, shape.name, state)
			duplicate := extGStateSource(t, shape.name, repeated)
			for _, tc := range []struct {
				name, header string
				reject       bool
			}{
				{"complete separator comment", "%d%%\n0 obj", false},
				{"PDF whitespace", "%d\t0\r\nobj", false},
				{"shortened keyword", "%d 0 bj\n ", true},
				{"junk in object number", "%dx 0 obj", true},
				{"displaced header", " %d 0 obj", true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					header := fmt.Sprintf(tc.header, shape.carrier)
					assertDuplicateProfileAdmitted(t, substituteObjectHeader(t, plain, shape.carrier, header), diag.Code{}, diag.PDFLocation{})
					edited := substituteObjectHeader(t, duplicate, shape.carrier, header)
					if tc.reject {
						assertDuplicateProfileRefusal(t, edited, "", diag.SourceInvalid, "", `duplicate key: "Type"`, diag.PDFLocation{Object: shape.warning.Object})
					} else {
						assertDuplicateProfileAdmitted(t, edited, diag.SourceRedundantExtGStateType, shape.warning)
					}
				})
			}
			t.Run("unrelated repair", func(t *testing.T) {
				raw := substituteObjectHeader(t, duplicate, 2, "2 0 bj\n ")
				assertDuplicateProfileAdmitted(t, raw, diag.SourceRedundantExtGStateType, shape.warning)
			})
		})
	}
}
