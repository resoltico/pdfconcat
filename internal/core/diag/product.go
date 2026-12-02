// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

import (
	"fmt"
	"strconv"
	"strings"
)

// AContentsTitleHasAWordWiderThanItsColumn renders the core-owned explanation.
func AContentsTitleHasAWordWiderThanItsColumn() Explanation {
	return explain("AContentsTitleHasAWordWiderThanItsColumn", "A contents title has a word wider than its column; shorten it or choose a larger canvas.")
}

// AContentsTitleHasNoVisibleRow renders the core-owned explanation.
func AContentsTitleHasNoVisibleRow() Explanation {
	return explain("AContentsTitleHasNoVisibleRow", "A contents title has no visible row.")
}

// AContentsTitleSPaintedInkCrossesItsNumberColumn renders the core-owned explanation.
func AContentsTitleSPaintedInkCrossesItsNumberColumn() Explanation {
	return explain("AContentsTitleSPaintedInkCrossesItsNumberColumn", "A contents title's painted ink crosses its number column; shorten it or choose a larger canvas.")
}

// ADestinationOutsideItsSourceDocumentWillBeOmitted renders the core-owned explanation.
func ADestinationOutsideItsSourceDocumentWillBeOmitted() Explanation {
	return explain("ADestinationOutsideItsSourceDocumentWillBeOmitted", "A destination outside its source document will be omitted.")
}

// AFormFieldReferenceIsMissingFreeOrHasThe renders the core-owned explanation.
func AFormFieldReferenceIsMissingFreeOrHasThe() Explanation {
	return explain("AFormFieldReferenceIsMissingFreeOrHasThe", "A form-field reference is missing, free, or has the wrong object generation.")
}

// APageContentStreamIsMissingHasTheWrongGeneration renders the core-owned explanation.
func APageContentStreamIsMissingHasTheWrongGeneration() Explanation {
	return explain("APageContentStreamIsMissingHasTheWrongGeneration", "A page content stream is missing, has the wrong generation, or is not a stream.")
}

// APageContentStreamReferencesAMissingOrFreeObject renders the core-owned explanation.
func APageContentStreamReferencesAMissingOrFreeObject() Explanation {
	return explain("APageContentStreamReferencesAMissingOrFreeObject", "A page content stream references a missing or free object, or the wrong object generation.")
}

// APageHasNonNullKidsReadersMayDropIts renders the core-owned explanation.
func APageHasNonNullKidsReadersMayDropIts() Explanation {
	return explain("APageHasNonNullKidsReadersMayDropIts", "A Page has non-null Kids; readers may drop its content.")
}

// APageTreeReferenceIsMissingFreeOrHasThe renders the core-owned explanation.
func APageTreeReferenceIsMissingFreeOrHasThe() Explanation {
	return explain("APageTreeReferenceIsMissingFreeOrHasThe", "A page-tree reference is missing, free, or has the wrong object generation.")
}

// APopulatedSignatureFieldIsUnsupportedBecauseCompositionCannotPreserve renders the core-owned explanation.
func APopulatedSignatureFieldIsUnsupportedBecauseCompositionCannotPreserve() Explanation {
	return explain("APopulatedSignatureFieldIsUnsupportedBecauseCompositionCannotPreserve", "A populated signature field is unsupported because composition cannot preserve its signature assurance. Deliver the original separately; unsigned null fields are allowed.")
}

// ARectangleMustContainFourCoordinates renders the core-owned explanation.
func ARectangleMustContainFourCoordinates() Explanation {
	return explain("ARectangleMustContainFourCoordinates", "A rectangle must contain four coordinates.")
}

// AResourceDictionarySharedWithAnAnnotationOrFieldIs renders the core-owned explanation.
func AResourceDictionarySharedWithAnAnnotationOrFieldIs() Explanation {
	return explain("AResourceDictionarySharedWithAnAnnotationOrFieldIs", "A resource dictionary shared with an annotation or field is unsupported; upstream validation would discard that role.")
}

// AStructureBoundingBoxHasNoPageScopeFittingCannot renders the core-owned explanation.
func AStructureBoundingBoxHasNoPageScopeFittingCannot() Explanation {
	return explain("AStructureBoundingBoxHasNoPageScopeFittingCannot", "A structure bounding box has no page scope; fitting cannot preserve its geometry. Use original page sizes or a reviewed source with explicit page association.")
}

// AWholeContentsRowCannotFitBeneathTheHeadingAnd renders the core-owned explanation.
func AWholeContentsRowCannotFitBeneathTheHeadingAnd() Explanation {
	return explain("AWholeContentsRowCannotFitBeneathTheHeadingAnd", "A whole contents row cannot fit beneath the heading and above the page-number exclusion; shorten the title, use a larger canvas or reduce page-number size/margin.")
}

// AnAbsentIDTreeIsDerivedFromUniqueValidatedStructureIDs renders the core-owned explanation.
func AnAbsentIDTreeIsDerivedFromUniqueValidatedStructureIDs() Explanation {
	return explain("AnAbsentIDTreeIsDerivedFromUniqueValidatedStructureIDs", "An absent IDTree is derived from unique validated structure IDs; retained semantics are unchanged.")
}

// AnOutlineReferenceIsMissingFreeOrHasTheWrong renders the core-owned explanation.
func AnOutlineReferenceIsMissingFreeOrHasTheWrong() Explanation {
	return explain("AnOutlineReferenceIsMissingFreeOrHasTheWrong", "An outline reference is missing, free, or has the wrong object generation.")
}

// AnOutputDestinationIsRequiredForBuild renders the core-owned explanation.
func AnOutputDestinationIsRequiredForBuild() Explanation {
	return explain("AnOutputDestinationIsRequiredForBuild", "An output destination is required for build.")
}

// AnUnclaimedStaleParentTreeEntryIsOmittedRetainedSemanticOwnership renders the core-owned explanation.
func AnUnclaimedStaleParentTreeEntryIsOmittedRetainedSemanticOwnership() Explanation {
	return explain("AnUnclaimedStaleParentTreeEntryIsOmittedRetainedSemanticOwnership", "An unclaimed stale ParentTree entry is omitted; retained semantic ownership is unchanged.")
}

// AssemblyFactsDoNotMatchTheirOwningParts renders the core-owned explanation.
func AssemblyFactsDoNotMatchTheirOwningParts() Explanation {
	return explain("AssemblyFactsDoNotMatchTheirOwningParts", "Assembly facts do not match their owning parts.")
}

// AuthoredSectionsAndImportedBookmarksExceedThePDFBackendS renders the core-owned explanation.
func AuthoredSectionsAndImportedBookmarksExceedThePDFBackendS() Explanation {
	return explain("AuthoredSectionsAndImportedBookmarksExceedThePDFBackendS", "Authored sections and imported bookmarks exceed the PDF backend's supported outline hierarchy; reduce section nesting or source bookmark depth.")
}

// CollidingDestinationNamesWereRenamedForThisOccurrence renders the core-owned explanation.
func CollidingDestinationNamesWereRenamedForThisOccurrence() Explanation {
	return explain("CollidingDestinationNamesWereRenamedForThisOccurrence", "Colliding destination names were renamed for this occurrence.")
}

// CompositionFactsDoNotMatchTheirOwningParts renders the core-owned explanation.
func CompositionFactsDoNotMatchTheirOwningParts() Explanation {
	return explain("CompositionFactsDoNotMatchTheirOwningParts", "Composition facts do not match their owning parts.")
}

// ContentsHeadingAndPageNumberExclusionLeaveNoRoomFor renders the core-owned explanation.
func ContentsHeadingAndPageNumberExclusionLeaveNoRoomFor() Explanation {
	return explain("ContentsHeadingAndPageNumberExclusionLeaveNoRoomFor", "Contents heading and page-number exclusion leave no room for entries; use a larger canvas or reduce page-number size/margin.")
}

// ContentsHeadingDoesNotFitItsWidthShortenItOr renders the core-owned explanation.
func ContentsHeadingDoesNotFitItsWidthShortenItOr() Explanation {
	return explain("ContentsHeadingDoesNotFitItsWidthShortenItOr", "Contents heading does not fit its width; shorten it or choose a larger canvas.")
}

// ContentsHeadingInkCrossesItsRightMarginShortenItOr renders the core-owned explanation.
func ContentsHeadingInkCrossesItsRightMarginShortenItOr() Explanation {
	return explain("ContentsHeadingInkCrossesItsRightMarginShortenItOr", "Contents heading ink crosses its right margin; shorten it or choose a larger canvas.")
}

// ContentsIndentationAndNumberColumnLeaveNoUsableTitleWidth renders the core-owned explanation.
func ContentsIndentationAndNumberColumnLeaveNoUsableTitleWidth() Explanation {
	return explain("ContentsIndentationAndNumberColumnLeaveNoUsableTitleWidth", "Contents indentation and number column leave no usable title width; reduce section nesting or choose a larger canvas.")
}

// ContentsMarginsLeaveNoUsableHeadingWidthChooseALarger renders the core-owned explanation.
func ContentsMarginsLeaveNoUsableHeadingWidthChooseALarger() Explanation {
	return explain("ContentsMarginsLeaveNoUsableHeadingWidthChooseALarger", "Contents margins leave no usable heading width; choose a larger canvas.")
}

// ContentsRequiresAtLeastOneAuthoredSection renders the core-owned explanation.
func ContentsRequiresAtLeastOneAuthoredSection() Explanation {
	return explain("ContentsRequiresAtLeastOneAuthoredSection", "Contents requires at least one authored section.")
}

// ContentsTitleAndNumberBoundsCannotFitInTheAvailable renders the core-owned explanation.
func ContentsTitleAndNumberBoundsCannotFitInTheAvailable() Explanation {
	return explain("ContentsTitleAndNumberBoundsCannotFitInTheAvailable", "Contents title and number bounds cannot fit in the available row; use a larger canvas or reduce page-number size/margin.")
}

// CyclicFormDefaultResourcesAreUnsupportedForCompatibilityComparison renders the core-owned explanation.
func CyclicFormDefaultResourcesAreUnsupportedForCompatibilityComparison() Explanation {
	return explain("CyclicFormDefaultResourcesAreUnsupportedForCompatibilityComparison", "Cyclic form default resources are unsupported for compatibility comparison.")
}

// DefaultMarginsLeaveNoUsableTextWidthGiveAnExplicit renders the core-owned explanation.
func DefaultMarginsLeaveNoUsableTextWidthGiveAnExplicit() Explanation {
	return explain("DefaultMarginsLeaveNoUsableTextWidthGiveAnExplicit", "Default margins leave no usable text width; give an explicit width of at least 1 point or a wider page.")
}

// DestinationDefinitionQHasNoPageTargetInTheOriginal renders the core-owned explanation.
func DestinationDefinitionQHasNoPageTargetInTheOriginal(originalName string) Explanation {
	return explain("DestinationDefinitionQHasNoPageTargetInTheOriginal", fmt.Sprintf("Destination definition %q has no page target in the original source.", originalName), originalName)
}

// DestinationNameTreeExceedsDepth renders the core-owned explanation.
func DestinationNameTreeExceedsDepth() Explanation {
	return explain("DestinationNameTreeExceedsDepth", "Destination name tree exceeds depth 64.")
}

// DestinationNameTreeRepeatsANode renders the core-owned explanation.
func DestinationNameTreeRepeatsANode() Explanation {
	return explain("DestinationNameTreeRepeatsANode", "Destination name tree repeats a node.")
}

// DirectItemsExceedTheAuthoredItemOrGeneratedPageBudget renders the core-owned explanation.
func DirectItemsExceedTheAuthoredItemOrGeneratedPageBudget() Explanation {
	return explain("DirectItemsExceedTheAuthoredItemOrGeneratedPageBudget", "Direct items exceed the authored item or generated-page budget.")
}

// DirectObjectNestingExceeds renders the core-owned explanation.
func DirectObjectNestingExceeds() Explanation {
	return explain("DirectObjectNestingExceeds", "Direct object nesting exceeds 128.")
}

// DocumentJavaScriptWillBeRemoved renders the core-owned explanation.
func DocumentJavaScriptWillBeRemoved() Explanation {
	return explain("DocumentJavaScriptWillBeRemoved", "Document JavaScript will be removed.")
}

// DuplicateDestinationByteStringKeysAreUnsupported renders the core-owned explanation.
func DuplicateDestinationByteStringKeysAreUnsupported() Explanation {
	return explain("DuplicateDestinationByteStringKeysAreUnsupported", "Duplicate destination byte-string keys are unsupported.")
}

// EffectiveSOURCEDATEEPOCHMustBeUnixSecondsFromThrough renders the core-owned explanation.
func EffectiveSOURCEDATEEPOCHMustBeUnixSecondsFromThrough() Explanation {
	return explain("EffectiveSOURCEDATEEPOCHMustBeUnixSecondsFromThrough", "Effective SOURCE_DATE_EPOCH must be Unix seconds from 0 through 253402300799.")
}

// EmbeddedFileIndexesWillBeRemoved renders the core-owned explanation.
func EmbeddedFileIndexesWillBeRemoved() Explanation {
	return explain("EmbeddedFileIndexesWillBeRemoved", "Embedded-file indexes will be removed.")
}

// EncryptedSourcesAreUnsupportedIncludingPDFsThatOpenWithoutA renders the core-owned explanation.
func EncryptedSourcesAreUnsupportedIncludingPDFsThatOpenWithoutA() Explanation {
	return explain("EncryptedSourcesAreUnsupportedIncludingPDFsThatOpenWithoutA", "Encrypted sources are unsupported, including PDFs that open without a password. Request an unrestricted, unencrypted assembly copy or deliver the originals separately.")
}

// ExpectedDOutputPagesFoundD renders the core-owned explanation.
func ExpectedDOutputPagesFoundD(expectedPages int64, actualPages int64) Explanation {
	return explain("ExpectedDOutputPagesFoundD", fmt.Sprintf("Expected %d output pages; found %d.", expectedPages, actualPages), strconv.FormatInt(expectedPages, 10), strconv.FormatInt(actualPages, 10))
}

// FittingDestinationUnrepresentable explains a destination that cannot be mapped safely.
func FittingDestinationUnrepresentable() Explanation {
	return explain("FittingDestinationUnrepresentable", "The local destination coordinates cannot be represented after fitting.")
}

// FittingAxisDestinationRotated explains the rotated-target refusal.
func FittingAxisDestinationRotated() Explanation {
	return explain("FittingAxisDestinationRotated", "Fitting cannot preserve the edge alignment of this destination on a rotated target.")
}

// FittingDestinationMapped reports the verified fitting disposition.
func FittingDestinationMapped() Explanation {
	return explain("FittingDestinationMapped", "The fitting plan maps local destination coordinates to the fitted target page.")
}

// FittingDestinationTarget identifies the original target behind an edited binding.
func FittingDestinationTarget(page, object, generation int64) Explanation {
	return explain("fitted_destination_target",
		fmt.Sprintf("Target original source page %d is object %d %d.", page, object, generation),
		strconv.FormatInt(page, 10), strconv.FormatInt(object, 10), strconv.FormatInt(generation, 10))
}

// StructureDestinationUnsupported explains a retained PDF 2.0 navigation refusal.
func StructureDestinationUnsupported() Explanation {
	return explain("StructureDestinationUnsupported", "The retained structure destination cannot be preserved.")
}

// FittingSourceFormWidgetsIsUnsupported renders the core-owned explanation.
func FittingSourceFormWidgetsIsUnsupported() Explanation {
	return explain("FittingSourceFormWidgetsIsUnsupported", "Fitting source form widgets is unsupported.")
}

// FontPostScriptNameQContainsALiteralHashFollowedBy renders the core-owned explanation.
func FontPostScriptNameQContainsALiteralHashFollowedBy(postScriptName string) Explanation {
	return explain("FontPostScriptNameQContainsALiteralHashFollowedBy", fmt.Sprintf("Font PostScript name %q contains a literal hash followed by two hexadecimal digits that the PDF backend may decode again; use a font with a different PostScript name.", postScriptName), postScriptName)
}

// FormDefaultResourcesAreNestedTooDeeplyForCompatibilityComparison renders the core-owned explanation.
func FormDefaultResourcesAreNestedTooDeeplyForCompatibilityComparison() Explanation {
	return explain("FormDefaultResourcesAreNestedTooDeeplyForCompatibilityComparison", "Form default resources are nested too deeply for compatibility comparison.")
}

// FormFieldMemberRequiresDictionary explains a malformed required field node.
func FormFieldMemberRequiresDictionary() Explanation {
	return explain("form_field_member_requires_dictionary", "A form field tree member must resolve to a dictionary.")
}

// FormFieldTreeExceedsTheSupportedDepthOf renders the core-owned explanation.
func FormFieldTreeExceedsTheSupportedDepthOf() Explanation {
	return explain("FormFieldTreeExceedsTheSupportedDepthOf", "Form field tree exceeds the supported depth of 64.")
}

// FormFieldTreeRepeatsANode renders the core-owned explanation.
func FormFieldTreeRepeatsANode() Explanation {
	return explain("FormFieldTreeRepeatsANode", "Form field tree repeats a node.")
}

// InvalidApplicationRequest renders the core-owned explanation.
func InvalidApplicationRequest() Explanation {
	return explain("InvalidApplicationRequest", "Invalid application request.")
}

// AllowedGlyphInkOutsideSheet reports ink clipped by a physical sheet edge.
func AllowedGlyphInkOutsideSheet(axis string, start, end, limit float64) Explanation {
	return Explanation{text: fmt.Sprintf("Glyph ink crosses a physical page edge and can be clipped. Ink spans %s %g to %g pt on a sheet spanning 0 to %g pt.", axis, start, end, limit)}
}

// AllowedTextOutsideArea reports measured bounds beyond the available text area.
func AllowedTextOutsideArea(subject, axis string, start, end, lower, upper float64) Explanation {
	return Explanation{text: fmt.Sprintf("%s exceeds the available text area. Its %s bounds span %g to %g pt, with %g to %g pt available.", subject, axis, start, end, lower, upper)}
}

// AllowedTextExceedsWrapWidth reports a line wider than its wrap box.
func AllowedTextExceedsWrapWidth(measurement string) Explanation {
	return Explanation{text: "Text exceeds the configured wrap width.", detail: measurement}
}

// PageNumberPlacementFailure reports the physical sheet independently of its label.
func PageNumberPlacementFailure(page int64, reason string) Explanation {
	if page == 0 {
		return Explanation{text: "Page-number placement failed. " + reason}
	}
	return Explanation{text: fmt.Sprintf("Page-number placement failed on physical page %d. %s", page, reason)}
}

// NavigationTargetsOmittedFromThisSourceOccurrenceWereRemoved renders the core-owned explanation.
func NavigationTargetsOmittedFromThisSourceOccurrenceWereRemoved() Explanation {
	return explain("NavigationTargetsOmittedFromThisSourceOccurrenceWereRemoved", "Navigation targets omitted from this source occurrence were removed.")
}

// NoStructureHierarchyIsSuppliedOrphanStructureClaimsOwnershipAre renders the core-owned explanation.
func NoStructureHierarchyIsSuppliedOrphanStructureClaimsOwnershipAre() Explanation {
	return explain("NoStructureHierarchyIsSuppliedOrphanStructureClaimsOwnershipAre", "No structure hierarchy is supplied; orphan structure claims/ownership are omitted and meaningful source content remains untagged.")
}

// NonemptyFormsRequireIdenticalResolvedDRDAQRepresentationsThese renders the core-owned explanation.
func NonemptyFormsRequireIdenticalResolvedDRDAQRepresentationsThese() Explanation {
	return explain("NonemptyFormsRequireIdenticalResolvedDRDAQRepresentationsThese", "Nonempty forms require identical resolved DR/DA/Q representations; these differ; assemble separately or flatten with a suitable PDF tool.")
}

// OddDestinationNameArray renders the core-owned explanation.
func OddDestinationNameArray() Explanation {
	return explain("OddDestinationNameArray", "Odd destination name array.")
}

// OriginalDestinationQIsNowQ renders the core-owned explanation.
func OriginalDestinationQIsNowQ(originalName string, replacementName string) Explanation {
	return explain("OriginalDestinationQIsNowQ", fmt.Sprintf("Original destination %q is now %q.", originalName, replacementName), originalName, replacementName)
}

// OriginalFieldQIsNowQ renders the core-owned explanation.
func OriginalFieldQIsNowQ(originalName string, replacementName string) Explanation {
	return explain("OriginalFieldQIsNowQ", fmt.Sprintf("Original field %q is now %q.", originalName, replacementName), originalName, replacementName)
}

// OutlineNodesMustBeDistinctIndirectObjects renders the core-owned explanation.
func OutlineNodesMustBeDistinctIndirectObjects() Explanation {
	return explain("OutlineNodesMustBeDistinctIndirectObjects", "Outline nodes must be distinct indirect objects.")
}

// PDFValidationChangedThePageSequenceOrOriginalEncodedContent renders the core-owned explanation.
func PDFValidationChangedThePageSequenceOrOriginalEncodedContent() Explanation {
	return explain("PDFValidationChangedThePageSequenceOrOriginalEncodedContent", "PDF validation changed the page sequence or original encoded content streams.")
}

// PageContentCouldNotBeDecodedCompletelyObtainAReviewed renders the core-owned explanation.
func PageContentCouldNotBeDecodedCompletelyObtainAReviewed() Explanation {
	return explain("PageContentCouldNotBeDecodedCompletelyObtainAReviewed", "Page content could not be decoded completely. Obtain a reviewed repair or deliver the original separately.")
}

// PageContentStreamsMustBeIndirectReferencesToExistingStreams renders the core-owned explanation.
func PageContentStreamsMustBeIndirectReferencesToExistingStreams() Explanation {
	return explain("PageContentStreamsMustBeIndirectReferencesToExistingStreams", "Page content streams must be indirect references to existing streams.")
}

// PageContentUsesAnUnsupportedEncodingSupplyAReviewedReadable renders the core-owned explanation.
func PageContentUsesAnUnsupportedEncodingSupplyAReviewedReadable() Explanation {
	return explain("PageContentUsesAnUnsupportedEncodingSupplyAReviewedReadable", "Page content uses an unsupported encoding. Supply a reviewed, readable PDF or deliver the original separately.")
}

// PageContentsMustResolveToAStreamOrAnArray renders the core-owned explanation.
func PageContentsMustResolveToAStreamOrAnArray() Explanation {
	return explain("PageContentsMustResolveToAStreamOrAnArray", "Page Contents must resolve to a stream or an array of existing streams.")
}

// PageContentsReferencesAMissingOrFreeObjectOrThe renders the core-owned explanation.
func PageContentsReferencesAMissingOrFreeObjectOrThe() Explanation {
	return explain("PageContentsReferencesAMissingOrFreeObjectOrThe", "Page Contents references a missing or free object, or the wrong object generation.")
}

// PageHasNoEffectiveMediaBox renders the core-owned explanation.
func PageHasNoEffectiveMediaBox() Explanation {
	return explain("PageHasNoEffectiveMediaBox", "Page has no effective MediaBox.")
}

// PageMustHaveFinitePositiveDisplayedPhysicalDimensions renders the core-owned explanation.
func PageMustHaveFinitePositiveDisplayedPhysicalDimensions() Explanation {
	return explain("PageMustHaveFinitePositiveDisplayedPhysicalDimensions", "Page must have finite positive displayed physical dimensions.")
}

// PageNumberExclusionLeavesNoUsableTextHeight renders the core-owned explanation.
func PageNumberExclusionLeavesNoUsableTextHeight() Explanation {
	return explain("PageNumberExclusionLeavesNoUsableTextHeight", "Page-number exclusion leaves no usable text height.")
}

// PageRotationMustBeAFiniteMultipleOfDegrees renders the core-owned explanation.
func PageRotationMustBeAFiniteMultipleOfDegrees() Explanation {
	return explain("PageRotationMustBeAFiniteMultipleOfDegrees", "Page rotation must be a finite multiple of 90 degrees.")
}

// PageSEffectiveCropBoxMediaBoxFrameMustHaveFinitePositive renders the core-owned explanation.
func PageSEffectiveCropBoxMediaBoxFrameMustHaveFinitePositive() Explanation {
	return explain("PageSEffectiveCropBoxMediaBoxFrameMustHaveFinitePositive", "Page's effective CropBox–MediaBox frame must have finite positive dimensions.")
}

// PageTreeContainsADirectRepeatedOrCyclicNode renders the core-owned explanation.
func PageTreeContainsADirectRepeatedOrCyclicNode() Explanation {
	return explain("PageTreeContainsADirectRepeatedOrCyclicNode", "Page tree contains a direct, repeated or cyclic node.")
}

// PageTreeCountDisagreesWithDLeaves renders the core-owned explanation.
func PageTreeCountDisagreesWithDLeaves(leafCount int64) Explanation {
	return explain("PageTreeCountDisagreesWithDLeaves", fmt.Sprintf("Page-tree Count disagrees with %d leaves.", leafCount), strconv.FormatInt(leafCount, 10))
}

// PageTreeExceedsTheSupportedDepthOf renders the core-owned explanation.
func PageTreeExceedsTheSupportedDepthOf() Explanation {
	return explain("PageTreeExceedsTheSupportedDepthOf", "Page tree exceeds the supported depth of 64.")
}

// PageTreeNodeSHasNoSupportedType renders the core-owned explanation.
func PageTreeNodeSHasNoSupportedType(objectReference string) Explanation {
	return explain("PageTreeNodeSHasNoSupportedType", fmt.Sprintf("Page-tree node %s has no supported Type.", objectReference), objectReference)
}

// PageTreeObjectSIsMissingOrEmpty renders the core-owned explanation.
func PageTreeObjectSIsMissingOrEmpty(objectReference string) Explanation {
	return explain("PageTreeObjectSIsMissingOrEmpty", fmt.Sprintf("Page-tree object %s is missing or empty.", objectReference), objectReference)
}

// PageUserUnitMustBeAFinitePositiveNumber renders the core-owned explanation.
func PageUserUnitMustBeAFinitePositiveNumber() Explanation {
	return explain("PageUserUnitMustBeAFinitePositiveNumber", "Page UserUnit must be a finite positive number.")
}

// PagesRequiresNonemptyKids renders the core-owned explanation.
func PagesRequiresNonemptyKids() Explanation {
	return explain("PagesRequiresNonemptyKids", "Pages requires nonempty Kids.")
}

// PartialSelectionOfSourcesContainingFormFieldsOrWidgetsIs renders the core-owned explanation.
func PartialSelectionOfSourcesContainingFormFieldsOrWidgetsIs() Explanation {
	return explain("PartialSelectionOfSourcesContainingFormFieldsOrWidgetsIs", "Partial selection of sources containing form fields or widgets is unsupported; select the whole source or flatten it with a suitable PDF tool.")
}

// PdfcpuNamespacedFieldsInThisOccurrenceTheReportContainsThe renders the core-owned explanation.
func PdfcpuNamespacedFieldsInThisOccurrenceTheReportContainsThe() Explanation {
	return explain("PdfcpuNamespacedFieldsInThisOccurrenceTheReportContainsThe", "pdfcpu namespaced fields in this occurrence; the report contains the actual mapping.")
}

// PredictedCollidingDestinationNamesWillBeRenamedForAffectedOccurrences renders the core-owned explanation.
func PredictedCollidingDestinationNamesWillBeRenamedForAffectedOccurrences() Explanation {
	return explain("PredictedCollidingDestinationNamesWillBeRenamedForAffectedOccurrences", "Predicted: colliding destination names will be renamed for affected occurrences.")
}

// PredictedPdfcpuMayNamespaceThisLaterFormIncludingDistinctNames renders the core-owned explanation.
func PredictedPdfcpuMayNamespaceThisLaterFormIncludingDistinctNames() Explanation {
	return explain("PredictedPdfcpuMayNamespaceThisLaterFormIncludingDistinctNames", "Predicted: pdfcpu may namespace this later form, including distinct names; build records actual mappings.")
}

// ReportAndOutputMustBeDifferentFiles renders the core-owned explanation.
func ReportAndOutputMustBeDifferentFiles() Explanation {
	return explain("ReportAndOutputMustBeDifferentFiles", "Report and output must be different files.")
}

// ResolvedContentsItemIsMissing renders the core-owned explanation.
func ResolvedContentsItemIsMissing() Explanation {
	return explain("ResolvedContentsItemIsMissing", "Resolved contents item is missing.")
}

// RetainedSourceContentHasIncompleteStructuralCoveragePreservationDoesNot renders the core-owned explanation.
func RetainedSourceContentHasIncompleteStructuralCoveragePreservationDoesNot() Explanation {
	return explain("RetainedSourceContentHasIncompleteStructuralCoveragePreservationDoesNot", "Retained source content has incomplete structural coverage; preservation does not invent missing semantics.")
}

// SIsOmitted renders the core-owned explanation.
func SIsOmitted(originalSite string) Explanation {
	return explain("SIsOmitted", fmt.Sprintf("%s is omitted.", originalSite), originalSite)
}

// SWillBeRemovedFromTheOutputCatalog renders the core-owned explanation.
func SWillBeRemovedFromTheOutputCatalog(catalogKey string) Explanation {
	return explain("SWillBeRemovedFromTheOutputCatalog", fmt.Sprintf("%s will be removed from the output catalog.", catalogKey), catalogKey)
}

// SelectedRangeDDIsOutsideTheSourceSD renders the core-owned explanation.
func SelectedRangeDDIsOutsideTheSourceSD(firstPage int64, lastPage int64, sourcePages int64) Explanation {
	return explain("SelectedRangeDDIsOutsideTheSourceSD", fmt.Sprintf("Selected range [%d,%d] is outside the source's %d pages.", firstPage, lastPage, sourcePages), strconv.FormatInt(firstPage, 10), strconv.FormatInt(lastPage, 10), strconv.FormatInt(sourcePages, 10))
}

// SelectedRangesMustBeAscendingAndDisjoint renders the core-owned explanation.
func SelectedRangesMustBeAscendingAndDisjoint() Explanation {
	return explain("SelectedRangesMustBeAscendingAndDisjoint", "Selected ranges must be ascending and disjoint.")
}

// SignatureValuesAreNotSupportedUnsignedSignatureFieldsAreAllowed renders the core-owned explanation.
func SignatureValuesAreNotSupportedUnsignedSignatureFieldsAreAllowed() Explanation {
	return explain("SignatureValuesAreNotSupportedUnsignedSignatureFieldsAreAllowed", "Signature values are not supported; unsigned signature fields are allowed.")
}

// SourceBytesChangedAfterInspectionS renders the core-owned explanation.
func SourceBytesChangedAfterInspectionS(sourcePath string) Explanation {
	return explain("SourceBytesChangedAfterInspectionS", fmt.Sprintf("Source bytes changed after inspection: %s", sourcePath), sourcePath)
}

// SourceInspectionReturnedInconsistentOccurrenceOwnership renders the core-owned explanation.
func SourceInspectionReturnedInconsistentOccurrenceOwnership() Explanation {
	return explain("SourceInspectionReturnedInconsistentOccurrenceOwnership", "Source inspection returned inconsistent occurrence ownership.")
}

// SourceOccurrenceFactsAreUnavailable renders the core-owned explanation.
func SourceOccurrenceFactsAreUnavailable() Explanation {
	return explain("SourceOccurrenceFactsAreUnavailable", "Source occurrence facts are unavailable.")
}

// SourceStructureClaimsAndOwnershipAreDiscardedByExplicitPolicy renders the core-owned explanation.
func SourceStructureClaimsAndOwnershipAreDiscardedByExplicitPolicy() Explanation {
	return explain("SourceStructureClaimsAndOwnershipAreDiscardedByExplicitPolicy", "Source structure claims and ownership are discarded by explicit policy.")
}

// SourceURIBaseIsRemovedRetainedRelativeURIActionsMay renders the core-owned explanation.
func SourceURIBaseIsRemovedRetainedRelativeURIActionsMay() Explanation {
	return explain("SourceURIBaseIsRemovedRetainedRelativeURIActionsMay", "Source URI Base is removed; retained relative URI actions may resolve differently.")
}

// SourceViewerSettingsAreOmittedFromComposedOutput renders the core-owned explanation.
func SourceViewerSettingsAreOmittedFromComposedOutput() Explanation {
	return explain("SourceViewerSettingsAreOmittedFromComposedOutput", "Source viewer settings are omitted from composed output.")
}

// SourcesForWhichThePDFValidatorReportsRepairsAreUnsupported renders the core-owned explanation.
func SourcesForWhichThePDFValidatorReportsRepairsAreUnsupported() Explanation {
	return explain("SourcesForWhichThePDFValidatorReportsRepairsAreUnsupported", "Sources for which the PDF validator reports repairs are unsupported. Obtain a reviewed repair or deliver the original separately.")
}

// TheComposedPDFCouldNotBeVerified renders the core-owned explanation.
func TheComposedPDFCouldNotBeVerified() Explanation {
	return explain("TheComposedPDFCouldNotBeVerified", "The composed PDF could not be verified.")
}

// TheComposedPDFFailedFinalValidation renders the core-owned explanation.
func TheComposedPDFFailedFinalValidation() Explanation {
	return explain("TheComposedPDFFailedFinalValidation", "The composed PDF failed final validation.")
}

// TheComposedPDFFailedOutputVerification renders the core-owned explanation.
func TheComposedPDFFailedOutputVerification() Explanation {
	return explain("TheComposedPDFFailedOutputVerification", "The composed PDF failed output verification.")
}

// TheComposedPDFRequiredAnUnsupportedRepair renders the core-owned explanation.
func TheComposedPDFRequiredAnUnsupportedRepair() Explanation {
	return explain("TheComposedPDFRequiredAnUnsupportedRepair", "The composed PDF required an unsupported repair.")
}

// TheDeclaredSourceStructureCannotBePreservedUseStructureDiscard renders the core-owned explanation.
func TheDeclaredSourceStructureCannotBePreservedUseStructureDiscard() Explanation {
	return explain("TheDeclaredSourceStructureCannotBePreservedUseStructureDiscard", "The declared source structure cannot be preserved. Use structure: \"discard\" for untagged output, obtain a reviewed repair, or deliver the original separately.")
}

// TheOperationWasInterrupted renders the core-owned explanation.
func TheOperationWasInterrupted() Explanation {
	return explain("TheOperationWasInterrupted", "The operation was interrupted.")
}

// TheOriginalNeedAppearancesRequestIsRetainedAsAViewerRequest renders the core-owned explanation.
func TheOriginalNeedAppearancesRequestIsRetainedAsAViewerRequest() Explanation {
	return explain("TheOriginalNeedAppearancesRequestIsRetainedAsAViewerRequest", "The original NeedAppearances request is retained as a viewer request, not regenerated artwork.")
}

// TheOriginalSourceEntryIsOmittedByOutputPolicy renders the core-owned explanation.
func TheOriginalSourceEntryIsOmittedByOutputPolicy() Explanation {
	return explain("TheOriginalSourceEntryIsOmittedByOutputPolicy", "The original source entry is omitted by output policy.")
}

// ThePDFBackendCouldNotBeInitialized renders the core-owned explanation.
func ThePDFBackendCouldNotBeInitialized() Explanation {
	return explain("ThePDFBackendCouldNotBeInitialized", "The PDF backend could not be initialized.")
}

// ThePDFBackendFailedDuringAssembly renders the core-owned explanation.
func ThePDFBackendFailedDuringAssembly() Explanation {
	return explain("ThePDFBackendFailedDuringAssembly", "The PDF backend failed during assembly.")
}

// ThePDFBackendFailedUnexpectedly renders the core-owned explanation.
func ThePDFBackendFailedUnexpectedly() Explanation {
	return explain("ThePDFBackendFailedUnexpectedly", "The PDF backend failed unexpectedly.")
}

// ThePDFCouldNotBeParsedOrValidatedObtainA renders the core-owned explanation.
func ThePDFCouldNotBeParsedOrValidatedObtainA() Explanation {
	return explain("ThePDFCouldNotBeParsedOrValidatedObtainA", "The PDF could not be parsed or validated. Obtain a reviewed repair or deliver the original separately.")
}

// ThePDFValidatorReportedACompatibilityNotice renders the core-owned explanation.
func ThePDFValidatorReportedACompatibilityNotice() Explanation {
	return explain("ThePDFValidatorReportedACompatibilityNotice", "The PDF validator reported a compatibility notice.")
}

// TheSameDestinationByteNameHasConflictingNameTreeAnd renders the core-owned explanation.
func TheSameDestinationByteNameHasConflictingNameTreeAnd() Explanation {
	return explain("TheSameDestinationByteNameHasConflictingNameTreeAnd", "The same destination byte name has conflicting name-tree and legacy targets; this combination is unsupported.")
}

// TheSelectedStructureCannotPreserveTableHeaderAssociationsIncludeThe renders the core-owned explanation.
func TheSelectedStructureCannotPreserveTableHeaderAssociationsIncludeThe() Explanation {
	return explain("TheSelectedStructureCannotPreserveTableHeaderAssociationsIncludeThe", "The selected structure cannot preserve table header associations. Include the referenced header pages, select the whole source, or explicitly discard structure.")
}

// TheSerializedPDFDisagreesWithTheResolvedContract renders the core-owned explanation.
func TheSerializedPDFDisagreesWithTheResolvedContract() Explanation {
	return explain("TheSerializedPDFDisagreesWithTheResolvedContract", "The serialized PDF disagrees with the resolved contract.")
}

// TheSourceDeclaresASignatureOrTimestampValueWhoseAssurance renders the core-owned explanation.
func TheSourceDeclaresASignatureOrTimestampValueWhoseAssurance() Explanation {
	return explain("TheSourceDeclaresASignatureOrTimestampValueWhoseAssurance", "The source declares a signature or timestamp value whose assurance composition cannot preserve. Deliver the original separately; signatures are not authenticated.")
}

// TheSourceDeclaresASignatureOrTimestampWhoseAssuranceComposition renders the core-owned explanation.
func TheSourceDeclaresASignatureOrTimestampWhoseAssuranceComposition() Explanation {
	return explain("TheSourceDeclaresASignatureOrTimestampWhoseAssuranceComposition", "The source declares a signature or timestamp whose assurance composition cannot preserve. Deliver the original separately.")
}

// TheSourceIsNotAPDFNoRecognizablePDFHeader renders the core-owned explanation.
func TheSourceIsNotAPDFNoRecognizablePDFHeader() Explanation {
	return explain("TheSourceIsNotAPDFNoRecognizablePDFHeader", "The source is not a PDF: no recognizable PDF header was found.")
}

// TheSourceRequestsDynamicRenderingWhoseGeneratedAppearanceCompositionCannot renders the core-owned explanation.
func TheSourceRequestsDynamicRenderingWhoseGeneratedAppearanceCompositionCannot() Explanation {
	return explain("TheSourceRequestsDynamicRenderingWhoseGeneratedAppearanceCompositionCannot", "The source requests dynamic rendering, whose generated appearance composition cannot preserve. Deliver the original separately.")
}

// TheSourceRequestsViewerRegeneratedFieldAppearances renders the core-owned explanation.
func TheSourceRequestsViewerRegeneratedFieldAppearances() Explanation {
	return explain("TheSourceRequestsViewerRegeneratedFieldAppearances", "The source requests viewer-regenerated field appearances.")
}

// TheSourceStructureCannotBePreserved renders the core-owned explanation.
func TheSourceStructureCannotBePreserved() Explanation {
	return explain("TheSourceStructureCannotBePreserved", "The source structure cannot be preserved.")
}

// TheSourceStructureIsMalformedOrUnsupported renders the core-owned explanation.
func TheSourceStructureIsMalformedOrUnsupported() Explanation {
	return explain("TheSourceStructureIsMalformedOrUnsupported", "The source structure is malformed or unsupported.")
}

// UnboundMarkedContentIDsSupplyNoHierarchyMeaningfulSourceContent renders the core-owned explanation.
func UnboundMarkedContentIDsSupplyNoHierarchyMeaningfulSourceContent() Explanation {
	return explain("UnboundMarkedContentIDsSupplyNoHierarchyMeaningfulSourceContent", "Unbound marked-content IDs supply no hierarchy; meaningful source content remains untagged.")
}

// UnboundSourceMarkedContentIDsAreIgnoredByExplicitStructure renders the core-owned explanation.
func UnboundSourceMarkedContentIDsAreIgnoredByExplicitStructure() Explanation {
	return explain("UnboundSourceMarkedContentIDsAreIgnoredByExplicitStructure", "Unbound source marked-content IDs are ignored by explicit structure discard; streams are unchanged.")
}

// PDFObjectZeroMustBeFree explains an invalid free-list head.
func PDFObjectZeroMustBeFree() Explanation {
	return explain("pdf_object_zero_must_be_free", "PDF cross-reference entry zero must be free.")
}

// UndefinedRetainedSourceReference explains an unbound edge in the composed source graph.
func UndefinedRetainedSourceReference(object, generation int64) Explanation {
	return explain("undefined_retained_source_reference",
		fmt.Sprintf("A retained source reference points to undefined PDF object %d %d.", object, generation),
		strconv.FormatInt(object, 10), strconv.FormatInt(generation, 10))
}

// UndefinedNavigationReference explains an unresolved enclosing navigation edge.
func UndefinedNavigationReference(object, generation int64) Explanation {
	return explain("undefined_navigation_reference",
		fmt.Sprintf("The navigation binding references undefined PDF object %d %d.", object, generation),
		strconv.FormatInt(object, 10), strconv.FormatInt(generation, 10))
}

// InvalidNavigationBinding explains an unexpected object in a navigation slot.
func InvalidNavigationBinding() Explanation {
	return explain("invalid_navigation_binding", "The navigation binding has an invalid value.")
}

// InvalidLocalGoToDestination explains a missing or malformed required action destination.
func InvalidLocalGoToDestination() Explanation {
	return explain("invalid_local_goto_destination", "A local GoTo action requires a destination array or name.")
}

// InvalidExplicitDestination explains missing or invalid required destination syntax.
func InvalidExplicitDestination() Explanation {
	return explain("invalid_explicit_destination", "The local destination has an invalid mode or operand list.")
}

// UnsupportedDestinationCoordinateValue renders the core-owned explanation.
func UnsupportedDestinationCoordinateValue() Explanation {
	return explain("UnsupportedDestinationCoordinateValue", "Unsupported destination coordinate value.")
}

// UnsupportedLiteralHashDictionaryKeyQUpstreamWouldChangeIts renders the core-owned explanation.
func UnsupportedLiteralHashDictionaryKeyQUpstreamWouldChangeIts(dictionaryKey string) Explanation {
	return explain("UnsupportedLiteralHashDictionaryKeyQUpstreamWouldChangeIts", fmt.Sprintf("Unsupported literal-hash dictionary key %q; upstream would change its identity.", dictionaryKey), dictionaryKey)
}

// UnsupportedLiteralHashNameIdentityUpstreamMayDecodeItTwice renders the core-owned explanation.
func UnsupportedLiteralHashNameIdentityUpstreamMayDecodeItTwice() Explanation {
	return explain("UnsupportedLiteralHashNameIdentityUpstreamMayDecodeItTwice", "Unsupported literal-hash name identity; upstream may decode it twice.")
}

// WidgetRectMustContainFourCoordinates renders the core-owned explanation.
func WidgetRectMustContainFourCoordinates() Explanation {
	return explain("WidgetRectMustContainFourCoordinates", "Widget Rect must contain four coordinates.")
}

// XFAWillBeRemovedStaticFieldsRemain renders the core-owned explanation.
func XFAWillBeRemovedStaticFieldsRemain() Explanation {
	return explain("XFAWillBeRemovedStaticFieldsRemain", "XFA will be removed; static fields remain.")
}

// OutputFormContentCouldNotBeDecodedCompletely explains output verification refusal.
func OutputFormContentCouldNotBeDecodedCompletely() Explanation {
	return explain("output_form_decode", "Output Form content could not be decoded completely.")
}

// CatalogPermissionStructuresRefused explains assurance lost by composition.
func CatalogPermissionStructuresRefused() Explanation {
	return explain("catalog_permissions", "The source declares catalog permission structures, which composition does not preserve. Deliver the original separately; certification is not authenticated.")
}

// DocumentTimestampsRefused explains unsupported timestamp assurance.
func DocumentTimestampsRefused() Explanation {
	return explain("document_timestamp", "Document timestamps are not supported.")
}

// OptionalContentRefused explains unsupported visibility-layer assurance.
func OptionalContentRefused() Explanation {
	return explain("optional_content", "The source has optional-content settings or bindings outside the composition policy for visibility layers. Deliver the original separately.")
}

// OptionalContentVersionRefused explains the effective-version floor for active layer controls.
func OptionalContentVersionRefused(effective, minimum string) Explanation {
	return explain("optional_content_version", fmt.Sprintf("The source has effective PDF version %s. These visibility controls require PDF %s or later for composition. Deliver the original separately.", effective, minimum), effective, minimum)
}

// OptionalContentDefaultRefusal describes the guarded plan option after proof.
func OptionalContentDefaultRefusal(option string) Explanation {
	return explain("optional_content_default", fmt.Sprintf("The default policy refuses visibility layers. This source qualifies for the plan setting \"optional_content\": %q. Deliver the original separately if its visibility controls must be preserved.", option), option)
}

// OptionalContentProfileUnproved explains a refusal to flatten a layer graph.
func OptionalContentProfileUnproved() Explanation {
	return explain("optional_content_profile", "The source does not match a supported always-on visibility layer profile.")
}

// OptionalContentOperatorFound identifies confirmed optional marked content.
func OptionalContentOperatorFound() Explanation {
	return explain("optional_content_operator", "The drawing stream contains an optional-content marked operator outside the admitted profiles.")
}

// OptionalContentProgramUnproved identifies drawing programs that cannot be proved independent.
func OptionalContentProgramUnproved() Explanation {
	return explain("optional_content_program", "The drawing stream could not be proved independent of optional content.")
}

// OptionalContentDecodeTruncated identifies an encoded stream that ended prematurely.
func OptionalContentDecodeTruncated() Explanation {
	return explain("optional_content_decode_truncated", "The drawing stream's encoded data ended before decoding completed.")
}

// OptionalContentDecodeFailed identifies a drawing stream whose encoding could not be read completely.
func OptionalContentDecodeFailed() Explanation {
	return explain("optional_content_decode_failed", "The drawing stream could not be decoded completely for optional-content proof.")
}

// OptionalContentDecodeUnsupported identifies an encoding outside the drawing proof.
func OptionalContentDecodeUnsupported() Explanation {
	return explain("optional_content_decode_unsupported", "The drawing stream uses an unsupported encoding for optional-content proof.")
}

// OptionalContentDecodeLimit identifies the byte limit for proving drawing programs.
func OptionalContentDecodeLimit() Explanation {
	return explain("optional_content_decode_limit", "Optional-content proof reached a byte limit while processing drawing data.")
}

// RedundantExtGStateType explains the source dictionary normalization.
func RedundantExtGStateType() Explanation {
	return explain("redundant_extgstate_type", "PDFConcat kept one Type entry because every occurrence in this dictionary named ExtGState.")
}

// RepeatedTrailerInfoRemoved explains omission of the repeated trailer slot.
func RepeatedTrailerInfoRemoved() Explanation {
	return explain("repeated_trailer_info_removed", "PDFConcat omitted all repeated entries in the source trailer's Info slot.")
}

// UndefinedDiscardedTrailerInfoReference identifies an unbound original Info edge.
func UndefinedDiscardedTrailerInfoReference(object, generation int64) Explanation {
	return explain("undefined_discarded_trailer_info_reference",
		fmt.Sprintf("A reference reached from the repeated trailer Info entries points to undefined PDF object %d %d.", object, generation),
		strconv.FormatInt(object, 10), strconv.FormatInt(generation, 10))
}

// OptionalContentFlattened explains the deliberate removal of layer controls.
func OptionalContentFlattened() Explanation {
	return explain("optional_content_flattened", "The layer qualifies for flattening. The composition plan removes its visibility controls and preserves the appearance of Form artwork retained after page selection.")
}

// OptionalContentGroupName identifies the original group in the warning.
func OptionalContentGroupName(name string) Explanation {
	return explain("optional_content_group_name", fmt.Sprintf("Original visibility group %q.", name), name)
}

// NavigationEvidence records a complete explanation and all original binding facts.
func NavigationEvidence(name string, targetObject, targetGeneration int64, targetPath string, targetPage int64, action, outline bool) Explanation {
	target := fmt.Sprintf("source object %d %d %s", targetObject, targetGeneration, targetPath)
	var text string
	switch {
	case outline && targetPage > 0:
		text = fmt.Sprintf("The targetless outline leaf was omitted. Target original source page %d is not retained.", targetPage)
	case outline:
		text = "The targetless outline leaf was omitted."
	case name != "" && targetPage > 0:
		text = fmt.Sprintf("Destination definition %q was omitted. Target original source page %d is not retained.", name, targetPage)
	case name != "":
		text = fmt.Sprintf("Destination definition %q was omitted.", name)
	case action && targetPage > 0:
		text = fmt.Sprintf("The action edge was removed with its dependent Next subtree; invalid local target at %s. Target original source page %d is not retained.", target, targetPage)
	case action:
		text = fmt.Sprintf("The action edge and dependent Next subtree were removed; the invalid local target is %s.", target)
	case targetPage > 0:
		text = fmt.Sprintf("The source navigation binding was removed. Target original source page %d is not retained.", targetPage)
	default:
		text = "The source navigation binding was removed."
	}
	return explain("navigation_binding", text, name, strconv.FormatInt(targetObject, 10), strconv.FormatInt(targetGeneration, 10), targetPath, strconv.FormatInt(targetPage, 10), strconv.FormatBool(action), strconv.FormatBool(outline))
}

// PredictedFieldScopeEvidence records the prediction's original field scope.
func PredictedFieldScopeEvidence() Explanation {
	return explain("predicted_field_scope", "The original Fields collection is a possible rename scope; no actual new name is predicted.")
}

// DestinationCollisionEvidence records the original name, not any guessed replacement.
func DestinationCollisionEvidence(originalName string) Explanation {
	return explain("predicted_destination_collision", fmt.Sprintf("Original destination %q collides; no actual replacement name is predicted.", originalName), originalName)
}

// StructureDiscardEvidence records the number of discarded ownership entries.
func StructureDiscardEvidence(entries int64) Explanation {
	return explain("structure_discard_entries", fmt.Sprintf("Detached %d structure claims/ownership entries; page and Form streams are unchanged.", entries), strconv.FormatInt(entries, 10))
}

// OrphanStructureEvidence records the number of orphan claims.
func OrphanStructureEvidence(entries int64) Explanation {
	return explain("orphan_structure_entries", fmt.Sprintf("Detached %d claims/ownership entries without changing page or Form streams.", entries), strconv.FormatInt(entries, 10))
}

// StaleStructureIndexEvidence records the original key and target.
func StaleStructureIndexEvidence(key int64, target string) Explanation {
	return explain("stale_structure_index", fmt.Sprintf("Key %d, target %s: no source object claims this key; forward hierarchy and all live reverse bindings were validated.", key, target), strconv.FormatInt(key, 10), target)
}

// DerivedStructureIDsEvidence records the established ID count.
func DerivedStructureIDsEvidence(ids int64) Explanation {
	return explain("derived_structure_ids", fmt.Sprintf("Indexed %d existing structure IDs; no ID or content was invented.", ids), strconv.FormatInt(ids, 10))
}

// URIBaseEvidence records the original removed base site as typed facts.
func URIBaseEvidence(object, generation int64, path string, assembly bool) Explanation {
	stage := "Inspection"
	if assembly {
		stage = "Assembly"
	}
	return explain("uri_base_removed", fmt.Sprintf("%s found a retained relative action. URI Base at source object %d %d %s is omitted.", stage, object, generation, path), strconv.FormatInt(object, 10), strconv.FormatInt(generation, 10), path)
}

// RelativeActionUsesPacketLocation explains a dependency on document location.
func RelativeActionUsesPacketLocation() Explanation {
	return explain("relative_action_context", "A retained relative external action can resolve differently at the packet location.")
}

// RelativeActionContextEvidence identifies the observed action and file specification slots.
func RelativeActionContextEvidence(kind string, filenameKeys []string, assembly bool) Explanation {
	stage := "Inspection"
	if assembly {
		stage = "Assembly"
	}
	message := fmt.Sprintf("%s found a retained relative %s action.", stage, kind)
	if len(filenameKeys) != 0 {
		message = fmt.Sprintf("%s The file specification uses /%s for relative paths.", message, strings.Join(filenameKeys, ", /"))
	}
	return explain("relative_action_context_evidence", message, append([]string{kind}, filenameKeys...)...)
}

// OptionalContentEmptyRemoved describes the planned removal of empty settings.
func OptionalContentEmptyRemoved() Explanation {
	return explain("optional_content_empty_removed", "The composition plan removes the source’s empty optional-content settings.")
}

// OptionalContentDeclarationRemoved describes removal of a proved-unused group.
func OptionalContentDeclarationRemoved() Explanation {
	return explain("optional_content_declaration_removed", "The composition plan removes a proved-unused, always-on visibility-group declaration.")
}

// OptionalContentWrappersRemoved describes the planned wrapper removal.
func OptionalContentWrappersRemoved() Explanation {
	return explain("optional_content_wrappers_removed", "The composition plan removes the source’s undeclared whole-page visibility wrappers and preserves the enclosed artwork on pages retained after selection.")
}

// MissingMarkedContentProperty identifies an unresolved property in a known scope.
func MissingMarkedContentProperty(name string) Explanation {
	return explain("missing_marked_content_property", fmt.Sprintf("The marked-content operator requires property %q in its resource scope.", name), name)
}

// MissingFontResource identifies an unresolved font selected in a known scope.
func MissingFontResource(name string) Explanation {
	return explain("missing_font_resource", fmt.Sprintf("The Tf operator requires font %q in its resource scope.", name), name)
}

// OptionalWrapperPreludeReason identifies the failed condition of the prelude proof.
type OptionalWrapperPreludeReason uint8

// Prelude proof outcomes reported by source admission.
const (
	OptionalPreludeAllowed OptionalWrapperPreludeReason = iota
	OptionalPreludeOperator
	OptionalPreludeNonidentity
	OptionalPreludeOrder
	OptionalPreludeStateUnresolved
	OptionalPreludeStateIneligible
	OptionalPreludeStateExtraEntry
	OptionalPreludeStateNullEntry
	OptionalPreludeStateInvalidType
	OptionalPreludeStateInvalidIntent
)

// OptionalWrapperPrelude renders the failed condition with the original operator address.
func OptionalWrapperPrelude(operator string, offset int64, reason OptionalWrapperPreludeReason) Explanation {
	message := fmt.Sprintf("The optional-content wrapper has a disallowed prelude operator %q at decoded byte %d.", operator, offset)
	switch reason {
	case OptionalPreludeNonidentity:
		message += " The matrix must be an exact identity."
	case OptionalPreludeOrder:
		message += " Each prelude operator can appear once, with the matrix before the graphics state."
	case OptionalPreludeStateUnresolved:
		message += " The graphics-state resource could not be resolved in the effective page resources."
	case OptionalPreludeStateIneligible:
		message += " The graphics-state resource must be a dictionary."
	case OptionalPreludeStateExtraEntry:
		message += " The graphics state contains an entry other than /RI or /Type."
	case OptionalPreludeStateNullEntry:
		message += " The graphics state contains an explicit null entry."
	case OptionalPreludeStateInvalidType:
		message += " The graphics state's /Type must be /ExtGState when supplied."
	case OptionalPreludeStateInvalidIntent:
		message += " The graphics state requires a valid /RI rendering intent."
	case OptionalPreludeAllowed, OptionalPreludeOperator:
	}
	return explain("optional_wrapper_prelude", message, operator, strconv.FormatInt(offset, 10), strconv.Itoa(int(reason)))
}

// OptionalWrapperShape describes an operator outside the admitted outer scope.
func OptionalWrapperShape(operator string, offset int64) Explanation {
	return explain("optional_wrapper_shape", fmt.Sprintf("Operator %q at decoded byte %d violates the single outer optional-content wrapper profile.", operator, offset), operator, strconv.FormatInt(offset, 10))
}

// OptionalWrapperDefaultRefusal names the plan setting for a proved wrapper.
func OptionalWrapperDefaultRefusal(option string) Explanation {
	return explain("optional_wrapper_default", fmt.Sprintf(`The undeclared page wrapper qualifies for removal with the plan setting "optional_content": %q. The default policy refuses it.`, option), option)
}

// ProvedZeroOffsetDiscardHint explains the preserve refusal and the packet policy choice.
func ProvedZeroOffsetDiscardHint() Explanation {
	return explain("proved_zero_offset_discard_hint", `A structure index refers to an unwritten object. Use a v11 plan with "structure": "discard" only if untagged output for the whole packet is acceptable.`)
}

// SourceEmphasisNormalized identifies the role repaired during source admission.
func SourceEmphasisNormalized(role string) Explanation {
	return explain("source_emphasis_normalized", fmt.Sprintf("The explicit %s emphasis role becomes a generic span. Visible bold or italic painting stays the same.", role), role)
}

// SourceAsideNormalized reports the semantic effect of the source-only fallback.
func SourceAsideNormalized() Explanation {
	return explain("source_aside_normalized", "The block Aside became a generic Div grouping. Its distinct aside role was lost.")
}
