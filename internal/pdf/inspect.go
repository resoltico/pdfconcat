// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdf

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/fault"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	packet "github.com/resoltico/pdfconcat/internal/core"
	"github.com/resoltico/pdfconcat/internal/core/diag"
)

// OccurrenceFacts describes one retained selection, without duplicating source identity.
type OccurrenceFacts struct {
	fittingPolicy        *packet.FitPolicy
	fitting              fittingPlan
	fitFindings          []diag.Diagnostic
	DestinationLocations map[string][]diag.PDFLocation
	packet.SourceFacts
	DestNames              []string
	PDF20AppearanceIssue   diag.AnnotationIssue
	AnnotationFittingIssue diag.AnnotationIssue
	OutlineDepth           int
	StructureCoverage      string
	HasUncoveredContent    bool
	UncoveredLocation      *diag.PDFLocation
	UnboundMCIDLocation    *diag.PDFLocation
}

// SourceFacts retains immutable whole-file identity and policy facts.
type SourceFacts struct {
	FieldCollectionLocation *diag.PDFLocation
	OccurrenceFacts
	SubsetPrefixes                         []string
	SHA256                                 [32]byte
	Bytes                                  int64
	Version                                string
	FormDefaultsDigest                     string
	HasFields, HasWidgets, NeedAppearances bool
}

type policyError struct {
	finding diag.Diagnostic
	err     error
}

func (e *policyError) Error() string { return e.finding.Message }
func (e *policyError) Unwrap() error { return e.err }
func refuse(code diag.Code, message diag.Explanation) error {
	return &policyError{finding: diag.Report(code, message), err: errors.New("PDF source refused")}
}

func pdfFailure(code diag.Code, message diag.Explanation, err error) error {
	d := diag.Report(code, message)
	d.Identity = diag.FindingIdentity{}
	d.Detail = strings.ToValidUTF8(err.Error(), "�")
	var policy *policyError
	if errors.As(err, &policy) {
		d.PDFLocation = policy.finding.PDFLocation
		if policy.finding.Detail != "" {
			d.Detail += ": " + policy.finding.Detail
		}
	}
	return &policyError{finding: d, err: err}
}

func diagnostic(err error, fallback diag.Code) diag.Diagnostic {
	code := fallback
	var policy *policyError
	errors.As(err, &policy)
	var backendFault fault.Panic
	if code == diag.SourceInvalid && errors.As(err, &backendFault) {
		code = diag.SourceProcessingFailed
	}
	d := diag.Report(code, diag.PDFProcessingFailure(err.Error()))
	if policy != nil {
		d = policy.finding
	}
	if policy == nil && code == diag.SourceInvalid {
		diag.ApplyExplanation(&d, diag.SourceUnparsable())
		d.Identity = diag.FindingIdentity{}
		d.Detail = strings.ToValidUTF8(err.Error(), "�")
	}
	if policy == nil && code == diag.SourceProcessingFailed {
		diag.ApplyExplanation(&d, diag.BackendFailed())
		d.Identity = diag.FindingIdentity{}
		d.Detail = strings.ToValidUTF8(err.Error(), "�")
	}
	var semantic *structureIntegrityError
	if d.PDFLocation == nil && errors.As(err, &semantic) {
		loc := semantic.location
		d.PDFLocation = &loc
	}
	var attributed *model.ValidationError
	if d.PDFLocation == nil && errors.As(err, &attributed) && attributed.ObjectNumber() > 0 {
		d.PDFLocation = &diag.PDFLocation{Object: attributed.ObjectNumber()}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		interrupted := diag.Report(diag.Interrupted, diag.InterruptedFailure(""))
		d.Code, d.Severity, d.Message, d.Remedy, d.Identity = interrupted.Code, interrupted.Severity, interrupted.Message, interrupted.Remedy, interrupted.Identity
	}
	return d
}

func readSource(c context.Context, data []byte, policy packet.StructurePolicy) (s *model.Context, origins sourceOrigins, ds []diag.Diagnostic, err error) {
	return readSourceReader(c, bytes.NewReader(data), SourcePolicies{Structure: policy})
}

// SourcePolicies are the effective source-admission choices for a packet.
type SourcePolicies struct {
	Structure       packet.StructurePolicy
	OptionalContent packet.OptionalContentPolicy
	Signatures      packet.SignaturePolicy
}

// readSourceReader treats a key the declared version predates as evidence that
// the source really is a later version, not as damage. Validation can leave a
// partly validated context behind, so each retry reads the source afresh at
// the required version. Versions strictly rise and are bounded by the newest
// one the validator knows. Policy follows the error type, never its text. One
// warning names the final version and the key that required it.
func readSourceReader(c context.Context, reader io.ReadSeeker, policies SourcePolicies) (*model.Context, sourceOrigins, []diag.Diagnostic, error) {
	var minimum *model.Version
	var raised *diag.Diagnostic
	declared := ""
	for {
		s, origins, ds, err := readSourceAt(c, reader, policies, minimum)
		var version *model.VersionRequirementError
		if !errors.As(err, &version) || s == nil || s.XRefTable == nil || version.RequiredVersion <= s.XRefTable.Version() || version.RequiredVersion > model.V20 {
			if raised != nil {
				ds = append([]diag.Diagnostic{*raised}, ds...)
			}
			return s, origins, ds, err
		}
		if declared == "" {
			declared = s.XRefTable.Version().String()
		}
		if _, seekErr := reader.Seek(0, io.SeekStart); seekErr != nil {
			return s, origins, ds, seekErr
		}
		required := version.RequiredVersion
		minimum = &required
		d := diag.Report(diag.SourceVersionRaised, diag.SourceVersionRaisedTo(declared, required.String()))
		d.Detail = strings.ToValidUTF8(version.Element, "�")
		var attributed *model.ValidationError
		if errors.As(err, &attributed) && attributed.ObjectNumber() > 0 {
			d.PDFLocation = &diag.PDFLocation{Object: attributed.ObjectNumber()}
		}
		raised = &d
	}
}

func readSourceAt(c context.Context, reader io.ReadSeeker, policies SourcePolicies, minimum *model.Version) (s *model.Context, origins sourceOrigins, ds []diag.Diagnostic, err error) {
	defer func() {
		if value := recover(); value != nil {
			err = pdfFailure(diag.SourceProcessingFailed, diag.BackendFailed(), fmt.Errorf("%v", value))
		}
	}()
	// pdfcpu v0.16.4 scans the whole file, including displaced headers.
	// Recognition is deliberately weaker than parsing: a truncated recognizable
	// header is malformed PDF, not a different input format.
	// Most inputs start with the header. For displaced or truncated headers
	// use streaming recognition with overlap, then let pdfcpu parse the file.
	buffered := bufio.NewReaderSize(contentReader{context: c, reader: reader}, 4<<10)
	header := []byte("%PDF-")
	for {
		chunk, readErr := buffered.Peek(buffered.Size())
		if bytes.Contains(chunk, header) {
			break
		}
		if errors.Is(readErr, io.EOF) {
			return nil, origins, nil, refuse(diag.SourceNotPDF, diag.NotPDFSource())
		}
		if readErr != nil {
			return nil, origins, nil, readErr
		}
		_, _ = buffered.Discard(len(chunk) - len(header) + 1)
	}
	if _, err = reader.Seek(0, io.SeekStart); err != nil {
		return nil, origins, nil, err
	}
	conf, err := configuration()
	if err != nil {
		return s, origins, ds, pdfFailure(diag.SourceProcessingFailed, diag.BackendInitializationFailed(), err)
	}
	conf.ValidationMode = model.ValidationStrict
	conf.AllowRedundantExtGStateType = true
	conf.AllowRepeatedClassicTrailerInfo = true
	conf.SkipSignatureCache = policies.Signatures == packet.SignaturesDiscard
	conf.ZeroOffsetPolicy = model.AdmitUnreferencedZeroOffsets
	if policies.Structure == packet.StructureDiscard {
		conf.ZeroOffsetPolicy = model.AdmitDiscardedStructureZeroOffsets
	}
	s, nulls, err := readPDFContextWithNulls(c, reader, conf)
	if errors.Is(err, pdfcpu.ErrEncrypted) || errors.Is(err, pdfcpu.ErrWrongPassword) || errors.Is(err, pdfcpu.ErrUnsupportedEncryptionFeature) || s != nil && s.Encrypt != nil {
		return s, origins, ds, refuse(diag.SourceEncrypted, diag.EncryptedSource())
	}
	if err != nil {
		return s, origins, ds, err
	}
	if minimum != nil {
		s.RootVersion = minimum
	}
	if err := checkDiscardedTrailerInfoReferences(c, s); err != nil {
		return s, origins, ds, err
	}
	if len(s.Read.MismatchedObjectHeaders) != 0 {
		if err := checkReadReferences(c, s, false); err != nil {
			return s, origins, ds, err
		}
	}
	discardedRows := map[int]bool{}
	for _, ref := range s.Read.DiscardedZeroOffsetReferences {
		discardedRows[ref.Entry.Object] = true
	}
	for _, entry := range s.ZeroOffsetEntries {
		if discardedRows[entry.Object] {
			continue
		}
		ds = append(ds, diag.IgnoredXRefEntry(diag.XRefEntry{Object: entry.Object, Generation: entry.Generation, Revision: entry.Revision, Offset: entry.XRefOffset}))
	}
	pages, e := rawPages(c, s)
	if e != nil {
		return s, origins, ds, e
	}
	s.PageCount = len(pages)
	if e := normalizeEmptyDrawingStreams(c, s, pages); e != nil {
		return s, origins, ds, e
	}
	originalContent, e := observePageContent(c, s, pages)
	if e != nil {
		return s, origins, ds, e
	}
	signatureEvidence, signatureFields, e := originalSignatureEvidence(c, s)
	if policies.Signatures != packet.SignaturesDiscard && c.Err() == nil {
		if refusal := signatureEvidence.refusal(true); refusal != nil {
			return s, origins, ds, refusal
		}
	}
	if e != nil {
		return s, origins, ds, e
	}
	xfa, e := observeSourceXFA(c, s, pages, signatureFields)
	if e != nil {
		return s, origins, ds, e
	}
	if e = detachProvedZeroOffsetStructure(s); e != nil {
		return s, origins, ds, e
	}
	if e = checkSourceAnnotationReferences(c, s, pages); e != nil {
		return s, origins, ds, e
	}
	if e = inspectRetainedDestinations(c, s, pages, true); e != nil {
		return s, origins, ds, e
	}
	layers, e := planOptionalContent(c, s, policies.OptionalContent, pages, originalContent, nulls)
	if e != nil {
		return s, origins, ds, e
	}
	undefinedReferences, e := isolateUndefinedSourceReferences(c, s)
	if e != nil {
		return s, origins, ds, e
	}
	cat, err := s.Catalog()
	if err != nil {
		return s, origins, ds, err
	}
	// This context belongs to this admission. The source snapshot and any
	// aliased stream objects are left intact by the page-local replacements.
	if layers.wrappers != nil {
		before, e := observePageContent(c, s, pages)
		if e != nil {
			return s, origins, ds, e
		}
		if e = originalContent.compare(before); e != nil {
			return s, origins, ds, e
		}
		if e = layers.wrappers.apply(c, s, pages, before, nulls); e != nil {
			return s, origins, ds, e
		}
		originalContent, e = observePageContent(c, s, pages)
		if e != nil {
			return s, origins, ds, e
		}
	}
	if layers.removeCatalog {
		if layers.catalogRemoval != nil && !sameLayerObject(cat["OCProperties"], layers.catalogRemoval) {
			return s, origins, ds, layerRefusal(catalogSite(s).key("OCProperties"), diag.OptionalContentRefused())
		}
		delete(cat, "OCProperties")
	}
	for _, owner := range layers.nullVisibility {
		delete(owner, "OC")
	}
	findings, e := admitSourceStructure(c, s, policies.Structure, nulls)
	ds = append(ds, findings...)
	if e != nil {
		return s, origins, ds, pdfFailure(diag.SourceInvalid, diag.StructureNotPreservable(), e)
	}
	for _, reference := range s.Read.DiscardedZeroOffsetReferences {
		entry := reference.Entry
		ds = append(ds, diag.DiscardedZeroOffsetStructureReference(reference.Root.ObjectNumber.Value(), reference.Slot,
			diag.XRefEntry{Object: entry.Object, Generation: entry.Generation, Revision: entry.Revision, Offset: entry.XRefOffset}))
	}
	pages, err = rawPages(c, s)
	if err != nil {
		return s, origins, ds, err
	}
	if err = checkDocument(c, s, pages); err != nil {
		return s, origins, ds, err
	}
	var signatures signatureDiscard
	if policies.Signatures == packet.SignaturesDiscard {
		signatures, err = planSignatureDiscard(c, s, pages, originalContent, signatureEvidence, signatureFields, xfa)
		if err != nil {
			return s, origins, ds, err
		}
	}
	origins, err = sourceOriginsFor(c, s)
	if err != nil {
		return s, origins, ds, err
	}
	origins.undefinedReferences = undefinedReferences
	origins.xfa = xfa
	if layers.wrappers != nil {
		for _, page := range layers.wrappers.pages {
			origins.strictLayerPages = append(origins.strictLayerPages, page.number)
		}
	}
	origins.catalog, e = captureCatalogSites(s, origins)
	if e != nil {
		return s, origins, ds, e
	}
	var restoreNamedOperands []func()
	origins.destinations, err = readDestinationDefinitions(c, s, &restoreNamedOperands)
	if err != nil {
		return s, origins, ds, err
	}
	// Remove only source viewer directives, after inspecting the original graph.
	// Other discarded catalog structures still require their own validation.
	for _, key := range []string{"PageLayout", "PageMode", "ViewerPreferences"} {
		raw := cat[key]
		delete(cat, key)
		if raw == nil {
			continue
		}
		// An undefined reference can dereference to nil too. Only an exact
		// live reference can establish an indirect null.
		if ref, ok := raw.(types.IndirectRef); ok && liveReference(s, ref) {
			if value, err := s.Dereference(ref); err == nil && value == nil {
				continue
			}
		}
		// Removing a value that only restates the PDF default changes nothing
		// a viewer shows, so it is not worth a warning.
		if viewerDefault(s, key, raw) {
			continue
		}
		d := diag.Report(diag.SourceViewerSettingsRemoved, diag.ViewerSettingsOmitted())
		d.PDFLocation = &diag.PDFLocation{Object: s.Root.ObjectNumber.Value(), Path: "Catalog." + key}
		ds = append(ds, d)
	}
	s.PageLayout, s.PageMode, s.ViewerPref = nil, nil, nil
	// Parsing is strict; semantic compatibility validation tolerates ancillary
	// producer differences while page/content preservation is checked directly.
	s.Configuration.ValidationMode = model.ValidationRelaxed
	s.XRefTable.ValidationMode = model.ValidationRelaxed
	observed, report, err := validatePageWitness(c, s, originalContent)
	for _, restore := range slices.Backward(restoreNamedOperands) {
		restore()
	}
	findings, repair := validationNotices(report)
	ds = append(ds, findings...)
	if err != nil {
		if repair != nil {
			ds = append(ds, diagnostic(repair, diag.SourceUnsupported))
		}
		return s, origins, ds, err
	}
	if repair != nil {
		return s, origins, ds, repair
	}
	if err = validateStructure(c, s); err != nil {
		return s, origins, ds, pdfFailure(diag.SourceInvalid, diag.StructureMalformed(), err)
	}
	if err = validateObservedEncoding(c, s, observed); err != nil {
		return s, origins, ds, err
	}
	if signatures.first != nil {
		var finding diag.Diagnostic
		origins.signatureArtwork, finding, err = signatures.apply(c, s, pages, observed)
		if err != nil {
			return s, origins, ds, err
		}
		ds = append(ds, finding)
		// Validation caches describe the original form. The admitted
		// context supplies normalized fields and no source signature flags.
		s.Form, err = s.DereferenceDict(cat["AcroForm"])
		if err != nil {
			return s, origins, ds, err
		}
		s.SignatureExist, s.AppendOnly = false, false
		clear(s.Signatures)
		s.URSignature, s.DSS = nil, nil
		s.CertifiedSigObjNr, s.URSignatureIncrement = 0, 0
	}
	s.SkipSignatureCache = false
	if len(layers.forms) > 0 {
		finding, e := layers.applyForms(c, s, pages)
		if e != nil {
			return s, origins, ds, e
		}
		ds = append(ds, finding)
	}
	if layers.catalogRemoval != nil {
		site := catalogSite(s).key("OCProperties")
		if layers.group != (types.IndirectRef{}) {
			ds = append(ds, sourceWarning(diag.SourceOptionalContentDeclarationRemoved, diag.OptionalContentDeclarationRemoved(), diag.OptionalContentGroupName(layers.name), site))
			for i := range pages {
				origins.strictLayerPages = append(origins.strictLayerPages, i+1)
			}
		} else {
			ds = append(ds, sourceWarning(diag.SourceOptionalContentEmptyRemoved, diag.OptionalContentEmptyRemoved(), diag.Explanation{}, site))
		}
	}
	if layers.wrappers != nil {
		ds = append(ds, sourceWarning(diag.SourceOptionalContentWrappersRemoved, diag.OptionalContentWrappersRemoved(), diag.Explanation{}, layers.wrappers.firstContentsSite()))
	}
	for _, entry := range slices.SortedFunc(maps.Keys(s.Read.RedundantExtGStateTypes), func(a, b model.RedundantExtGStateType) int {
		if a.Object.ObjectNumber != b.Object.ObjectNumber {
			return a.Object.ObjectNumber.Value() - b.Object.ObjectNumber.Value()
		}
		return a.DictionaryOffset - b.DictionaryOffset
	}) {
		site := sourceSite{ref: entry.Object, page: origins.pages[entry.Object], path: "Object"}
		if entry.DictionaryOffset != 0 {
			site.path = fmt.Sprintf("Object@%d", entry.DictionaryOffset)
		}
		d := diag.Report(diag.SourceRedundantExtGStateType, diag.RedundantExtGStateType())
		d.PDFLocation = site.key("Type").location()
		ds = append(ds, d)
	}
	if len(s.Read.DiscardedTrailerInfo) != 0 {
		d := diag.Report(diag.SourceRepeatedTrailerInfoRemoved, diag.RepeatedTrailerInfoRemoved())
		d.PDFLocation = &diag.PDFLocation{Path: "Trailer.Info"}
		ds = append(ds, d)
	}
	return s, origins, ds, nil
}

// checkDocument enforces structural and fidelity safeguards on original source
// graphs and serialized output alike. Viewer normalization is not part of it.
func checkDocument(c context.Context, s *model.Context, pages []pageRef) error {
	s.PageCount = len(pages)
	if err := walkObjects(c, s, func(d types.Dict) error {
		if resource, ok := d["Resources"]; ok {
			resourceDict, e := s.DereferenceDict(resource)
			if e != nil {
				return e
			}
			resourceType, e := nameValue(s, resourceDict["Type"])
			if e != nil {
				return e
			}
			resourceFieldType, e := s.Dereference(resourceDict["FT"])
			if e != nil {
				return e
			}
			if resourceType == types.Name("Annot") || resourceFieldType != nil {
				return refuse(diag.SourceUnsupported, diag.ResourceDictionarySharedWithAnnotation())
			}
		}
		subtype, e := nameValue(s, d["Subtype"])
		if e != nil {
			return e
		}
		if subtype == types.Name("Widget") {
			rect, e := s.DereferenceArray(d["Rect"])
			if e != nil || len(rect) != 4 {
				return refuse(diag.SourceInvalid, diag.WidgetRectCoordinates())
			}
		}
		for key := range d {
			decoded, e := types.DecodeName(key)
			if e == nil && decoded != key {
				return refuse(diag.SourceUnsupported, diag.DictionaryKeyHashEscape(key))
			}
		}
		return nil
	}); err != nil {
		return err
	}
	cat, err := s.Catalog()
	if err != nil {
		return err
	}
	rendering, e := s.Dereference(cat["NeedsRendering"])
	if e != nil {
		return e
	}
	if rendering == types.Boolean(true) {
		return refuse(diag.SourceDynamicForm, diag.DynamicRendering())
	}
	if _, err := fields(c, s); err != nil {
		return err
	}
	return nil
}

type pageTreeNode struct {
	ref    types.IndirectRef
	dict   types.Dict
	parent *pageTreeNode
}

type pageRef struct {
	ref    types.IndirectRef
	dict   types.Dict
	parent *pageTreeNode
}

// rawPages rejects content-replacing tree repair before pdfcpu validation runs.
func rawPages(c context.Context, s *model.Context) ([]pageRef, error) {
	if s.Root == nil || !liveReference(s, *s.Root) {
		return nil, sourceSite{path: "Trailer.Root"}.wrap(refuse(diag.SourceDamaged, diag.PageTreeReferenceUndefined()))
	}
	catalog, err := s.Catalog()
	if err != nil {
		return nil, err
	}
	capacity := min(max(s.PageCount, 0), 100_000)
	visited := make(map[types.IndirectRef]bool, capacity)
	pages := make([]pageRef, 0, capacity)
	var walk func(types.Object, int, *pageTreeNode) (int, error)
	walk = func(o types.Object, depth int, parent *pageTreeNode) (int, error) {
		if err := c.Err(); err != nil {
			return 0, err
		}
		if depth > 64 {
			return 0, refuse(diag.SourceUnsupported, diag.PageTreeTooDeep())
		}
		ref, indirect := o.(types.IndirectRef)
		if !indirect || visited[ref] {
			return 0, refuse(diag.SourceDamaged, diag.PageTreeNodeRepeated())
		}
		if !liveReference(s, ref) {
			return 0, refuse(diag.SourceDamaged, diag.PageTreeReferenceUndefined())
		}
		visited[ref] = true
		d, err := s.DereferenceDict(o)
		if err != nil || len(d) == 0 {
			return 0, refuse(diag.SourceDamaged, diag.PageTreeObjectMissing(fmt.Sprint(ref)))
		}
		typ, err := s.Dereference(d["Type"])
		if err != nil {
			return 0, err
		}
		switch typ {
		case types.Name("Page"):
			kids, err := s.Dereference(d["Kids"])
			if err != nil {
				return 0, err
			}
			if kids != nil {
				return 0, refuse(diag.SourceDamaged, diag.PageWithKids())
			}
			pages = append(pages, pageRef{ref: ref, dict: d, parent: parent})
			return 1, nil
		case types.Name("Pages"):
			node := &pageTreeNode{ref: ref, dict: d, parent: parent}
			kids, err := s.DereferenceArray(d["Kids"])
			if err != nil || len(kids) == 0 {
				return 0, refuse(diag.SourceDamaged, diag.PagesWithoutKids())
			}
			count := 0
			for _, kid := range kids {
				n, err := walk(kid, depth+1, node)
				if err != nil {
					return 0, err
				}
				count += n
			}
			v, err := s.Dereference(d["Count"])
			if err != nil || v != types.Integer(count) {
				return 0, refuse(diag.SourceDamaged, diag.PageTreeCountMismatch(int64(count)))
			}
			return count, nil
		default:
			return 0, refuse(diag.SourceDamaged, diag.PageTreeNodeType(fmt.Sprint(ref)))
		}
	}
	_, err = walk(catalog["Pages"], 0, nil)
	return pages, err
}

// walkObjects visits direct containers in all materialized indirect objects once.
// Indirect links are handled by the outer xref loop, avoiding graph recursion.
func walkObjects(c context.Context, s *model.Context, visit func(types.Dict) error) error {
	return objectLocations(c, s, true, func(d types.Dict, _ diag.PDFLocation) error { return visit(d) })
}

func observeSource(c context.Context, s *model.Context, origins sourceOrigins) (SourceFacts, []diag.Diagnostic, error) {
	geometries, err := pageGeometries(c, s)
	if err != nil {
		return SourceFacts{}, nil, err
	}
	return observe(c, s, origins, nil, geometries)
}

func observe(c context.Context, s *model.Context, origins sourceOrigins, policy *packet.FitPolicy, geometries []pageGeometry) (SourceFacts, []diag.Diagnostic, error) {
	facts := SourceFacts{OccurrenceFacts: OccurrenceFacts{SourceFacts: packet.SourceFacts{Pages: s.PageCount}}, Version: s.XRefTable.Version().String()}
	if policy != nil {
		normalized, err := policy.Normalize()
		if err != nil {
			return facts, nil, err
		}
		facts.fittingPolicy = &normalized
	}
	prefixes, err := importedSubsetPrefixes(c, s)
	facts.SubsetPrefixes = prefixes
	if err != nil {
		return facts, nil, err
	}
	catalog, err := s.Catalog()
	if err != nil {
		return facts, nil, err
	}
	marked, e := markedContent(c, s)
	if e != nil {
		return facts, nil, e
	}
	facts.StructureCoverage = marked.coverage()
	facts.HasUncoveredContent = !marked.complete
	facts.UncoveredLocation = marked.uncovered
	facts.UnboundMCIDLocation = marked.unboundMCID

	var ds []diag.Diagnostic
	base := catalogSite(s)
	add := func(code diag.Code, message diag.Explanation, site sourceSite) {
		ds = append(ds, sourceWarning(code, message, diag.SourceEntryOmitted(), site))
	}

	for _, entry := range []struct {
		key  string
		code diag.Code
	}{{"PageLabels", diag.SourcePageLabelsRemoved}, {"OutputIntents", diag.SourceOutputIntentsRemoved}, {"OpenAction", diag.SourceDocumentActionsRemoved}, {"AA", diag.SourceDocumentActionsRemoved}, {"AF", diag.SourceAttachmentsRemoved}} {
		if catalog[entry.key] != nil {
			add(entry.code, diag.CatalogEntryRemoved(entry.key), origins.catalogEntry(entry.key, base.key(entry.key)))
		}
	}
	names, err := s.DereferenceDict(catalog["Names"])
	if err != nil {
		return facts, ds, err
	}
	if names["JavaScript"] != nil {
		add(diag.SourceDocumentActionsRemoved, diag.DocumentJavaScriptRemoved(), origins.catalogEntry("Names.JavaScript", base.key("Names").anchor(catalog["Names"], origins).key("JavaScript")))
	}
	if names["EmbeddedFiles"] != nil {
		add(diag.SourceAttachmentsRemoved, diag.EmbeddedFileIndexesRemoved(), origins.catalogEntry("Names.EmbeddedFiles", base.key("Names").anchor(catalog["Names"], origins).key("EmbeddedFiles")))
	}
	form, err := s.DereferenceDict(catalog["AcroForm"])
	if err != nil {
		return facts, ds, err
	}
	if origins.xfa != (sourceSite{}) {
		add(diag.SourceXfaRemoved, diag.XFARemoved(), origins.xfa)
	}
	rendering, err := s.Dereference(form["NeedAppearances"])
	if err != nil {
		return facts, ds, err
	}
	facts.NeedAppearances = rendering == types.Boolean(true)
	roots, err := s.DereferenceArray(form["Fields"])
	if err != nil {
		return facts, ds, err
	}
	facts.HasFields = len(roots) > 0
	if facts.HasFields {
		facts.FieldCollectionLocation = origins.catalogEntry("AcroForm.Fields", base.key("AcroForm").anchor(catalog["AcroForm"], origins).key("Fields")).location()
	}
	if facts.NeedAppearances && facts.HasFields {
		site := origins.catalogEntry("AcroForm.NeedAppearances", base.key("AcroForm").anchor(catalog["AcroForm"], origins).key("NeedAppearances"))
		ds = append(ds, sourceWarning(diag.FormAppearanceRegenerationRequested, diag.FieldAppearancesRegenerated(), diag.NeedAppearancesRetained(), site))
	}
	if facts.HasFields {
		signature := types.Dict{"DR": form["DR"], "DA": form["DA"], "Q": form["Q"]}
		facts.FormDefaultsDigest, err = resourceIdentity(c, s, signature)
		if err != nil {
			return facts, ds, err
		}
	}
	err = walkObjects(c, s, func(d types.Dict) error {
		subtype, e := nameValue(s, d["Subtype"])
		if e != nil {
			return e
		}
		if subtype == types.Name("Widget") {
			facts.HasWidgets = true
		}

		return nil
	})
	if err != nil {
		return facts, ds, err
	}
	facts.fitting, err = planFitting(geometries, facts.fittingPolicy, 1, origins)
	if err != nil {
		return facts, ds, err
	}
	facts.PageSizes = fittingRuns(facts.fitting)
	facts.FirstSize = geometries[0].size
	facts.LastSize = geometries[len(geometries)-1].size

	destinations, err := readDestinations(c, s)
	if err != nil {
		return facts, ds, err
	}
	destinationNames := make([]string, 0, len(destinations))
	for name := range destinations {
		destinationNames = append(destinationNames, name)
	}
	slices.Sort(destinationNames)
	facts.DestinationLocations = map[string][]diag.PDFLocation{}
	for _, name := range destinationNames {
		d := destinations[name]
		sites := d.sites
		if original, ok := origins.destinations[name]; ok {
			sites = original.sites
		}
		if d.page < 1 {
			for _, site := range sites {
				ds = append(ds, sourceWarning(diag.DestinationsDropped, diag.ForeignDestinationOmitted(), diag.DestinationWithoutPageTarget(name), site))
			}
			continue
		}
		facts.DestNames = append(facts.DestNames, name)
		for _, site := range sites {
			if location := site.location(); location != nil {
				facts.DestinationLocations[name] = append(facts.DestinationLocations[name], *location)
			}
		}
	}
	facts.PDF20AppearanceIssue, err = appearanceIssue(c, s)
	if err != nil {
		return facts, ds, err
	}
	facts.Selection = []packet.PageRange{{First: 1, Last: s.PageCount}}
	facts.OutlineDepth, err = outlineDepth(c, s)
	if err != nil {
		return facts, ds, err
	}
	slices.Sort(facts.DestNames)
	return facts, ds, nil
}

func generation(e *model.XRefTableEntry) int {
	if e.Generation == nil {
		return 0
	}
	return *e.Generation
}

// liveReference checks identity before dereferencing: the backend's low-level
// dereference API can resolve an object number despite a generation mismatch.
// viewerDefaults are the ISO 32000 default values of catalog viewer
// directives and viewer preferences. A preference without a fixed default,
// such as Duplex or NumCopies, always differs.
var viewerDefaults = map[string]string{
	"PageLayout":            "SinglePage",
	"PageMode":              "UseNone",
	"HideToolbar":           "false",
	"HideMenubar":           "false",
	"HideWindowUI":          "false",
	"FitWindow":             "false",
	"CenterWindow":          "false",
	"DisplayDocTitle":       "false",
	"NonFullScreenPageMode": "UseNone",
	"Direction":             "L2R",
	"ViewArea":              "CropBox",
	"ViewClip":              "CropBox",
	"PrintArea":             "CropBox",
	"PrintClip":             "CropBox",
	"PrintScaling":          "AppDefault",
}

// viewerDefault reports whether a viewer directive restates the default.
// Unreadable or unexpected values are not defaults.
func viewerDefault(s *model.Context, key string, raw types.Object) bool {
	value, err := s.Dereference(raw)
	if err != nil {
		return false
	}
	if key != "ViewerPreferences" {
		return scalarDefault(key, value)
	}
	preferences, ok := value.(types.Dict)
	if !ok {
		return false
	}
	for name, entry := range preferences {
		entry, err := s.Dereference(entry)
		if err != nil || !scalarDefault(name, entry) {
			return false
		}
	}
	return true
}

func scalarDefault(key string, value types.Object) bool {
	want, ok := viewerDefaults[key]
	if !ok {
		return false
	}
	switch v := value.(type) {
	case types.Name:
		return v.Value() == want
	case types.Boolean:
		return strconv.FormatBool(v.Value()) == want
	default:
		return false
	}
}

func liveReference(s *model.Context, ref types.IndirectRef) bool {
	e := s.Table[ref.ObjectNumber.Value()]
	return e != nil && !e.Free && generation(e) == ref.GenerationNumber.Value()
}
