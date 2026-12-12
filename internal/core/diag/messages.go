// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

import (
	"context"
	"errors"
	"fmt"
)

// IOCause supplies classified adapter facts. Native text is detail only.
type IOCause struct{ NativeDetail, File string }

var ioMessages = map[Code]*Message{}

func init() {
	for _, entry := range []struct {
		codes []Code
		id    string
		text  string
	}{
		{[]Code{PlanUnreadable, PlanInputInvalid, PlanTooLarge}, "plan_read_failed", "Cannot read the plan."},
		{[]Code{FontUnreadable, FontInputInvalid}, "font_read_failed", "Cannot read the font file."},
		{[]Code{SourceUnreadable, SourceInputInvalid}, "source_read_failed", "Cannot read the source file."},
		{[]Code{SourceChanged}, "source_reread_failed", "The source file could not be read again for assembly."},
		{[]Code{OutputWriteFailed}, "output_write_failed", "Cannot write the output PDF."},
		{[]Code{OutputInvalid}, "staged_output_unverifiable", "Cannot verify the staged output PDF."},
		{[]Code{OutputPublishFailed}, "output_publication_failed", "Publishing the output PDF failed."},
		{[]Code{ReportWriteFailed}, "report_write_failed", "Writing or publishing the report failed."},
	} {
		m := message(entry.id, entry.text, "")
		for _, code := range entry.codes {
			ioMessages[code] = m
		}
	}
}

var ioFailed = message("io_failed", "An I/O operation failed.", "")

// IOFailure renders complete product explanations from classified adapter facts.
func IOFailure(code Code, facts IOCause) Diagnostic {
	var e Explanation
	if m, ok := ioMessages[code]; ok {
		e = m.say()
	} else if code == Interrupted {
		e = interrupted()
	} else {
		e = ioFailed.say()
	}
	d := Report(code, e.WithDetail(facts.NativeDetail))
	d.File = facts.File
	return d
}

var (
	stageCleanupOutput = fixed("stage_cleanup_output_failed", "Could not clean up the staged output PDF.", "")
	stageCleanupReport = fixed("stage_cleanup_report_failed", "Could not clean up the staged report.", "")
	scratchUnavailable = fixed("source_scratch_unavailable", "Cannot use temporary storage for a private source snapshot.",
		"Choose a writable temporary directory with enough space.")
)

// StageCleanupFailure reports the cleanup operation independently of whether
// the destination was published.
func StageCleanupFailure(code Code, file, detail string) Diagnostic {
	e := stageCleanupOutput()
	if code == ReportWriteFailed {
		e = stageCleanupReport()
	}
	d := Report(code, e.WithDetail(detail))
	d.File = file
	return d
}

// SourceScratchError marks a failure in temporary source storage.
type SourceScratchError struct{ Cause error }

func (e *SourceScratchError) Error() string { return e.Cause.Error() }
func (e *SourceScratchError) Unwrap() error { return e.Cause }

// SourceScratchDiagnostic gives inspection and assembly the same diagnosis,
// independently of the native error that a scratch path and a source can share.
func SourceScratchDiagnostic(err error, file string) (Diagnostic, bool) {
	var scratch *SourceScratchError
	if !errors.As(err, &scratch) {
		return Diagnostic{}, false
	}
	detail := err.Error()
	for _, interruption := range []error{context.Canceled, context.DeadlineExceeded} {
		if errors.Is(err, interruption) {
			return IOFailure(Interrupted, IOCause{NativeDetail: detail, File: file}), true
		}
	}
	d := Report(SourceUnreadable, scratchUnavailable().WithDetail(detail))
	d.File = file
	return d, true
}

// XRefEntry is accepted original-entry evidence, independent of a backend object.
type XRefEntry struct {
	Object, Generation, Revision int
	Offset                       int64
}

var (
	ignoredXRefEntry = message("ignored_xref_entry",
		"An unreferenced zero-offset classic xref entry was ignored: object {object} generation {generation} in xref revision {revision} at offset {offset}.", "")
	discardedStructureXRef = message("discarded_structure_xref_reference",
		"The discarded structure index referenced zero-offset object {object} generation {generation} in xref revision {revision} at offset {offset}.", "")
)

func (e XRefEntry) args() []Arg {
	return []Arg{Number("object", int64(e.Object)), Number("generation", int64(e.Generation)), Number("revision", int64(e.Revision)), Number("offset", e.Offset)}
}

// IgnoredXRefEntry owns the product explanation and factual identity of this finding.
func IgnoredXRefEntry(entry XRefEntry) Diagnostic {
	d := Report(SourceXRefEntryIgnored, ignoredXRefEntry.say(entry.args()...))
	d.Identity.Phase = "source_admission"
	d.PDFLocation = &PDFLocation{Object: entry.Object, Path: fmt.Sprintf("xref/%d/revision/%d/generation/%d", entry.Offset, entry.Revision, entry.Generation)}
	return d
}

// DiscardedZeroOffsetStructureReference records the index slot and original xref evidence.
func DiscardedZeroOffsetStructureReference(root int, slot string, entry XRefEntry) Diagnostic {
	d := Report(SourceXRefStructureReferenceDiscarded, discardedStructureXRef.say(entry.args()...))
	d.Identity.Phase = "source_admission"
	d.PDFLocation = &PDFLocation{Object: root, Path: slot}
	return d
}
