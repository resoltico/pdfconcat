# Plan v11

A plan is one UTF-8 JSON object with `version: 11`. Use source objects to select
input pages, page items for extra pages, and groups for sections or
shared path scopes. For whole files and plain blanks, the CLI also accepts PDF
operands and `--blank`. See the README for [product scope and boundaries](../README.md#scope-and-boundaries)
and the [installation guide](INSTALL.md) for setup and updates.

For a first run without preparing source PDFs, use
[the generated-only example](#examples). The following plan illustrates a fuller
packet. Save the plan beside `inputs/`. Provide `inputs/cover.pdf`,
`inputs/evidence/report.pdf` with at least seven pages, and
`inputs/evidence/plots.pdf`.

```json
{
  "version": 11,
  "output": "packet.pdf",
  "dir": "inputs",
  "page_defaults": { "size": "A4", "text": { "size": 24 } },
  "page_numbers": {},
  "items": [
    { "source": "cover.pdf" },
    { "contents": {} },
    {
      "title": "Evidence",
      "dir": "evidence",
      "start_on": "odd",
      "divider": {},
      "items": [
        { "source": "report.pdf", "pages": [[2, 4], [7, 7]] },
        { "title": "Figures", "items": [{ "source": "plots.pdf" }] }
      ]
    },
    { "page": { "text": { "value": "Appendix" } }, "count": 2 }
  ]
}
```

## Examples

Start with [generated-only.json](../examples/plans/generated-only.json). It creates
two coloured text pages followed by three blank pages and needs no source PDFs
or external font. From the repository root, with `pdfconcat` on PATH:

```sh
pdfconcat check --plan examples/plans/generated-only.json
pdfconcat build --plan examples/plans/generated-only.json -o generated-pages.pdf
```

The other examples are templates: provide the inputs below or edit their paths.
Paths in this table are relative to the saved plan's directory, including any
`dir` scopes already declared in the plan. Copy a plan into your packet's working
folder before adapting it. CLI `-o` and `--report` paths remain relative to the
shell's working directory. Each source must satisfy the
[source policy](PDF-POLICY.md#source-policy); unless a page minimum is given,
the example includes the whole PDF.

| Plan | Demonstrates | Inputs to provide |
| --- | --- | --- |
| [generated-only.json](../examples/plans/generated-only.json) | Coloured text pages and repeated blanks | None |
| [basic.json](../examples/plans/basic.json) | PDFs mixed with text pages whose size comes from neighbouring sources | `cover.pdf`, `sections/01.pdf`, `sections/02.pdf`, `appendix.pdf` |
| [latvian-text.json](../examples/plans/latvian-text.json) | Latin, Greek and Cyrillic text with the bundled font | `01.pdf`, `02.pdf` |
| [font-file.json](../examples/plans/font-file.json) | A custom font, then an explicit return to the bundled font | `01.pdf`, `02.pdf`, and a supported static TrueType or OpenType CFF1 font at `fonts/Example.ttf` |
| [grouped-directories.json](../examples/plans/grouped-directories.json) | Relative paths in nested directory scopes | `source/cover.pdf`, `source/part-1/01.pdf`, `source/part-1/02.pdf`, `source/part-2/01.pdf`, `source/part-2/02.pdf` |
| [packet-composition.json](../examples/plans/packet-composition.json) | Selected pages, nested sections, a title divider, linked contents, odd starts and numbering | `inputs/cover.pdf`; `inputs/report.pdf` with at least 8 pages; `inputs/figures/plots.pdf` with at least 8 pages |

An ordinary generated text page does not create a section or bookmark. The
composition example uses titled groups and `divider` for that purpose.

## Members and paths

| Member | Meaning |
| --- | --- |
| `version` | Required integer token `11` |
| `items` | Required nonempty array of the four item shapes below |
| `output` | Output PDF; CLI `-o` overrides it |
| `dir` | Scope for relative paths in top-level items |
| `page_defaults` | Default style for page items and dividers |
| `fitting` | Set a displayed-size `target` and optional per-side `tolerance` |
| `page_numbers` | Optional numbering, labels and overlay placement |
| `metadata` | Optional authored `title`, `author`, `subject`, `language` |
| `timestamp` | Optional nonnegative UTC Unix seconds, through 253402300799 |
| `signatures` | `refuse` (default) or explicit `discard` |
| `optional_content` | `refuse` (default) or `flatten-visible-content` |
| `structure` | `preserve` (default) or explicit `discard` |
| `$schema` | Optional editor schema URL; ignored string |

Each item is exactly one of:

- A source object with required `source` and optional `pages` selection.
- A generated item with `page` and optional `count` (default 1).
- A contents item with `contents`.
- A group with nonempty `items` and at least one declared `dir`, `title`,
  `start_on` or `numbering`; `divider` is allowed only with `title`.

Every item may declare boolean `numbering`. Groups pass this eligibility choice
to descendants, and the most specific declaration wins.

Unknown members are errors. Wrong combinations of known members are
`plan_item_shape`; encountered unknown members retain first-fault precedence.
Each source needs its own object; a bare path string is not an item.

The base directory is the named plan file's supplied directory. For stdin it is
`--base-dir`, or the working directory. Source paths and item font files resolve
against their enclosing items directory, changed by top-level/group `dir`.
Output and fonts declared in root `page_defaults` resolve against the base directory.
A group's `dir` applies to its children; a font declared in that group's
`divider` resolves in the enclosing item scope, before the group's `dir`.
CLI output/report paths resolve against the working directory.

Paths are joined lexically: `a/link/../b.pdf` becomes `a/b.pdf`. Absolute paths
remain absolute. Empty/NUL paths are invalid. On Windows, drive-relative `C:x`,
rooted-without-drive `\x`, the characters `< > " | ? *` and control characters, and
stream syntax `name:stream` are refused in every path. Output and report paths
are also refused when a name ends with a dot or space, which Win32 would silently
remove, or is a device name such as `CON` or `NUL`. Ordinary relative, absolute
and UNC paths use `filepath` conventions. Input symlinks to regular files are
supported.

## Source selections

`pages` is a nonempty array of positive inclusive integer pairs, such as
`[[2,4],[7,7]]`. Pairs must ascend without duplicates, overlaps or reversal.
Adjacent pairs normalize to one range. A bound beyond the original source page
count is `source_selection_out_of_range`. Omission and an explicit full-range
selection have the same whole-source behavior. To repeat or reorder material,
use separate source occurrences; there is no page-expression language.

For example, this plan emits source page 3, then pages 1–2, then page 3 again.
Save it beside a `source.pdf` with at least three pages. Each occurrence has its
own ascending selection; a single selection such as `[[3,3],[1,2]]` is refused.

```json
{
  "version": 11,
  "output": "reordered.pdf",
  "items": [
    { "source": "source.pdf", "pages": [[3, 3]] },
    { "source": "source.pdf", "pages": [[1, 2]] },
    { "source": "source.pdf", "pages": [[3, 3]] }
  ]
}
```

PDFConcat validates and hashes the entire source before selection. Every
whole-source refusal applies even to content on omitted pages. The source version
contributes to the output version, and source PageLabels are removed. Selection
composes visible pages and provides no redaction guarantee.

Partial selection requires the admitted source to have no form fields or
widgets. Signature discard can make a signature-only form eligible for partial
selection. If any fields or widgets remain, partial selection returns
`source_selection_form_unsupported`. Full-range forms follow the
[form rules](PDF-POLICY.md#forms-fitting-and-catalog). Fitting and PDF 2.0
appearance compatibility use the retained selected view.

PDFConcat removes local navigation to omitted pages within each source occurrence.
Local links can target only pages retained in their own occurrence. When removal leaves
a link annotation without a navigation binding, PDFConcat removes the annotation
and its tagged object references. Other valid actions on the same link remain.
Retained source bookmarks preserve their native navigation beneath the
innermost authored section. Removed navigation produces
`source_navigation_removed`; an excessive composed outline hierarchy is
`source_outline_depth_unsupported`. Retained relative URI and remote GoTo
actions can resolve differently at the packet location. See
[external action context](PDF-POLICY.md#external-action-context) for the warnings
and the source URI Base policy.

## Sections, title dividers and odd starts

A group with `title` is an authored section. Its JSON pointer is its identity;
repeated titles remain separate sections. Groups without a title only group
or align material and create no navigation entry. Sections nest in authored
order; source bookmarks appear beneath their nearest titled section. Ordinary
generated pages create no section of their own.

Titles are nonempty single-line Unicode strings, not whitespace-only, with no
control or format characters, and at most 10,000 characters. Their original text
is preserved without trimming or normalization. The supported-script, glyph and
font rules below apply when a title is painted in a divider or contents. A
bookmark-only title does not require a font it never uses.

`divider: {}` adds exactly one generated title page before the children. Its
settings layer over root `page_defaults`, but its text is always the section
title. Declaring `divider.text.value` is forbidden, including an empty value.
A section without `divider` adds no title page.

`start_on` is `any` by default or `odd`. An odd boundary inserts at most one blank
immediately before the group when its next physical page would otherwise be
even. Nested starts naturally share the same odd page. The padding uses
the preceding physical sheet's displayed size, or the global fit target. It has
no background, text or page-number overlay. If that size cannot form a supported
generated canvas, fit the packet or omit odd alignment. This describes physical
PDF page positions; it does not configure a printer or impose sheets.

All pages count from 1: covers, contents, dividers, authored blanks and automatic
padding. A section targets its first non-padding page, including its divider.
Its inclusive range excludes its own entry padding but includes child padding.
For example, after cover page 1, an unaligned parent whose first odd-start child
inserts padding page 2 and content page 3 has range `[2,3]`, target 3; the child
has range `[3,3]`, target 3. A section's range start and navigation target can
differ. Reports and navigation retain these physical indexes; authored labels are
resolved separately below.

## Linked contents

At most one `contents` item is allowed, at any position, including inside a
section. It requires at least one authored section. Its optional `title` defaults
to `Contents`; optional `size` defaults to `fitting.target`, otherwise A4. An explicit
size is authored before fitting. Without a contents item, no contents pages are
created, and ordinary plans need no sections.

Contents lists all authored sections once in preorder, including its containing
section, with wrapped titles and resolved target labels. Each clickable row
targets the whole destination page. It does not list itself or imported source
bookmarks. It uses the root `page_defaults.text.font` (bundled Noto Sans when
unspecified), black text, an 18pt repeated heading, 12pt entries, 36pt margins,
12pt indentation per section depth, 6pt row gaps and leading 1.2.
The inherited font applies to headings, entry titles, numeric labels and em dashes;
it must support those characters, including all decimal digits and the em dash used
for layout measurement. Its file path retains the root base-directory scope even
when contents is nested under a group's `dir`. Other `page_defaults` text fields
(value, size, color, positioning and spacing) do not configure contents. Page-number
overlays keep their separate bundled-font policy.
Each row stays on one page. Pagination and link rectangles use the measured
title and label bounds, including the possible em dash. The resolved labels
fit the reserved number column without reflowing titles. PDFConcat refuses
overwide indentation, unsupported text and rows too tall for the available
height. Titles stay whole at the fixed contents text size.

Contents and nonempty generated text reserve the selected overlay edge plus
6 pt of clearance when their own page-number overlay is eligible. Fitting maps
that physical exclusion back into the authored canvas. Large margins can
reduce the available text height. Generated blanks need room only for the
page-number overlay itself.

## Page numbering

Omitting `page_numbers` paints no numbers and authors no PageLabels; contents
then displays physical target pages. An empty object enables these defaults:

| Field | Default | Meaning |
| --- | --- | --- |
| `mode` | `physical` | `physical` or `consecutive` |
| `start` | 1 | Positive integer within the supported page-index range |
| `kinds` | `["source","page","divider","contents"]` | Eligible kinds; `[]` selects none |
| `position` | `bottom-center` | `top-left`, `top-center`, `top-right`, `bottom-left`, `bottom-center`, `bottom-right` |
| `size` | 9 pt | 1–14,400 pt; point number or length string |
| `margin` | 8 mm | 0–14,400 pt; distance from outlined ink to the selected nearest edges |

The inherited item `numbering` override applies first, then kind eligibility.
Automatic padding is never eligible. Physical mode labels eligible physical page
p as `start+p-1`; suppressed pages and padding still occupy physical positions.
Consecutive mode advances only on eligible pages. If an eligible label would
exceed the supported index range, PDFConcat reports the first affected physical
page and the highest usable start for the selected mode before output staging.
Suppression affects both painting and consecutive counting.

Contents uses the target's resolved decimal label, or an em dash (—) for an
unnumbered target. Links retain their original physical target, including an
unnumbered divider. PDF PageLabels agree with these labels and use empty labels
for ineligible spans. Conservative digit bounds include the start offset and
avoid iterative contents pagination. Numbers use bundled Noto Sans with a black fill and a thin white outline.

The complete logical and outlined ink envelopes must fit. A zero margin can fail even
when painted ink fits. Numbers may overlap existing source content; there is no
source-content overlap detector or reflow. Generated text is laid out within the
reserved interval; explicit `overflow: allow` still warns about overflow.
Unfitted source content and geometry remain intact outside the overlay.

## Optional content

Both policies remove [proved-empty optional-content settings](PDF-POLICY.md#optional-content)
and report a source warning. Direct CLI operands use the default `refuse` policy.

Set `"optional_content": "flatten-visible-content"` to opt in to removal of
proved-unused always-on group declarations, always-visible Form controls, or bare
undeclared whole-page wrappers. PDFConcat checks the entire original source,
including pages outside an item's selection. Check and Build identify the original
PDF location and affected items. The packet preserves the artwork on retained
pages and removes the admitted visibility controls.
See the [PDF policy](PDF-POLICY.md#optional-content) for eligibility, effective
versions and the supported wrapper prelude.

## Document identity, time and structure

`metadata` accepts optional strings `title`, `author`, `subject` and `language`.
Values retain authored Unicode, with at most 10,000 characters each. NUL and
characters forbidden in XML 1.0 are refused. `language` uses BCP 47 syntax,
including private-use and unknown well-formed subtags. Repeated variants or
extension singletons, repeated or misplaced script subtags, and other malformed
sequences are refused. No language is inferred. Author is one string, including
any punctuation. Missing fields stay absent; an empty/whitespace title does not
enable DisplayDocTitle.

### Authored language

`metadata.language` is the default shaping language for generated body text,
divider titles and contents headings/rows. Absent language is neutral; private-use
or unmatched well-formed tags use the shaping engine's neutral language-system
fallback. The authored tag and ToUnicode text are preserved. Default navigation
text such as Contents remains English. Imported source language and canonical
decimal page labels retain their meanings.

### Metadata and time

XMP is canonical output metadata. PDF 1.7 also has synchronized Info fields;
PDF 2.0 uses XMP without compatibility Info. The catalog language is the authored
default; imported subtrees retain their source language and narrower overrides.
Only an authored meaningful title enables the generated DisplayDocTitle viewer
preference. Source document titles, dates and viewer directives are not adopted.

Dates are absent by default. `timestamp` supplies creation/modification times in
UTC. The process frontend captures `SOURCE_DATE_EPOCH` as a fallback; the plan
wins, and an overridden environment value is not parsed. Effective malformed,
negative or unrepresentable values are invalid before staging. No timestamp CLI
flag or core environment read is involved.

The same executable and effective declarations/source/font bytes produce the
same PDF bytes across clocks, worker counts and output/report directories.
Equivalent resolved source path spellings do not affect PDF identity. Reports
and cross-toolchain/platform equality are outside this byte guarantee.

### Structure

`structure: "preserve"` is the default. Supported source structure, reading
order, language, attributes, IDs and annotation relationships are retained per
occurrence, pruned for selection and remapped for fitting. Malformed or
unsupported declared hierarchies are refused, including corruption on omitted pages;
use explicit discard or a reviewed source rather than silently losing semantics.
A source with no effective structure tree is untagged: orphan ownership/claims
are removed with a located warning, while page/Form streams remain unchanged.
Numeric MCIDs alone supply no semantic hierarchy. Limited derived-index
corrections can warn without changing retained semantics; conflicting indexes,
duplicate IDs/owners and damaged trees remain errors. See
[structure ownership](PDF-POLICY.md#structure-ownership) for the admission and
normalization rules.
Generated meaningful text is tagged; backgrounds, padding and overlay numbers
are artifacts. `structure: "discard"` explicitly removes structure claims and
ownership before tag validation, with source-loss warnings. This permits unusable
tags. The [classic-xref exception](PDF-POLICY.md#narrow-classic-xref-input-tolerance)
admits proved zero-offset index references and reports each discarded slot.
When a preserve refusal suggests discard for such a reference, the hint
confirms only the affected source's discard admission. Choosing discard
removes structure from the whole packet, including other sources and
generated pages.
Page, content, encoding, security, signature, encryption, form and publication
safeguards still apply. Inspection and build re-admission apply the same
effective policy to the actual source bytes.

A preserved table selection must retain every referenced header element.
Otherwise check and build refuse it before staging; include the header pages,
select the whole source, or explicitly use `structure: "discard"`.

Result `structure.coverage` is `none` when no semantic content is retained or
structure is discarded, `partial` when retained content lacks semantic coverage,
and `complete` when all retained meaningful content is structurally accounted
for. Known coverage survives later failures; unresolved coverage is null.
Sources with actual uncovered content are usable. When the packet's coverage is
`partial`, each such source gets a `source_structure_partial` warning; a packet
with coverage `none` reports that fact once, without per-source warnings.
Blank and artifact-only sources are neutral when combined with covered content.
This does not invent semantics, certify PDF/UA, or replace human
reading-order/accessibility review.
Source PDF/UA identifiers are never copied to the output.

## Signatures

Set the root member `"signatures": "discard"` to compose a copy from sources
whose signature state can be removed with proved ownership and appearance
fidelity. Check and Build apply the setting to the entire source before selection.
Direct inputs and plans using the default `"signatures": "refuse"` refuse
populated signatures, catalog permissions and document timestamps.

Use `pdfconcat check --plan FILE` to determine whether a source qualifies.
`source_signature_discarded` identifies the kinds of state that composition
omits from each affected source and lists its consuming items. Build reports
publication separately.
Any retained signature mark is static page artwork. Keep the original for
authentication. See the [signature policy](PDF-POLICY.md#signatures) for the
visibility and form limits.

## Generated pages and layering

Each `page` item declares a blank or a page with one styled text block; `count`
repeats that page. Use these pages for covers, separators and explanatory inserts,
or build a plan containing only generated pages. Text wraps inside its block;
overflow follows `text.overflow` and never creates another page. Declare separate
page items to continue text manually. Linked contents uses its own pagination.

Each setting comes from item `page`, then root `page_defaults`, then built-ins. Text
members merge individually. `font` is atomic: a file object replaces the whole
choice; `default` explicitly selects the embedded font. `background: none` clears
a fill; `value: ""` clears text. Empty text still validates its selected font.

| Setting | Built-in | Values |
| --- | --- | --- |
| `size` | `inherit` | Paper name or `WIDTHxHEIGHT[unit]` |
| `background` | `none` | `#RGB`, `#RRGGBB`, `none` |
| `text.value` | Empty | Up to 10,000 characters |
| `text.font` | `default` | Built-in Noto Sans or object with `file` |
| `text.size` | 12 pt | Length, 1–14,400 pt |
| `text.color` | `#000000` | RGB hex color |
| `text.anchor` | `center` | Nine-point anchor |
| `text.x`, `text.y` | 0 | Offsets, +x right and +y up |
| `text.width` | Page width minus 72 pt | Length, 1–14,400 pt |
| `text.align` | `center` | `left`, `center`, `right`, `justify` |
| `text.leading` | 1.2 | Baseline distance / font size, 1–10 |
| `text.wrap` | `word` | `word`, `emergency` |
| `text.overflow` | `error` | `error`, `allow` |

`inherit` uses the last page of the nearest preceding selected source. Leading
generated pages use the first selected page of the first following source.
Displayed size means CropBox intersected with MediaBox, rotation applied,
multiplied by UserUnit. Generated pages, dividers and contents never change the
source neighbor used by later inheritance. With `fitting`, inherited pages use
the target size. Without a source or `fitting.target`, give an explicit size. Inherited
generated sides must be 1–14,400 pt; source-only pages are not subject to that
generated-size limit.

Paper names are portrait and match in any letter case: ISO 216 `A0`–`A10` and
`B0`–`B10`, `Letter`, `Legal` and `Tabloid`. Use dimensions such as `297x210mm` for landscape. Each generated side
is 1–14,400 pt. Lengths are JSON numbers in points or decimal strings with an
optional `pt`, `mm`, `cm`, `in` suffix; omitted units mean points. Strings contain
no spaces or exponents. Offsets stay within ±14,400 pt. `fitting.target` accepts the same
sizes except `inherit`.

## Text placement

The anchor is `top-left`, `top`, `top-right`, `left`, `center`, `right`,
`bottom-left`, `bottom`, or `bottom-right`. It attaches the matching point of the
logical text block to the page. Offsets move that block. Alignment positions
individual lines inside it, independently of the anchor.

For nonempty text, the logical block is at least its configured width, even for
a short word; an overflowing line can make it wider. Its height uses font
ascent/descent plus `leading × size` per additional baseline. Ink bounds also
account for bearings and shaped mark offsets. Moving a full-width block sideways
can overflow even when its text looks short; give an appropriate width.

```json
{
  "version": 11,
  "output": "positioned-text.pdf",
  "items": [{ "page": {
    "size": "A4",
    "text": {
      "value": "A narrow text block that wraps",
      "anchor": "top-right", "x": "-20mm", "y": "-20mm",
      "width": "60mm", "align": "left"
    }
  }}]
}
```

Default `wrap: "word"` wrapping is greedy at U+0020. Leading paragraph spaces and
internal space runs are retained; spaces consumed by a wrap disappear at that
break. Trailing spaces have no measured line width and are not justified. NBSP
and other accepted spaces are glyphs, not break opportunities. Justification
stretches interior ordinary spaces on wrapped lines, except the last line of a
paragraph.

For long paths and identifiers, set `text.wrap` to `emergency`. Ordinary wrapping
runs first; oversized tokens are then split into fitting fragments, without
repacking following words into the last fragment. Breaks preserve extended
graphemes, ligatures and shaping dependencies such as kerning. An indivisible
shaping run can still be too wide. Leading indentation stays on the first
fragment and trailing spaces on the last; indentation can still cause overflow.
In this opt-in mode even tokens containing NBSP can split at safe boundaries.
No hyphens or other characters are inserted, and letters/marks are not normalized.
PDF extraction can introduce visual line breaks; uninterrupted copy-and-paste
across wraps is not guaranteed. Keep canonical identifiers and paths in the
caller's authoritative metadata.

Generated pages and title dividers inherit the policy from `page_defaults`; an
explicit `wrap: "word"` overrides it with ordinary wrapping. It does not change
contents or page-number overlay layout. For example, a generated page can declare:

```json
{
  "version": 11,
  "items": [{ "page": {
    "size": "A4",
    "text": {
      "value": "originals/data/Supporting/A11111111111111111111111111111111111111111111111/original/résumé.txt",
      "size": 11, "wrap": "emergency"
    }
  }}]
}
```

Consumers remain responsible for metadata wording, cover organization and
handling genuine layout refusals.

CRLF, CR and LF are line breaks. One final line break adds nothing; adjacent
breaks create an empty line. Letters/marks are not normalized. TAB, other controls,
U+2028/U+2029 and format characters (joiners, bidi controls, soft hyphen) are
refused. Supported scripts are left-to-right Latin, Greek, Cyrillic and suitable
Common/Inherited characters. RTL/complex scripts are refused even if a font has
their glyphs. Missing glyph sequences are errors.

By default, PDFConcat refuses an unsplittable word or fragment wider than the
block or measured bounds outside the available text area. `allow` uses the
measured layout and warns about excess wrap width, bounds outside the available
area or ink crossing a physical page edge. Ink outside the page can be clipped.
Empty text produces no text geometry. Whitespace can have logical bounds
without ink. If the default margins leave a nonempty value less than 1 pt of
text width, supply a valid explicit width or a wider page. Text layout uses
the authored canvas before fitting.

## Fonts

`default` is embedded Noto Sans Regular, with mark shaping and ToUnicode/ActualText
extraction. A file choice may be static TrueType (`glyf`) or OpenType CFF1,
including Adobe Source Serif 4 static OTF. Collections, variable fonts/CFF2,
damaged fonts, restricted embedding and bitmap-only embedding permissions are
refused. No system-font lookup is performed.

Text drawn with the same font shares its embedded program. Unused TrueType glyph
outlines are removed when the font's permissions allow subsetting; otherwise the
original TrueType program is embedded in full. CFF1 fonts always retain every
glyph and are converted to an identity-CID CFF program without an added subset
prefix. To discard an unusable inherited font when clearing text, also set
`font` to `default`.

A font's PostScript name must meet the PDF name-safety policy: a literal hash
followed by two hexadecimal digits is refused by `check` and `build` as
`font_invalid`. Use a font with a different PostScript name. Ordinary hashes and
names resembling subset names remain supported. See the [font metadata
requirements](PDF-POLICY.md#text-and-pruning) and [notices](../internal/legal/THIRD_PARTY_NOTICES.md).

## Strictness and limits

The decoder stops at the first encountered fault: unknown/wrong-case member,
duplicate member, null, wrong JSON type, grammar/range error, trailing data,
invalid UTF-8 or unpaired surrogate. One leading UTF-8 BOM is accepted and counted
in offsets. Offsets are zero-based; line/column are one-based bytes. Only plan
version 11 is supported; version checks follow the same first-fault order.

After an optional leading UTF-8 BOM, empty or JSON-whitespace-only input is
`plan_syntax`; supply a JSON plan object.

Limits: 64 MiB original JSON, 64 group levels, 100,000 authored item nodes
(including groups), and 100,000 explicit selection pairs across the plan.
Aggregate authored text is bounded to 64 MiB independently of JSON encoding;
repeated page counts retain one authored text declaration.
`count` is 1–100,000. The actual generated-page total is at most 100,000,
including dividers, contents and automatic padding. Source selections and
repeated generated runs stay compact; selected source pages have no fixed
page-count cap. Actual totals must fit the backend's representable page
index. These limits are not a constant-memory guarantee.

`count`, page indexes and `version` need integer tokens: `3.0` and `3e0` are
rejected. Missing/unsupported version is
`plan_version_unsupported`; missing items is `plan_type`; empty arrays and low
counts are `plan_value`; excessive/overflowing counts are `plan_limit`.

`pdfconcat schema plan` prints the editor schema. Its title patterns use
Unicode character classes derived from the same rules as the decoder.
Standard JSON Schema cannot
distinguish integer lexemes such as `3` and `3.0`; encoding, duplicate members,
converted unit bounds, platform paths and aggregate limits also require the
decoder. Schema validity alone is not a successful check of a packet.

## Selective fitting and source geometry

Set `"fitting": {"target": "A4", "tolerance": "1pt"}` to keep integer-rounded
595 × 842 pt A4 sheets. The object requires `target`. Omitted `tolerance`
defaults to .01 pt and keeps ordinary two-decimal 595.28 × 841.89 pt A4.
Tolerance accepts a nonnegative length through 14,400 pt. PDFConcat converts
decimal units to physical points before rounding to binary64, so equivalent
lengths such as `1in` and `25.4mm` resolve to the same tolerance. Negative nonzero
values are refused even if they would round to zero. Zero, including signed
zero, requires exact dimensions.

Each ordered displayed side must fall within the fixed target's inclusive
interval, with each endpoint rounded once in float64 arithmetic. The comparison
uses the supplied orientation and the same target for every page. Without
`fitting`, pages keep their native geometry.

Displayed size uses the validated effective CropBox/MediaBox intersection,
rotation and UserUnit. Matching pages retain native origins, boxes, rotation,
UserUnit, clipping and content coordinate systems. They acquire no fitting Form.
Other assembly policies and explicit overlays still apply. Transformed pages use
zero-origin target MediaBox/CropBox, zero rotation and effective UserUnit one.
Their own non-null BleedBox/TrimBox/ArtBox references are omitted with separate
located warnings; default printing bounds apply. Production-print fidelity is
unsupported. See [fitting restrictions](PDF-POLICY.md#fitting).

Odd-start padding uses the preceding expected displayed frame, including
near-target dimensions of kept pages, subject to the generated-page size limits.
Other inherited or default generated canvases use `fitting.target` when
fitting is enabled. Reports record expected frames for generated parts and
[page-size runs](CLI.md#selected-source-page-size-runs) for selected source pages.

Fitting may refuse a finite but ill-conditioned coordinate system before Check
succeeds. The [forward accuracy boundary](PDF-POLICY.md#forward-fitting-accuracy)
protects painting as well as declared page geometry. A large-origin page can keep
its original geometry while requiring reviewed rebasing before transformation.
