// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

import "strings"

// Fixed catalog messages. Each constructor reports one meaning without parameters.
var (
	// ContentsTitleWordTooWide reports: a contents title has a word wider than its column.
	ContentsTitleWordTooWide = fixed("contents_title_word_too_wide",
		"A contents title has a word wider than its column.",
		"Shorten it or choose a larger canvas.")
	// ContentsTitleWithoutRow reports: a contents title has no visible row.
	ContentsTitleWithoutRow = fixed("contents_title_without_row",
		"A contents title has no visible row.",
		"")
	// ContentsTitleInkCrossesNumbers reports: a contents title's painted ink crosses its number column.
	ContentsTitleInkCrossesNumbers = fixed("contents_title_ink_crosses_numbers",
		"A contents title's painted ink crosses its number column.",
		"Shorten it or choose a larger canvas.")
	// ForeignDestinationOmitted reports: a destination outside its source document will be omitted.
	ForeignDestinationOmitted = fixed("foreign_destination_omitted",
		"A destination outside its source document will be omitted.",
		"")
	// FormFieldReferenceUndefined reports: a form-field reference is missing, free, or has the wrong object generation.
	FormFieldReferenceUndefined = fixed("form_field_reference_undefined",
		"A form-field reference is missing, free, or has the wrong object generation.",
		"")
	// PageContentStreamUndefined reports: a page content stream is missing, has the wrong generation, or is not a stream.
	PageContentStreamUndefined = fixed("page_content_stream_undefined",
		"A page content stream is missing, has the wrong generation, or is not a stream.",
		"")
	// PageContentStreamReferenceUndefined reports: a page content stream references a missing or free object, or the wrong object generation.
	PageContentStreamReferenceUndefined = fixed("page_content_stream_reference_undefined",
		"A page content stream references a missing or free object, or the wrong object generation.",
		"")
	// PageWithKids reports: A Page has non-null Kids; readers may drop its content.
	PageWithKids = fixed("page_with_kids",
		"A Page has non-null Kids; readers may drop its content.",
		"")
	// PageTreeReferenceUndefined reports: a page-tree reference is missing, free, or has the wrong object generation.
	PageTreeReferenceUndefined = fixed("page_tree_reference_undefined",
		"A page-tree reference is missing, free, or has the wrong object generation.",
		"")
	// PopulatedSignatureField reports: a populated signature field is unsupported because composition cannot preserve its signature assurance. Unsigned null fields are allowed.
	PopulatedSignatureField = fixed("populated_signature_field",
		"A populated signature field is unsupported because composition cannot preserve its signature assurance. Unsigned null fields are allowed.",
		"Deliver the original separately.")
	// RectangleCoordinates reports: a rectangle must contain four coordinates.
	RectangleCoordinates = fixed("rectangle_coordinates",
		"A rectangle must contain four coordinates.",
		"")
	// ResourceDictionarySharedWithAnnotation reports: a resource dictionary shared with an annotation or field is unsupported; upstream validation would discard that role.
	ResourceDictionarySharedWithAnnotation = fixed("resource_dictionary_shared_with_annotation",
		"A resource dictionary shared with an annotation or field is unsupported; upstream validation would discard that role.",
		"")
	// StructureBoxWithoutPage reports: a structure bounding box has no page scope; fitting cannot preserve its geometry.
	StructureBoxWithoutPage = fixed("structure_box_without_page",
		"A structure bounding box has no page scope; fitting cannot preserve its geometry.",
		"Use original page sizes or a reviewed source with explicit page association.")
	// ContentsRowTooTall reports: a whole contents row cannot fit beneath the heading and above the page-number exclusion.
	ContentsRowTooTall = fixed("contents_row_too_tall",
		"A whole contents row cannot fit beneath the heading and above the page-number exclusion.",
		"Shorten the title, use a larger canvas or reduce page-number size/margin.")
	// StructureIDTreeDerived reports: an absent IDTree is derived from unique validated structure IDs; retained semantics are unchanged.
	StructureIDTreeDerived = fixed("structure_id_tree_derived",
		"An absent IDTree is derived from unique validated structure IDs; retained semantics are unchanged.",
		"")
	// OutlineReferenceUndefined reports: an outline reference is missing, free, or has the wrong object generation.
	OutlineReferenceUndefined = fixed("outline_reference_undefined",
		"An outline reference is missing, free, or has the wrong object generation.",
		"")
	// OutputDestinationRequired reports: an output destination is required for build.
	OutputDestinationRequired = fixed("output_destination_required",
		"An output destination is required for build.",
		"Give an output path.")
	// StaleParentTreeEntryOmitted reports: an unclaimed stale ParentTree entry is omitted; retained semantic ownership is unchanged.
	StaleParentTreeEntryOmitted = fixed("stale_parent_tree_entry_omitted",
		"An unclaimed stale ParentTree entry is omitted; retained semantic ownership is unchanged.",
		"")
	// AssemblyFactsMismatch reports: assembly facts do not match their owning parts.
	AssemblyFactsMismatch = fixed("assembly_facts_mismatch",
		"Assembly facts do not match their owning parts.",
		"")
	// OutlineTooDeep reports: authored sections and imported bookmarks exceed the PDF backend's supported outline hierarchy.
	OutlineTooDeep = fixed("outline_too_deep",
		"Authored sections and imported bookmarks exceed the PDF backend's supported outline hierarchy.",
		"Reduce section nesting or source bookmark depth.")
	// DestinationNamesRenamed reports: colliding destination names were renamed for this occurrence.
	DestinationNamesRenamed = fixed("destination_names_renamed",
		"Colliding destination names were renamed for this occurrence.",
		"")
	// CompositionFactsMismatch reports: composition facts do not match their owning parts.
	CompositionFactsMismatch = fixed("composition_facts_mismatch",
		"Composition facts do not match their owning parts.",
		"")
	// ContentsWithoutEntryRoom reports: contents heading and page-number exclusion leave no room for entries.
	ContentsWithoutEntryRoom = fixed("contents_without_entry_room",
		"Contents heading and page-number exclusion leave no room for entries.",
		"Use a larger canvas or reduce page-number size/margin.")
	// ContentsHeadingTooWide reports: contents heading does not fit its width.
	ContentsHeadingTooWide = fixed("contents_heading_too_wide",
		"Contents heading does not fit its width.",
		"Shorten it or choose a larger canvas.")
	// ContentsHeadingInkCrossesMargin reports: contents heading ink crosses its right margin.
	ContentsHeadingInkCrossesMargin = fixed("contents_heading_ink_crosses_margin",
		"Contents heading ink crosses its right margin.",
		"Shorten it or choose a larger canvas.")
	// ContentsWithoutTitleWidth reports: contents indentation and number column leave no usable title width.
	ContentsWithoutTitleWidth = fixed("contents_without_title_width",
		"Contents indentation and number column leave no usable title width.",
		"Reduce section nesting or choose a larger canvas.")
	// ContentsWithoutHeadingWidth reports: contents margins leave no usable heading width.
	ContentsWithoutHeadingWidth = fixed("contents_without_heading_width",
		"Contents margins leave no usable heading width.",
		"Choose a larger canvas.")
	// ContentsWithoutSections reports: contents requires at least one authored section.
	ContentsWithoutSections = fixed("contents_without_sections",
		"Contents requires at least one authored section.",
		"")
	// ContentsRowBoundsTooWide reports: contents title and number bounds cannot fit in the available row.
	ContentsRowBoundsTooWide = fixed("contents_row_bounds_too_wide",
		"Contents title and number bounds cannot fit in the available row.",
		"Use a larger canvas or reduce page-number size/margin.")
	// FormDefaultResourcesCyclic reports: cyclic form default resources are unsupported for compatibility comparison.
	FormDefaultResourcesCyclic = fixed("form_default_resources_cyclic",
		"Cyclic form default resources are unsupported for compatibility comparison.",
		"")
	// DefaultMarginsWithoutTextWidth reports: default margins leave no usable text width.
	DefaultMarginsWithoutTextWidth = fixed("default_margins_without_text_width",
		"Default margins leave no usable text width.",
		"Give an explicit width of at least 1 point or a wider page.")
	// DestinationNameTreeTooDeep reports: destination name tree exceeds depth 64.
	DestinationNameTreeTooDeep = fixed("destination_name_tree_too_deep",
		"Destination name tree exceeds depth 64.",
		"")
	// DestinationNameTreeRepeated reports: destination name tree repeats a node.
	DestinationNameTreeRepeated = fixed("destination_name_tree_repeated",
		"Destination name tree repeats a node.",
		"")
	// DirectItemsOverBudget reports: direct items exceed the authored item or generated-page budget.
	DirectItemsOverBudget = fixed("direct_items_over_budget",
		"Direct items exceed the authored item or generated-page budget.",
		"")
	// DirectObjectTooDeep reports: direct object nesting exceeds 128.
	DirectObjectTooDeep = fixed("direct_object_too_deep",
		"Direct object nesting exceeds 128.",
		"")
	// DocumentJavaScriptRemoved reports: document JavaScript will be removed.
	DocumentJavaScriptRemoved = fixed("document_javascript_removed",
		"Document JavaScript will be removed.",
		"")
	// DestinationKeysDuplicated reports: duplicate destination byte-string keys are unsupported.
	DestinationKeysDuplicated = fixed("destination_keys_duplicated",
		"Duplicate destination byte-string keys are unsupported.",
		"")
	// SourceDateEpochRange reports: effective SOURCE_DATE_EPOCH must be Unix seconds from 0 through 253402300799.
	SourceDateEpochRange = fixed("source_date_epoch_range",
		"Effective SOURCE_DATE_EPOCH must be Unix seconds from 0 through 253402300799.",
		"")
	// EmbeddedFileIndexesRemoved reports: embedded-file indexes will be removed.
	EmbeddedFileIndexesRemoved = fixed("embedded_file_indexes_removed",
		"Embedded-file indexes will be removed.",
		"")
	// EncryptedSource reports: encrypted sources are unsupported, including PDFs that open without a password. Request an unrestricted, unencrypted assembly copy or deliver the originals separately.
	EncryptedSource = fixed("source_encrypted",
		"Encrypted sources are unsupported, including PDFs that open without a password.",
		"Request an unrestricted, unencrypted assembly copy or deliver the originals separately.")
	// FittingDestinationUnrepresentable reports: the local destination coordinates cannot be represented after fitting.
	FittingDestinationUnrepresentable = fixed("fitting_destination_unrepresentable",
		"The local destination coordinates cannot be represented after fitting.",
		"")
	// FittingAxisDestinationRotated reports: fitting cannot preserve the edge alignment of this destination on a rotated target.
	FittingAxisDestinationRotated = fixed("fitting_axis_destination_rotated",
		"Fitting cannot preserve the edge alignment of this destination on a rotated target.",
		"")
	// FittingDestinationMapped reports: the fitting plan maps local destination coordinates to the fitted target page.
	FittingDestinationMapped = fixed("fitting_destination_mapped",
		"The fitting plan maps local destination coordinates to the fitted target page.",
		"")
	// StructureDestinationUnsupported reports: the retained structure destination cannot be preserved.
	StructureDestinationUnsupported = fixed("structure_destination_unsupported",
		"The retained structure destination cannot be preserved.",
		"")
	// FittingFormWidgets reports: fitting source form widgets is unsupported.
	FittingFormWidgets = fixed("fitting_form_widgets",
		"Fitting source form widgets is unsupported.",
		"")
	// FormDefaultResourcesTooDeep reports: form default resources are nested too deeply for compatibility comparison.
	FormDefaultResourcesTooDeep = fixed("form_default_resources_too_deep",
		"Form default resources are nested too deeply for compatibility comparison.",
		"")
	// FormFieldNotDictionary reports: a form field tree member must resolve to a dictionary.
	FormFieldNotDictionary = fixed("form_field_not_dictionary",
		"A form field tree member must resolve to a dictionary.",
		"")
	// FormFieldTreeTooDeep reports: form field tree exceeds the supported depth of 64.
	FormFieldTreeTooDeep = fixed("form_field_tree_too_deep",
		"Form field tree exceeds the supported depth of 64.",
		"")
	// FormFieldTreeRepeated reports: form field tree repeats a node.
	FormFieldTreeRepeated = fixed("form_field_tree_repeated",
		"Form field tree repeats a node.",
		"")
	// InvalidApplicationRequest reports: invalid application request.
	InvalidApplicationRequest = fixed("invalid_application_request",
		"Invalid application request.",
		"")
	// OmittedNavigationRemoved reports: navigation targets omitted from this source occurrence were removed.
	OmittedNavigationRemoved = fixed("omitted_navigation_removed",
		"Navigation targets omitted from this source occurrence were removed.",
		"")
	// OrphanStructureIgnored reports: no structure hierarchy is supplied; orphan structure claims/ownership are omitted and meaningful source content remains untagged.
	OrphanStructureIgnored = fixed("orphan_structure_ignored",
		"No structure hierarchy is supplied; orphan structure claims/ownership are omitted and meaningful source content remains untagged.",
		"")
	// FormDefaultsDiffer reports: nonempty forms require identical resolved DR/DA/Q representations; these differ.
	FormDefaultsDiffer = fixed("form_defaults_differ",
		"Nonempty forms require identical resolved DR/DA/Q representations; these differ.",
		"Assemble separately or flatten with a suitable PDF tool.")
	// DestinationNameArrayOdd reports: odd destination name array.
	DestinationNameArrayOdd = fixed("destination_name_array_odd",
		"Odd destination name array.",
		"")
	// OutlineNodesShared reports: outline nodes must be distinct indirect objects.
	OutlineNodesShared = fixed("outline_nodes_shared",
		"Outline nodes must be distinct indirect objects.",
		"")
	// ValidationChangedPages reports: PDF validation changed the page sequence or original encoded content streams.
	ValidationChangedPages = fixed("validation_changed_pages",
		"PDF validation changed the page sequence or original encoded content streams.",
		"")
	// PageContentTruncated reports: page content could not be decoded completely.
	PageContentTruncated = fixed("page_content_truncated",
		"Page content could not be decoded completely.",
		"Obtain a reviewed repair or deliver the original separately.")
	// PageContentStreamsDirect reports: page content streams must be indirect references to existing streams.
	PageContentStreamsDirect = fixed("page_content_streams_direct",
		"Page content streams must be indirect references to existing streams.",
		"")
	// PageContentEncodingUnsupported reports: page content uses an unsupported encoding.
	PageContentEncodingUnsupported = fixed("page_content_encoding_unsupported",
		"Page content uses an unsupported encoding.",
		"Supply a reviewed, readable PDF or deliver the original separately.")
	// PageContentsMalformed reports: page Contents must resolve to a stream or an array of existing streams.
	PageContentsMalformed = fixed("page_contents_malformed",
		"Page Contents must resolve to a stream or an array of existing streams.",
		"")
	// PageContentsReferenceUndefined reports: page Contents references a missing or free object, or the wrong object generation.
	PageContentsReferenceUndefined = fixed("page_contents_reference_undefined",
		"Page Contents references a missing or free object, or the wrong object generation.",
		"")
	// PageWithoutMediaBox reports: page has no effective MediaBox.
	PageWithoutMediaBox = fixed("page_without_media_box",
		"Page has no effective MediaBox.",
		"")
	// PageDimensionsInvalid reports: page must have finite positive displayed physical dimensions.
	PageDimensionsInvalid = fixed("page_dimensions_invalid",
		"Page must have finite positive displayed physical dimensions.",
		"")
	// PageNumberExclusionWithoutTextHeight reports: page-number exclusion leaves no usable text height.
	PageNumberExclusionWithoutTextHeight = fixed("page_number_exclusion_without_text_height",
		"Page-number exclusion leaves no usable text height.",
		"")
	// PageRotationInvalid reports: page rotation must be a finite multiple of 90 degrees.
	PageRotationInvalid = fixed("page_rotation_invalid",
		"Page rotation must be a finite multiple of 90 degrees.",
		"")
	// PageFrameInvalid reports: page's effective CropBox–MediaBox frame must have finite positive dimensions.
	PageFrameInvalid = fixed("page_frame_invalid",
		"Page's effective CropBox–MediaBox frame must have finite positive dimensions.",
		"")
	// PageTreeNodeRepeated reports: page tree contains a direct, repeated or cyclic node.
	PageTreeNodeRepeated = fixed("page_tree_node_repeated",
		"Page tree contains a direct, repeated or cyclic node.",
		"")
	// PageTreeTooDeep reports: page tree exceeds the supported depth of 64.
	PageTreeTooDeep = fixed("page_tree_too_deep",
		"Page tree exceeds the supported depth of 64.",
		"")
	// PageUserUnitInvalid reports: page UserUnit must be a finite positive number.
	PageUserUnitInvalid = fixed("page_user_unit_invalid",
		"Page UserUnit must be a finite positive number.",
		"")
	// PagesWithoutKids reports: pages requires nonempty Kids.
	PagesWithoutKids = fixed("pages_without_kids",
		"Pages requires nonempty Kids.",
		"")
	// PartialSelectionWithForms reports: partial selection of sources containing form fields or widgets is unsupported.
	PartialSelectionWithForms = fixed("partial_selection_with_forms",
		"Partial selection of sources containing form fields or widgets is unsupported.",
		"Select the whole source or flatten it with a suitable PDF tool.")
	// FieldsNamespaced reports: pdfcpu namespaced fields in this occurrence; the report contains the actual mapping.
	FieldsNamespaced = fixed("fields_namespaced",
		"pdfcpu namespaced fields in this occurrence; the report contains the actual mapping.",
		"")
	// DestinationRenamesPredicted reports: predicted: colliding destination names will be renamed for affected occurrences.
	DestinationRenamesPredicted = fixed("destination_renames_predicted",
		"Predicted: colliding destination names will be renamed for affected occurrences.",
		"")
	// FieldNamespacingPredicted reports: predicted: pdfcpu may namespace this later form, including distinct names; build records actual mappings.
	FieldNamespacingPredicted = fixed("field_namespacing_predicted",
		"Predicted: pdfcpu may namespace this later form, including distinct names; build records actual mappings.",
		"")
	// ReportSameAsOutput reports: report and output must be different files.
	ReportSameAsOutput = fixed("report_is_output",
		"Report and output must be different files.",
		"")
	// ResolvedContentsMissing reports: resolved contents item is missing.
	ResolvedContentsMissing = fixed("resolved_contents_missing",
		"Resolved contents item is missing.",
		"")
	// StructureCoveragePartial reports: retained source content has incomplete structural coverage; preservation does not invent missing semantics.
	StructureCoveragePartial = fixed("structure_coverage_partial",
		"Retained source content has incomplete structural coverage; preservation does not invent missing semantics.",
		"")
	// SelectedRangesOrder reports: selected ranges must be ascending and disjoint.
	SelectedRangesOrder = fixed("selected_ranges_order",
		"Selected ranges must be ascending and disjoint.",
		"")
	// SignatureValues reports: signature values are not supported; unsigned signature fields are allowed.
	SignatureValues = fixed("signature_values",
		"Signature values are not supported; unsigned signature fields are allowed.",
		"")
	// OccurrenceOwnershipInconsistent reports: source inspection returned inconsistent occurrence ownership.
	OccurrenceOwnershipInconsistent = fixed("occurrence_ownership_inconsistent",
		"Source inspection returned inconsistent occurrence ownership.",
		"")
	// OccurrenceFactsUnavailable reports: source occurrence facts are unavailable.
	OccurrenceFactsUnavailable = fixed("occurrence_facts_unavailable",
		"Source occurrence facts are unavailable.",
		"")
	// StructureDiscarded reports: source structure claims and ownership are discarded by explicit policy.
	StructureDiscarded = fixed("structure_discarded",
		"Source structure claims and ownership are discarded by explicit policy.",
		"")
	// URIBaseRemoved reports: source URI Base is removed; retained relative URI actions may resolve differently.
	URIBaseRemoved = fixed("uri_base_removed",
		"Source URI Base is removed; retained relative URI actions may resolve differently.",
		"")
	// ViewerSettingsOmitted reports: source viewer settings are omitted from composed output.
	ViewerSettingsOmitted = fixed("viewer_settings_omitted",
		"Source viewer settings are omitted from composed output.",
		"")
	// SourceNeedsRepair reports: sources for which the PDF validator reports repairs are unsupported.
	SourceNeedsRepair = fixed("source_needs_repair",
		"Sources for which the PDF validator reports repairs are unsupported.",
		"Obtain a reviewed repair or deliver the original separately.")
	// OutputUnverifiable reports: the composed PDF could not be verified.
	OutputUnverifiable = fixed("output_unverifiable",
		"The composed PDF could not be verified.",
		"")
	// OutputValidationFailed reports: the composed PDF failed final validation.
	OutputValidationFailed = fixed("output_validation_failed",
		"The composed PDF failed final validation.",
		"")
	// OutputVerificationFailed reports: the composed PDF failed output verification.
	OutputVerificationFailed = fixed("output_verification_failed",
		"The composed PDF failed output verification.",
		"")
	// OutputNeedsRepair reports: the composed PDF required an unsupported repair.
	OutputNeedsRepair = fixed("output_needs_repair",
		"The composed PDF required an unsupported repair.",
		"")
	// StructureNotPreservable reports: the declared source structure cannot be preserved.
	StructureNotPreservable = fixed("structure_not_preservable",
		"The declared source structure cannot be preserved.",
		"Use structure: \"discard\" for untagged output, obtain a reviewed repair, or deliver the original separately.")
	// NeedAppearancesRetained reports: the original NeedAppearances request is retained as a viewer request, not regenerated artwork.
	NeedAppearancesRetained = fixed("need_appearances_retained",
		"The original NeedAppearances request is retained as a viewer request, not regenerated artwork.",
		"")
	// SourceEntryOmitted reports: the original source entry is omitted by output policy.
	SourceEntryOmitted = fixed("source_entry_omitted",
		"The original source entry is omitted by output policy.",
		"")
	// BackendInitializationFailed reports: the PDF backend could not be initialized.
	BackendInitializationFailed = fixed("backend_initialization_failed",
		"The PDF backend could not be initialized.",
		"")
	// BackendAssemblyFailed reports: the PDF backend failed during assembly.
	BackendAssemblyFailed = fixed("backend_assembly_failed",
		"The PDF backend failed during assembly.",
		"")
	// BackendFailed reports: the PDF backend failed unexpectedly.
	BackendFailed = fixed("backend_failed",
		"The PDF backend failed unexpectedly.",
		"")
	// SourceUnparsable reports: the PDF could not be parsed or validated.
	SourceUnparsable = fixed("source_unparsable",
		"The PDF could not be parsed or validated.",
		"Obtain a reviewed repair or deliver the original separately.")
	// ValidatorNotice reports: the PDF validator reported a compatibility notice.
	ValidatorNotice = fixed("validator_notice",
		"The PDF validator reported a compatibility notice.",
		"")
	// DestinationDefinitionsConflict reports: the same destination byte name has conflicting name-tree and legacy targets; this combination is unsupported.
	DestinationDefinitionsConflict = fixed("destination_definitions_conflict",
		"The same destination byte name has conflicting name-tree and legacy targets; this combination is unsupported.",
		"")
	// TableHeadersNotPreservable reports: the selected structure cannot preserve table header associations.
	TableHeadersNotPreservable = fixed("table_headers_not_preservable",
		"The selected structure cannot preserve table header associations.",
		"Include the referenced header pages, select the whole source, or explicitly discard structure.")
	// SerializedOutputMismatch reports: the serialized PDF disagrees with the resolved contract.
	SerializedOutputMismatch = fixed("serialized_output_mismatch",
		"The serialized PDF disagrees with the resolved contract.",
		"")
	// SignatureValueDeclared reports: the source declares a signature or timestamp value whose assurance composition cannot preserve. Signatures are not authenticated.
	SignatureValueDeclared = fixed("signature_value_declared",
		"The source declares a signature or timestamp value whose assurance composition cannot preserve. Signatures are not authenticated.",
		"Deliver the original separately.")
	// SignatureDeclared reports: the source declares a signature or timestamp whose assurance composition cannot preserve.
	SignatureDeclared = fixed("signature_declared",
		"The source declares a signature or timestamp whose assurance composition cannot preserve.",
		"Deliver the original separately.")
	// NotPDFSource reports: the source is not a PDF: no recognizable PDF header was found.
	NotPDFSource = fixed("source_not_pdf",
		"The source is not a PDF: no recognizable PDF header was found.",
		"")
	// DynamicRendering reports: the source requests dynamic rendering, whose generated appearance composition cannot preserve.
	DynamicRendering = fixed("dynamic_rendering",
		"The source requests dynamic rendering, whose generated appearance composition cannot preserve.",
		"Deliver the original separately.")
	// FieldAppearancesRegenerated reports: the source requests viewer-regenerated field appearances.
	FieldAppearancesRegenerated = fixed("field_appearances_regenerated",
		"The source requests viewer-regenerated field appearances.",
		"")
	// StructureUnsupported reports: the source structure cannot be preserved.
	StructureUnsupported = fixed("structure_unsupported",
		"The source structure cannot be preserved.",
		"")
	// StructureMalformed reports: the source structure is malformed or unsupported.
	StructureMalformed = fixed("structure_malformed",
		"The source structure is malformed or unsupported.",
		"")
	// UnboundMarkedContent reports: unbound marked-content IDs supply no hierarchy; meaningful source content remains untagged.
	UnboundMarkedContent = fixed("unbound_marked_content",
		"Unbound marked-content IDs supply no hierarchy; meaningful source content remains untagged.",
		"")
	// UnboundMarkedContentIgnored reports: unbound source marked-content IDs are ignored by explicit structure discard; streams are unchanged.
	UnboundMarkedContentIgnored = fixed("unbound_marked_content_ignored",
		"Unbound source marked-content IDs are ignored by explicit structure discard; streams are unchanged.",
		"")
	// PDFObjectZeroMustBeFree reports: PDF cross-reference entry zero must be free.
	PDFObjectZeroMustBeFree = fixed("pdf_object_zero_must_be_free",
		"PDF cross-reference entry zero must be free.",
		"")
	// InvalidNavigationBinding reports: the navigation binding has an invalid value.
	InvalidNavigationBinding = fixed("invalid_navigation_binding",
		"The navigation binding has an invalid value.",
		"")
	// InvalidLocalGoToDestination reports: a local GoTo action requires a destination array or name.
	InvalidLocalGoToDestination = fixed("invalid_local_go_to_destination",
		"A local GoTo action requires a destination array or name.",
		"")
	// InvalidExplicitDestination reports: the local destination has an invalid mode or operand list.
	InvalidExplicitDestination = fixed("invalid_explicit_destination",
		"The local destination has an invalid mode or operand list.",
		"")
	// UnsupportedDestinationCoordinateValue reports: unsupported destination coordinate value.
	UnsupportedDestinationCoordinateValue = fixed("unsupported_destination_coordinate_value",
		"Unsupported destination coordinate value.",
		"")
	// NameHashEscape reports: unsupported literal-hash name identity; upstream may decode it twice.
	NameHashEscape = fixed("name_hash_escape",
		"Unsupported literal-hash name identity; upstream may decode it twice.",
		"")
	// WidgetRectCoordinates reports: widget Rect must contain four coordinates.
	WidgetRectCoordinates = fixed("widget_rect_coordinates",
		"Widget Rect must contain four coordinates.",
		"")
	// XFARemoved reports: XFA will be removed; static fields remain.
	XFARemoved = fixed("xfa_removed",
		"XFA will be removed; static fields remain.",
		"")
	// OutputFormContentCouldNotBeDecodedCompletely reports: output Form content could not be decoded completely.
	OutputFormContentCouldNotBeDecodedCompletely = fixed("output_form_content_could_not_be_decoded_completely",
		"Output Form content could not be decoded completely.",
		"")
	// CatalogPermissionStructuresRefused reports: the source declares catalog permission structures, which composition does not preserve. Certification is not authenticated.
	CatalogPermissionStructuresRefused = fixed("catalog_permission_structures_refused",
		"The source declares catalog permission structures, which composition does not preserve. Certification is not authenticated.",
		"Deliver the original separately.")
	// DocumentTimestampsRefused reports: document timestamps are not supported.
	DocumentTimestampsRefused = fixed("document_timestamps_refused",
		"Document timestamps are not supported.",
		"")
	// OptionalContentRefused reports: the source has optional-content settings or bindings outside the composition policy for visibility layers.
	OptionalContentRefused = fixed("optional_content_refused",
		"The source has optional-content settings or bindings outside the composition policy for visibility layers.",
		"Deliver the original separately.")
	// OptionalContentProfileUnproved reports: the source does not match a supported always-on visibility layer profile.
	OptionalContentProfileUnproved = fixed("optional_content_profile_unproved",
		"The source does not match a supported always-on visibility layer profile.",
		"")
	// OptionalContentOperatorFound reports: the drawing stream contains an optional-content marked operator outside the admitted profiles.
	OptionalContentOperatorFound = fixed("optional_content_operator_found",
		"The drawing stream contains an optional-content marked operator outside the admitted profiles.",
		"")
	// OptionalContentProgramUnproved reports: the drawing stream could not be proved independent of optional content.
	OptionalContentProgramUnproved = fixed("optional_content_program_unproved",
		"The drawing stream could not be proved independent of optional content.",
		"")
	// OptionalContentDecodeTruncated reports: the drawing stream's encoded data ended before decoding completed.
	OptionalContentDecodeTruncated = fixed("optional_content_decode_truncated",
		"The drawing stream's encoded data ended before decoding completed.",
		"")
	// OptionalContentDecodeFailed reports: the drawing stream could not be decoded completely for optional-content proof.
	OptionalContentDecodeFailed = fixed("optional_content_decode_failed",
		"The drawing stream could not be decoded completely for optional-content proof.",
		"")
	// OptionalContentDecodeUnsupported reports: the drawing stream uses an unsupported encoding for optional-content proof.
	OptionalContentDecodeUnsupported = fixed("optional_content_decode_unsupported",
		"The drawing stream uses an unsupported encoding for optional-content proof.",
		"")
	// OptionalContentDecodeLimit reports: optional-content proof reached a byte limit while processing drawing data.
	OptionalContentDecodeLimit = fixed("optional_content_decode_limit",
		"Optional-content proof reached a byte limit while processing drawing data.",
		"")
	// RedundantExtGStateType reports: PDFConcat kept one Type entry because every occurrence in this dictionary named ExtGState.
	RedundantExtGStateType = fixed("redundant_ext_g_state_type",
		"PDFConcat kept one Type entry because every occurrence in this dictionary named ExtGState.",
		"")
	// RepeatedTrailerInfoRemoved reports: PDFConcat omitted all repeated entries in the source trailer's Info slot.
	RepeatedTrailerInfoRemoved = fixed("repeated_trailer_info_removed",
		"PDFConcat omitted all repeated entries in the source trailer's Info slot.",
		"")
	// OptionalContentFlattened reports: the layer qualifies for flattening. The composition plan removes its visibility controls and preserves the appearance of Form artwork retained after page selection.
	OptionalContentFlattened = fixed("optional_content_flattened",
		"The layer qualifies for flattening. The composition plan removes its visibility controls and preserves the appearance of Form artwork retained after page selection.",
		"")
	// PredictedFieldScopeEvidence reports: the original Fields collection is a possible rename scope; no actual new name is predicted.
	PredictedFieldScopeEvidence = fixed("predicted_field_scope_evidence",
		"The original Fields collection is a possible rename scope; no actual new name is predicted.",
		"")
	// RelativeActionUsesPacketLocation reports: a retained relative external action can resolve differently at the packet location.
	RelativeActionUsesPacketLocation = fixed("relative_action_uses_packet_location",
		"A retained relative external action can resolve differently at the packet location.",
		"")
	// OptionalContentEmptyRemoved reports: the composition plan removes the source’s empty optional-content settings.
	OptionalContentEmptyRemoved = fixed("optional_content_empty_removed",
		"The composition plan removes the source’s empty optional-content settings.",
		"")
	// OptionalContentDeclarationRemoved reports: the composition plan removes a proved-unused, always-on visibility-group declaration.
	OptionalContentDeclarationRemoved = fixed("optional_content_declaration_removed",
		"The composition plan removes a proved-unused, always-on visibility-group declaration.",
		"")
	// OptionalContentWrappersRemoved reports: the composition plan removes the source’s undeclared whole-page visibility wrappers and preserves the enclosed artwork on pages retained after selection.
	OptionalContentWrappersRemoved = fixed("optional_content_wrappers_removed",
		"The composition plan removes the source’s undeclared whole-page visibility wrappers and preserves the enclosed artwork on pages retained after selection.",
		"")
	// SourceAsideNormalized reports: the block Aside became a generic Div grouping. Its distinct aside role was lost.
	SourceAsideNormalized = fixed("source_aside_normalized",
		"The block Aside became a generic Div grouping. Its distinct aside role was lost.",
		"")
)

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

// Parameterized catalog messages and their typed constructors.
var (
	msgDestinationWithoutPageTarget = message("destination_without_page_target",
		`Destination definition "{name}" has no page target in the original source.`, "")
	msgOutputPageCount = message("output_page_count",
		"Expected {expected, plural, one {# output page} other {# output pages}}; the output has {actual, plural, one {# page} other {# pages}}.", "")
	msgFittingDestinationTarget = message("fitted_destination_target",
		"Target original source page {page} is object {object} {generation}.", "")
	msgFontNameHashEscape = message("font_name_hash_escape",
		`Font PostScript name "{name}" contains a literal hash followed by two hexadecimal digits that the PDF backend may decode again.`,
		"Use a font with a different PostScript name.")
	msgGlyphInkOutsideSheet = message("glyph_ink_outside_sheet",
		"Glyph ink crosses a physical page edge and can be clipped. Ink spans {axis} {start} to {end} on a sheet spanning 0 to {limit}.", "")
	msgGlyphInkOutsideArea = message("glyph_ink_outside_area",
		"Glyph ink exceeds the available text area. Its {axis} bounds span {start} to {end}, with {lower} to {upper} available.", "")
	msgTextLayoutOutsideArea = message("text_layout_outside_area",
		"Text layout exceeds the available text area. Its {axis} bounds span {start} to {end}, with {lower} to {upper} available.", "")
	msgTextExceedsWrapWidth  = message("text_exceeds_wrap_width", "Text exceeds the configured wrap width.", "")
	msgDestinationRenamed    = message("destination_renamed", `Original destination "{original}" is now "{replacement}".`, "")
	msgFieldRenamed          = message("field_renamed", `Original field "{original}" is now "{replacement}".`, "")
	msgPageTreeCountMismatch = message("page_tree_count_mismatch",
		"Page-tree Count disagrees with {leaves, plural, one {# leaf} other {# leaves}}.", "")
	msgPageTreeNodeType           = message("page_tree_node_type", "Page-tree node {object} has no supported Type.", "")
	msgPageTreeObjectMissing      = message("page_tree_object_missing", "Page-tree object {object} is missing or empty.", "")
	msgSiteOmitted                = message("site_omitted", "{site} is omitted.", "")
	msgCatalogEntryRemoved        = message("catalog_entry_removed", "{key} will be removed from the output catalog.", "")
	msgSelectedRangeOutsideSource = message("selected_range_outside_source",
		"Selected range [{first},{last}] is outside the source's {pages, plural, one {# page} other {# pages}}.", "")
	msgSourceBytesChanged               = message("source_bytes_changed", `The source file "{path}" changed after inspection.`, "")
	msgUndefinedRetainedSourceReference = message("undefined_retained_source_reference",
		"A retained source reference points to undefined PDF object {object} {generation}.", "")
	msgUndefinedNavigationReference = message("undefined_navigation_reference",
		"The navigation binding references undefined PDF object {object} {generation}.", "")
	msgDictionaryKeyHashEscape = message("dictionary_key_hash_escape",
		`Unsupported literal-hash dictionary key "{key}"; upstream would change its identity.`, "")
	msgOptionalContentVersion = message("optional_content_version",
		"The source has effective PDF version {effective}. These visibility controls require PDF {minimum} or later for composition.",
		"Deliver the original separately.")
	msgOptionalContentDefault = message("optional_content_default",
		`The default policy refuses visibility layers. This source qualifies for the plan setting "optional_content": "{option}".`,
		"Deliver the original separately if its visibility controls must be preserved.")
	msgUndefinedDiscardedTrailerInfoReference = message("undefined_discarded_trailer_info_reference",
		"A reference reached from the repeated trailer Info entries points to undefined PDF object {object} {generation}.", "")
	msgOptionalContentGroupName = message("optional_content_group_name", `Original visibility group "{name}".`, "")
	msgOutlineLeafOmittedPage   = message("navigation_outline_omitted_page",
		"The targetless outline leaf was omitted. Target original source page {page} is not retained.", "")
	msgOutlineLeafOmitted     = message("navigation_outline_omitted", "The targetless outline leaf was omitted.", "")
	msgDestinationOmittedPage = message("navigation_destination_omitted_page",
		`Destination definition "{name}" was omitted. Target original source page {page} is not retained.`, "")
	msgDestinationOmitted = message("navigation_destination_omitted", `Destination definition "{name}" was omitted.`, "")
	msgActionRemovedPage  = message("navigation_action_removed_page",
		"The action edge was removed with its dependent Next subtree; invalid local target at source object {object} {generation} {path}. Target original source page {page} is not retained.", "")
	msgActionRemoved = message("navigation_action_removed",
		"The action edge and dependent Next subtree were removed; the invalid local target is source object {object} {generation} {path}.", "")
	msgBindingRemovedPage = message("navigation_binding_removed_page",
		"The source navigation binding was removed. Target original source page {page} is not retained.", "")
	msgBindingRemoved       = message("navigation_binding_removed", "The source navigation binding was removed.", "")
	msgDestinationCollision = message("predicted_destination_collision",
		`Original destination "{name}" collides; no actual replacement name is predicted.`, "")
	msgStructureDiscardEntries = message("structure_discard_entries",
		"Detached {entries, plural, one {# structure claim or ownership entry} other {# structure claims or ownership entries}}; page and Form streams are unchanged.", "")
	msgOrphanStructureEntries = message("orphan_structure_entries",
		"Detached {entries, plural, one {# claim or ownership entry} other {# claims or ownership entries}} without changing page or Form streams.", "")
	msgStaleStructureIndex = message("stale_structure_index",
		"Key {key}, target {target}: no source object claims this key; forward hierarchy and all live reverse bindings were validated.", "")
	msgDerivedStructureIDs = message("derived_structure_ids",
		"Indexed {ids, plural, one {# existing structure ID} other {# existing structure IDs}}; no ID or content was invented.", "")
	msgURIBaseInspection = message("uri_base_evidence_inspection",
		"Inspection found a retained relative action. URI Base at source object {object} {generation} {path} is omitted.", "")
	msgURIBaseAssembly = message("uri_base_evidence_assembly",
		"Assembly found a retained relative action. URI Base at source object {object} {generation} {path} is omitted.", "")
	msgRelativeActionInspection     = message("relative_action_evidence_inspection", "Inspection found a retained relative {kind} action.", "")
	msgRelativeActionAssembly       = message("relative_action_evidence_assembly", "Assembly found a retained relative {kind} action.", "")
	msgRelativeActionKeysInspection = message("relative_action_keys_evidence_inspection",
		"Inspection found a retained relative {kind} action. The file specification uses {keys} for relative paths.", "")
	msgRelativeActionKeysAssembly = message("relative_action_keys_evidence_assembly",
		"Assembly found a retained relative {kind} action. The file specification uses {keys} for relative paths.", "")
	msgMissingMarkedContentProperty = message("missing_marked_content_property",
		`The marked-content operator requires property "{name}" in its resource scope.`, "")
	msgMissingFontResource  = message("missing_font_resource", `The Tf operator requires font "{name}" in its resource scope.`, "")
	msgOptionalWrapperShape = message("optional_wrapper_shape",
		`Operator "{operator}" at decoded byte {offset} violates the single outer optional-content wrapper profile.`, "")
	msgOptionalWrapperDefault = message("optional_wrapper_default",
		`The undeclared page wrapper qualifies for removal with the plan setting "optional_content": "{option}". The default policy refuses it.`, "")
	msgSourceEmphasisNormalized = message("source_emphasis_normalized",
		"The explicit {role} emphasis role becomes a generic span. Visible bold or italic painting stays the same.", "")
)

// ProvedZeroOffsetDiscardHint explains the preserve refusal and the packet policy choice.
var ProvedZeroOffsetDiscardHint = fixed("proved_zero_offset_discard_hint",
	"A structure index refers to an unwritten object.",
	`Use a v11 plan with "structure": "discard" only if untagged output for the whole packet is acceptable.`)

// optionalWrapperPrelude holds one whole message per failed prelude condition.
var optionalWrapperPrelude = map[OptionalWrapperPreludeReason]*Message{}

func init() {
	const base = `The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}.`
	for _, r := range []struct {
		reason OptionalWrapperPreludeReason
		id     string
		extra  string
	}{
		{OptionalPreludeOperator, "optional_wrapper_prelude", ""},
		{OptionalPreludeNonidentity, "optional_wrapper_prelude_nonidentity", " The matrix must be an exact identity."},
		{OptionalPreludeOrder, "optional_wrapper_prelude_order", " Each prelude operator can appear once, with the matrix before the graphics state."},
		{OptionalPreludeStateUnresolved, "optional_wrapper_prelude_state_unresolved", " The graphics-state resource could not be resolved in the effective page resources."},
		{OptionalPreludeStateIneligible, "optional_wrapper_prelude_state_ineligible", " The graphics-state resource must be a dictionary."},
		{OptionalPreludeStateExtraEntry, "optional_wrapper_prelude_state_extra_entry", " The graphics state contains an entry other than /RI or /Type."},
		{OptionalPreludeStateNullEntry, "optional_wrapper_prelude_state_null_entry", " The graphics state contains an explicit null entry."},
		{OptionalPreludeStateInvalidType, "optional_wrapper_prelude_state_type", " The graphics state's /Type must be /ExtGState when supplied."},
		{OptionalPreludeStateInvalidIntent, "optional_wrapper_prelude_state_intent", " The graphics state requires a valid /RI rendering intent."},
	} {
		optionalWrapperPrelude[r.reason] = message(r.id, base+r.extra, "")
	}
	optionalWrapperPrelude[OptionalPreludeAllowed] = optionalWrapperPrelude[OptionalPreludeOperator]
}

// DestinationWithoutPageTarget reports a destination definition without a page target.
func DestinationWithoutPageTarget(name string) Explanation {
	return msgDestinationWithoutPageTarget.say(Text("name", name))
}

// OutputPageCount reports a written page count that differs from the plan.
func OutputPageCount(expected, actual int64) Explanation {
	return msgOutputPageCount.say(Count("expected", expected), Count("actual", actual))
}

// FittingDestinationTarget identifies the original target behind an edited binding.
func FittingDestinationTarget(page, object, generation int64) Explanation {
	return msgFittingDestinationTarget.say(Number("page", page), Number("object", object), Number("generation", generation))
}

// FontNameHashEscape reports a PostScript name the backend may decode twice.
func FontNameHashEscape(name string) Explanation {
	return msgFontNameHashEscape.say(Text("name", name))
}

// AllowedGlyphInkOutsideSheet reports ink clipped by a physical sheet edge.
func AllowedGlyphInkOutsideSheet(axis string, start, end, limit float64) Explanation {
	return msgGlyphInkOutsideSheet.say(Text("axis", axis), Length("start", start), Length("end", end), Length("limit", limit))
}

// AllowedGlyphInkOutsideArea reports glyph ink beyond the available text area.
func AllowedGlyphInkOutsideArea(axis string, start, end, lower, upper float64) Explanation {
	return msgGlyphInkOutsideArea.say(Text("axis", axis), Length("start", start), Length("end", end), Length("lower", lower), Length("upper", upper))
}

// AllowedTextLayoutOutsideArea reports text layout beyond the available text area.
func AllowedTextLayoutOutsideArea(axis string, start, end, lower, upper float64) Explanation {
	return msgTextLayoutOutsideArea.say(Text("axis", axis), Length("start", start), Length("end", end), Length("lower", lower), Length("upper", upper))
}

// AllowedTextExceedsWrapWidth reports a line wider than its wrap box; the
// measurement is technical detail.
func AllowedTextExceedsWrapWidth(measurement string) Explanation {
	e := msgTextExceedsWrapWidth.say()
	e.detail = measurement
	return e
}

// DestinationRenamed reports an actual destination rename.
func DestinationRenamed(original, replacement string) Explanation {
	return msgDestinationRenamed.say(Text("original", original), Text("replacement", replacement))
}

// FieldRenamed reports an actual form-field rename.
func FieldRenamed(original, replacement string) Explanation {
	return msgFieldRenamed.say(Text("original", original), Text("replacement", replacement))
}

// PageTreeCountMismatch reports a page-tree Count that disagrees with its leaves.
func PageTreeCountMismatch(leaves int64) Explanation {
	return msgPageTreeCountMismatch.say(Count("leaves", leaves))
}

// PageTreeNodeType reports a page-tree node without a supported Type.
func PageTreeNodeType(object string) Explanation {
	return msgPageTreeNodeType.say(Text("object", object))
}

// PageTreeObjectMissing reports a missing or empty page-tree object.
func PageTreeObjectMissing(object string) Explanation {
	return msgPageTreeObjectMissing.say(Text("object", object))
}

// SiteOmitted reports an original site omitted by output policy.
func SiteOmitted(site string) Explanation { return msgSiteOmitted.say(Text("site", site)) }

// CatalogEntryRemoved reports a catalog entry removed from the output.
func CatalogEntryRemoved(key string) Explanation { return msgCatalogEntryRemoved.say(Text("key", key)) }

// SelectedRangeOutsideSource reports a selection beyond the source's pages.
func SelectedRangeOutsideSource(first, last, pages int64) Explanation {
	return msgSelectedRangeOutsideSource.say(Number("first", first), Number("last", last), Count("pages", pages))
}

// SourceBytesChanged reports a source that changed after inspection.
func SourceBytesChanged(path string) Explanation {
	return msgSourceBytesChanged.say(Text("path", path))
}

// UndefinedRetainedSourceReference explains an unbound edge in the composed source graph.
func UndefinedRetainedSourceReference(object, generation int64) Explanation {
	return msgUndefinedRetainedSourceReference.say(Number("object", object), Number("generation", generation))
}

// UndefinedNavigationReference explains an unresolved enclosing navigation edge.
func UndefinedNavigationReference(object, generation int64) Explanation {
	return msgUndefinedNavigationReference.say(Number("object", object), Number("generation", generation))
}

// DictionaryKeyHashEscape reports a dictionary key whose identity upstream would change.
func DictionaryKeyHashEscape(key string) Explanation {
	return msgDictionaryKeyHashEscape.say(Text("key", key))
}

// OptionalContentVersionRefused explains the effective-version floor for active layer controls.
func OptionalContentVersionRefused(effective, minimum string) Explanation {
	return msgOptionalContentVersion.say(Text("effective", effective), Text("minimum", minimum))
}

// OptionalContentDefaultRefusal describes the guarded plan option after proof.
func OptionalContentDefaultRefusal(option string) Explanation {
	return msgOptionalContentDefault.say(Text("option", option))
}

// UndefinedDiscardedTrailerInfoReference identifies an unbound original Info edge.
func UndefinedDiscardedTrailerInfoReference(object, generation int64) Explanation {
	return msgUndefinedDiscardedTrailerInfoReference.say(Number("object", object), Number("generation", generation))
}

// OptionalContentGroupName identifies the original group in the warning.
func OptionalContentGroupName(name string) Explanation {
	return msgOptionalContentGroupName.say(Text("name", name))
}

// NavigationEvidence records a complete explanation and all original binding facts.
func NavigationEvidence(name string, targetObject, targetGeneration int64, targetPath string, targetPage int64, action, outline bool) Explanation {
	page := Number("page", targetPage)
	target := []Arg{Number("object", targetObject), Number("generation", targetGeneration), Text("path", targetPath)}
	switch {
	case outline && targetPage > 0:
		return msgOutlineLeafOmittedPage.say(page)
	case outline:
		return msgOutlineLeafOmitted.say()
	case name != "" && targetPage > 0:
		return msgDestinationOmittedPage.say(Text("name", name), page)
	case name != "":
		return msgDestinationOmitted.say(Text("name", name))
	case action && targetPage > 0:
		return msgActionRemovedPage.say(append(target, page)...)
	case action:
		return msgActionRemoved.say(target...)
	case targetPage > 0:
		return msgBindingRemovedPage.say(page)
	default:
		return msgBindingRemoved.say()
	}
}

// DestinationCollisionEvidence records the original name, not any guessed replacement.
func DestinationCollisionEvidence(name string) Explanation {
	return msgDestinationCollision.say(Text("name", name))
}

// StructureDiscardEvidence records the number of discarded ownership entries.
func StructureDiscardEvidence(entries int64) Explanation {
	return msgStructureDiscardEntries.say(Count("entries", entries))
}

// OrphanStructureEvidence records the number of orphan claims.
func OrphanStructureEvidence(entries int64) Explanation {
	return msgOrphanStructureEntries.say(Count("entries", entries))
}

// StaleStructureIndexEvidence records the original key and target.
func StaleStructureIndexEvidence(key int64, target string) Explanation {
	return msgStaleStructureIndex.say(Number("key", key), Text("target", target))
}

// DerivedStructureIDsEvidence records the established ID count.
func DerivedStructureIDsEvidence(ids int64) Explanation {
	return msgDerivedStructureIDs.say(Count("ids", ids))
}

// URIBaseEvidence records the original removed base site and the stage that
// established it, as whole sentences per stage.
func URIBaseEvidence(object, generation int64, path string, assembly bool) Explanation {
	m := msgURIBaseInspection
	if assembly {
		m = msgURIBaseAssembly
	}
	return m.say(Number("object", object), Number("generation", generation), Text("path", path)).sameCause("uri_base_evidence")
}

// RelativeActionContextEvidence identifies the observed action, file
// specification slots and the stage that established them.
func RelativeActionContextEvidence(kind string, filenameKeys []string, assembly bool) Explanation {
	if len(filenameKeys) == 0 {
		m := msgRelativeActionInspection
		if assembly {
			m = msgRelativeActionAssembly
		}
		return m.say(Text("kind", kind)).sameCause("relative_action_evidence")
	}
	m := msgRelativeActionKeysInspection
	if assembly {
		m = msgRelativeActionKeysAssembly
	}
	return m.say(Text("kind", kind), Text("keys", "/"+strings.Join(filenameKeys, ", /"))).sameCause("relative_action_evidence")
}

// MissingMarkedContentProperty identifies an unresolved property in a known scope.
func MissingMarkedContentProperty(name string) Explanation {
	return msgMissingMarkedContentProperty.say(Text("name", name))
}

// MissingFontResource identifies an unresolved font selected in a known scope.
func MissingFontResource(name string) Explanation {
	return msgMissingFontResource.say(Text("name", name))
}

// OptionalWrapperPrelude renders the failed condition with the original operator address.
func OptionalWrapperPrelude(operator string, offset int64, reason OptionalWrapperPreludeReason) Explanation {
	m, ok := optionalWrapperPrelude[reason]
	if !ok {
		panic("unknown optional-content prelude reason")
	}
	return m.say(Text("operator", operator), Number("offset", offset))
}

// OptionalWrapperShape describes an operator outside the admitted outer scope.
func OptionalWrapperShape(operator string, offset int64) Explanation {
	return msgOptionalWrapperShape.say(Text("operator", operator), Number("offset", offset))
}

// OptionalWrapperDefaultRefusal names the plan setting for a proved wrapper.
func OptionalWrapperDefaultRefusal(option string) Explanation {
	return msgOptionalWrapperDefault.say(Text("option", option))
}

// SourceEmphasisNormalized identifies the role repaired during source admission.
func SourceEmphasisNormalized(role string) Explanation {
	return msgSourceEmphasisNormalized.say(Text("role", role))
}

var activeActionRemoved = message("active_action_removed",
	"A {kind} action, which can run code or launch a program, is removed from retained content.",
	"Deliver the original separately if its scripts or launch actions are needed.")

// ActiveActionRemoved explains the removal of an action that runs code.
func ActiveActionRemoved(kind string) Explanation {
	return activeActionRemoved.say(Text("kind", kind))
}

var sourceVersionRaised = message("source_version_raised",
	"The PDF declares version {declared} but uses keys of version {required}, so it is read as version {required}.",
	"")

// SourceVersionRaisedTo explains reading a source at the version its keys require.
func SourceVersionRaisedTo(declared, required string) Explanation {
	return sourceVersionRaised.say(Text("declared", declared), Text("required", required))
}
