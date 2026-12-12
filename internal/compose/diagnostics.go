// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package compose

import (
	"context"
	"errors"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/typeset"
)

// Diagnostic maps text and placement failures to product diagnostics.
func Diagnostic(err error, item string) diag.Diagnostic { return diagnosticWidth(err, item, "", 0) }

// PageNumberDiagnostic distinguishes physical overlay placement from body layout.
func PageNumberDiagnostic(err error, page int64) diag.Diagnostic {
	return diagnosticWidth(err, "", "", page)
}

func diagnosticWidth(err error, item, widthOrigin string, page int64) diag.Diagnostic {
	var placement placementError
	if errors.As(err, &placement) {
		var d diag.Diagnostic
		if item == "" {
			d = diag.Report(diag.TextOverflow, placement.explanation)
		} else {
			d = diag.Report(diag.TextOverflow, placement.explanation, item)
		}
		if page != 0 {
			diag.AttachEvidence(&d, diag.PageNumberPhysicalPage(page))
		}
		return d
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return diag.Report(diag.Interrupted, diag.InterruptedFailure(err.Error()), item)
	}
	var embedding *typeset.EmbeddingError
	var text *typeset.TextError
	var overflow *typeset.OverflowError
	switch {
	case errors.As(err, &embedding):
		return diag.Report(diag.FontNotEmbeddable, diag.FontNotEmbeddableFailure(err.Error()), item)
	case errors.As(err, &text) && text.GlyphMissingOnly():
		return diag.Report(diag.TextGlyphMissing, diag.TextGlyphMissingFailure(err.Error()), item)
	case errors.As(err, &text):
		return diag.Report(diag.TextUnsupportedCharacter, diag.TextUnsupportedFailure(err.Error()), item)
	case errors.Is(err, typeset.ErrShapingFailed):
		return diag.Report(diag.AssemblyFailed, diag.TextShapingFailure(err.Error()), item)
	case errors.As(err, &overflow):
		if !implicatedWidth(overflow) {
			widthOrigin = ""
		}
		d := diag.Report(diag.TextOverflow, diag.GeneratedTextOverflow(overflow.Measurements(), widthOrigin, overflow.FixedWidthExceedsPage()), item)
		d.AuthoredRef = widthOrigin
		return d
	}
	return diag.Report(diag.FontInvalid, diag.FontPreparationFailure(err.Error()), item)
}

func implicatedWidth(overflow *typeset.OverflowError) bool {
	if overflow.FixedWidthExceedsPage() {
		return true
	}
	for _, finding := range overflow.Findings {
		if finding.Kind == typeset.FindingWordTooWide {
			return true
		}
	}
	return false
}
