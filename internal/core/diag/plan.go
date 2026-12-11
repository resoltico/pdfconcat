// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

// Plan, declaration and value-grammar messages.
var (
	// PlanFontPathInvalid reports a malformed font path.
	PlanFontPathInvalid = fixed("font_path_invalid", "A font path must be valid UTF-8 without NUL.", "")
	// PlanPageSizeInvalid reports a page size outside its grammar.
	PlanPageSizeInvalid = fixed("page_size_invalid", "A page size must be inherit or 1 to 14400 points per side.", "")
	// PlanTextInvalid reports malformed or oversized authored text.
	PlanTextInvalid = fixed("text_invalid", "Text must be valid UTF-8 without NUL and at most 10000 characters.", "")
	// PlanTextGeometryInvalid reports text geometry outside the point limits.
	PlanTextGeometryInvalid = fixed("text_geometry_invalid", "Text geometry must be finite and within the point limits.", "")
	// PlanTextSizeInvalid reports a text size, width or leading outside its range.
	PlanTextSizeInvalid = fixed("text_size_invalid", "Text size and width must be at least 1 point, and leading must be 1 to 10.", "")
	// PlanTextStyleUnknown reports an unknown text style value.
	PlanTextStyleUnknown = fixed("text_style_unknown", "A text style value is unknown.", "")
	// PlanPathsInvalid reports a malformed output or directory path.
	PlanPathsInvalid = fixed("paths_invalid", "Paths must be valid UTF-8 without NUL.", "")
	// PlanTimestampOutOfRange reports a timestamp outside the UTC range.
	PlanTimestampOutOfRange = fixed("timestamp_out_of_range", "The timestamp must be Unix seconds from 0 through 253402300799.", "")
	// PlanStructurePolicyInvalid reports an unknown structure policy.
	PlanStructurePolicyInvalid = fixed("structure_policy_invalid", "Structure must be preserve or discard.", "")
	// PlanSignaturePolicyInvalid reports an unknown signature policy.
	PlanSignaturePolicyInvalid = fixed("signature_policy_invalid", "Signatures must be refuse or discard.", "")
	// PlanOptionalContentPolicyInvalid reports an unknown optional-content policy.
	PlanOptionalContentPolicyInvalid = fixed("optional_content_policy_invalid", "Optional content must be refuse or flatten-visible-content.", "")
	// PlanPageNumbersInvalid reports an invalid page-number declaration.
	PlanPageNumbersInvalid = fixed("page_numbers_invalid", "The page-number declaration is invalid.", "")
	// PlanPageNumberPositionUnknown reports an unknown page-number position.
	PlanPageNumberPositionUnknown = fixed("page_number_position_unknown", "The page-number position is unknown.", "")
	// PlanPageNumberKindInvalid reports an invalid or repeated page-number kind.
	PlanPageNumberKindInvalid = fixed("page_number_kind_invalid", "Page-number kinds must select source, page, divider or contents, each once.", "")
	// PlanPageNumberModeInvalid reports an unknown numbering mode.
	PlanPageNumberModeInvalid = fixed("page_number_mode_invalid", "The page-number mode must be physical or consecutive.", "")
	// PlanPageNumberStartInvalid reports a start outside the page-index range.
	PlanPageNumberStartInvalid = fixed("page_number_start_invalid", "The page-number start must fit the positive page-index range.", "")
	// PlanPageNumberMarginNegative reports a negative page-number margin.
	PlanPageNumberMarginNegative = fixed("page_number_margin_negative", "The page-number margin must not be negative.", "")
	// PlanAuthoredTextLimit reports authored text over its total limit.
	PlanAuthoredTextLimit = fixed("authored_text_limit", "Authored text exceeds 64 MiB.", "")
	// PlanGroupNestingLimit reports group nesting over its limit.
	PlanGroupNestingLimit = fixed("group_nesting_limit", "Group nesting exceeds 64 levels.", "")
	// PlanItemsEmpty reports an empty item list.
	PlanItemsEmpty = fixed("items_empty", "Items must not be empty.", "")
	// PlanItemCountLimit reports too many authored items.
	PlanItemCountLimit = fixed("item_count_limit", "The plan exceeds 100000 authored items.", "")
	// PlanItemShapeInvalid reports an item of no supported shape.
	PlanItemShapeInvalid = fixed("item_shape_invalid",
		"An item must be a source item, page item, contents item or useful group; a divider requires a title.", "")
	// PlanItemCycle reports a cyclic item graph.
	PlanItemCycle = fixed("item_cycle", "The item graph contains a cycle.", "")
	// PlanItemIdentityInvalid reports missing, invalid or repeated item identities.
	PlanItemIdentityInvalid = fixed("item_identity_invalid", "Item identities must be nonempty, valid and unique.", "")
	// PlanSourcePagesEmpty reports an empty page selection.
	PlanSourcePagesEmpty = fixed("source_pages_empty", "A source pages selection must not be empty.", "")
	// PlanSourcePathInvalid reports an empty or malformed source path.
	PlanSourcePathInvalid = fixed("source_path_invalid", "A source path must be valid and nonempty.", "")
	// PlanSourceRangesInvalid reports ranges that are not ascending and disjoint.
	PlanSourceRangesInvalid = fixed("source_ranges_invalid", "Source page ranges must be positive, ascending and disjoint.", "")
	// PlanSelectionPairLimit reports too many selection pairs.
	PlanSelectionPairLimit = fixed("selection_pair_limit", "The plan exceeds 100000 source selection pairs.", "")
	// PlanGeneratedCountLimit reports a generated count over its limit.
	PlanGeneratedCountLimit = fixed("generated_count_limit", "A generated page count exceeds 100000.", "")
	// PlanGeneratedCountInvalid reports a nonpositive generated count.
	PlanGeneratedCountInvalid = fixed("generated_count_invalid", "A generated page count must be at least 1.", "")
	// PlanContentsInvalid reports an invalid or repeated contents item.
	PlanContentsInvalid = fixed("contents_invalid", "Contents requires a valid title and size, and may occur only once.", "")
	// PlanDirectoryInvalid reports a malformed group directory.
	PlanDirectoryInvalid = fixed("directory_invalid", "A directory must be valid UTF-8 without NUL.", "")
	// PlanGroupStartInvalid reports an unknown group start.
	PlanGroupStartInvalid = fixed("group_start_invalid", "A group start must be any or odd.", "")
	// PlanSectionTitleInvalid reports a section title that is not visible single-line text.
	PlanSectionTitleInvalid = fixed("section_title_invalid", "A section title must be visible single-line text without control or format characters.", "")
	// PlanDerivedIdentityCollision reports a derived identity that repeats another.
	PlanDerivedIdentityCollision = fixed("derived_identity_collision", "Authored and derived item identities must be unique.", "")
	// PlanDividerTextSupplied reports divider text that the section title supplies.
	PlanDividerTextSupplied = fixed("divider_text_supplied", "Divider text is supplied by its section title.", "")
	// PlanDividerUntitled reports a divider outside a titled section.
	PlanDividerUntitled = fixed("divider_untitled", "A divider requires a titled section.", "")
	// PlanGeneratedPageLimit reports too many generated pages.
	PlanGeneratedPageLimit = fixed("generated_page_limit", "The plan exceeds 100000 generated pages.", "")
	// PlanContentsUntitled reports contents without any titled section.
	PlanContentsUntitled = fixed("contents_untitled", "Contents requires at least one titled section.", "")
	// PlanMetadataForbiddenCharacter reports a character XMP cannot carry.
	PlanMetadataForbiddenCharacter = fixed("metadata_forbidden_character", "Metadata contains a character forbidden in XMP XML 1.0.", "")
	// PlanMetadataInvalid reports malformed or oversized metadata.
	PlanMetadataInvalid = fixed("metadata_invalid", "Metadata must be valid UTF-8 without NUL and at most 10000 characters per value.", "")
	// PlanLanguageInvalid reports a malformed language tag.
	PlanLanguageInvalid = fixed("language_invalid", "The language must be a syntactically valid BCP 47 tag with unique variants and extension singletons.", "")
	// PlanFitSourceDimensionsInvalid reports source dimensions unusable for fitting.
	PlanFitSourceDimensionsInvalid = fixed("fit_source_dimensions_invalid", "Source physical dimensions must be finite and positive.", "")
	// PlanPageNumberStartLimit reports a start beyond the page-index range.
	PlanPageNumberStartLimit = fixed("page_number_start_limit", "The page-number start exceeds the supported page-index range.", "")
	// PlanLengthRange reports a length outside the point range.
	PlanLengthRange = fixed("length_out_of_range", "A length must be within ±14400 points.", "")
	// PlanPositiveLengthRange reports a length outside its positive range.
	PlanPositiveLengthRange = fixed("positive_length_out_of_range", "A length is outside its point range; positive lengths must be at least 1 point.", "")
	// PlanPageSideRange reports a page side outside its range.
	PlanPageSideRange = fixed("page_side_out_of_range", "Each page side must be 1 to 14400 points.", "")
	// PlanColorInvalid reports a malformed colour.
	PlanColorInvalid = fixed("color_invalid", "A colour must be #RGB or #RRGGBB.", "")
	// PlanNumberRange reports a number outside the finite range.
	PlanNumberRange = fixed("number_out_of_range", "The number is outside the supported finite range.", "")

	// PlanNotAdmitted reports layout of an unadmitted plan.
	PlanNotAdmitted = fixed("plan_not_admitted", "The plan has not been admitted.", "")
	// SourceFactsUnavailable reports missing inspection facts.
	SourceFactsUnavailable = fixed("source_facts_unavailable", "Source inspection facts are unavailable.", "")
	// SourceSelectionDisagrees reports selection facts that disagree with the page count.
	SourceSelectionDisagrees = fixed("source_selection_disagrees", "Selected source ranges and page count disagree.", "")
	// SourceWithoutPages reports a source without retained pages.
	SourceWithoutPages = fixed("source_without_pages", "A source must contain at least one retained page.", "")
	// PacketPageIndexLimit reports a packet beyond the page-index range.
	PacketPageIndexLimit = fixed("packet_page_index_limit", "The packet exceeds the supported page-index range.", "")
	// SelectedPagesPageIndexLimit reports a selection beyond the page-index range.
	SelectedPagesPageIndexLimit = fixed("selected_pages_page_index_limit", "The selected source page count exceeds the supported page-index range.", "")
	// GeneratedPagesLimit reports generated pages beyond their limit.
	GeneratedPagesLimit = fixed("generated_pages_limit", "Generated pages exceed 100000, or the contents page count is unavailable.", "")
	// PageSizeUnavailable reports a generated page without a size source.
	PageSizeUnavailable = fixed("page_size_required",
		"A generated page has no page size: there is no source page to inherit from.", "Give an explicit page size or a fitting size.")
	// InheritedPageSideTooSmall reports an inherited side under 1 point.
	InheritedPageSideTooSmall = fixed("inherited_page_side_too_small",
		"An inherited generated-page side is smaller than 1 point.", "Give an explicit page size.")
	// InheritedPageTooLarge reports an inherited side over the limit.
	InheritedPageTooLarge = fixed("inherited_page_too_large", "An inherited page exceeds 14400 points.", "Give an explicit page size.")
	// OddStartPaddingUnsupported reports a page that cannot supply a padding blank.
	OddStartPaddingUnsupported = fixed("odd_start_padding_unsupported",
		"The preceding physical page cannot supply a supported odd-start blank.", "Fit the packet or omit odd alignment.")
	// SourceGeometryUnusable reports source geometry that fitting cannot decide.
	SourceGeometryUnusable = fixed("source_geometry_unusable", "The page geometry cannot be used for fitting.", "")

	// PlanTrailingData reports data after the plan object.
	PlanTrailingData = fixed("plan_trailing_data", "The plan must be one JSON object; trailing data is not allowed.", "")
	// PlanEmpty reports an empty plan document.
	PlanEmpty = fixed("plan_empty", "The plan is empty.", "Provide a JSON plan object.")
	// PlanNotJSON reports plan bytes that are not valid JSON.
	PlanNotJSON = fixed("plan_not_json", "The plan is not one valid JSON object in UTF-8.", "")
	// PlanDuplicateName reports a repeated member name.
	PlanDuplicateName = fixed("plan_duplicate_member", "A member is repeated in one object.", "")
	// PlanWrongType reports a value of the wrong JSON type.
	PlanWrongType = fixed("plan_wrong_type", "The value has the wrong JSON type.", "")
	// PlanNullValue reports a JSON null.
	PlanNullValue = fixed("plan_null", "null is not allowed.", "")
	// PlanObjectMemberExpected reports a non-member token in an object.
	PlanObjectMemberExpected = fixed("plan_member_expected", "An object member was expected.", "")
	// PlanTooLargeInput reports a plan over the size limit.
	PlanTooLargeInput  = fixed("plan_too_large", "The plan exceeds 64 MiB.", "")
	planVersionMissing = message("plan_version_missing", "The plan has no version.", "Set version to {version}.")
	// PlanItemsMissing reports a plan without items.
	PlanItemsMissing = fixed("plan_items_missing", "The required member items is missing.", "")
	// PlanContentsRepeated reports a second contents item.
	PlanContentsRepeated = fixed("plan_contents_repeated", "A packet may contain at most one contents item.", "")
	// PlanTitleLimit reports a title over its limit.
	PlanTitleLimit = fixed("plan_title_limit", "A title exceeds 10000 characters.", "")
	// PlanTitleNotSingleLine reports a title with control or format characters.
	PlanTitleNotSingleLine = fixed("plan_title_single_line", "Titles must be single-line text without control or format characters.", "")
	// PlanTitleBlank reports an empty or whitespace-only title.
	PlanTitleBlank = fixed("plan_title_blank", "A title must not be empty or whitespace-only.", "")
	// PlanTextLimit reports text over its limit.
	PlanTextLimit = fixed("plan_text_limit", "Text exceeds 10000 characters.", "")
	// PlanLeadingInvalid reports leading outside its range.
	PlanLeadingInvalid = fixed("plan_leading_invalid", "Leading must be 1 to 10.", "")
	// PlanPageIndexNotInteger reports a page index that is not a JSON integer.
	PlanPageIndexNotInteger = fixed("plan_page_index_type", "Source page indexes must be JSON integers.", "")
	// PlanPageIndexToken reports a page index that is not a positive integer token.
	PlanPageIndexToken = fixed("plan_page_index_token", "Source page indexes must use positive integer tokens.", "")
	// PlanPageIndexRange reports a page index outside the positive range.
	PlanPageIndexRange = fixed("plan_page_index_range", "A source page index is outside the supported positive range.", "")
	// PlanPageIndexZero reports a page index below 1.
	PlanPageIndexZero = fixed("plan_page_index_zero", "Source page indexes start at 1.", "")
	// PlanRangePairInvalid reports ranges that are not ascending inclusive pairs.
	PlanRangePairInvalid = fixed("plan_range_pairs", "Source page ranges must be ascending inclusive pairs.", "")
	// PlanCountNotNumber reports a count that is not a JSON number.
	PlanCountNotNumber = fixed("plan_count_type", "count must be a JSON number.", "")
	// PlanCountToken reports a count that is not an integer token.
	PlanCountToken = fixed("plan_count_token", "count must use an integer token, such as 3 (not 3.0 or 3e0).", "")
	// PlanCountLimit reports a count over its limit.
	PlanCountLimit = fixed("plan_count_limit", "count exceeds 100000.", "")
	// PlanCountZero reports a count below 1.
	PlanCountZero = fixed("plan_count_zero", "count must be at least 1.", "")
	// PlanFittingTargetMissing reports fitting without a target.
	PlanFittingTargetMissing = fixed("plan_fitting_target_missing", "Fitting requires a target member.", "")
	// PlanFontFileMissing reports a font without a file member.
	PlanFontFileMissing = fixed("plan_font_file_missing", "A font requires a file member.", "")

	planUnknownMember  = message("plan_unknown_member", `Unknown member "{name}".`, "Member names are case-sensitive.")
	planVersion        = message("plan_version_unsupported", "The plan version is not supported.", "Set version to {version}.")
	planVersionType    = message("plan_version_type", "The version must be a JSON integer.", "Set version to {version}.")
	planTypeExpected   = message("plan_type_expected", "Expected {expected}, received {received}.", "")
	planValueExpected  = message("plan_value_expected", "The value must be one of: {values}.", "")
	planLengthInvalid  = message("length_invalid", `"{text}" is not a valid length.`, "Use a decimal number with pt, mm, cm or in.")
	planSizeInvalid    = message("size_invalid", `"{text}" is not a valid page size.`, "Use a paper name or WIDTHxHEIGHT with an optional unit.")
	planFitSide        = message("fit_side_out_of_range", "Fitting requires finite page sides from 1 through {limit}.", "")
	planFitTolerance   = message("fit_tolerance_out_of_range", "The fitting tolerance must be from 0 through {limit}.", "")
	planNumberingLimit = message("page_numbering_limit", "Page numbering exceeds the limit at physical page {page}.",
		"Set page_numbers.start to at most {start} in {mode} mode.")
	planEnumUnknown = message("plan_enum_unknown", `Unknown {kind} "{value}".`, "")
)

// UnknownPlanMember reports a member not defined at its place.
func UnknownPlanMember(name string) Explanation { return planUnknownMember.say(Text("name", name)) }

// UnsupportedPlanVersion reports an unsupported plan version.
func UnsupportedPlanVersion(version int64) Explanation {
	return planVersion.say(Number("version", version))
}

// PlanVersionNotInteger reports a version that is not a JSON integer.
func PlanVersionNotInteger(version int64) Explanation {
	return planVersionType.say(Number("version", version))
}

// PlanVersionAbsent reports a plan without its version.
func PlanVersionAbsent(version int64) Explanation {
	return planVersionMissing.say(Number("version", version))
}

// PlanTypeExpected reports a JSON token of the wrong kind.
func PlanTypeExpected(expected, received string) Explanation {
	return planTypeExpected.say(Text("expected", expected), Text("received", received))
}

// PlanValueExpected lists the accepted values of an enumerated member.
func PlanValueExpected(values string) Explanation {
	return planValueExpected.say(Text("values", values))
}

// PlanLengthInvalid reports text outside the length grammar.
func PlanLengthInvalid(text string) Explanation { return planLengthInvalid.say(Text("text", text)) }

// PlanSizeInvalid reports text outside the page-size grammar.
func PlanSizeInvalid(text string) Explanation { return planSizeInvalid.say(Text("text", text)) }

// PlanFitSideOutOfRange reports a fitting side outside its range.
func PlanFitSideOutOfRange(limit float64) Explanation { return planFitSide.say(Length("limit", limit)) }

// PlanFitToleranceOutOfRange reports a fitting tolerance outside its range.
func PlanFitToleranceOutOfRange(limit float64) Explanation {
	return planFitTolerance.say(Length("limit", limit))
}

// PlanNumberingLimit reports numbering beyond the page-index range.
func PlanNumberingLimit(page, start int64, mode string) Explanation {
	return planNumberingLimit.say(Number("page", page), Number("start", start), Text("mode", mode))
}

// PlanEnumUnknown reports an unknown enumerated value of a named kind.
func PlanEnumUnknown(kind, value string) Explanation {
	return planEnumUnknown.say(Text("kind", kind), Text("value", value))
}

// Cause returns the catalog explanation an error carries. An error without
// one is unexpected evidence: it is reported generically with its text as detail.
func Cause(err error) Explanation {
	if e, ok := Explained(err); ok {
		return e
	}
	return unexplained().WithDetail(err.Error())
}

var unexplained = fixed("unexplained_failure", "An unexpected failure occurred.", "")

// Destination messages.
var (
	// DestinationNotRegular reports a destination that is not a regular file.
	DestinationNotRegular = fixed("destination_not_regular", "The destination is not a regular file.", "Choose a different path.")
	// DestinationExists reports an occupied destination without replacement authority.
	DestinationExists = fixed("destination_exists", "The destination exists.",
		"Choose a new path or use --overwrite to authorize replacement.")
	// DestinationPublishedExists reports occupancy proved at publication.
	DestinationPublishedExists = fixed("destination_published_exists", "The destination already exists.", "Choose a new path.")
	// ReportExistsInputsUnknown reports an occupied report path when the plan inputs are unknown.
	ReportExistsInputsUnknown = fixed("report_exists_inputs_unknown",
		"The report destination exists and the plan inputs are unknown.", "Choose a new report path.")
	// DestinationIdentityUnavailable reports a destination whose identity could not be established.
	DestinationIdentityUnavailable = fixed("destination_identity_unavailable", "The destination's file identity could not be established.", "")

	destinationParent = message("destination_parent_invalid", `The destination folder "{parent}" does not exist or is not a directory.`,
		"Choose an existing directory or create it.")
	destinationIsInput = message("destination_is_input", `The destination is the same file as input "{input}".`,
		"Choose a different filename or directory.")
)

// DestinationParentInvalid reports a missing or non-directory destination parent.
func DestinationParentInvalid(parent string) Explanation {
	return destinationParent.say(Text("parent", parent))
}

// DestinationIsInput reports a destination aliasing an input.
func DestinationIsInput(input string) Explanation {
	return destinationIsInput.say(Text("input", input))
}

// PlanGeneratedBeforeContentsLimit reports generated pages over the limit before contents and padding.
var PlanGeneratedBeforeContentsLimit = fixed("generated_pages_before_contents_limit",
	"The plan generates more than 100000 pages before contents and padding.", "")

// PlanItemNotObject reports an item that is not a JSON object.
var PlanItemNotObject = fixed("plan_item_not_object",
	"An item must be a source object, page object, contents object or group object.", `For example: '{"source":"source.pdf"}'.`)

// WorkingDirectoryFailure explains a working directory the host could not supply.
func WorkingDirectoryFailure(detail string) Explanation { return workingDirectory().WithDetail(detail) }

var workingDirectory = fixed("working_directory_unavailable", "Cannot determine the working directory.", "")
