// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// The default namespace is the PDF 1.7 vocabulary (ISO 32000-1 §14.8.4).
// Explicit namespace roles retain their namespace's own vocabulary/mappings.
var defaultRoles = strings.Fields("Document Part Art Sect Div BlockQuote Caption TOC TOCI Index NonStruct Private P H H1 H2 H3 H4 H5 H6 L LI Lbl LBody Table TR TH TD THead TBody TFoot Span Quote Note Reference BibEntry Code Link Annot Ruby RB RT RP Warichu WT WP Figure Formula Form")

func standardDefaultRole(name string) bool { return slices.Contains(defaultRoles, name) }

// readRoleMap distinguishes an omitted per-role entry from a declared null.
func readRoleMap(c context.Context, s *model.Context, raw types.Object, loc diag.PDFLocation, nulls dictionaryNullEvidence) (types.Dict, error) {
	mapping, err := s.DereferenceDict(raw)
	if err != nil {
		return nil, structureAt(err, loc)
	}
	errNullTarget := errors.New("role map target must not be null")
	if keys := nulls.keys(mapping); len(keys) > 0 {
		return nil, structureAt(errNullTarget, mapEntryLocation(loc, slices.Min(keys)))
	}
	for _, name := range slices.Sorted(maps.Keys(mapping)) {
		if err := c.Err(); err != nil {
			return nil, err
		}
		if ref, ok := mapping[name].(types.IndirectRef); ok && liveReference(s, ref) {
			target, err := s.Dereference(ref)
			if err != nil {
				return nil, structureAt(err, mapEntryLocation(loc, name))
			}
			if target == nil {
				return nil, structureAt(errNullTarget, mapEntryLocation(loc, name))
			}
		}
	}
	return mapping, nil
}

func structureRoleMaps(c context.Context, s *model.Context, root types.Dict, loc diag.PDFLocation, nulls dictionaryNullEvidence) (types.Dict, map[types.IndirectRef]types.Dict, error) {
	roles, err := defaultRoleMap(c, s, root, loc, nulls)
	if err != nil {
		return nil, nil, err
	}
	spaces, err := validateNamespaces(c, s, root, roles, loc, nulls)
	return roles, spaces, err
}

// defaultRoleMap checks declaration shape before any element can propose a repair.
func defaultRoleMap(c context.Context, s *model.Context, root types.Dict, loc diag.PDFLocation, nulls dictionaryNullEvidence) (types.Dict, error) {
	loc = structureMapLocation(root, "RoleMap", loc)
	roles, err := readRoleMap(c, s, root["RoleMap"], loc, nulls)
	if err != nil {
		return nil, err
	}
	names := slices.Sorted(maps.Keys(roles))
	for _, name := range names {
		if err := c.Err(); err != nil {
			return nil, err
		}
		raw := roles[name]
		target, err := nameValue(s, raw)
		if ref, ok := raw.(types.IndirectRef); ok && !liveReference(s, ref) || err != nil || target == "" {
			return nil, structureAt(errors.New("role map target must be a name"), mapEntryLocation(loc, name))
		}
	}
	// Check cycles even in declarations that no element uses.
	checked := map[string]bool{}
	for _, name := range names {
		path := map[string]bool{}
		for roles[name] != nil && !checked[name] {
			if err := c.Err(); err != nil {
				return nil, err
			}
			if path[name] {
				return nil, structureAt(errors.New("cyclic structure role map"), mapEntryLocation(loc, name))
			}
			path[name] = true
			target, err := nameValue(s, roles[name])
			if err != nil {
				return nil, structureAt(err, mapEntryLocation(loc, name))
			}
			name = string(target)
		}
		maps.Copy(checked, path)
	}
	return roles, nil
}

func structureMapLocation(d types.Dict, key string, loc diag.PDFLocation) diag.PDFLocation {
	loc.Path = "StructTreeRoot." + key
	if ref, ok := d[key].(types.IndirectRef); ok {
		loc.Object = ref.ObjectNumber.Value()
	}
	return loc
}

func mapEntryLocation(loc diag.PDFLocation, name string) diag.PDFLocation {
	loc.Path += fmt.Sprintf("[%q]", name)
	return loc
}

type structureBindings struct {
	roles, classes types.Dict
	spaces         map[types.IndirectRef]types.Dict
}

func (b structureBindings) validateElement(c context.Context, s *model.Context, d types.Dict, ref types.IndirectRef, normal *structureNormalization) error {
	site := sourceSite{ref: ref, path: "StructTreeRoot.K"}
	role, err := nameValue(s, d["S"])
	if err != nil {
		return structureAt(err, *site.key("S").location())
	}
	initial, err := elementNamespaceRole(d, role)
	if err != nil {
		return structureAt(err, *site.key("NS").location())
	}
	if normal != nil && d["S"] == role && d["NS"] == nil && (role == "Strong" || role == "Em") && b.roles[string(role)] == nil {
		span, err := resolveNamespaceRole(c, s, b.spaces, b.roles, namespaceRole{name: "Span"})
		if err != nil {
			return structureAt(err, *site.key("S").location())
		}
		if span.name != "Span" {
			return structureAt(errors.New("emphasis cannot be normalized because Span is remapped"), *site.key("S").location())
		}
		normal.emphasis = append(normal.emphasis, emphasisNormalization{element: d, role: role, site: site.key("S")})
	} else if _, err := resolveNamespaceRole(c, s, b.spaces, b.roles, initial); err != nil {
		return structureAt(err, *site.key("S").location())
	}
	if d["C"] == nil {
		return nil
	}
	_, err = mapAttributeClasses(s, d["C"], func(name types.Name) (types.Object, error) {
		attribute, e := s.Dereference(b.classes[string(name)])
		if e != nil {
			return nil, e
		}
		if attribute == nil {
			return nil, errors.New("structure class has no ClassMap binding: " + string(name))
		}
		return name, nil
	}, 0)
	return structureAt(err, *site.key("C").location())
}
