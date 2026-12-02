// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// Normalize effective dictionary absence before the backend or semantic
// consumers interpret the graph. The original source and staged bytes stay intact.
func normalizeStructureDictionaryNulls(c context.Context, s *model.Context, root types.Dict, loc diag.PDFLocation) error {
	if err := omitNullStructureFields(s, root, "StructTreeRoot", loc, "ClassMap", "IDTree", "Namespaces", "ParentTree", "ParentTreeNextKey", "RoleMap"); err != nil {
		return err
	}
	classes, err := s.DereferenceDict(root["ClassMap"])
	classLoc := structureMapLocation(root, "ClassMap", loc)
	if err != nil {
		return structureAt(err, classLoc)
	}
	for _, name := range slices.Sorted(maps.Keys(classes)) {
		if err := c.Err(); err != nil {
			return err
		}
		if err := omitNullStructureEntry(s, classes, name); err != nil {
			return structureAt(err, mapEntryLocation(classLoc, name))
		}
	}
	loc.Path = "StructTreeRoot.K"
	seen := map[types.IndirectRef]bool{}
	var walk func(types.Object, diag.PDFLocation, int, bool) error
	walk = func(raw types.Object, where diag.PDFLocation, depth int, arrayMember bool) error {
		if err := c.Err(); err != nil {
			return err
		}
		if depth > 256 {
			return structureAt(errors.New("structure nesting exceeds 256"), where)
		}
		value, err := structureBindingValue(s, raw)
		if err != nil {
			return structureAt(err, where)
		}
		if value == nil && arrayMember {
			return structureAt(errors.New("structure array child is null"), where)
		}
		if ref, ok := raw.(types.IndirectRef); ok {
			if seen[ref] {
				return nil // The ownership walk checks cycles and duplicate links.
			}
			seen[ref] = true
			where.Object = ref.ObjectNumber.Value()
			where.Path = "StructTreeRoot.K"
		}
		switch object := value.(type) {
		case types.Array:
			for i, child := range object {
				member := where
				member.Path += fmt.Sprintf("[%d]", i)
				if err := walk(child, member, depth+1, true); err != nil {
					return err
				}
			}
		case types.Dict:
			if object["S"] != nil {
				if err := omitNullStructureFields(s, object, "StructTreeRoot.K", where, "A", "C", "ID", "NS", "Pg", "Ref", "Type"); err != nil {
					return err
				}
				child := where
				child.Path += ".K"
				return walk(object["K"], child, depth+1, false)
			}
			kind, err := nameValue(s, object["Type"])
			if err != nil {
				return structureAt(err, where)
			}
			switch kind {
			case "MCR":
				return omitNullStructureFields(s, object, where.Path, where, "Pg", "Stm", "StmOwn")
			case "OBJR":
				return omitNullStructureFields(s, object, where.Path, where, "Pg")
			}
		}
		return nil
	}
	return walk(root["K"], loc, 0, false)
}

func omitNullStructureFields(s *model.Context, d types.Dict, path string, loc diag.PDFLocation, keys ...string) error {
	for _, key := range keys {
		if err := omitNullStructureEntry(s, d, key); err != nil {
			loc.Path = path + "." + key
			return structureAt(err, loc)
		}
	}
	return nil
}

func omitNullStructureEntry(s *model.Context, d types.Dict, key string) error {
	raw, ok := d[key].(types.IndirectRef)
	if !ok {
		return nil // The parser already omits literal null dictionary entries.
	}
	value, err := structureBindingValue(s, raw)
	if err != nil {
		return err
	}
	if value == nil {
		delete(d, key)
	}
	return nil
}
