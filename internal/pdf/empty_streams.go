// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"context"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// normalizeEmptyDrawingStreams rewrites encoded drawing streams that hold no
// bytes at all as unfiltered empty streams. Producers commonly write blank
// page content as a zero-length FlateDecode stream; qpdf, Poppler and Acrobat
// read it as empty content, so it is not damage. Only page contents, Form
// XObjects and tiling patterns qualify: an empty image or font program still
// fails its own decoding checks.
func normalizeEmptyDrawingStreams(c context.Context, s *model.Context, pages []pageRef) error {
	drawing := map[int]bool{}
	for _, page := range pages {
		value, err := s.Dereference(page.dict["Contents"])
		if err != nil {
			continue // Content admission reports unreadable contents itself.
		}
		entries := types.Array{page.dict["Contents"]}
		if array, ok := value.(types.Array); ok {
			entries = array
		}
		for _, entry := range entries {
			if ref, ok := entry.(types.IndirectRef); ok {
				drawing[ref.ObjectNumber.Value()] = true
			}
		}
	}
	for number, entry := range s.Table {
		if err := c.Err(); err != nil {
			return err
		}
		if entry == nil || entry.Free {
			continue
		}
		stream, ok := entry.Object.(types.StreamDict)
		if !ok || len(stream.Raw) != 0 || len(stream.FilterPipeline) == 0 {
			continue
		}
		subtype := stream.NameEntry("Subtype")
		patternType := stream.IntEntry("PatternType")
		if !drawing[number] && (subtype == nil || *subtype != "Form") && (patternType == nil || *patternType != 1) {
			continue
		}
		dict := types.Dict{}
		for key, value := range stream.Dict {
			if key != "Filter" && key != "DecodeParms" && key != "DL" {
				dict[key] = value
			}
		}
		dict["Length"] = types.Integer(0)
		zero := int64(0)
		stream.Dict = dict
		stream.StreamLength, stream.FilterPipeline, stream.Content = &zero, nil, []byte{}
		entry.Object = stream
	}
	return nil
}
