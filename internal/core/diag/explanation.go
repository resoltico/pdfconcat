// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

import (
	"crypto/sha256"
	"errors"
	"strings"
)

// FindingIdentity describes a semantic cause and its typed parameters. Rendered
// wording and opaque backend detail are deliberately outside this identity.
type FindingIdentity struct {
	Kind       string
	Phase      string
	Parameters [32]byte
}

// Explanation is a rendered catalog message with its identity. Only catalog
// messages construct one; technical detail never enters its text.
type Explanation struct {
	text     string
	remedy   string
	detail   string
	identity FindingIdentity
}

// WithDetail attaches opaque technical evidence, such as native or backend
// error text, which is rendered separately and excluded from identity.
func (e Explanation) WithDetail(detail string) Explanation {
	e.detail = strings.ToValidUTF8(detail, "�")
	return e
}

// Err carries the explanation through an error-returning core rule.
func (e Explanation) Err() error { return &explainedError{e} }

type explainedError struct{ explanation Explanation }

func (e *explainedError) Error() string { return e.explanation.text }

// Explained returns the catalog explanation carried by err, if any.
func Explained(err error) (Explanation, bool) {
	var explained *explainedError
	if errors.As(err, &explained) {
		return explained.explanation, true
	}
	return Explanation{}, false
}

// Report constructs a product finding from a catalog explanation.
func Report(code Code, explanation Explanation, items ...string) Diagnostic {
	if explanation.identity.Kind == "" {
		panic("diagnostic without a catalog explanation: " + code.String())
	}
	d := newDiagnostic(code, explanation.text, items...)
	d.Remedy = explanation.remedy
	d.Identity = explanation.identity
	d.Detail = explanation.detail
	return d
}

// Boundary constructs a finding for an adapter-owned boundary code, whose
// wording belongs to that interface. Core codes take catalog explanations.
func Boundary(code Code, message string, items ...string) Diagnostic {
	for _, entry := range registry {
		if entry.Code.name == code.name {
			panic("core diagnostic needs a catalog explanation: " + code.name)
		}
	}
	return newDiagnostic(code, message, items...)
}

// ApplyExplanation changes rendering and its semantic cause together.
func ApplyExplanation(d *Diagnostic, e Explanation) {
	d.Message, d.Remedy, d.Identity = e.text, e.remedy, e.identity
}

// AttachEvidence records an independently typed cause or binding as detail.
// The combined identity is derived from both typed identities, never from
// rendered text. Unattributable evidence is not merged.
func AttachEvidence(d *Diagnostic, e Explanation) {
	d.Detail = e.text
	if d.Identity.Kind == "" || e.identity.Kind == "" {
		d.Identity = FindingIdentity{}
		return
	}
	hash := sha256.New()
	for _, part := range [][]byte{[]byte(e.identity.Kind), d.Identity.Parameters[:], e.identity.Parameters[:]} {
		Text("", string(part)).identity(hash)
	}
	copy(d.Identity.Parameters[:], hash.Sum(nil))
}

var (
	interrupted        = fixed("interrupted", "The operation was interrupted.", "")
	invalidPath        = fixed("input_path_unusable", "The input path could not be used.", "")
	fontPreparation    = fixed("font_preparation_failed", "The font could not be prepared for embedding.", "")
	fontNotEmbeddable  = fixed("font_not_embeddable", "The font's licensing flags do not permit embedding.", "Choose a font that permits embedding.")
	publicationInspect = fixed("publication_inspection_failed", "The existing destination could not be inspected.", "")
	pdfProcessing      = fixed("pdf_processing_failed", "PDF processing failed.", "")
	outputWriting      = fixed("staged_output_write_failed", "Writing the staged output failed.", "")
	textShaping        = fixed("text_shaping_failed", "Generated text could not be shaped.", "")
	textUnsupported    = fixed("text_unsupported_character", "The text contains characters that cannot be rendered.",
		"Use left-to-right Latin, Greek or Cyrillic text with combining marks, U+0020 and U+00A0 spaces and line breaks.")
	textGlyphMissing  = fixed("text_glyph_missing", "The font has no glyph for some characters of the text.", "Choose a font that covers every character of the text.")
	textOverflow      = fixed("generated_text_overflow", "Generated text overflows its area.", `Shorten or wrap the text, move it, or set overflow "allow".`)
	textOverflowWidth = message("generated_text_overflow_width", `Generated text overflows the width set by "{origin}".`, `Shorten or wrap the text, move it, or set overflow "allow".`)
	textWiderThanPage = fixed("generated_text_wider_than_page", "The text block is wider than the page.",
		`Reduce the effective text width and address any remaining overflow, or set overflow "allow" for deliberate off-page placement.`)
	textWidthWiderThanPage = message("generated_text_width_wider_than_page", `The text block width set by "{origin}" is wider than the page.`,
		`Reduce the effective text width and address any remaining overflow, or set overflow "allow" for deliberate off-page placement.`)
)

// InterruptedFailure explains cancellation or deadline evidence, never a path or PDF fault.
func InterruptedFailure(reason string) Explanation { return interrupted().WithDetail(reason) }

// InvalidPathFailure explains native path-grammar evidence.
func InvalidPathFailure(reason string) Explanation { return invalidPath().WithDetail(reason) }

// FontPreparationFailure explains font preparation evidence.
func FontPreparationFailure(reason string) Explanation { return fontPreparation().WithDetail(reason) }

// FontNotEmbeddableFailure explains a font whose licensing flags forbid embedding.
func FontNotEmbeddableFailure(reason string) Explanation {
	return fontNotEmbeddable().WithDetail(reason)
}

// PublicationInspectionFailure explains native destination inspection evidence.
func PublicationInspectionFailure(reason string) Explanation {
	return publicationInspect().WithDetail(reason)
}

// PDFProcessingFailure explains unclassified backend evidence without deciding policy.
func PDFProcessingFailure(reason string) Explanation { return pdfProcessing().WithDetail(reason) }

// OutputWritingFailure explains a staged output writer failure.
func OutputWritingFailure(reason string) Explanation { return outputWriting().WithDetail(reason) }

// TextShapingFailure explains a shaping failure with its technical detail.
func TextShapingFailure(reason string) Explanation { return textShaping().WithDetail(reason) }

// TextUnsupportedFailure lists the rejected characters as detail.
func TextUnsupportedFailure(problems string) Explanation {
	return textUnsupported().WithDetail(problems)
}

// TextGlyphMissingFailure lists the characters without glyphs as detail.
func TextGlyphMissingFailure(problems string) Explanation {
	return textGlyphMissing().WithDetail(problems)
}

// GeneratedTextOverflow names the authored width setting when one determined
// the width; the measured findings are detail.
func GeneratedTextOverflow(findings, widthOrigin string, widerThanPage bool) Explanation {
	switch {
	case widerThanPage && widthOrigin != "":
		return textWidthWiderThanPage.say(Text("origin", widthOrigin)).WithDetail(findings)
	case widerThanPage:
		return textWiderThanPage().WithDetail(findings)
	case widthOrigin != "":
		return textOverflowWidth.say(Text("origin", widthOrigin)).WithDetail(findings)
	default:
		return textOverflow().WithDetail(findings)
	}
}
