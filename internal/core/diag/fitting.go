// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

var (
	// FittingAffineCannotBeRepresented explains an unrepresentable required affine.
	FittingAffineCannotBeRepresented = fixed("fit_geometry",
		"The page requires a fitting transform whose finite geometry or supported forward-placement accuracy cannot be established.",
		"Use original page sizes.")
	// FittingAnnotationOwnershipUnsupported explains unsafe shared coordinate ownership.
	FittingAnnotationOwnershipUnsupported = fixed("fit_annotation_ownership",
		"An annotation dictionary has multiple retained bindings and at least one page transforms; fitting cannot preserve its coordinate ownership.",
		"Use original page sizes or distinct annotation dictionaries.")
	// FittingWidgetOwnershipUnsupported explains transformed or unproved widget owners.
	FittingWidgetOwnershipUnsupported = fixed("fit_widget_ownership",
		"A form widget transforms or has unresolved or conflicting page ownership while other pages transform.",
		"Use original page sizes or establish kept widget ownership.")
	// SourceOccurrenceGeometryIsInconsistent explains a prepared geometry ownership failure.
	SourceOccurrenceGeometryIsInconsistent = fixed("source_geometry_owner",
		"Source occurrence geometry does not match its resolved fitting owner.", "")
	// FittingCompositionAccuracyCannotBeEstablished explains a source graphics-state
	// composition whose transformed placement cannot be certified.
	FittingCompositionAccuracyCannotBeEstablished = fixed("fit_composition_accuracy",
		"The source graphics-state composition cannot preserve supported fitting accuracy.",
		"Use original page sizes or a reviewed rebased source.")

	fittingPrintBox = message("fit_print_box",
		"Fitting omits this page's {key} entry; the expected output uses default printing bounds. Production-print fidelity is unsupported.", "")
)

// FittingPrintBoxOmission explains the expected omission of one optional print entry.
func FittingPrintBoxOmission(key string) Explanation { return fittingPrintBox.say(Text("key", key)) }
