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

// Adobe PDF Reference 1.4 §9.7.4 defines the earlier Tagged PDF vocabulary.
// PDF 1.5 added the remaining roles supported in the PDF 1.7 default namespace.
var legacyDefaultRoles = strings.Fields("Document Part Art Sect Div BlockQuote Caption TOC TOCI Index NonStruct Private P H H1 H2 H3 H4 H5 H6 L LI Lbl LBody Table TR TH TD Span Quote Note Reference BibEntry Code Link Figure Formula Form")
var addedDefaultRoles = strings.Fields("THead TBody TFoot Annot Ruby RB RT RP Warichu WT WP")

func standardDefaultRole(version model.Version, name string) bool {
	return slices.Contains(legacyDefaultRoles, name) ||
		version >= model.V15 && slices.Contains(addedDefaultRoles, name)
}

// structureBindingValue distinguishes a live null from an invalid identity
// before the backend can treat either as absent.
func structureBindingValue(s *model.Context, raw types.Object) (types.Object, error) {
	if ref, ok := raw.(types.IndirectRef); ok && !liveReference(s, ref) {
		return nil, errors.New("structure binding must refer to a live object")
	}
	return s.Dereference(raw)
}

// readRoleMap returns only the effective entries. PDF dictionary values that
// resolve to null have the same meaning as an omitted entry.
func readRoleMap(c context.Context, s *model.Context, raw types.Object, loc diag.PDFLocation) (types.Dict, error) {
	object, err := structureBindingValue(s, raw)
	if err != nil || object == nil {
		return nil, structureAt(err, loc)
	}
	mapping, ok := object.(types.Dict)
	if !ok {
		return nil, structureAt(errors.New("role map must be a dictionary"), loc)
	}
	roles := make(types.Dict, len(mapping))
	for _, name := range slices.Sorted(maps.Keys(mapping)) {
		if err := c.Err(); err != nil {
			return nil, err
		}
		target, err := structureBindingValue(s, mapping[name])
		if err != nil {
			return nil, structureAt(err, mapEntryLocation(loc, name))
		}
		if target != nil {
			roles[name] = target
		}
	}
	return roles, nil
}

type defaultRoleBindings struct {
	active      types.Dict
	declaredDiv bool
}

func structureRoleMaps(c context.Context, s *model.Context, root types.Dict, loc diag.PDFLocation) (defaultRoleBindings, namespaceSet, error) {
	roles, err := defaultRoleMap(c, s, root, loc)
	if err != nil {
		return defaultRoleBindings{}, namespaceSet{}, err
	}
	spaces, err := readNamespaces(c, s, root, loc)
	if err != nil {
		return defaultRoleBindings{}, namespaceSet{}, err
	}
	for _, ref := range spaces.discoveryOrder {
		space := spaces.definitions[ref]
		for _, name := range slices.Sorted(maps.Keys(space.roles)) {
			if _, err := resolveNamespaceRole(c, s, spaces, roles.active, namespaceRole{namespace: ref, name: name}); err != nil {
				return defaultRoleBindings{}, namespaceSet{}, structureAt(err, mapEntryLocation(space.mapLocation, name))
			}
		}
	}
	return roles, spaces, nil
}

// defaultRoleMap verifies every declaration, then selects the bindings
// that apply in this document's effective version before any source repair.
func defaultRoleMap(c context.Context, s *model.Context, root types.Dict, loc diag.PDFLocation) (defaultRoleBindings, error) {
	loc = structureMapLocation(root, "RoleMap", loc)
	roles, err := readRoleMap(c, s, root["RoleMap"], loc)
	if err != nil {
		return defaultRoleBindings{}, err
	}
	names := slices.Sorted(maps.Keys(roles))
	for _, name := range names {
		if err := c.Err(); err != nil {
			return defaultRoleBindings{}, err
		}
		target, ok := roles[name].(types.Name)
		if !ok || target == "" {
			return defaultRoleBindings{}, structureAt(errors.New("role map target must be a name"), mapEntryLocation(loc, name))
		}
	}
	// Check cycles even in declarations that no element uses.
	checked := map[string]bool{}
	for _, name := range names {
		path := map[string]bool{}
		for roles[name] != nil && !checked[name] {
			if err := c.Err(); err != nil {
				return defaultRoleBindings{}, err
			}
			if path[name] {
				return defaultRoleBindings{}, structureAt(errors.New("cyclic structure role map"), mapEntryLocation(loc, name))
			}
			path[name] = true
			target, _ := roles[name].(types.Name) // The declaration shape was checked above.
			name = string(target)
		}
		maps.Copy(checked, path)
	}
	bindings := defaultRoleBindings{active: roles, declaredDiv: roles["Div"] != nil}
	version := s.XRefTable.Version()
	// ISO 32000-1 §14.7.3 Note 3: before PDF 1.5, standard types end a
	// role-map chain. Remove their bindings so import cannot reactivate them.
	if version < model.V15 {
		for name := range roles {
			if standardDefaultRole(version, name) {
				delete(roles, name)
			}
		}
	}
	return bindings, nil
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
	spaces         namespaceSet
	declaredDiv    bool
}

func (b structureBindings) validateElement(c context.Context, s *model.Context, d types.Dict, ref types.IndirectRef, parent types.Object, normal *structureNormalization) error {
	site := sourceSite{ref: ref, path: "StructTreeRoot.K"}
	role, err := nameValue(s, d["S"])
	if err != nil {
		return structureAt(err, *site.key("S").location())
	}
	initial, err := b.spaces.elementRole(d, role)
	if err != nil {
		return structureAt(err, *site.key("NS").location())
	}
	unmappedSourceRole := normal != nil && d["S"] == role && d["NS"] == nil && b.roles[string(role)] == nil
	roleSite := site.key("S")
	switch {
	case unmappedSourceRole && (role == "Strong" || role == "Em"):
		span, err := resolveNamespaceRole(c, s, b.spaces, b.roles, namespaceRole{name: "Span"})
		if err != nil {
			return structureAt(err, *roleSite.location())
		}
		if span.name != "Span" {
			return structureAt(errors.New("emphasis cannot be normalized because Span is remapped"), *roleSite.location())
		}
		normal.emphasis = append(normal.emphasis, emphasisNormalization{element: d, role: role, site: roleSite})
	case unmappedSourceRole && role == "Aside" && s.XRefTable.Version() == model.V14:
		if b.declaredDiv {
			return structureAt(errors.New("aside cannot be normalized because Div is remapped"), *roleSite.location())
		}
		normal.asides = append(normal.asides, asideNormalization{element: d, parent: parent, site: roleSite})
	default:
		if _, err := resolveNamespaceRole(c, s, b.spaces, b.roles, initial); err != nil {
			return structureAt(err, *roleSite.location())
		}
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
