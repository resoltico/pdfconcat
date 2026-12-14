// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf_test

import (
	"bytes"
	"os"
	"strconv"
	"testing"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/pdf"
	"github.com/resoltico/pdfconcat/internal/pdffixture"
)

// A key newer than the declared version raises the source's effective version
// with one located warning instead of refusing the file.
func TestVersionGatedKeysRaiseTheSourceVersion(t *testing.T) {
	attachment := func(header, filespecExtra string) *pdffixture.Doc {
		doc := pdffixture.Attachment("gated")
		doc.Version = header
		return insertEntry(doc, 6, filespecExtra)
	}
	for _, tc := range []struct {
		name, want, output string
		doc                *pdffixture.Doc
	}{
		{"AFRelationship under 1.3", "1.4", "1.7", attachment("1.3", "/AFRelationship /Data")},
		{"Trans under 1.0", "1.1", "1.7", insertEntry(pdffixture.Versioned("gated", "1.0", ""), 3, "/Trans << /S /R >>")},
		{"collection item under 1.4", "1.7", "1.7", attachment("1.4", "/CI << >>")},
		{"encrypted payload under 1.7", "2.0", "2.0", attachment("1.7", "/EP << /Type /EncryptedPayload /Subtype /Example >>")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts, _, ds := pdf.Inspect(t.Context(), tc.doc.Bytes(), "", nil)
			if diag.Outcome(ds) != "ok" || codeCount(ds, diag.SourceVersionRaised) != 1 || facts.Version != tc.want {
				t.Fatalf("version %q: %+v", facts.Version, ds)
			}
			for _, d := range ds {
				if d.Code == diag.SourceVersionRaised && (d.PDFLocation == nil || d.Detail == "") {
					t.Fatalf("unlocated: %+v", d)
				}
			}
			path := assembleSourceBytes(t, tc.doc.Bytes())
			qpdfCheck(t, path)
			if got := run(t, qpdfTool, "--show-npages", path); len(got) == 0 {
				t.Fatal("no pages")
			}
			if header := readHeader(t, path); header != tc.output {
				t.Fatalf("output version %s", header)
			}
		})
	}
}

// Zero-length encoded drawing streams are empty content. Normalization leaves
// other streams alone: an empty encoded image passes through unchanged, as
// admission never decodes images.
func TestZeroLengthDrawingStreamsAreEmptyContent(t *testing.T) {
	empty := "<< /Length 0 /Filter /FlateDecode >>\nstream\n\nendstream"
	for _, tc := range []struct {
		name string
		doc  func() *pdffixture.Doc
	}{
		{"page contents", func() *pdffixture.Doc {
			doc := pdffixture.Plain("blank")
			doc.Objs[3] = []byte(empty)
			return doc
		}},
		{"form xobject", func() *pdffixture.Doc {
			doc := pdffixture.Plain("form")
			doc.Objs = append(doc.Objs, []byte("<< /Type /XObject /Subtype /Form /BBox [0 0 10 10] /Length 0 /Filter /FlateDecode >>\nstream\n\nendstream"))
			doc.Objs[3] = streamBody("BT /F1 12 Tf 50 700 Td (form) Tj ET /X0 Do")
			return addPageResource(doc, "/XObject << /X0 6 0 R >>")
		}},
		{"tiling pattern", func() *pdffixture.Doc {
			doc := pdffixture.Plain("pattern")
			doc.Objs = append(doc.Objs, []byte("<< /Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 10 10] /XStep 10 /YStep 10 /Resources << >> /Length 0 /Filter /FlateDecode >>\nstream\n\nendstream"))
			doc.Objs[3] = streamBody("BT /F1 12 Tf 50 700 Td (pattern) Tj ET /Pattern cs /P0 scn 0 0 20 20 re f")
			return addPageResource(doc, "/Pattern << /P0 6 0 R >>")
		}},
		{"image", func() *pdffixture.Doc {
			doc := pdffixture.Plain("image")
			doc.Objs = append(doc.Objs, []byte("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 0 /Filter /FlateDecode >>\nstream\n\nendstream"))
			doc.Objs[3] = streamBody("BT /F1 12 Tf 50 700 Td (image) Tj ET q 10 0 0 10 0 0 cm /I0 Do Q")
			return addPageResource(doc, "/XObject << /I0 6 0 R >>")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := tc.doc().Bytes()
			_, _, ds := pdf.Inspect(t.Context(), data, "", nil)
			if diag.Outcome(ds) != "ok" || len(ds) != 0 {
				t.Fatalf("refused or warned: %+v", ds)
			}
			path := assembleSourceBytes(t, data)
			qpdfCheck(t, path)
			filtered := 0
			for _, d := range qpdfDictionaries(t, path) {
				if d["/Filter"] != nil && d["/Length"] == float64(0) {
					filtered++
				}
			}
			if want := map[bool]int{true: 1, false: 0}[tc.name == "image"]; filtered != want {
				t.Fatalf("empty encoded streams in output: %d, want %d", filtered, want)
			}
		})
	}
}

func streamBody(content string) []byte {
	return []byte("<< /Length " + strconv.Itoa(len(content)) + " >>\nstream\n" + content + "\nendstream")
}

// readHeader returns the version in a file's %PDF- header.
func readHeader(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	line, _, _ := bytes.Cut(data, []byte("\n"))
	return string(bytes.TrimPrefix(bytes.TrimSpace(line), []byte("%PDF-")))
}

// addPageResource adds a resource category to the one-page fixture's page.
func addPageResource(doc *pdffixture.Doc, entry string) *pdffixture.Doc {
	doc.Objs[2] = bytes.Replace(doc.Objs[2], []byte("/Resources << "), []byte("/Resources << "+entry+" "), 1)
	return doc
}
