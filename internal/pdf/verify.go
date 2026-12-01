// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bytes"
	"context"
	"errors"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

func readOutput(c context.Context, data []byte) (*model.Context, error) {
	return readSerializedOutput(c, bytes.NewReader(data), nil, nil, nil)
}

// Check raw reference, catalog, layer and navigation evidence before semantic validation.
func readSerializedOutput(c context.Context, reader io.ReadSeeker, navigation *navigationObservation, strictLayerPages []int64, signatures *signatureStage) (*model.Context, error) {
	conf, err := configuration()
	if err != nil {
		return nil, err
	}
	conf.ValidationMode = model.ValidationStrict
	s, nulls, err := readPDFContextWithNulls(c, reader, conf)
	if err != nil {
		return nil, err
	}
	if s.Encrypt != nil {
		return nil, errors.New("composed output must be unencrypted")
	}
	if err := checkReadReferences(c, s, true); err != nil {
		return nil, err
	}
	cat, err := s.Catalog()
	if err != nil {
		return nil, err
	}
	for key := range cat {
		if key == "OCProperties" {
			value, e := layerValue(s, cat[key], catalogSite(s).key(key))
			if e != nil {
				return nil, e
			}
			if value == nil {
				continue
			}
		}
		if !outputCatalogKey(key) {
			return nil, errors.New("unexpected output catalog key: " + key)
		}
	}
	if cat["ViewerPreferences"] != nil {
		prefs, e := s.DereferenceDict(cat["ViewerPreferences"])
		if e != nil || len(prefs) != 1 || prefs["DisplayDocTitle"] != types.Boolean(true) {
			return nil, errors.New("unexpected output viewer preferences")
		}
	}
	names, err := s.DereferenceDict(cat["Names"])
	if err != nil {
		return nil, err
	}
	for key := range names {
		if key != "Dests" {
			return nil, errors.New("unexpected output name tree: " + key)
		}
	}
	form, err := s.DereferenceDict(cat["AcroForm"])
	if err != nil {
		return nil, err
	}
	if form["XFA"] != nil {
		return nil, errors.New("XFA remains in output")
	}
	pages, err := rawPages(c, s)
	if err != nil {
		return nil, err
	}
	before, err := observePageContent(c, s, pages)
	if err != nil {
		return nil, err
	}
	evidence := newLayerProgramEvidence(s)
	if err = verifySerializedLayerPages(c, s, pages, before, strictLayerPages, evidence); err != nil {
		return nil, err
	}
	if err = scanLayerGraph(c, s, pages, &optionalContentPlan{}, layerDetect, evidence); err != nil {
		return nil, err
	}
	if err = detectLayerPagePrograms(c, s, pages, before, evidence); err != nil {
		return nil, err
	}
	if err = checkOutputSignatures(c, s, signatures != nil); err != nil {
		return nil, err
	}
	if navigation != nil {
		if err = navigation.verify(c, s); err != nil {
			return nil, err
		}
	}
	if navigation == nil {
		if _, err = readDestinations(c, s); err != nil {
			return nil, err
		}
		if err = inspectRetainedDestinations(c, s, pages, false); err != nil {
			return nil, err
		}
	}
	if signatures != nil {
		if err = signatures.verify(c, s, pages, before, false); err != nil {
			return nil, err
		}
	}
	if err = checkDocument(c, s, pages); err != nil {
		return nil, err
	}
	if err = verifyOriginalStructureRoleMaps(c, s, cat, nulls); err != nil {
		return nil, err
	}
	observed, report, err := validatePageWitness(c, s, before)
	if err != nil {
		return nil, err
	}
	if _, repair := validationNotices(report); repair != nil {
		return nil, repair
	}

	if err := validateObservedEncoding(c, s, observed); err != nil {
		return nil, err
	}
	if err := validateOutputFormEncoding(c, s); err != nil {
		return nil, err
	}
	if err = validateStructure(c, s); err != nil {
		return nil, err
	}
	return s, nil
}

// Check serialized declarations before the backend can normalize the graph.
func verifyOriginalStructureRoleMaps(c context.Context, s *model.Context, cat types.Dict, nulls dictionaryNullEvidence) error {
	loc := diag.PDFLocation{Object: s.Root.ObjectNumber.Value(), Path: "Catalog.StructTreeRoot"}
	raw := cat["StructTreeRoot"]
	if ref, ok := raw.(types.IndirectRef); ok {
		loc.Object = ref.ObjectNumber.Value()
	}
	root, err := s.DereferenceDict(raw)
	if err != nil {
		return structureAt(err, loc)
	}
	if root == nil {
		return nil
	}
	_, _, err = structureRoleMaps(c, s, root, loc, nulls)
	return err
}
