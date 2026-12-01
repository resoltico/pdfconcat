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

func validateNamespaces(c context.Context, s *model.Context, root, global types.Dict, loc diag.PDFLocation) (map[types.IndirectRef]types.Dict, error) {
	loc = structureMapLocation(root, "Namespaces", loc)
	list, err := s.DereferenceArray(root["Namespaces"])
	if err != nil {
		return nil, structureAt(err, loc)
	}
	if len(list) > 0 && !s.PDF20() {
		return nil, structureAt(errors.New("structure namespaces require PDF 2.0"), loc)
	}
	spaces := make(map[types.IndirectRef]types.Dict, len(list))
	refs := make([]types.IndirectRef, 0, len(list))
	for i, value := range list {
		entry := loc
		entry.Path += fmt.Sprintf("[%d]", i)
		ref, ok := value.(types.IndirectRef)
		if !ok || !liveReference(s, ref) {
			return nil, structureAt(errors.New("namespace must be a live indirect dictionary"), entry)
		}
		entry.Object = ref.ObjectNumber.Value()
		d, e := s.DereferenceDict(ref)
		if e != nil {
			return nil, structureAt(e, entry)
		}
		if d == nil {
			return nil, structureAt(errors.New("invalid namespace dictionary"), entry)
		}
		typeLoc := entry
		typeLoc.Path += ".Type"
		kind, e := structureBindingValue(s, d["Type"])
		if e != nil {
			return nil, structureAt(e, typeLoc)
		}
		if kind != nil && kind != types.Name("Namespace") {
			return nil, structureAt(errors.New("namespace Type must be Namespace when present"), typeLoc)
		}
		name, e := s.DereferenceText(d["NS"])
		if e != nil || name == "" {
			return nil, structureAt(errors.New("namespace lacks a name"), entry)
		}
		spaces[ref] = d
		refs = append(refs, ref)
	}
	// Check original map and target identities before following aliases to another map.
	roleMaps := make(map[types.IndirectRef]types.Dict, len(refs))
	for _, ref := range refs {
		space := spaces[ref]
		mapping, e := readRoleMap(c, s, space["RoleMapNS"], namespaceRoleMapLocation(ref, space))
		if e != nil {
			return nil, e
		}
		roleMaps[ref] = mapping
	}
	for _, ref := range refs {
		for _, name := range slices.Sorted(maps.Keys(roleMaps[ref])) {
			if _, e := resolveNamespaceRole(c, s, spaces, global, namespaceRole{namespace: ref, name: name}); e != nil {
				return nil, structureAt(e, mapEntryLocation(namespaceRoleMapLocation(ref, spaces[ref]), name))
			}
		}
	}
	return spaces, nil
}

func namespaceRoleMapLocation(owner types.IndirectRef, space types.Dict) diag.PDFLocation {
	if mappingRef, ok := space["RoleMapNS"].(types.IndirectRef); ok {
		owner = mappingRef
	}
	return diag.PDFLocation{Object: owner.ObjectNumber.Value(), Path: "Namespace.RoleMapNS"}
}

func renameNamespaceDefaultRoles(c context.Context, s *model.Context, list types.Array, prefix string, roles types.Dict) error {
	for _, value := range list {
		ref, ok := value.(types.IndirectRef)
		if !ok {
			return errors.New("namespace must be indirect")
		}
		d, err := s.DereferenceDict(ref)
		if err != nil {
			return err
		}
		mapping, err := readRoleMap(c, s, d["RoleMapNS"], namespaceRoleMapLocation(ref, d))
		if err != nil {
			return err
		}
		if mapping == nil {
			delete(d, "RoleMapNS")
			continue
		}
		for key, target := range mapping {
			if name, ok := target.(types.Name); ok && roles[string(name)] != nil {
				mapping[key] = types.Name(prefix + string(name))
			}
		}
		d["RoleMapNS"] = mapping
	}
	return nil
}

type namespaceRole struct {
	namespace types.IndirectRef
	name      string
}

func elementNamespaceRole(d types.Dict, name types.Name) (namespaceRole, error) {
	role := namespaceRole{name: string(name)}
	if raw := d["NS"]; raw != nil {
		ns, ok := raw.(types.IndirectRef)
		if !ok {
			return namespaceRole{}, errors.New("structure namespace must be indirect")
		}
		role.namespace = ns
	}
	return role, nil
}

func roleNamespace(s *model.Context, spaces map[types.IndirectRef]types.Dict, ref types.IndirectRef) (string, error) {
	if ref == (types.IndirectRef{}) {
		return pdf17StructureNamespace, nil
	}
	return s.DereferenceText(spaces[ref]["NS"])
}

func resolveNamespaceRole(c context.Context, s *model.Context, spaces map[types.IndirectRef]types.Dict, global types.Dict, initial namespaceRole) (namespaceRole, error) {
	seen := map[namespaceRole]bool{}
	current := initial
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
			d := spaces[current.namespace]
			if d == nil {
				return namespaceRole{}, errors.New("role target namespace is absent from Namespaces")
			}
			var e error
			mapping, e = s.DereferenceDict(d["RoleMapNS"])
			if e != nil {
				return namespaceRole{}, e
			}
		}
		value, err := structureBindingValue(s, mapping[current.name])
		if err != nil {
			return namespaceRole{}, err
		}
		if value == nil {
			ns, err := roleNamespace(s, spaces, current.namespace)
			if err != nil {
				return namespaceRole{}, err
			}
			if current.name == "" || ns == pdf17StructureNamespace && !standardDefaultRole(current.name) ||
				ns == pdf20StructureNamespace && !standardPDF20Role(current.name) {
				return namespaceRole{}, fmt.Errorf("structure role %q has no binding in namespace %q", current.name, ns)
			}
			return current, nil
		}
		switch v := value.(type) {
		case types.Name:
			current = namespaceRole{name: string(v)}
		case types.Array:
			if len(v) != 2 {
				return namespaceRole{}, errors.New("invalid namespaced role target")
			}
			name, e := nameValue(s, v[0])
			if e != nil || name == "" {
				return namespaceRole{}, errors.New("namespaced role target must name a role")
			}
			ns, ok := v[1].(types.IndirectRef)
			if !ok {
				return namespaceRole{}, errors.New("role target namespace must be indirect")
			}
			current = namespaceRole{namespace: ns, name: string(name)}
		default:
			return namespaceRole{}, errors.New("invalid namespace role mapping")
		}
	}
}
