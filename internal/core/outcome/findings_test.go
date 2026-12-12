// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package outcome_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/resoltico/pdfconcat/internal/core/diag"
	"github.com/resoltico/pdfconcat/internal/core/outcome"
)

func TestFullPreservesDistinctFindingsAndMergesOnlyEquivalentConsumers(t *testing.T) {
	base := diag.Report(diag.SourceViewerSettingsRemoved, diag.ViewerSettingsOmitted(), "first")
	base.File = "/source.pdf"
	base.PDFLocation = &diag.PDFLocation{Object: 1, Path: "Catalog.PageLayout"}
	equivalent := base
	equivalent.PDFLocation = &diag.PDFLocation{Object: 1, Path: "Catalog.PageLayout"}
	equivalent.Items = []string{"second", "first"}
	otherEntry := base
	otherEntry.PDFLocation = &diag.PDFLocation{Object: 1, Path: "Catalog.PageMode"}
	otherMessage := base
	otherMessage.Message = "Another disposition."
	otherDetail := base
	otherDetail.Detail = "Additional rendered evidence."
	otherFacts := base
	diag.AttachEvidence(&otherFacts, diag.DestinationCollisionEvidence("other-name"))
	otherLocation := base
	otherLocation.Location = &diag.Location{File: "/plan.json", Line: 2, Column: 3, Offset: 8, Ref: "/items/0"}
	r := outcome.New("check")
	r.Diagnostics = []diag.Diagnostic{base, equivalent, otherEntry, otherMessage, otherDetail, otherFacts, otherLocation}
	full := r.Full()
	if len(full.Diagnostics) != 4 || !reflect.DeepEqual(full.Diagnostics[0].Items, []string{"first", "second"}) {
		t.Fatalf("findings were lost or duplicated: %+v", full.Diagnostics)
	}
	if !reflect.DeepEqual(full.Full(), full) {
		t.Fatal("normalization is not idempotent")
	}
	if !reflect.DeepEqual(r.Diagnostics[0].Items, []string{"first"}) || len(r.Diagnostics) != 7 {
		t.Fatal("normalization mutated the input")
	}
}

func TestFullOrdersByOutcomePriorityAndPreservesPeerOrder(t *testing.T) {
	r := outcome.New("check")
	r.Diagnostics = []diag.Diagnostic{
		finding(diag.PlanNull, "invalid first"),
		finding(diag.SourceUnreadable, "failed first"),
		finding(diag.PlanValue, "invalid second"),
		finding(diag.SourceXfaRemoved, "warning"),
		finding(diag.ReportWriteFailed, "failed second"),
		finding(diag.Interrupted, "interrupted"),
	}
	full := r.Full()
	want := []string{"failed second", "interrupted", "failed first", "invalid first", "invalid second", "warning"}
	for i, label := range want {
		if full.Diagnostics[i].Detail != label {
			t.Fatalf("priority or peer order changed at %d: %+v", i, full.Diagnostics)
		}
	}
	if full.Status != diag.StatusInterrupted || r.Diagnostics[0].Detail != "invalid first" {
		t.Fatal("ordering changed outcome or input", full)
	}
}

func TestFindingIdentityUsesTypedFactsAndPhaseNotWording(t *testing.T) {
	first := diag.Report(diag.DestinationsRenamed, diag.DestinationRenamed("original-a", "replacement"), "first")
	first.File = "source.pdf"
	first.PDFLocation = &diag.PDFLocation{Object: 4, Path: "Names.Dests"}
	first.Identity.Phase = "assembly"
	same := first
	same.Message = "Different rendering."
	same.Detail = "Different rendered technical explanation."
	same.Items = []string{"second"}
	other := diag.Report(diag.DestinationsRenamed, diag.DestinationRenamed("original-b", "replacement"), "third")
	other.File = first.File
	other.PDFLocation = first.PDFLocation
	other.Identity.Phase = "assembly"
	other.Message = first.Message
	other.Detail = first.Detail
	phase := first
	phase.Identity.Phase = "prediction"
	r := outcome.New("build")
	r.Diagnostics = []diag.Diagnostic{first, same, other, phase}
	full := r.Full()
	if len(full.Diagnostics) != 3 || !reflect.DeepEqual(full.Diagnostics[0].Items, []string{"first", "second"}) {
		t.Fatalf("wording or typed facts controlled identity incorrectly: %+v", full.Diagnostics)
	}
}

func TestDistinctConsumersPrecedeSummaryCap(t *testing.T) {
	r := outcome.New("check")
	items := []string{"first", "second", "first", "third"}
	for range outcome.SummaryLimit {
		items = append(items, "second")
	}
	r.Diagnostics = []diag.Diagnostic{diag.Report(diag.PlanValue, diag.SourceDateEpochRange(), items...)}
	full := r.Full()
	summary, omitted := full.SummaryGroups()
	if omitted != 0 || summary[0].ItemsOmitted != 0 || !reflect.DeepEqual(summary[0].Items, []string{"first", "second", "third"}) {
		t.Fatalf("duplicate consumers reached the summary: %+v", summary)
	}
	if !reflect.DeepEqual(r.Diagnostics[0].Items, items) || len(r.Diagnostics[0].Items) <= outcome.SummaryLimit {
		t.Fatal("normalization mutated the uncapped input")
	}
}

func TestSignatureDiscardIdentityUsesCounts(t *testing.T) {
	first := diag.SignatureDiscarded(diag.SignatureDiscardCounts{Widgets: 1, DocumentTimestamps: 1})
	first.File, first.Items = "source.pdf", []string{"/items/0"}
	same := diag.SignatureDiscarded(diag.SignatureDiscardCounts{Widgets: 1, DocumentTimestamps: 1})
	same.File, same.Items = first.File, []string{"/items/1"}
	same.Detail = "Different rendering."
	other := diag.SignatureDiscarded(diag.SignatureDiscardCounts{Widgets: 1, SignatureValues: 1})
	other.File, other.Items, other.Detail = first.File, []string{"/items/2"}, first.Detail
	r := outcome.New("check")
	r.Diagnostics = []diag.Diagnostic{first, same, other}
	full := r.Full()
	if len(full.Diagnostics) != 2 || !reflect.DeepEqual(full.Diagnostics[0].Items, []string{"/items/0", "/items/1"}) ||
		!reflect.DeepEqual(full.Diagnostics[1].Items, []string{"/items/2"}) {
		t.Fatalf("signature counts did not determine finding identity: %+v", full.Diagnostics)
	}
}

// finding labels a synthetic diagnostic through its detail, which ordering ignores.
func finding(code diag.Code, label string) diag.Diagnostic {
	return diag.Report(code, diag.PDFProcessingFailure(label))
}

func TestSummaryGroupsRepeatedFindingsByCodeFileAndKind(t *testing.T) {
	occurrence := func(file string, page, object int, item string) diag.Diagnostic {
		d := diag.Report(diag.SourceURIBaseRemoved, diag.URIBaseEvidence(int64(object), 0, "Catalog.URI.Base", false), item)
		d.File, d.PDFLocation = file, &diag.PDFLocation{Page: page, Object: object}
		d.Detail = "object " + strconv.Itoa(object)
		return d
	}
	r := outcome.New("check")
	for i, page := range []int{3, 1, 2, 5} {
		r.Diagnostics = append(r.Diagnostics, occurrence("a.pdf", page, 10+i, "/items/0"))
	}
	r.Diagnostics = append(r.Diagnostics, occurrence("b.pdf", 1, 7, "/items/1"),
		diag.Report(diag.PlanValue, diag.SourceDateEpochRange(), "/a"), diag.Report(diag.PlanValue, diag.SourceDateEpochRange(), "/b"))
	full := r.Full()
	if len(full.Diagnostics) != 7 {
		t.Fatalf("full report lost occurrences: %d", len(full.Diagnostics))
	}
	groups, omitted := full.SummaryGroups()
	if omitted != 0 || len(groups) != 4 {
		t.Fatalf("groups: %+v", groups)
	}
	// Errors sort first; groups keep the order of their first occurrence.
	a := groups[2]
	if a.File != "a.pdf" || a.Occurrences != 4 || !reflect.DeepEqual(a.Pages, [][2]int{{1, 3}, {5, 5}}) ||
		!reflect.DeepEqual(a.Objects, [][2]int{{10, 13}}) || a.PDFLocation != nil || a.Detail != "" ||
		!reflect.DeepEqual(a.Items, []string{"/items/0"}) {
		t.Fatalf("grouped occurrence: %+v", a)
	}
	if b := groups[3]; b.File != "b.pdf" || b.Occurrences != 1 || b.Pages != nil || b.PDFLocation == nil || b.Detail == "" {
		t.Fatalf("single occurrence changed: %+v", b)
	}
	// Findings without a file or identity kind are never merged.
	if groups[0].Occurrences != 1 || groups[1].Occurrences != 1 {
		t.Fatalf("unattributed findings merged: %+v", groups[:2])
	}
}
