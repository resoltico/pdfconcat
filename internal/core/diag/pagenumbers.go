// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

var (
	// PageNumberWithoutGlyphs reports a page number that paints nothing.
	PageNumberWithoutGlyphs = fixed("page_number_without_glyphs", "The page number has no painted glyphs.", "")
	// PageNumberPlacementInvalid reports an invalid physical footer request.
	PageNumberPlacementInvalid = fixed("page_number_placement_invalid", "The physical footer placement is invalid.", "")

	pageNumberPositionUnfit = message("page_number_position_unfit",
		"Page number {number} at {position} cannot fit its complete logical and ink bounds.",
		"Reduce page_numbers.size or margin, or use a larger page.")
	pageNumberUnfit = message("page_number_unfit",
		"Page number {number} at size {size} and margin {margin} cannot fit.", "")
	pageNumberWidth = fixed("page_number_exceeds_width", "The page number exceeds the physical page width.",
		"Reduce page_numbers.size or increase the sheet width.")
	pageNumberBelow     = fixed("page_number_below_page", "The page number extends below the physical page.", "")
	pageNumberAbove     = fixed("page_number_above_page", "The page number extends above the physical page.", "")
	pageNumberBothEdges = fixed("page_number_below_and_above_page", "The page number extends below and above the physical page.", "")
	pageNumberEnvelope  = message("page_number_envelope_too_high",
		"Its complete logical and ink envelope is {height} high, exceeding the {sheet} sheet height, so a margin change alone cannot fit it.",
		"Reduce page_numbers.size or increase the sheet height.")
	pageNumberMarginAtLeast = message("page_number_margin_at_least", "A larger margin fits the page number.",
		"Increase page_numbers.margin to at least {margin}.")
	pageNumberMarginAtMost = message("page_number_margin_at_most", "A smaller margin fits the page number.",
		"Decrease page_numbers.margin to at most {margin}.")
	pageNumberMarginIncrease = fixed("page_number_margin_increase", "A larger margin may fit the page number.",
		"Increase page_numbers.margin. If it still does not fit vertically, reduce page_numbers.size or increase the sheet height.")
	pageNumberMarginDecrease = fixed("page_number_margin_decrease", "A smaller margin may fit the page number.",
		"Decrease page_numbers.margin. If it still does not fit vertically, reduce page_numbers.size or increase the sheet height.")
	pageNumberBoundsInvalid = fixed("page_number_bounds_invalid", "The measured footer bounds or physical viewport are invalid.", "")
	pageNumberPhysicalPage  = message("page_number_physical_page", "The page number belongs to physical page {page}.", "")
)

// PageNumberPositionUnfit reports a positioned page number outside the page.
func PageNumberPositionUnfit(number int64, position string) Explanation {
	return pageNumberPositionUnfit.say(Number("number", number), Text("position", position))
}

// PageNumberOverflow holds the measured facts of a bottom page number that cannot fit.
type PageNumberOverflow struct {
	Number       int64
	Size, Margin float64
	Width        bool // crosses a vertical sheet edge
	Below, Above bool // crosses the bottom or top sheet edge
	// EnvelopeHeight is set when the whole envelope is taller than SheetHeight.
	EnvelopeHeight, SheetHeight float64
	// MarginLimit is a verified margin that fits, when one exists.
	MarginLimit *float64
}

// PageNumberOverflowFailure describes every failed axis with whole sentences.
func PageNumberOverflowFailure(o PageNumberOverflow) Explanation {
	parts := []Explanation{pageNumberUnfit.say(Number("number", o.Number), Length("size", o.Size), Length("margin", o.Margin))}
	if o.Width {
		parts = append(parts, pageNumberWidth())
	}
	switch {
	case o.Below && o.Above:
		parts = append(parts, pageNumberBothEdges())
	case o.Below:
		parts = append(parts, pageNumberBelow())
	case o.Above:
		parts = append(parts, pageNumberAbove())
	}
	switch {
	case !o.Below && !o.Above:
	case o.EnvelopeHeight > o.SheetHeight:
		parts = append(parts, pageNumberEnvelope.say(Length("height", o.EnvelopeHeight), Length("sheet", o.SheetHeight)))
	case o.MarginLimit != nil && o.Below:
		parts = append(parts, pageNumberMarginAtLeast.say(Length("margin", *o.MarginLimit)))
	case o.MarginLimit != nil:
		parts = append(parts, pageNumberMarginAtMost.say(Length("margin", *o.MarginLimit)))
	case o.Below:
		parts = append(parts, pageNumberMarginIncrease())
	default:
		parts = append(parts, pageNumberMarginDecrease())
	}
	if len(parts) == 1 {
		parts = append(parts, pageNumberBoundsInvalid())
	}
	return combine(parts...)
}

// PageNumberPhysicalPage locates a placement failure on its physical sheet.
func PageNumberPhysicalPage(page int64) Explanation {
	return pageNumberPhysicalPage.say(Number("page", page))
}
