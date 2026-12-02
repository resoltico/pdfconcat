// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"context"
	"errors"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// Verify the grouping position from the original hierarchy, after the
// ownership walk proved the parent links and all child and reverse bindings.
func (b structureBindings) validateAsideGrouping(c context.Context, s *model.Context, aside asideNormalization) error {
	parent, err := b.resolvedStructureElementRole(c, s, aside.parent)
	if err != nil {
		return err
	}
	switch parent {
	case "Document", "Part", "Art", "Sect", "Div":
	default:
		return errors.New("aside must have an ordinary grouping parent to normalize to Div")
	}
	raw := aside.element["K"]
	value, err := structureBindingValue(s, raw)
	if err != nil {
		return err
	}
	children, ok := value.(types.Array)
	if !ok && value != nil {
		children = types.Array{raw}
	}
	if len(children) == 0 {
		return errors.New("aside must have paragraph or heading children to normalize to Div")
	}
	for _, child := range children {
		role, err := b.resolvedStructureElementRole(c, s, child)
		if err != nil {
			return err
		}
		switch role {
		case "P", "H", "H1", "H2", "H3", "H4", "H5", "H6":
		default:
			return errors.New("aside must have only paragraph or heading children to normalize to Div")
		}
	}
	return nil
}

func (b structureBindings) resolvedStructureElementRole(c context.Context, s *model.Context, raw types.Object) (string, error) {
	if _, ok := raw.(types.IndirectRef); !ok {
		return "", errors.New("aside grouping requires indirect structure elements")
	}
	value, err := structureBindingValue(s, raw)
	if err != nil {
		return "", err
	}
	d, ok := value.(types.Dict)
	if !ok || d["S"] == nil {
		return "", errors.New("aside grouping requires structure elements")
	}
	role, err := nameValue(s, d["S"])
	if err != nil {
		return "", err
	}
	initial, err := b.spaces.elementRole(d, role)
	if err != nil {
		return "", err
	}
	resolved, err := resolveNamespaceRole(c, s, b.spaces, b.roles, initial)
	return resolved.name, err
}
