// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

// SignatureDiscardReason identifies a failed ownership or fidelity proof.
type SignatureDiscardReason string

// SignatureAppearanceClosingLookaheadBytes bounds the physical closing-token proof.
const SignatureAppearanceClosingLookaheadBytes = 4 << 10

// Signature discard proof failures.
const (
	SignatureOwnership              SignatureDiscardReason = "ownership"
	SignaturePermissions            SignatureDiscardReason = "permissions"
	SignatureVisibility             SignatureDiscardReason = "visibility"
	SignatureDegeneratePrint        SignatureDiscardReason = "degenerate_print"
	SignatureAppearanceNonTrivia    SignatureDiscardReason = "appearance_non_trivia"
	SignatureAppearanceEncoding     SignatureDiscardReason = "appearance_encoding"
	SignatureAppearanceBoundary     SignatureDiscardReason = "appearance_boundary"
	SignatureAppearanceClosingLimit SignatureDiscardReason = "appearance_closing_limit"
	SignatureAppearance             SignatureDiscardReason = "appearance"
	SignatureRegeneration           SignatureDiscardReason = "regeneration"
	SignatureTransparencySetting    SignatureDiscardReason = "transparency_setting"
	SignatureCompositing            SignatureDiscardReason = "compositing"
	SignatureContentBoundary        SignatureDiscardReason = "content_boundary"
)

var signatureDiscardRefusal = map[SignatureDiscardReason]*Message{
	SignatureOwnership:           message("signature_discard_ownership", "The source has signature state with an unproved or conflicting owner.", ""),
	SignaturePermissions:         message("signature_discard_permissions", "The source has a permission or validation structure that cannot be discarded safely.", ""),
	SignatureVisibility:          message("signature_discard_visibility", "The signature widget's normal screen and print visibility cannot be preserved as page artwork.", ""),
	SignatureDegeneratePrint:     message("signature_discard_degenerate_print", "The printable signature widget has a degenerate rectangle and an appearance whose lack of ink cannot be proved in print mode.", ""),
	SignatureAppearanceNonTrivia: message("signature_discard_appearance_content", "The printable signature widget has a degenerate rectangle and its decoded appearance contains more than PDF whitespace and comments.", ""),
	SignatureAppearanceEncoding:  message("signature_discard_appearance_encoding", "The printable degenerate signature widget has an appearance with damaged encoding or extra encoded data.", ""),
	SignatureAppearanceBoundary:  message("signature_discard_appearance_boundary", "The printable degenerate signature widget has an appearance with an unproved stream length or malformed closing tokens.", ""),
	SignatureAppearance:          message("signature_discard_appearance", "The signature widget has no provably selected static normal appearance.", ""),
	SignatureRegeneration:        message("signature_discard_regeneration", "The form requests appearance regeneration or its regeneration setting cannot be proved inactive.", ""),
	SignatureTransparencySetting: message("signature_discard_transparency", "The signature widget has a malformed blend mode or alpha setting.", ""),
	SignatureCompositing:         message("signature_discard_compositing", "The signature widget could render differently as page artwork because of stacking or compositing.", ""),
	SignatureContentBoundary:     message("signature_discard_content_boundary", "The original page graphics state cannot be safely isolated from the signature artwork.", ""),
}

var (
	signatureDiscardClosingLimit = message("signature_discard_closing_limit",
		"The signature appearance reaches the {limit}-byte closing-token lookahead limit.", "")
	signatureAppearanceObject = message("signature_appearance_object",
		"The appearance slot references PDF object {object} with generation {generation}.", "")
	signatureDiscardGuidance = message("source_signature_discard_guidance",
		"The source may qualify for an unsigned copy.",
		`If you deliver the original separately and want an unsigned copy, set "{member}": "{policy}" in a plan and run pdfconcat check --plan FILE to see whether the source qualifies.`)
	// XFAWithoutStaticFields explains why an XFA-only source cannot be composed.
	XFAWithoutStaticFields = fixed("xfa_without_static_fields",
		"The source contains XFA form content without a usable static form.", "Supply a PDF with a static form rendition.")
	signatureStateDiscarded = fixed("signature_state_discarded",
		"Composition discards the listed source signature state. Any retained signature mark becomes static page artwork.",
		"Use the original for authentication.")
	signatureDiscardEvidence = message("signature_discard_evidence",
		"Removed state: {fields, plural, one {# populated signature field} other {# populated signature fields}}, "+
			"{widgets, plural, one {# widget} other {# widgets}}, {values, plural, one {# signature value} other {# signature values}}, "+
			"{timestamps, plural, one {# document timestamp} other {# document timestamps}}, "+
			"{permissions, plural, one {# permission structure} other {# permission structures}}, "+
			"{stores, plural, one {# validation store} other {# validation stores}} and "+
			"{flags, plural, one {# signature flag entry} other {# signature flag entries}}.", "")
	undefinedXFAReference = message("undefined_xfa_reference",
		"The XFA declaration references undefined PDF object {object} {generation}.", "")
)

// SignatureDiscardUnsupported explains why signature normalization was refused.
func SignatureDiscardUnsupported(reason SignatureDiscardReason) Explanation {
	if reason == SignatureAppearanceClosingLimit {
		return signatureDiscardClosingLimit.say(Number("limit", SignatureAppearanceClosingLookaheadBytes))
	}
	m, ok := signatureDiscardRefusal[reason]
	if !ok {
		panic("unknown signature discard reason: " + string(reason))
	}
	return m.say()
}

// SignatureAppearanceObject identifies the stream referenced by the located appearance slot.
func SignatureAppearanceObject(object, generation int64) Explanation {
	return signatureAppearanceObject.say(Number("object", object), Number("generation", generation))
}

// SignedSourceRefusal explains a refused signed source and, when the plan
// setting can apply, how to check eligibility for an unsigned copy.
func SignedSourceRefusal(reason Explanation, member, policy string) Explanation {
	return combine(reason, signatureDiscardGuidance.say(Text("member", member), Text("policy", policy)))
}

// SignatureDiscardCounts records the removed state of one admitted source.
type SignatureDiscardCounts struct {
	PopulatedSignatureFields int
	Widgets                  int
	SignatureValues          int
	DocumentTimestamps       int
	PermissionStructures     int
	ValidationStores         int
	SignatureFlagEntries     int
}

// SignatureDiscard returns the typed counts carried by a discard finding.
func (d Diagnostic) SignatureDiscard() (SignatureDiscardCounts, bool) {
	if d.signatureDiscard == nil {
		return SignatureDiscardCounts{}, false
	}
	return *d.signatureDiscard, true
}

// SignatureDiscarded reports the effect on the composed copy with its evidence.
func SignatureDiscarded(counts SignatureDiscardCounts) Diagnostic {
	d := Report(SourceSignatureDiscarded, signatureStateDiscarded())
	d.Identity.Phase = "source_observation"
	d.signatureDiscard = &counts
	count := func(name string, n int) Arg { return Count(name, int64(n)) }
	AttachEvidence(&d, signatureDiscardEvidence.say(
		count("fields", counts.PopulatedSignatureFields), count("widgets", counts.Widgets), count("values", counts.SignatureValues),
		count("timestamps", counts.DocumentTimestamps), count("permissions", counts.PermissionStructures),
		count("stores", counts.ValidationStores), count("flags", counts.SignatureFlagEntries)))
	return d
}

// UndefinedXFAReference explains a broken reference in the original XFA declaration.
func UndefinedXFAReference(object, generation int64) Explanation {
	return undefinedXFAReference.say(Number("object", object), Number("generation", generation))
}
