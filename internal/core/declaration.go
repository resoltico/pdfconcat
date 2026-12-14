// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package packet

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// Declaration is the complete authored packet, before native path resolution.
// Values and presence are independent of provenance. Admission owns a deep copy.
type Declaration struct {
	Metadata        *Metadata
	Timestamp       *int64
	Structure       StructurePolicy
	OptionalContent OptionalContentPolicy
	Signatures      SignaturePolicy
	Output, Dir     string
	Fitting         *FitPolicy
	PageNumbers     *PageNumbers
	PageDefaults    PageStyle
	Items           []Item
}

func copyValue[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
func copyStyle(s PageStyle) PageStyle { s.Background.Value = copyValue(s.Background.Value); return s }
func copyMetadata(m *Metadata) *Metadata {
	if m == nil {
		return nil
	}
	return &Metadata{Title: copyValue(m.Title), Author: copyValue(m.Author), Subject: copyValue(m.Subject), Language: copyValue(m.Language)}
}
func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
func validSize(s Size, inherit bool) bool {
	return inherit && s == (Size{}) || finite(s.Width) && finite(s.Height) && s.Width >= 1 && s.Width <= MaxSide && s.Height >= 1 && s.Height <= MaxSide
}
func validTitle(s string) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > MaxAuthoredFieldRunes {
		return false
	}
	visible := false
	for _, r := range s {
		if TitleRuneForbidden(r) {
			return false
		}
		visible = visible || !TitleRuneWhitespace(r)
	}
	return visible
}

// TitleRuneForbidden identifies controls, format characters and line separators.
func TitleRuneForbidden(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029'
}

// TitleRuneWhitespace identifies runes that cannot make a title nonempty.
func TitleRuneWhitespace(r rune) bool { return unicode.IsSpace(r) }

func validateStyle(s PageStyle) error {
	if !utf8.ValidString(s.Text.Font.Value.Path) || strings.ContainsRune(s.Text.Font.Value.Path, 0) {
		return diag.PlanFontPathInvalid().Err()
	}
	t := s.Text
	if !validSize(s.Size.Value, true) {
		return diag.PlanPageSizeInvalid().Err()
	}
	if !utf8.ValidString(t.Value.Value) || strings.ContainsRune(t.Value.Value, 0) || utf8.RuneCountInString(t.Value.Value) > MaxAuthoredFieldRunes {
		return diag.PlanTextInvalid().Err()
	}
	for _, v := range []float64{t.Size.Value, t.X.Value, t.Y.Value, t.Width.Value, t.Leading.Value} {
		if !finite(v) || math.Abs(v) > MaxSide {
			return diag.PlanTextGeometryInvalid().Err()
		}
	}
	if t.Size.Value < 1 || t.Leading.Value < 1 || t.Leading.Value > 10 || t.Width.Present && t.Width.Value < 1 {
		return diag.PlanTextSizeInvalid().Err()
	}
	if !slices.Contains(t.Anchor.Value.Values(), string(t.Anchor.Value)) || !slices.Contains(t.Align.Value.Values(), string(t.Align.Value)) || !slices.Contains(t.Wrap.Value.Values(), string(t.Wrap.Value)) || !slices.Contains(t.Overflow.Value.Values(), string(t.Overflow.Value)) {
		return diag.PlanTextStyleUnknown().Err()
	}
	return nil
}

// ValidateDeclaration validates semantic rules before traversal and clones every
// caller-owned mutable container. A shared subtree is copied with node accounting;
// an active cycle is refused before recursion. Missing identities are deterministic.
func ValidateDeclaration(d Declaration) (Declaration, []diag.Diagnostic) {
	fail := func(code diag.Code, e diag.Explanation, ref string) (Declaration, []diag.Diagnostic) {
		return Declaration{}, []diag.Diagnostic{diag.Report(code, e, ref)}
	}
	if d.Metadata != nil {
		if err := ValidateMetadata(*d.Metadata); err != nil {
			return fail(diag.PlanValue, diag.Cause(err), "metadata")
		}
	}
	for _, path := range []string{d.Output, d.Dir} {
		if !utf8.ValidString(path) || strings.ContainsRune(path, 0) {
			return fail(diag.PathInvalid, diag.PlanPathsInvalid(), "paths")
		}
	}
	d.Metadata = copyMetadata(d.Metadata)
	d.Timestamp = copyValue(d.Timestamp)
	if d.Timestamp != nil && (*d.Timestamp < 0 || *d.Timestamp > MaxTimestamp) {
		return fail(diag.PlanValue, diag.PlanTimestampOutOfRange(), "timestamp")
	}
	if d.Structure == "" {
		d.Structure = StructurePreserve
	}
	if d.Structure != StructurePreserve && d.Structure != StructureDiscard {
		return fail(diag.PlanValue, diag.PlanStructurePolicyInvalid(), "structure")
	}
	if d.Signatures == "" {
		d.Signatures = SignaturesRefuse
	}
	if !slices.Contains(d.Signatures.Values(), string(d.Signatures)) {
		return fail(diag.PlanValue, diag.PlanSignaturePolicyInvalid(), SignaturePolicyMember)
	}
	if d.OptionalContent == "" {
		d.OptionalContent = OptionalContentRefuse
	}
	if !slices.Contains(d.OptionalContent.Values(), string(d.OptionalContent)) {
		return fail(diag.PlanValue, diag.PlanOptionalContentPolicyInvalid(), "optional_content")
	}
	if d.Fitting != nil {
		policy, err := d.Fitting.Normalize()
		if err != nil {
			return fail(diag.PlanValue, diag.Cause(err), "fitting")
		}
		d.Fitting = &policy
	}
	d.PageDefaults = copyStyle(d.PageDefaults.Over(Defaults()))
	if err := validateStyle(d.PageDefaults); err != nil {
		return fail(diag.PlanValue, diag.Cause(err), "page_defaults")
	}
	if d.PageNumbers != nil {
		n := *d.PageNumbers
		n.Kinds = slices.Clone(n.Kinds)

		if n.Mode != "physical" && n.Mode != "consecutive" || n.Start < 1 || n.Start > MaxPageIndex || !finite(n.Size) || n.Size < 1 || n.Size > MaxSide || !finite(n.Margin) || n.Margin < 0 || n.Margin > MaxSide {
			return fail(diag.PlanValue, diag.PlanPageNumbersInvalid(), "page_numbers")
		}
		switch n.Position {
		case "top-left", "top-center", "top-right", "bottom-left", "bottom-center", "bottom-right":
		default:
			return fail(diag.PlanValue, diag.PlanPageNumberPositionUnknown(), "page_numbers")
		}
		kinds := map[PartKind]bool{}
		for _, kind := range n.Kinds {
			if kind != PartSource && kind != PartPage && kind != PartDivider && kind != PartContents || kinds[kind] {
				return fail(diag.PlanValue, diag.PlanPageNumberKindInvalid(), "page_numbers")
			}
			kinds[kind] = true
		}
		d.PageNumbers = &n
	}
	nodes, generated, pairs, contents, sections := 0, 0, 0, 0, 0
	active := map[Item]bool{}
	refs := map[string]bool{}
	var problem []diag.Diagnostic
	refuse := func(code diag.Code, e diag.Explanation, ref string) {
		if problem == nil {
			problem = []diag.Diagnostic{diag.Report(code, e, ref)}
		}
	}
	textBytes := 0
	chargeText := func(text, ref string) {
		if len(text) > MaxAuthoredTextBytes-textBytes {
			refuse(diag.PlanLimit, diag.PlanAuthoredTextLimit(), ref)
			return
		}
		textBytes += len(text)
	}
	chargeText(d.PageDefaults.Text.Value.Value, "page_defaults")
	if d.Metadata != nil {
		for _, value := range []*string{d.Metadata.Title, d.Metadata.Author, d.Metadata.Subject, d.Metadata.Language} {
			if value != nil {
				chargeText(*value, "metadata")
			}
		}
	}
	var walk func([]Item, int, string) []Item
	walk = func(items []Item, depth int, parent string) []Item {
		if depth > MaxNesting {
			refuse(diag.PlanLimit, diag.PlanGroupNestingLimit(), parent)
			return nil
		}
		if len(items) == 0 {
			refuse(diag.PlanValue, diag.PlanItemsEmpty(), parent)
			return nil
		}
		result := make([]Item, 0, len(items))
		for index, item := range items {
			if problem != nil {
				break
			}
			nodes++
			if nodes > MaxEntries {
				refuse(diag.PlanLimit, diag.PlanItemCountLimit(), parent)
				break
			}
			ref := fmt.Sprintf("%s/%d", parent, index)
			if item == nil {
				refuse(diag.PlanItemShape, diag.PlanItemShapeInvalid(), ref)
				break
			}
			switch v := item.(type) {
			case *SourceItem:
				if v == nil {
					refuse(diag.PlanItemShape, diag.PlanItemShapeInvalid(), ref)
					continue
				}
			case *PageItem:
				if v == nil {
					refuse(diag.PlanItemShape, diag.PlanItemShapeInvalid(), ref)
					continue
				}
			case *ContentsItem:
				if v == nil {
					refuse(diag.PlanItemShape, diag.PlanItemShapeInvalid(), ref)
					continue
				}
			case *GroupItem:
				if v == nil {
					refuse(diag.PlanItemShape, diag.PlanItemShapeInvalid(), ref)
					continue
				}
			default:
				refuse(diag.PlanItemShape, diag.PlanItemShapeInvalid(), ref)
				continue
			}
			if active[item] {
				refuse(diag.PlanValue, diag.PlanItemCycle(), ref)
				break
			}
			if supplied := item.itemRef(); supplied != "" {
				ref = supplied
			}
			if !utf8.ValidString(ref) || strings.ContainsRune(ref, 0) || refs[ref] {
				refuse(diag.PlanValue, diag.PlanItemIdentityInvalid(), ref)
				break
			}
			refs[ref] = true
			active[item] = true
			switch v := item.(type) {
			case *SourceItem:
				c := *v
				c.Ref = ref
				c.Numbering = copyValue(v.Numbering)
				c.Selection = slices.Clone(v.Selection)
				if c.Selection != nil && len(c.Selection) == 0 {
					refuse(diag.PlanValue, diag.PlanSourcePagesEmpty(), ref)
				}
				if c.Path == "" || !utf8.ValidString(c.Path) || strings.ContainsRune(c.Path, 0) {
					refuse(diag.PathInvalid, diag.PlanSourcePathInvalid(), ref)
				}
				previous := 0
				for _, r := range c.Selection {
					pairs++
					if r.First < 1 || r.Last < r.First || r.First <= previous {
						refuse(diag.PlanValue, diag.PlanSourceRangesInvalid(), ref)
					}
					previous = r.Last
				}
				normalized := make([]PageRange, 0, len(c.Selection))
				for _, span := range c.Selection {
					if len(normalized) > 0 && normalized[len(normalized)-1].Last < math.MaxInt && span.First == normalized[len(normalized)-1].Last+1 {
						normalized[len(normalized)-1].Last = span.Last
					} else {
						normalized = append(normalized, span)
					}
				}
				if c.Selection != nil {
					c.Selection = normalized
				}
				if pairs > MaxSelectionPairs {
					refuse(diag.PlanLimit, diag.PlanSelectionPairLimit(), ref)
				}
				result = append(result, &c)
			case *PageItem:
				c := *v
				c.Ref = ref
				c.Numbering = copyValue(v.Numbering)
				c.Style = copyStyle(v.Style)
				if c.Style.Text.Value.Present {
					chargeText(c.Style.Text.Value.Value, ref)
				}
				if c.Count > MaxGeneratedPages {
					refuse(diag.PlanLimit, diag.PlanGeneratedCountLimit(), ref)
					break
				}
				generated += c.Count
				if c.Count < 1 {
					refuse(diag.PlanValue, diag.PlanGeneratedCountInvalid(), ref)
				}
				if err := validateStyle(c.Style.Over(d.PageDefaults)); err != nil {
					refuse(diag.PlanValue, diag.Cause(err), ref)
				}
				result = append(result, &c)
			case *ContentsItem:
				c := *v
				c.Ref = ref
				c.Numbering = copyValue(v.Numbering)
				contents++
				chargeText(c.Title, ref)
				if c.Title == "" && !c.TitlePresent {
					c.Title = "Contents"
				}
				if !validTitle(c.Title) || !validSize(c.Size, true) || contents > 1 {
					refuse(diag.PlanValue, diag.PlanContentsInvalid(), ref)
				}
				result = append(result, &c)
			case *GroupItem:
				c := *v
				c.Ref = ref
				c.Numbering = copyValue(v.Numbering)
				if !utf8.ValidString(c.Dir) || strings.ContainsRune(c.Dir, 0) {
					refuse(diag.PathInvalid, diag.PlanDirectoryInvalid(), ref)
				}
				if c.StartOn != "" && c.StartOn != "any" && c.StartOn != "odd" {
					refuse(diag.PlanValue, diag.PlanGroupStartInvalid(), ref)
				}
				if c.Title != "" || c.TitlePresent {
					chargeText(c.Title, ref)
					sections++
					if !validTitle(c.Title) {
						refuse(diag.PlanValue, diag.PlanSectionTitleInvalid(), ref)
					}
				}
				if c.Divider != nil {
					derived := dividerRef(c.Ref)
					if refs[derived] {
						refuse(diag.PlanValue, diag.PlanDerivedIdentityCollision(), derived)
					}
					refs[derived] = true
					if c.Divider.Text.Value.Present {
						refuse(diag.PlanValue, diag.PlanDividerTextSupplied(), ref)
					}
					style := copyStyle(*c.Divider)
					c.Divider = &style
					generated++
					if c.Title == "" && !c.TitlePresent {
						refuse(diag.PlanValue, diag.PlanDividerUntitled(), ref)
					}
					if err := validateStyle(style.Over(d.PageDefaults)); err != nil {
						refuse(diag.PlanValue, diag.Cause(err), ref)
					}
				}
				c.Items = walk(v.Items, depth+1, ref)
				result = append(result, &c)
			}
			delete(active, item)
			if generated > MaxGeneratedPages || generated < 0 {
				refuse(diag.PlanLimit, diag.PlanGeneratedPageLimit(), ref)
			}
		}
		return result
	}
	d.Items = walk(d.Items, 0, "item")
	if contents > 0 && sections == 0 {
		refuse(diag.PlanValue, diag.PlanContentsUntitled(), "items")
	}
	if problem != nil {
		return Declaration{}, problem
	}
	return d, nil
}

// PlanOverrides supplies execution values after full authored validation.
type PlanOverrides struct {
	Output            string
	Fitting           *FitPolicy
	TimestampFallback *int64
}

// AdmitDeclaration is the production plan constructor. It validates and owns
// the authored declaration before applying any execution options or deriving
// the immutable traversal.
func AdmitDeclaration(input Declaration, overrides ...PlanOverrides) (Plan, []diag.Diagnostic) {
	d, ds := ValidateDeclaration(input)
	if len(ds) > 0 {
		return Plan{}, ds
	}
	for _, config := range overrides {
		if config.Output != "" {
			if !utf8.ValidString(config.Output) || strings.ContainsRune(config.Output, 0) {
				return Plan{}, []diag.Diagnostic{diag.Report(diag.PathInvalid, diag.PlanPathsInvalid(), "paths")}
			}
			d.Output = config.Output
		}
		if config.Fitting != nil {
			policy, err := config.Fitting.Normalize()
			if err != nil {
				return Plan{}, []diag.Diagnostic{diag.Report(diag.PlanValue, diag.Cause(err), "fitting")}
			}
			d.Fitting = &policy
		}
		if d.Timestamp == nil && config.TimestampFallback != nil {
			if timestamp := *config.TimestampFallback; timestamp < 0 || timestamp > MaxTimestamp {
				return Plan{}, []diag.Diagnostic{diag.Report(diag.PlanValue, diag.PlanTimestampOutOfRange(), "timestamp")}
			}
			d.Timestamp = copyValue(config.TimestampFallback)
		}
		if d.Metadata == nil {
			d.Metadata = &Metadata{}
		}
	}
	return preparePlan(d), nil
}

func preparePlan(d Declaration) Plan {
	p := newPlan(d.Output, d.Fitting, d.PageNumbers, d.PageDefaults, d.Items)
	p.metadata = copyMetadata(d.Metadata)
	p.timestamp = copyValue(d.Timestamp)
	p.structure = d.Structure
	p.optionalContent = d.OptionalContent
	p.signatures = d.Signatures
	p.declaration = &d
	return p
}

func cloneItems(items []Item) []Item {
	result := make([]Item, len(items))
	for index, item := range items {
		switch v := item.(type) {
		case *SourceItem:
			c := *v
			c.Numbering = copyValue(v.Numbering)
			c.Selection = slices.Clone(v.Selection)
			result[index] = &c
		case *PageItem:
			c := *v
			c.Numbering = copyValue(v.Numbering)
			c.Style = copyStyle(v.Style)
			result[index] = &c
		case *ContentsItem:
			c := *v
			c.Numbering = copyValue(v.Numbering)
			result[index] = &c
		case *GroupItem:
			c := *v
			c.Numbering = copyValue(v.Numbering)
			if v.Divider != nil {
				s := copyStyle(*v.Divider)
				c.Divider = &s
			}
			c.Items = cloneItems(v.Items)
			result[index] = &c
		}
	}
	return result
}

func cloneDeclaration(d Declaration) Declaration {
	d.Metadata = copyMetadata(d.Metadata)
	d.Timestamp = copyValue(d.Timestamp)
	d.Fitting = copyValue(d.Fitting)
	d.PageDefaults = copyStyle(d.PageDefaults)
	if d.PageNumbers != nil {
		n := *d.PageNumbers
		n.Kinds = slices.Clone(n.Kinds)
		d.PageNumbers = &n
	}
	d.Items = cloneItems(d.Items)
	return d
}
