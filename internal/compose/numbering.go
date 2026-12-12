// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package compose

import (
	"math"
	"strconv"
	"strings"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/typeset"
)

// placementError is a page-number placement fault explained by the catalog.
type placementError struct{ explanation diag.Explanation }

func (e placementError) Error() string { return "page number placement failed" }

// PageNumberLayout owns the one digit measurement used for page-number placement.
type PageNumberLayout struct {
	digits  *typeset.Digits
	numbers packet.PageNumbers
}

// NewPageNumberLayout measures the page-number font once.
func NewPageNumberLayout(font *typeset.Font, numbers packet.PageNumbers) (*PageNumberLayout, error) {
	digits, err := typeset.NewDigits(font, numbers.Size)
	if err != nil {
		return nil, err
	}
	return &PageNumberLayout{digits: digits, numbers: numbers}, nil
}

// Place measures a footer on a physical page.
func (f *PageNumberLayout) Place(size packet.Size, number int64) (*typeset.Placed, error) {
	position := string(f.numbers.Position)
	if position == "" || position == "bottom-center" {
		return bottomNumberPlacement(f.digits, size, number, f.numbers.Margin)
	}
	text := strconv.FormatInt(number, 10)
	width := float64(len(text)) * f.digits.CellWidth
	placed, err := placeOutlinedDigits(f.digits, text, width, 0)
	if err != nil {
		return nil, err
	}
	if placed.InkBounds == nil {
		return nil, placementError{diag.PageNumberWithoutGlyphs()}
	}
	ink := placed.InkBounds
	dx := (size.Width - width) / 2
	dy := f.numbers.Margin - ink.Y
	if strings.HasSuffix(position, "-left") {
		dx = f.numbers.Margin - ink.X
	} else if strings.HasSuffix(position, "-right") {
		dx = size.Width - f.numbers.Margin - ink.X - ink.Width
	}
	if strings.HasPrefix(position, "top-") {
		dy = size.Height - f.numbers.Margin - ink.Y - ink.Height
	}
	placed, err = placeOutlinedDigits(f.digits, text, width+dx, dy)
	if err != nil {
		return nil, err
	}
	if !numberFits(placed, size) {
		return nil, placementError{diag.PageNumberPositionUnfit(number, position)}
	}
	return placed, nil
}

// Check verifies that the page can contain its footer.
func (f *PageNumberLayout) Check(size packet.Size, number int64) error {
	_, err := f.Place(size, number)
	return err
}

// Font returns the font used by every footer.
func (f *PageNumberLayout) Font() *typeset.Font { return f.digits.Font }

// StrokeWidth is the white outline's physical width, including both sides.
func (f *PageNumberLayout) StrokeWidth() float64 { return numberStrokeWidth(f.digits.Size) }

func numberStrokeWidth(size float64) float64 { return min(1, size*0.08) }

func placeOutlinedDigits(digits *typeset.Digits, text string, right, baseline float64) (*typeset.Placed, error) {
	placed, err := digits.Place(text, right, baseline)
	if err != nil {
		return nil, err
	}
	if ink := placed.InkBounds; ink != nil {
		stroke := numberStrokeWidth(digits.Size)
		ink.X -= stroke / 2
		ink.Y -= stroke / 2
		ink.Width += stroke
		ink.Height += stroke
	}
	return placed, nil
}

// Union measures all footer glyphs for font resource preparation.
func (f *PageNumberLayout) Union() (*typeset.Placed, error) {
	return f.digits.Place("0123456789", 10*f.digits.CellWidth, 0)
}

// ExclusionTop returns the physical top of the footer's logical and ink envelope.
func (f *PageNumberLayout) ExclusionTop() float64 {
	radius := f.StrokeWidth() / 2
	return f.numbers.Margin - (f.digits.InkBottom - radius) + max(f.digits.Top, f.digits.InkTop+radius)
}

func bottomNumberPlacement(digits *typeset.Digits, size packet.Size, number int64, margin float64) (*typeset.Placed, error) {
	if number < 1 || math.IsNaN(margin) || math.IsInf(margin, 0) || margin < 0 {
		return nil, placementError{diag.PageNumberPlacementInvalid()}
	}
	text := strconv.FormatInt(number, 10)
	width := float64(len(text)) * digits.CellWidth
	placed, err := placeOutlinedDigits(digits, text, (size.Width+width)/2, 0)
	if err != nil {
		return nil, err
	}
	if placed.InkBounds == nil {
		return nil, placementError{diag.PageNumberWithoutGlyphs()}
	}
	unshifted := placed
	placed, err = placeOutlinedDigits(digits, text, (size.Width+width)/2, margin-placed.InkBounds.Y)
	if err != nil {
		return nil, err
	}
	if !numberFits(placed, size) {
		return nil, bottomNumberOverflow(digits, size, number, margin, unshifted, placed)
	}
	return placed, nil
}

func numberFits(placed *typeset.Placed, size packet.Size) bool {
	for _, bounds := range []*typeset.Rect{&placed.Bounds, placed.InkBounds} {
		if bounds == nil {
			continue
		}
		if !(bounds.X >= 0 && bounds.Y >= 0 && bounds.X+bounds.Width <= size.Width && bounds.Y+bounds.Height <= size.Height) {
			return false
		}
	}
	return true
}

// bottomNumberOverflow describes all failed axes after the original logical/ink guard
// refuses placement. Unshifted measurements estimate margin limits; actual
// placement validates each numerical hint.
func bottomNumberOverflow(digits *typeset.Digits, size packet.Size, number int64, margin float64, unshifted, placed *typeset.Placed) error {
	ink := placed.InkBounds
	left := math.Min(placed.Bounds.X, ink.X)
	right := math.Max(placed.Bounds.X+placed.Bounds.Width, ink.X+ink.Width)
	bottom := math.Min(placed.Bounds.Y, ink.Y)
	top := math.Max(placed.Bounds.Y+placed.Bounds.Height, ink.Y+ink.Height)
	o := diag.PageNumberOverflow{Number: number, Size: placed.Size, Margin: margin,
		Width: left < 0 || right > size.Width, Below: bottom < 0, Above: top > size.Height, SheetHeight: size.Height}
	if o.Below || o.Above {
		unshiftedBottom := math.Min(unshifted.Bounds.Y, unshifted.InkBounds.Y)
		unshiftedTop := math.Max(unshifted.Bounds.Y+unshifted.Bounds.Height, unshifted.InkBounds.Y+unshifted.InkBounds.Height)
		if height := unshiftedTop - unshiftedBottom; height > size.Height {
			o.EnvelopeHeight = height
		} else {
			minimum := unshifted.InkBounds.Y - unshiftedBottom
			maximum := size.Height - (unshiftedTop - unshifted.InkBounds.Y)
			// Advice renders lengths at two decimals, so the proposed margin is
			// rounded outward to that precision and verified by actual placement.
			proposed := math.Ceil(minimum*100) / 100
			if !o.Below {
				proposed = math.Floor(maximum*100) / 100
			}
			text := strconv.FormatInt(number, 10)
			candidate, err := placeOutlinedDigits(digits, text, (size.Width+unshifted.Bounds.Width)/2, proposed-unshifted.InkBounds.Y)
			if proposed >= minimum && proposed <= maximum && err == nil && numberFits(candidate, size) {
				o.MarginLimit = &proposed
			}
		}
	}
	return placementError{diag.PageNumberOverflowFailure(o)}
}

// Available returns the generated canvas interval left by the selected physical
// overlay, inverse transformed through proportional fitting before pagination.
func (f *PageNumberLayout) Available(canvas, physical packet.Size) (float64, float64) {
	scale, offset := 1.0, 0.0
	if canvas != physical {
		scale = math.Min(physical.Width/canvas.Width, physical.Height/canvas.Height)
		offset = (physical.Height - canvas.Height*scale) / 2
	}
	bottom, top := 0.0, canvas.Height
	if strings.HasPrefix(string(f.numbers.Position), "top-") {
		radius := f.StrokeWidth() / 2
		edge := physical.Height - f.numbers.Margin - (f.digits.InkTop + radius) + min(f.digits.Bottom, f.digits.InkBottom-radius)
		top = math.Min(top, (edge-6-offset)/scale)
	} else {
		bottom = math.Max(bottom, (f.ExclusionTop()+6-offset)/scale)
	}
	return bottom, top
}
