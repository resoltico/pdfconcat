// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import "github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"

// actionTraits records what an action subtype can do when a viewer runs it.
type actionTraits struct {
	// runsCode: it runs a script or launches a program, so composition
	// removes it from retained content.
	runsCode bool
	// layerOpaque: its effect cannot be analysed for visibility layers.
	layerOpaque bool
	// formScript: it can change form fields without naming them.
	formScript bool
}

// actionSubtypes is the one classification of action subtypes. A subtype
// not listed, such as GoTo, URI, Named, SubmitForm or ResetForm, has none
// of these traits.
var actionSubtypes = map[types.Name]actionTraits{
	"JavaScript":       {runsCode: true, layerOpaque: true, formScript: true},
	"Launch":           {runsCode: true, layerOpaque: true},
	"ImportData":       {runsCode: true, formScript: true},
	"RichMediaExecute": {runsCode: true, layerOpaque: true},
	"Rendition":        {layerOpaque: true},
	"Movie":            {layerOpaque: true},
	"Sound":            {layerOpaque: true},
	"GoTo3DView":       {layerOpaque: true},
}

// runsCode reports an action that composition removes: a Rendition runs
// code only when it carries a JS script.
func runsCode(action types.Dict, kind types.Name) bool {
	if kind == "Rendition" {
		return action["JS"] != nil
	}
	return actionSubtypes[kind].runsCode
}
