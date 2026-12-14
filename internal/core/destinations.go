// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package packet

import (
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// DestinationRole is a product publication role, independent of native identity.
type DestinationRole uint8

// Publication roles used by the native adapter.
const (
	OutputDestination DestinationRole = iota
	ReportDestination
)

// MayReplace is shared by role admission and the actual staged-file commit.
func MayReplace(role DestinationRole, overwrite, inputsKnown bool) bool {
	return overwrite && (role == OutputDestination || inputsKnown)
}

// DestinationFacts are observations supplied by the native identity adapter.
type DestinationFacts struct {
	Role                                                            DestinationRole
	Path                                                            string
	Exists, Regular, Overwrite, InputsKnown                         bool
	InvalidParent, AliasedInput, InspectionFailure, IdentityFailure string
	// Unusable is a classified path failure: refused grammar, or an existing
	// destination the adapter observed cannot be replaced.
	Unusable error
}

// CheckDestination applies product refusal rules to explicit observed facts.
func CheckDestination(f DestinationFacts) []diag.Diagnostic {
	if f.Path == "" {
		return nil
	}
	notRegular, isInput, inspection, parentInvalid := diag.OutputNotRegular, diag.OutputIsInput, diag.OutputInspectionFailed, diag.OutputParentInvalid
	if f.Role == ReportDestination {
		notRegular, isInput, inspection, parentInvalid = diag.ReportNotRegular, diag.ReportIsInput, diag.ReportInspectionFailed, diag.ReportParentInvalid
	}
	var ds []diag.Diagnostic
	add := func(code diag.Code, e diag.Explanation) {
		d := diag.Report(code, e)
		d.File = f.Path
		ds = append(ds, d)
	}
	role := diag.OutputPath
	if f.Role == ReportDestination {
		role = diag.ReportPath
	}
	switch {
	case f.Unusable != nil:
		ds = append(ds, diag.PathFailure(role, inspection, f.Unusable, f.Path))
	case f.Exists && !f.Regular:
		add(notRegular, diag.DestinationNotRegular())
	case f.InvalidParent != "":
		add(parentInvalid, diag.DestinationParentInvalid(f.InvalidParent))
	case !f.Exists && f.InspectionFailure != "":
		add(inspection, diag.PublicationInspectionFailure(f.InspectionFailure))
	case f.IdentityFailure != "":
		add(inspection, diag.DestinationIdentityUnavailable().WithDetail(f.IdentityFailure))
	case f.AliasedInput != "":
		add(isInput, diag.DestinationIsInput(f.AliasedInput))
	case f.Exists && !MayReplace(f.Role, f.Overwrite, f.InputsKnown):
		ds = append(ds, destinationExists(f.Role, f.Path, f.InputsKnown, diag.DestinationExists()))
	}
	return ds
}

// PublicationDestinationExists explains occupancy proved by atomic no-replace.
func PublicationDestinationExists(role DestinationRole, path string, inputsKnown bool) diag.Diagnostic {
	return destinationExists(role, path, inputsKnown, diag.DestinationPublishedExists())
}

func destinationExists(role DestinationRole, path string, inputsKnown bool, e diag.Explanation) diag.Diagnostic {
	code := diag.OutputExists
	if role == ReportDestination {
		code = diag.ReportExists
		if !inputsKnown {
			e = diag.ReportExistsInputsUnknown()
		}
	}
	d := diag.Report(code, e)
	d.File = path
	return d
}

// CheckReportSeparation owns the product rule after native identity observation.
func CheckReportSeparation(same bool, path string) []diag.Diagnostic {
	if !same {
		return nil
	}
	d := diag.Report(diag.ReportIsOutput, diag.ReportSameAsOutput())
	d.File = path
	return []diag.Diagnostic{d}
}
