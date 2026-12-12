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

// Paper is a named portrait paper size.
type Paper struct {
	Name string
	Size Size
}

func millimetres(width, height float64) Size { return Size{width * 72 / 25.4, height * 72 / 25.4} }

// Papers is the one table of paper names: ISO 216 A0–A10 and B0–B10, then
// US Letter, Legal and Tabloid. Names match without regard to ASCII case.
var Papers = []Paper{
	{"A0", millimetres(841, 1189)}, {"A1", millimetres(594, 841)}, {"A2", millimetres(420, 594)},
	{"A3", millimetres(297, 420)}, {"A4", millimetres(210, 297)}, {"A5", millimetres(148, 210)},
	{"A6", millimetres(105, 148)}, {"A7", millimetres(74, 105)}, {"A8", millimetres(52, 74)},
	{"A9", millimetres(37, 52)}, {"A10", millimetres(26, 37)},
	{"B0", millimetres(1000, 1414)}, {"B1", millimetres(707, 1000)}, {"B2", millimetres(500, 707)},
	{"B3", millimetres(353, 500)}, {"B4", millimetres(250, 353)}, {"B5", millimetres(176, 250)},
	{"B6", millimetres(125, 176)}, {"B7", millimetres(88, 125)}, {"B8", millimetres(62, 88)},
	{"B9", millimetres(44, 62)}, {"B10", millimetres(31, 44)},
	{"Letter", Size{612, 792}}, {"Legal", Size{612, 1008}}, {"Tabloid", Size{792, 1224}},
}

// PaperSize finds a paper name, ignoring ASCII case only so that the match
// never depends on locale or Unicode case folding.
func PaperSize(name string) (Size, bool) {
	for _, paper := range Papers {
		if asciiEqualFold(paper.Name, name) {
			return paper.Size, true
		}
	}
	return Size{}, false
}

func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		x, y := a[i], b[i]
		if 'A' <= x && x <= 'Z' {
			x += 'a' - 'A'
		}
		if 'A' <= y && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

// PaperNamesDescription lists the paper names for help and schemas.
func PaperNamesDescription() string {
	return "Paper names are portrait and match in any letter case: A0–A10, B0–B10 (ISO 216), Letter, Legal and Tabloid."
}

// PaperNamePattern is a schema pattern matching exactly the paper names in any ASCII case.
func PaperNamePattern() string {
	var b strings.Builder
	b.WriteString("^(")
	for i, paper := range Papers {
		if i > 0 {
			b.WriteByte('|')
		}
		for _, r := range paper.Name {
			if 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' {
				b.WriteString("[" + strings.ToUpper(string(r)) + strings.ToLower(string(r)) + "]")
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteString(")$")
	return b.String()
}

// ParseSize accepts portrait paper names or explicit dimensions.
func ParseSize(text string, inherit bool) (Size, error) {
	if text == "inherit" && inherit {
		return Size{}, nil
	}
	if size, ok := PaperSize(text); ok {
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
