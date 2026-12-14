// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

// Package outcome defines complete factual execution outcomes.
package outcome

import (
	"slices"

	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// Output records publication separately from trailing errors.
type Output struct {
	Path      string
	Published bool
	SHA256    string
	Bytes     *int64
}

// Pages keeps counts null until the corresponding facts are known.
type Pages struct {
	Source    *int64
	Generated *int64
	Total     *int64
}

// Report records actual report-path files.
type Report struct {
	Path    string
	Written bool
}

// Text records authored text layout and measured overflow.
type Text struct {
	Font      string
	FontSize  float64
	Bounds    [4]float64
	InkBounds *[4]float64
	Overflow  bool
}

// Span maps an inclusive original-source range to its physical output range.
type Span struct {
	Source [2]int
	Output [2]int64
}

// Section records declared identity separately from resolved navigation/ranges.
type Section struct {
	Item        string
	Title       string
	Parent      *string
	TargetPage  *int64
	OutputPages *[2]int64
}

// Part is one compact declared or resolved leaf in the complete report.
type Part struct {
	Item          string
	InputPages    *int64
	Spans         *[]Span
	Section       string
	Reason        string
	BeforeItem    string
	Kind          packet.PartKind
	Path          string
	SHA256        string
	Bytes         *int64
	Pages         *int64
	Count         int
	OutputPages   *[2]int64
	Size          *packet.Size
	OutputSize    *packet.Size
	Text          *Text
	FieldsRenamed []packet.FieldRename
	PageSizes     *[]packet.PageSizeRun
}

// Result is the complete run outcome before stdout caps.
type Result struct {
	Metadata  *packet.Metadata
	Timestamp *int64
	Structure *Structure
	Numbering *[]packet.NumberSpan

	Command     string
	Status      diag.Status
	Output      *Output
	Pages       *Pages
	Fitting     *packet.FitPolicy
	PageNumbers *packet.PageNumbers
	Diagnostics []diag.Diagnostic

	Report             *Report
	Parts              []Part
	Sections           []Section
	PreviewRowsOmitted int
}

// Structure records policy and semantic coverage, not PDF/UA certification.
type Structure struct {
	Policy   packet.StructurePolicy
	Coverage *string
}

// New starts a result with unknown facts and no diagnostics.
func New(command string) Result {
	return Result{Command: command, Status: "ok", Diagnostics: []diag.Diagnostic{}}
}

// Full normalizes diagnostics without caps and always includes report parts.
func (r Result) Full() Result {
	r.Diagnostics = coalesce(r.Diagnostics)
	r.Status = diag.Outcome(r.Diagnostics)
	if r.Parts == nil {
		r.Parts = []Part{}
	}
	if r.Sections == nil {
		r.Sections = []Section{}
	}
	return r
}

// SummaryLimit bounds diagnostic records, item references and preview rows.
const SummaryLimit = 20

// Group is one or more occurrences of a finding with the same code, file
// and identity kind. It presents the first occurrence's explanation, the
// union of consuming items, and compact ranges of the occurrences' original
// pages and objects. Location and detail stay only when every occurrence
// shares them.
type Group struct {
	diag.Diagnostic
	Occurrences    int
	Pages, Objects [][2]int
}

// SummaryGroups groups a finalized result's findings for summaries and caps
// groups and their consuming items. Full reports keep every occurrence.
func (r Result) SummaryGroups() ([]Group, int) {
	all := Groups(r.Diagnostics)
	n := min(len(all), SummaryLimit)
	groups := all[:n:n]
	for i := range groups {
		d := &groups[i].Diagnostic
		if len(d.Items) > SummaryLimit {
			d.ItemsOmitted = len(d.Items) - SummaryLimit
			d.Items = d.Items[:SummaryLimit]
		}
	}
	return groups, len(all) - n
}

// Groups combines ordered findings that share code, file and identity kind,
// keeping the order of each group's first occurrence. Findings without a
// file or identity kind, or located in the plan, stay alone.
func Groups(findings []diag.Diagnostic) []Group {
	type key struct {
		code       diag.Code
		file, kind string
	}
	var groups []Group
	index := map[key]int{}
	pages, objects := map[int][]int{}, map[int][]int{}
	for _, d := range findings {
		k := key{d.Code, d.File, d.Identity.Kind}
		// Plan-located findings point at different authored values.
		groupable := d.File != "" && d.Identity.Kind != "" && d.Location == nil && d.AuthoredRef == ""
		at, grouped := index[k]
		if !groupable || !grouped {
			at = len(groups)
			if groupable {
				index[k] = at
			}
			first := d
			first.Items = slices.Clone(d.Items)
			groups = append(groups, Group{Diagnostic: first})
		} else {
			g := &groups[at].Diagnostic
			for _, item := range d.Items {
				if !slices.Contains(g.Items, item) {
					g.Items = append(g.Items, item)
				}
			}
			if g.Detail != d.Detail {
				g.Detail = ""
			}
			if g.PDFLocation != nil && (d.PDFLocation == nil || *g.PDFLocation != *d.PDFLocation) {
				g.PDFLocation = nil
			}
		}
		groups[at].Occurrences++
		if d.PDFLocation != nil && d.PDFLocation.Page > 0 {
			pages[at] = append(pages[at], d.PDFLocation.Page)
		}
		if d.PDFLocation != nil && d.PDFLocation.Object > 0 {
			objects[at] = append(objects[at], d.PDFLocation.Object)
		}
	}
	for at := range groups {
		if groups[at].Occurrences > 1 {
			groups[at].Pages, groups[at].Objects = ranges(pages[at]), ranges(objects[at])
		}
	}
	return groups
}

// ranges compacts positive numbers into sorted inclusive ranges.
func ranges(values []int) [][2]int {
	slices.Sort(values)
	values = slices.Compact(values)
	var out [][2]int
	for _, v := range values {
		if n := len(out); n > 0 && out[n-1][1]+1 == v {
			out[n-1][1] = v
		} else {
			out = append(out, [2]int{v, v})
		}
	}
	return out
}

func coalesce(input []diag.Diagnostic) []diag.Diagnostic {
	if len(input) == 0 {
		return []diag.Diagnostic{}
	}
	output := make([]diag.Diagnostic, 0, len(input))
	type findingKey struct {
		code                        diag.Code
		file                        string
		identity                    diag.FindingIdentity
		location                    diag.Location
		pdfLocation                 diag.PDFLocation
		hasLocation, hasPDFLocation bool
	}
	groups := map[findingKey]int{}
	seen := map[findingKey]map[string]bool{}
	for _, d := range input {
		d.ItemsOmitted = 0
		if d.Severity != "warning" || d.File == "" || d.Identity.Kind == "" || d.AuthoredRef != "" {
			d.Items = distinctItems(d.Items)
			output = append(output, d)
			continue
		}
		key := findingKey{code: d.Code, file: d.File, identity: d.Identity}
		// Only these finding families carry equivalent navigation evidence
		// from occurrence inspection and actual assembly.
		observedNavigation := (d.Code == diag.SourceNavigationRemoved || d.Code == diag.SourceURIBaseRemoved || d.Code == diag.SourceRelativeActionContext ||
			d.Code == diag.SourceActiveContentRemoved) &&
			(d.Identity.Phase == "source_observation" || d.Identity.Phase == "assembly")
		if observedNavigation {
			key.identity.Phase = ""
		}
		if d.Location != nil {
			key.location = *d.Location
			key.hasLocation = true
		}
		if d.PDFLocation != nil {
			key.pdfLocation = *d.PDFLocation
			key.hasPDFLocation = true
		}
		index, exists := groups[key]
		if !exists {
			index = len(output)
			groups[key] = index
			seen[key] = map[string]bool{}
			output = append(output, d)
			output[index].Items = nil
		} else if observedNavigation && d.Identity.Phase == "assembly" && output[index].Identity.Phase != "assembly" {
			items := output[index].Items
			output[index] = d
			output[index].Items = items
		}
		for _, item := range d.Items {
			if !seen[key][item] {
				seen[key][item] = true
				output[index].Items = append(output[index].Items, item)
			}
		}
	}
	slices.SortStableFunc(output, func(a, b diag.Diagnostic) int {
		return diag.Priority(b) - diag.Priority(a)
	})
	return output
}

func distinctItems(input []string) []string {
	if len(input) < 2 {
		return slices.Clone(input)
	}
	items := make([]string, 0, len(input))
	seen := make(map[string]bool, len(input))
	for _, item := range input {
		if !seen[item] {
			seen[item] = true
			items = append(items, item)
		}
	}
	return items
}
