// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

// AnnotationIssueKind is a closed observed incompatibility, never rendered wording.
type AnnotationIssueKind uint8

// Supported annotation incompatibilities. Zero means no observed issue.
const (
	NoAnnotationIssue AnnotationIssueKind = iota
	RotatedAppearanceMissing
	TextIconAppearanceMissing
	CaretAppearanceMissing
	CaptionedLineAppearanceMissing
	FreeTextAppearanceMissing
	InteractiveAreaCrossesFrame
	ArtworkCrossesFrame
	PDF20AppearanceMissing
)

// AnnotationIssue carries facts observed by the PDF adapter.
type AnnotationIssue struct {
	Kind    AnnotationIssueKind
	Page    int
	Subtype string
	Site    PDFLocation
}

// Present reports whether an incompatibility was established.
func (i AnnotationIssue) Present() bool { return i.Kind != NoAnnotationIssue }

// PageAnnotationMustBeIndirect describes an invalid page annotation slot.
var PageAnnotationMustBeIndirect = fixed("page_annotation_must_be_indirect",
	"A page annotation must be an indirect reference to an annotation dictionary.", "")

const fittingAnnotationRemedy = "Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes."

var fittingAnnotation = map[AnnotationIssueKind]*Message{
	RotatedAppearanceMissing: message("annotation_fitting_rotated",
		"The NoRotate annotation on selected page {page} has no usable normal appearance; baking rotation cannot preserve viewer-generated bounds and pivot.", fittingAnnotationRemedy),
	TextIconAppearanceMissing: message("annotation_fitting_text_icon",
		"The Text icon on selected page {page} has no usable normal appearance; its rectangle does not bound the viewer-generated icon, so fitting cannot preserve source clipping.", fittingAnnotationRemedy),
	CaretAppearanceMissing: message("annotation_fitting_caret",
		"The Caret on selected page {page} has no usable normal appearance; fitting cannot preserve its viewer-generated symbol through rectangle and inset changes alone.", fittingAnnotationRemedy),
	CaptionedLineAppearanceMissing: message("annotation_fitting_captioned_line",
		"The captioned Line on selected page {page} has no usable normal appearance; fitting cannot preserve viewer-generated caption text layout.", fittingAnnotationRemedy),
	FreeTextAppearanceMissing: message("annotation_fitting_free_text",
		"The FreeText annotation on selected page {page} has no usable normal appearance; fitting cannot preserve its text layout.", fittingAnnotationRemedy),
	InteractiveAreaCrossesFrame: message("annotation_fitting_interactive_area",
		"An interactive annotation hit area on selected page {page} crosses the visible source boundary; fitting cannot preserve its clipped interaction region.", fittingAnnotationRemedy),
	ArtworkCrossesFrame: message("annotation_fitting_artwork",
		"An annotation without a usable normal appearance on selected page {page} crosses the visible source boundary; fitting cannot clip viewer-generated artwork or hit areas.", fittingAnnotationRemedy),
}

var (
	fittingViewerDependence = message("fitting_annotation_viewer_dependence",
		`Viewers can differ in the placement or orientation of the "{subtype}" annotation after fitting bakes page rotation.`,
		"Use original page sizes to keep the source's viewer-dependent behavior.")
	pdf20AnnotationAppearance = message("pdf20_annotation_appearance",
		`The PDF 2.0 {subtype} annotation requires an appearance dictionary (AP); source "{source}" requires PDF 2.0 output.`,
		"Supply complete annotation appearances or assemble the affected source separately.")
)

// FittingAnnotationRefusal owns each complete product sentence and remedy.
func FittingAnnotationRefusal(issue AnnotationIssue) Explanation {
	m, ok := fittingAnnotation[issue.Kind]
	if !ok {
		panic("not a fitting incompatibility")
	}
	return m.say(Number("page", int64(issue.Page)))
}

// FittingAnnotationViewerDependence describes the NoRotate portability advisory.
func FittingAnnotationViewerDependence(subtype string) Explanation {
	return fittingViewerDependence.say(Text("subtype", subtype))
}

// PDF20AnnotationRefusal owns the output-version incompatibility explanation.
func PDF20AnnotationRefusal(issue AnnotationIssue, versionSource string) Explanation {
	if issue.Kind != PDF20AppearanceMissing {
		panic("not a PDF 2.0 appearance incompatibility")
	}
	return pdf20AnnotationAppearance.say(Text("subtype", issue.Subtype), Text("source", versionSource))
}
