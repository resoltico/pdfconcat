// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

// Package packet defines the assembly domain without PDF or filesystem I/O.
package packet

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// MaxNesting bounds authored group nesting.
const MaxNesting = 64

// MaxAuthoredFieldRunes bounds each authored text, title and metadata value.
const MaxAuthoredFieldRunes = 10000

// MaxEntries bounds all authored item nodes, including groups.
const MaxEntries = 100_000

// MaxSelectionPairs bounds the aggregate authored source range pairs.
const MaxSelectionPairs = 100_000

// MaxPageIndex is the largest page index representable by the PDF backend.
const MaxPageIndex = int64(math.MaxInt)

// MaxGeneratedPages bounds both an item count and the packet total.
const MaxGeneratedPages = 100_000

// MaxAuthoredTextBytes bounds aggregate authored text independently of JSON encoding.
const MaxAuthoredTextBytes = 64 << 20

// MaxSide is the generated canvas/length limit in points.
const MaxSide = 14_400.0

// Size is a physical width and height in points.
type Size struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Color is an eight-bit sRGB triplet.
type Color struct{ R, G, B uint8 }

var decimalLength = regexp.MustCompile(`^-?([0-9]+(\.[0-9]+)?|\.[0-9]+)(pt|mm|cm|in)?$`)
var dimensions = regexp.MustCompile(`^([0-9]+(\.[0-9]+)?|\.[0-9]+)x([0-9]+(\.[0-9]+)?|\.[0-9]+)(pt|mm|cm|in)?$`)

// Length parses a decimal point length with an optional physical unit.
func Length(text string) (float64, error) {
	if !decimalLength.MatchString(text) {
		return 0, diag.PlanLengthInvalid(text).Err()
	}
	factor := 1.0
	for unit, scale := range map[string]float64{"pt": 1, "mm": 72 / 25.4, "cm": 72 / 2.54, "in": 72} {
		if strings.HasSuffix(text, unit) {
			text = strings.TrimSuffix(text, unit)
			factor = scale
			break
		}
	}
	n, err := strconv.ParseFloat(text, 64)
	n *= factor
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > MaxSide {
		return 0, diag.PlanLengthRange().Err()
	}
	return n, nil
}

// ParseSize accepts portrait paper names or explicit dimensions.
func ParseSize(text string, inherit bool) (Size, error) {
	if text == "inherit" && inherit {
		return Size{}, nil
	}
	paper := map[string]Size{
		"A3": {297 * 72 / 25.4, 420 * 72 / 25.4}, "A4": {210 * 72 / 25.4, 297 * 72 / 25.4}, "A5": {148 * 72 / 25.4, 210 * 72 / 25.4},
		"B4": {250 * 72 / 25.4, 353 * 72 / 25.4}, "B5": {176 * 72 / 25.4, 250 * 72 / 25.4},
		"Letter": {612, 792}, "Legal": {612, 1008}, "Tabloid": {792, 1224},
	}
	if size, ok := paper[text]; ok {
		return size, nil
	}
	m := dimensions.FindStringSubmatch(text)
	if m == nil {
		return Size{}, diag.PlanSizeInvalid(text).Err()
	}
	w, e1 := Length(m[1] + m[5])
	h, e2 := Length(m[3] + m[5])
	if e1 != nil || e2 != nil || w < 1 || h < 1 {
		return Size{}, diag.PlanPageSideRange().Err()
	}
	return Size{w, h}, nil
}

// ParseColor accepts RGB hex colors and optionally an absent fill.
func ParseColor(text string, none bool) (*Color, error) {
	if none && text == "none" {
		return nil, nil
	}
	if len(text) != 4 && len(text) != 7 || !strings.HasPrefix(text, "#") {
		return nil, diag.PlanColorInvalid().Err()
	}
	s := text[1:]
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	n, err := strconv.ParseUint(s, 16, 24)
	if err != nil {
		return nil, diag.PlanColorInvalid().Err()
	}
	return &Color{uint8(n >> 16), uint8(n >> 8 & 0xff), uint8(n & 0xff)}, nil
}
