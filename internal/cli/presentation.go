// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package cli

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"

	"github.com/resoltico/pdfconcat/internal/app"
	"github.com/resoltico/pdfconcat/internal/core/outcome"
	result "github.com/resoltico/pdfconcat/internal/wire"
)

// Summary omits parts and bounds both diagnostics and their consumer pointers.
func Summary(input app.Result) result.Result {
	return result.ProjectSummary(input.Full())
}

// JSON writes a complete JSON document and newline.
func JSON(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = w.Write(append(data, '\n'))
	return err
}

// Render writes a capped JSON document or a text summary with separate diagnostics.
func Render(w, stderr io.Writer, r app.Result, asJSON bool) error {
	return renderFinal(w, stderr, r.Full(), asJSON)
}

func renderFinal(w, stderr io.Writer, r app.Result, asJSON bool) error {
	if asJSON {
		return JSON(w, result.ProjectSummary(r))
	}
	report := r.Report
	// Errors come first: they explain the outcome the facts below describe.
	groups, diagnosticsOmitted := r.SummaryGroups()
	for _, g := range groups {
		if _, err := fmt.Fprintln(stderr, diagnosticText(g, report)); err != nil {
			return err
		}
	}
	if diagnosticsOmitted > 0 {
		if _, err := fmt.Fprintf(stderr, "%d more diagnostics; %s\n", diagnosticsOmitted, reportHint(report)); err != nil {
			return err
		}
	}
	rows, omitted := previewRows(r, report)
	lines := []string{fmt.Sprintf("%s %s", r.Command, r.Status)}
	if r.Pages != nil && r.Pages.Total != nil {
		lines = append(lines, fmt.Sprintf("Pages: %d", *r.Pages.Total))
	}
	if r.Output != nil {
		switch {
		case r.Command == string(app.Check):
			lines = append(lines, "Planned output: "+terminalSafe(r.Output.Path))
		case r.Output.Published:
			lines = append(lines, "Output: "+terminalSafe(r.Output.Path))
		default:
			lines = append(lines, "Output: "+terminalSafe(r.Output.Path)+" (not published)")
		}
	}
	lines = append(lines, rows...)
	if omitted > 0 {
		lines = append(lines, fmt.Sprintf("%d more preview rows; %s", omitted, reportHint(report)))
	}
	if report != nil {
		line := "Report: " + terminalSafe(report.Path)
		if !report.Written {
			line += " (not written)"
		}
		lines = append(lines, line)
	}
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}

// reportHint describes access to uncapped details using actual report visibility.
func reportHint(report *outcome.Report) string {
	if report == nil {
		return "use --report for full details."
	}
	if report.Written {
		return "see the saved report for uncapped processing details."
	}
	return "full report unavailable; resolve the report failure before requesting it again."
}

// diagnosticText keeps each finding group on one terminal-safe line.
func diagnosticText(g outcome.Group, report *outcome.Report) string {
	d := g.Diagnostic
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s: %s", d.Severity, d.Code, terminalSafe(d.Message))
	if d.Remedy != "" {
		fmt.Fprintf(&b, " Remedy: %s", terminalSafe(d.Remedy))
	}
	if g.Occurrences > 1 {
		fmt.Fprintf(&b, " [%d occurrences]", g.Occurrences)
	}
	if len(g.Pages) > 0 {
		fmt.Fprintf(&b, " [PDF pages %s]", rangeList(g.Pages))
	}
	if len(g.Objects) > 0 {
		fmt.Fprintf(&b, " [PDF objects %s]", rangeList(g.Objects))
	}
	if location := d.PDFLocation; location != nil {
		if location.Object > 0 {
			fmt.Fprintf(&b, " [PDF object %d]", location.Object)
		}
		if location.Page > 0 {
			fmt.Fprintf(&b, " [PDF page %d]", location.Page)
		}
		if location.Path != "" {
			fmt.Fprintf(&b, " [PDF path %s]", terminalSafe(location.Path))
		}
	}
	file := d.File
	if d.Location != nil && d.Location.File != "" {
		file = d.Location.File
	}
	if file != "" {
		fmt.Fprintf(&b, " [file %s", terminalSafe(file))
		if d.Location != nil && d.Location.Line > 0 {
			fmt.Fprintf(&b, ":%d:%d", d.Location.Line, d.Location.Column)
		}
		b.WriteByte(']')
	}
	pointer := ""
	if d.Location != nil && d.Location.Ref != "" {
		pointer = d.Location.Ref
		fmt.Fprintf(&b, " [pointer %s]", terminalSafe(pointer))
	}
	var items []string
	for _, item := range d.Items {
		if item != pointer {
			items = append(items, terminalSafe(item))
		}
	}
	if len(items) > 0 || d.ItemsOmitted > 0 {
		b.WriteString(" [items ")
		b.WriteString(strings.Join(items, ", "))
		if d.ItemsOmitted > 0 {
			if len(items) > 0 {
				b.WriteString("; ")
			}
			fmt.Fprintf(&b, "%d more; %s", d.ItemsOmitted, strings.TrimSuffix(reportHint(report), "."))
		}
		b.WriteByte(']')
	}
	if d.Detail != "" {
		fmt.Fprintf(&b, " [detail %s]", terminalSafe(d.Detail))
	}
	return b.String()
}

func rangeList(ranges [][2]int) string {
	parts := make([]string, len(ranges))
	for i, r := range ranges {
		parts[i] = strconv.Itoa(r[0])
		if r[1] != r[0] {
			parts[i] += "–" + strconv.Itoa(r[1])
		}
	}
	return strings.Join(parts, ", ")
}

// terminalSafe renders text verbatim, so paths can be copied, escaping only
// control characters and bidirectional formatting characters that could
// reorder or hide what the terminal shows.
func terminalSafe(text string) string {
	var b strings.Builder
	for _, r := range strings.ToValidUTF8(text, "\uFFFD") {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029' {
			fmt.Fprintf(&b, "\\u{%X}", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// previewRows omits facts that are not known yet: a row appears only with
// at least one known fact, and only its known facts.
func previewRows(r app.Result, report *outcome.Report) ([]string, int) {
	var rows []string
	add := func(subject string, facts ...string) {
		var known []string
		for _, fact := range facts {
			if fact != "" {
				known = append(known, fact)
			}
		}
		if len(known) > 0 {
			rows = append(rows, subject+": "+strings.Join(known, ", "))
		}
	}
	pages := func(span *[2]int64) string {
		if span == nil {
			return ""
		}
		return fmt.Sprintf("pages %d–%d", span[0], span[1])
	}
	considered := 0
	for _, section := range r.Sections {
		if len(rows) == outcome.SummaryLimit {
			break
		}
		considered++
		target := ""
		if section.TargetPage != nil {
			target = fmt.Sprintf("target page %d", *section.TargetPage)
		}
		add("Section "+terminalSafe(section.Title), target, pages(section.OutputPages))
	}
	for _, part := range r.Parts {
		if len(rows) == outcome.SummaryLimit {
			break
		}
		considered++
		switch part.Kind {
		case app.PartSource:
			selected := ""
			if part.Spans != nil {
				mapping := *part.Spans
				var spans []string
				for _, span := range mapping[:min(len(mapping), outcome.SummaryLimit)] {
					spans = append(spans, fmt.Sprintf("%d–%d", span.Source[0], span.Source[1]))
				}
				selected = "selected " + strings.Join(spans, ",")
				if len(mapping) > outcome.SummaryLimit {
					selected += fmt.Sprintf(" (%d more spans; %s)", len(mapping)-outcome.SummaryLimit, strings.TrimSuffix(reportHint(report), "."))
				}
			}
			add("Source "+terminalSafe(part.Path), selected, pages(part.OutputPages))
		case app.PartPadding:
			add("Padding before "+terminalSafe(part.BeforeItem)+" (odd start)", pages(part.OutputPages))
		case app.PartPage, app.PartDivider, app.PartContents:
			add(string(part.Kind)+" "+terminalSafe(part.Item), pages(part.OutputPages))
		}
	}
	return rows, r.PreviewRowsOmitted + len(r.Sections) + len(r.Parts) - considered
}
