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

const (
	pdf17StructureNamespace = "http://iso.org/pdf/ssn"
	pdf20StructureNamespace = "http://iso.org/pdf2/ssn"
)

// ISO 32000-2 Annex L lists the standard PDF 2.0 roles. Table 366
// also admits explicitly numbered headings above the PDF 1.7 limit.
var pdf20Roles = strings.Fields("Document DocumentFragment Part Div Sect Aside NonStruct Title Sub P H Lbl Em Strong Span Link Annot Form Ruby RB RT RP Warichu WT WP FENote L LI LBody Table TR TH TD THead TBody TFoot Caption Figure Formula Artifact")

func standardPDF20Role(name string) bool {
	if slices.Contains(pdf20Roles, name) {
		return true
	}
	digits, ok := strings.CutPrefix(name, "H")
	if !ok || digits == "" || digits[0] == '0' {
		return false
	}
	return strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) == -1
}

type namespaceDefinition struct {
	dict, roles types.Dict
	name        string
	mapLocation diag.PDFLocation
}

type namespaceSet struct {
	list           types.Array
	listed         map[types.IndirectRef]bool
	definitions    map[types.IndirectRef]namespaceDefinition
	discoveryOrder []types.IndirectRef
}

// Table 354 requires membership for a structure element's NS entry.
// A Table 356 role-map target instead names its namespace by indirect
// reference. Discover those definitions transitively without listing them.
func readNamespaces(c context.Context, s *model.Context, root types.Dict, loc diag.PDFLocation) (namespaceSet, error) {
	loc = structureMapLocation(root, "Namespaces", loc)
	list, err := s.DereferenceArray(root["Namespaces"])
	if err != nil {
		return namespaceSet{}, structureAt(err, loc)
	}
	if len(list) > 0 && !s.PDF20() {
		return namespaceSet{}, structureAt(errors.New("structure namespaces require PDF 2.0"), loc)
	}
	spaces := namespaceSet{list: list, listed: make(map[types.IndirectRef]bool, len(list)),
		definitions: make(map[types.IndirectRef]namespaceDefinition, len(list))}
	type pendingNamespace struct {
		ref types.IndirectRef
		loc diag.PDFLocation
	}
	var pending []pendingNamespace
	add := func(ref types.IndirectRef, loc diag.PDFLocation) {
		if _, queued := spaces.definitions[ref]; !queued {
			spaces.definitions[ref] = namespaceDefinition{}
			pending = append(pending, pendingNamespace{ref, loc})
		}
	}
	for i, value := range list {
		entry := loc
		entry.Path += fmt.Sprintf("[%d]", i)
		ref, ok := value.(types.IndirectRef)
		if !ok {
			return namespaceSet{}, structureAt(errors.New("namespace must be indirect"), entry)
		}
		spaces.listed[ref] = true
		add(ref, entry)
	}
	for len(pending) > 0 {
		if err := c.Err(); err != nil {
			return namespaceSet{}, err
		}
		entry := pending[0]
		pending = pending[1:]
		definition, err := readNamespace(c, s, entry.ref, entry.loc)
		if err != nil {
			return namespaceSet{}, err
		}
		spaces.definitions[entry.ref] = definition
		spaces.discoveryOrder = append(spaces.discoveryOrder, entry.ref)
		for _, name := range slices.Sorted(maps.Keys(definition.roles)) {
			target, err := namespaceMappingTarget(s, definition.roles[name])
			where := mapEntryLocation(definition.mapLocation, name)
			if err != nil {
				return namespaceSet{}, structureAt(err, where)
			}
			if target.namespace != (types.IndirectRef{}) {
				add(target.namespace, where)
			}
		}
	}
	return spaces, nil
}

func readNamespace(c context.Context, s *model.Context, ref types.IndirectRef, loc diag.PDFLocation) (namespaceDefinition, error) {
	if !liveReference(s, ref) {
		return namespaceDefinition{}, structureAt(errors.New("namespace must be a live indirect dictionary"), loc)
	}
	loc.Object = ref.ObjectNumber.Value()
	d, err := s.DereferenceDict(ref)
	if err != nil {
		return namespaceDefinition{}, structureAt(err, loc)
	}
	if d == nil {
		return namespaceDefinition{}, structureAt(errors.New("invalid namespace dictionary"), loc)
	}
	typeLoc := loc
	typeLoc.Path += ".Type"
	kind, err := structureBindingValue(s, d["Type"])
	if err != nil {
		return namespaceDefinition{}, structureAt(err, typeLoc)
	}
	if kind != nil && kind != types.Name("Namespace") {
		return namespaceDefinition{}, structureAt(errors.New("namespace Type must be Namespace when present"), typeLoc)
	}
	name, err := s.DereferenceText(d["NS"])
	if err != nil || name == "" {
		return namespaceDefinition{}, structureAt(errors.New("namespace lacks a name"), loc)
	}
	mapOwner := ref
	if indirect, ok := d["RoleMapNS"].(types.IndirectRef); ok {
		mapOwner = indirect
	}
	mapLoc := diag.PDFLocation{Object: mapOwner.ObjectNumber.Value(), Path: "Namespace.RoleMapNS"}
	roles, err := readRoleMap(c, s, d["RoleMapNS"], mapLoc)
	if err != nil {
		return namespaceDefinition{}, err
	}
	return namespaceDefinition{dict: d, roles: roles, name: name, mapLocation: mapLoc}, nil
}

func renameNamespaceDefaultRoles(c context.Context, s *model.Context, root types.Dict, prefix string, roles types.Dict) (types.Array, error) {
	spaces, err := readNamespaces(c, s, root, diag.PDFLocation{})
	if err != nil {
		return nil, err
	}
	for _, ref := range spaces.discoveryOrder {
		space := spaces.definitions[ref]
		if space.roles == nil {
			delete(space.dict, "RoleMapNS")
			continue
		}
		for key, target := range space.roles {
			if name, ok := target.(types.Name); ok && roles[string(name)] != nil {
				space.roles[key] = types.Name(prefix + string(name))
			}
		}
		space.dict["RoleMapNS"] = space.roles
	}
	return spaces.list, nil
}

type namespaceRole struct {
	namespace types.IndirectRef
	name      string
}

func (spaces namespaceSet) elementRole(d types.Dict, name types.Name) (namespaceRole, error) {
	role := namespaceRole{name: string(name)}
	if raw := d["NS"]; raw != nil {
		ns, ok := raw.(types.IndirectRef)
		if !ok {
			return namespaceRole{}, errors.New("structure namespace must be indirect")
		}
		if !spaces.listed[ns] {
			return namespaceRole{}, errors.New("structure element namespace is absent from Namespaces")
		}
		role.namespace = ns
	}
	return role, nil
}

func (spaces namespaceSet) name(ref types.IndirectRef) string {
	if ref == (types.IndirectRef{}) {
		return pdf17StructureNamespace
	}
	return spaces.definitions[ref].name
}

func namespaceMappingTarget(s *model.Context, value types.Object) (namespaceRole, error) {
	switch v := value.(type) {
	case types.Name:
		return namespaceRole{name: string(v)}, nil
	case types.Array:
		if len(v) != 2 {
			return namespaceRole{}, errors.New("invalid namespaced role target")
		}
		name, err := structureBindingValue(s, v[0])
		role, named := name.(types.Name)
		if err != nil || !named || role == "" {
			return namespaceRole{}, errors.New("namespaced role target must name a role")
		}
		ns, ok := v[1].(types.IndirectRef)
		if !ok {
			return namespaceRole{}, errors.New("role target namespace must be indirect")
		}
		return namespaceRole{namespace: ns, name: string(role)}, nil
	default:
		return namespaceRole{}, errors.New("invalid namespace role mapping")
	}
}

func resolveNamespaceRole(c context.Context, s *model.Context, spaces namespaceSet, global types.Dict, current namespaceRole) (namespaceRole, error) {
	seen := map[namespaceRole]bool{}
	for {
		if err := c.Err(); err != nil {
			return namespaceRole{}, err
		}
		if seen[current] {
			return namespaceRole{}, errors.New("cyclic namespace role mapping")
		}
		seen[current] = true
		mapping := global
		if current.namespace != (types.IndirectRef{}) {
			definition, ok := spaces.definitions[current.namespace]
			if !ok {
				return namespaceRole{}, errors.New("role target namespace is unresolved")
			}
			mapping = definition.roles
		}
		value := mapping[current.name]
		if value == nil {
			ns := spaces.name(current.namespace)
			if current.name == "" || ns == pdf17StructureNamespace && !standardDefaultRole(s.XRefTable.Version(), current.name) ||
				ns == pdf20StructureNamespace && !standardPDF20Role(current.name) {
				return namespaceRole{}, fmt.Errorf("structure role %q has no binding in namespace %q", current.name, ns)
			}
			return current, nil
		}
		next, err := namespaceMappingTarget(s, value)
		if err != nil {
			return namespaceRole{}, err
		}
		current = next
	}
}
