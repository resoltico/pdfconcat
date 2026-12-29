# Command line and result v12

PDFConcat combines PDFs directly or follows a JSON assembly plan. Plans add page
selections, sections, navigation and simple text inserts; see the
[product scope](../README.md#scope-and-boundaries) and [plan reference](PLAN.md).

```text
pdfconcat build [options] (--plan FILE|- | ITEM...)
pdfconcat check [options] (--plan FILE|- | ITEM...)
pdfconcat schema plan|result
pdfconcat version [--json]
pdfconcat --version [--json]
pdfconcat licenses
pdfconcat help [COMMAND]
```

`licenses` prints the license notices of PDFConcat and of the third-party code
and fonts inside the executable.

Each `ITEM` is a PDF path or `--blank`. Items retain their supplied order and may
contain only blanks when `--fit-to` supplies their size. A plan cannot be combined
with these direct items.

`pdfconcat COMMAND --help` (or `-h`) and `pdfconcat help COMMAND` show the same
command topic. Bare `help` and root `--help` list commands. Help is plain text.
`pdfconcat --version` prints `pdfconcat X.Y.Z` for a release. Use `pdfconcat version`
for the commit, Go version and platform in text, or `--json` with either form
for the structured version result. Options interleave with operands. `--` ends
option parsing, and a path such as `./--blank` is always a source.

| Option | Meaning |
| --- | --- |
| `--plan FILE`, `--plan -` | Named plan or stdin; excludes source/blank operands |
| `--blank` | Insert one generated page; size comes from a source or `--fit-to SIZE` |
| `-o FILE`, `--output FILE` | Output PDF; overrides plan output, relative to cwd |
| `--base-dir DIR` | Base for stdin plans only |
| `--fit-to SIZE` | Replace the plan fitting policy with this target and the CLI tolerance |
| `--fit-tolerance LENGTH` | Set the absolute per-side tolerance. Requires `--fit-to` in the same invocation |
| `--report FILE` | Full JSON report, relative to cwd |
| `--overwrite` | Permit replacement of existing regular output/report files |
| `--json` | Print one JSON result on stdout; text is the default |
| `--help`, `-h` | Help |

Values accept `--option=value` or separate arguments. Each ordinary option is
single-use; repeated `--blank` operands are allowed.

A separate required value cannot be a recognized option token (including
`--blank`); an omitted value is refused before input or report I/O. To name a
file like an option, use `--report=--json` or `--report ./--json`. A literal
`--` can be an option value; it ends options only when encountered between
options or operands.

Argument diagnostics use `argv:N`, with the command at `argv:0`. Mixing a plan
and direct inputs points to the argument that creates the conflict. A disallowed
base directory points to `--base-dir`. For `schema`, the first selector must be
`plan` or `result`. The diagnostic for surplus selectors points to the first
extra argument.

Direct input arguments refuse populated signature state. If you deliver the
original separately and want an unsigned copy, set `"signatures": "discard"` in
a [plan](PLAN.md#signatures) and run `pdfconcat check --plan FILE` to see whether
the source qualifies. The refusal includes this guidance in text and JSON.
Build reports whether it published the PDF. See the
[signature policy](PDF-POLICY.md#signatures).

## Build, check and fitting

`build` needs output from `-o` or the plan. `check` does not need an output path.
When given a destination, `check` validates its role, existence and parent
directory. Both commands validate fonts, inspect distinct sources, resolve
page ranges and sizes, and lay out text. `check` can write a requested report.
Assembly, staged PDF verification and publication run only in `build` and can
still fail after a successful `check`.

A direct blank inherits the last selected page size of the nearest preceding
source, or the first selected page size of the first following source. With no
source, supply a fit target:

```sh
pdfconcat check --blank --fit-to A4
pdfconcat build --blank --fit-to A4 -o blank.pdf
```

`--fit-to` accepts the sheet grammar in [PLAN](PLAN.md#generated-pages-and-layering).
It replaces the complete policy after plan admission. With no `--fit-tolerance`,
the replacement uses .01 pt. With neither option, the plan supplies the policy.
Pages outside the tolerance are centered proportionally on the chosen sheet,
retaining their artwork clipping, pattern proportions and annotation geometry.
See [PDF policy](PDF-POLICY.md#fitting) for annotation appearance limits, fitting
refusals, forms, destination handling and the effective output version.

Sections, dividers, contents, odd starts and page numbers are declared in
[PLAN](PLAN.md). Its [examples index](PLAN.md#examples) lists ready-to-adapt plans
and their required inputs, including a plan that needs no source PDFs.

`--plan -` reads standard input with the plan byte limit. A read failure or
cancellation during acquisition returns `plan_unreadable` or `interrupted`
without writing a requested report.

PDF sources and output use regular files, not stdin/stdout. To extend an existing
PDF, pass it as the first source and choose a different output path. An output
cannot alias an input, even with `--overwrite`; replacement is not appending.

## Output

Text is the default: stderr holds one line per finding group, written before
stdout's result summary so errors lead. The summary shows only known facts: a
preview row appears once one of its facts is known. `check` names the destination
as `Planned output`; `build` marks an output or report that was not published.
Paths and messages print verbatim, with only control and bidirectional formatting
characters escaped as `\u{XXXX}`, so a path can be copied from the terminal.
With `--json`, stdout holds exactly one capped JSON result and
stderr is empty unless writing stdout fails. `schema result` covers results,
reports and JSON version objects. JSON member order is not a consumer contract.

A stdout write failure, including a closed pipe reader, returns exit 1. When
stderr is available it receives `error: Writing to standard output failed.` with
the operating system's error as `[detail …]`; nothing is guaranteed when stderr
is also broken. Any PDF or report already published remains saved. Its
saved processing facts do not imply that the final stdout summary was delivered.

In text mode, usage errors print diagnostics and a help hint on stderr, with
empty stdout. For build, check and version, an exact `--json` before the option
delimiter selects JSON even when argument parsing fails. A `--` consumed as an
option's required value is not that delimiter. The parser reports the first
fault it encounters while reading arguments. Checks that require the complete
invocation run after parsing.

```json
{
  "format_version": 12,
  "command": "build",
  "status": "ok",
  "output": {
    "path": "/abs/packet.pdf",
    "published": true,
    "sha256": "0000000000000000000000000000000000000000000000000000000000000000",
    "bytes": 11039
  },
  "pages": {
    "source": 1,
    "generated": 1,
    "total": 2
  },
  "fitting": null,
  "diagnostics": [],
  "diagnostics_omitted": 0,
  "report": null,
  "page_numbers": null,
  "metadata": {},
  "timestamp": null,
  "structure": {
    "policy": "preserve",
    "coverage": "complete"
  },
  "numbering": []
}
```

This example assumes fully covered source and generated content. The digest is
illustrative; real digests are lowercase SHA-256 hex.
`output` is null until a path is known. `published` records actual namespace
publication; digest/bytes appear only when true. Page counts are null until
established by the corresponding completed stages. `fitting` contains the admitted
`target` dimensions and resolved `tolerance` in points, or null. An error never invents zero
pages. Warnings do not make an outcome invalid.

| Status | Exit | Meaning |
| --- | ---: | --- |
| `ok` | 0 | No errors; warnings possible |
| `invalid` | 2 | Usage, plan, path, policy, overflow or destination refusal |
| `failed` | 1 | Environment, backend, verification or publication failure |

A path the user can correct is invalid input in every role (source, plan, font,
output, report): a refused name, a missing file or folder, a nonregular file,
denied access, a read-only file or one open in another program. Only faults the
path does not explain, such as a full disk or a device error, select `failed`.
| `interrupted` | 130 | Cancelled |

Processing status precedence is interrupted, failed, then invalid. If rendering
succeeds, the exit follows that status.
Diagnostic presentation keeps output-publication and report-writing failures
first, then interruption, other failures, invalid-input errors and warnings.
Stage/first-use order stays stable within each priority group. This keeps bounded
publication failures and the cause of the overall outcome visible under caps.
The summary groups findings that share a code, file and finding kind into one
entry: `occurrences` counts them, `pdf_pages` and `pdf_objects` hold compact
inclusive ranges of their original pages and objects, and the entry shows the first
occurrence's message, with location and detail only when all occurrences share
them. Findings located in the plan are never grouped. The summary shows at most
20 groups, with `diagnostics_omitted` for the rest. A full report lists every
occurrence, each with `occurrences: 1`. Each entry shows at most 20 consumer
pointers, with `items_omitted`. A full report has no such caps. Omission hints
distinguish a saved report from an unavailable requested report; they do not
recommend reading a failed report.
A saved report holds uncapped processing details but cannot predict its own late
publication/durability error; the final CLI result remains authoritative.

Diagnostics include severity, stable code, free-form English message and, when known,
file, consumer pointers and plan location. Locations have zero-based byte offset,
one-based byte line/column and JSON pointer. Stdin uses a virtual file label.
Messages may change; branch on code/status rather than matching their prose.

Result v12 applies to `check`, `build`, full reports and `version --json`.
Plans use version 11.
Only `source_signature_discarded` carries `signature_discard`. All seven counts
are nonnegative integers and include zero.

| Member | What it counts |
| --- | --- |
| `populated_signature_fields` | Removed populated signature fields, including those containing timestamps |
| `widgets` | Removed widgets owned by those fields |
| `signature_values` | Removed non-timestamp signature dictionaries, including permission-associated signatures |
| `document_timestamps` | Removed signature dictionaries classified by `/DocTimeStamp` or `/ETSI.RFC3161` |
| `permission_structures` | Removed `/Perms` dictionaries |
| `validation_stores` | Removed `/DSS` and catalog `/VRI` entries |
| `signature_flag_entries` | Removed `/SigFlags` entries |

A shared value dictionary is counted once. The counts describe one successfully
normalized source and cover all its consuming items. Use the complete
`--report` for uncapped findings and item references. The warning can survive
a later failure. Consult command status and `output.published` separately.
The counts record PDF state removed during admission. Authentication and
certificate validation require the original.

Text diagnostics include the source or font file, plan line/column and JSON
pointer when known, plus consuming item pointers. PDF findings include the
original object, page or dictionary path when available. Paths and pointers are
quoted. Control characters in paths and messages are escaped while printable
Unicode stays readable. The same 20-diagnostic and 20-consumer limits apply, with
omission counts and report guidance based on actual report availability. JSON
and full reports preserve the original values.

Document metadata/timestamps, resolved numbering spans and structure coverage
are included in results and full reports. Unknown facts are null. Physical
`target_page` and output spans retain physical indexes regardless of numbering.
See the [plan contract](PLAN.md#document-identity-time-and-structure).

Both input modes remove proved-empty optional-content settings. Use
`"optional_content": "flatten-visible-content"` in a plan to allow the other
[admitted optional-content profiles](PDF-POLICY.md#optional-content).
Fitted-destination and optional-content findings describe planned changes.
Use `output.published` to determine whether Build committed a PDF.

## Reports and committed state

Use `--report FILE` to request a full JSON report, including when `check` or
`build` fails. Reporting happens after application execution. A rejected
command line, an unavailable working directory, or a failed stdin plan read
produces no report. Report targets are checked against known plan, font and
source inputs and the output. Each destination needs an existing parent
directory. Existing targets
must be regular files. PDFConcat accepts input symlinks to regular files and
refuses symlinks, directories, and devices as destinations.

When the plan could not be decoded, its inputs are unknown. Choose a fresh
report path in that case. Report publication uses no-replace even with
`--overwrite` to protect inputs that the decoder could not identify.
Existing-target and known-collision refusals use `report_exists`,
`report_not_regular`, `report_is_input` or `report_is_output`.
An atomic no-replace collision uses the same exit 2 and destination code as an
existing target found during preflight (`output_exists` or `report_exists`).
It advises choosing a fresh path. Replacement advice requires preflight to
verify a regular destination distinct from all known inputs.

Before any work, preflight also checks that an existing destination it may
replace can be replaced: a read-only file, a destination folder without write
access, or (on Windows) a file another program holds open without delete
sharing selects `output_unavailable` or `report_unavailable`. Publication
repeats the check and remains the authority.

Existing files are compared by native identity, including hard links. If either
name is absent, PDFConcat compares their resolved parent directories and checks
leaf spellings conservatively. Names in the same directory that differ only in
case, canonical Unicode form, or ignorable or format characters can be refused
even on a filesystem that distinguishes them. Windows and recognized FAT and
SMB volumes also account for DOS spelling and potential short-name aliases when
checking reports or publishing a PDF. For a short-name conflict, choose
different extensions or directories. PDFConcat rechecks report destinations
after PDF publication and report serialization, including when the output was
initially absent. A destination can still fail to write after its parent passes
preflight.

Each invocation starts without saved PDFConcat settings, caches, or job
history. Large source PDFs use snapshots in the operating system's temporary
directory during inspection and assembly. Allow space for concurrent
source inspections and the largest individual assembly source. A
temporary-storage failure reports `source_unreadable` in either stage, with the
input and the scratch operation. Each spill stays bound to its original
directory for reopening and cleanup. The verifier reads the completed PDF
through the owned staging handle, including for destinations with no read
permission bits. It compares the staged length and SHA-256 with the assembler's
emitted bytes before publication.

On macOS and Linux, new output and report files use ordinary umask permissions.
The empty sibling stage takes an existing destination's permission bits before
data is written. Before publication, the final destination check supplies the
replacement's permission bits and the stage is synced with that mode. On
Windows, the mode setting controls the file's read-only attribute. PDFConcat
writes no custom access control list. Temporary filenames leave the full
filesystem filename limit available for the destination. PDF and report stages
stay bound to their original parent directory for cleanup. An observed parent
replacement prevents publication.

A crash or forced termination can leave source snapshots and sibling PDF or
report stages containing document bytes on disk. Later invocations leave these
files in place. A sibling stage is named `.pdfconcat.<random>.tmp`; the leading
dot hides it on macOS and Linux, and on Windows it carries the hidden and
temporary attributes until publication. To remove stages left after a forced
termination, delete matching files beside the destination once no PDFConcat
process is running, for example `Remove-Item -Force .pdfconcat.*.tmp` in
PowerShell (`-Force` includes hidden files) or `rm -f .pdfconcat.*.tmp`. For sensitive jobs, use a private per-job workspace for the
PDF and report destinations and the temporary directory. Before launching
PDFConcat, point `TMPDIR` on macOS and Linux or `TMP` on Windows to the
workspace's temporary directory. Each output or report stage stays beside its
own destination. After the process exits, retain the published files you need
and clean up the workspace.

Without `--overwrite`, publication uses a no-replace rename with a hard-link
fallback. Where the file system supports neither, as exFAT on macOS, PDFConcat
creates the destination exclusively and then renames the stage over that empty
reservation: an existing destination is still refused, and only a process that
removes or replaces the reservation in between can lose its file. With `--overwrite`, publication uses a replacing rename when the
destination rules permit replacement. Reports with unknown inputs still use
no-replace. On Unix, the containing directory is synced after publication. A
trailing sync or temp-cleanup failure can coexist with `output.published: true`
or `report.written: true`. PDF publication and report publication are separate
operations. Use the final CLI result to determine whether the report was written
and whether any trailing operation failed. PDFConcat creates no recovery copies.

A full report adds preorder `sections` with `item`, `title`, nullable `parent`,
`target_page` and `output_pages`. It records `page_numbers` once at packet level.
It includes one compact part per source occurrence, page item run, divider,
contents item or padding span:

```json
{
  "format_version": 12,
  "command": "check",
  "status": "ok",
  "output": null,
  "pages": {
    "source": 0,
    "generated": 2,
    "total": 2
  },
  "fitting": null,
  "diagnostics": [],
  "diagnostics_omitted": 0,
  "report": {
    "path": "/abs/report.json",
    "written": true
  },
  "parts": [
    {
      "item": "/items/0",
      "kind": "page",
      "pages": 2,
      "count": 2,
      "output_pages": [
        1,
        2
      ],
      "size": {
        "width": 100,
        "height": 200
      },
      "output_size": {"width": 100, "height": 200},
      "text": null,
      "input_pages": null,
      "spans": null,
      "page_sizes": null,
      "fields_renamed": null
    }
  ],
  "page_numbers": null,
  "sections": [],
  "metadata": {},
  "timestamp": null,
  "structure": {
    "policy": "preserve",
    "coverage": "none"
  },
  "numbering": []
}
```

Source parts include full-input `input_pages`, hash/byte count, emitted `pages`
and compact `spans` such as `{"source":[2,4],"output":[10,12]}`. Unknown source
mappings and non-source parts use `spans: null`; known source mappings are
nonempty arrays. Divider parts reference their section; padding records
`reason: odd_start` and `before_item`.
Complete leaf ranges partition physical pages 1..N once. Nested section ranges
may overlap. Until the physical page sequence has been resolved, emitted
counts/spans/ranges and section targets stay null, and no padding is predicted.
A later compatibility, numbering, text-layout or build failure can retain a complete predicted sequence.
A nonnull total means the physical sequence is known; it does not establish
successful PDF publication.

Source parts include path, known byte hash/length and actual
`fields_renamed` records. Readable refused sources retain byte facts; unestablished
page counts/ranges remain null. Page items and dividers include `count` and, when
known, authored `size` and measured `text`. Contents and padding parts include
their authored canvas size but no text-layout object. Generated `output_size`
records the expected displayed frame after layout resolves. Source parts have
`output_size: null` and carry their geometry in `page_sizes`. Text bounds stay
in authored coordinates.

Text `bounds` and `ink_bounds` are `[left, bottom, right, top]` in points
(1/72 inch), measured from the lower-left corner of the authored page before
fitting. `bounds` encloses the logical text block; `ink_bounds` encloses its
painted glyphs. For example, `bounds: [10, 20, 70, 50]` describes a block 60 pt
wide and 30 pt high, starting 10 pt from the left edge and 20 pt from the bottom.
It does not describe a width of 70 pt or a height of 50 pt, and fitting to a
different sheet does not convert these reported coordinates.

`text` is null when no generated-text layout is available, including empty text,
an unresolved layout, and source, contents or padding parts. A measured
whitespace-only block can have logical bounds and `ink_bounds: null` because it
paints no glyphs. `font_size` is in points; `font` is `default` for bundled Noto
Sans or the resolved path of the selected font file.

Ranges are inclusive and 1-based. Check ranges and rename warnings are predictions.
Only build records actual field-name mappings. The backend may namespace a later
nonempty form even without a collision; check does not copy its private prefix
algorithm. Check uses null for unestablished mapping facts; [] means an observed empty mapping.

### Selected source page-size runs

Every part has nullable `page_sizes`. Non-source parts use null and retain the
existing authored meaning of `size`. Once complete validated selected geometry
and fit decisions are known, source parts contain nonempty runs:

`[{"source":[2,4],"source_size":{"width":595.28,"height":841.89},"output_size":{"width":595.28,"height":841.89}}]`

`source` is an inclusive original source-page range, not a selected or output
ordinal. `spans` separately owns physical output mapping. Runs combine only
adjacent original pages whose source AND output sizes are exactly equal; gaps and
near-but-distinct dimensions never merge. Dimensions are full-precision positive
finite physical points (1/72 inch), without generated canvas limits.

`source_size` is the pre-fit displayed frame. `output_size` is the resolved
EXPECTED displayed size, not evidence of PDF publication. Without fitting, or on
a kept page, it is the actual source size; on a transformed page it is the target.
Complete known runs survive later refusals and failures even if counts/spans
remain unresolved. Unknown/invalid selections or incomplete geometry use null,
never an empty array or a falsely complete prefix. Standard output may omit parts;
request the existing full report to inspect all runs.

```sh
# Part covering output page 12 (for a successful/published packet).
jq '.parts[] | select(.output_pages != null) | select(.output_pages[0] <= 12 and .output_pages[1] >= 12)' packet.report.json
# Every warning and its source file.
jq '.diagnostics[] | select(.severity == "warning") | {code,file,items}' packet.report.json
# Source identities that were established by inspection.
jq '.parts[] | select(.kind == "source") | {path,sha256,bytes}' packet.report.json
```

## Generate a plan from a directory

Declare the sort order and preserve filenames as array elements. Do not split
filenames on newlines. Plans require valid UTF-8 paths.

### bash and zsh

Globs and `jq --args` preserve quotes and newlines within filenames.
`LC_ALL=C` requests byte order. The example uses bash. In zsh, replace
`shopt -s nullglob` with `setopt NULL_GLOB`. For lists beyond the OS argument
limit, use a program that writes each filename as a separate JSON element.

```sh
( export LC_ALL=C
  shopt -s nullglob
  chapters=()
  for chapter in chapters/*.pdf; do
    [[ -f "$chapter" ]] && chapters+=("$chapter")
  done
  if [[ ${#chapters[@]} -eq 0 ]]; then
    printf '%s\n' 'No PDF files in chapters/.' >&2
    exit 1
  fi
  jq -n '{version: 11, items: ($ARGS.positional | map({source: .}))}' --args "${chapters[@]}" > plan.json ) &&
pdfconcat build --plan plan.json -o book.pdf
```

### PowerShell

Ordinal sorting makes the order explicit. Force a string array even for one
file, and write an explicit UTF-8 file rather than relying on console pipeline
encoding. A leading BOM is accepted.

```powershell
$items = [string[]]@(Get-ChildItem chapters -File | Where-Object { $_.Extension -ieq '.pdf' } | ForEach-Object { 'chapters/' + $_.Name })
if ($items.Count -eq 0) { throw 'no PDF files in chapters/' }
[Array]::Sort($items, [StringComparer]::Ordinal)
@{ version = 11; items = @($items | ForEach-Object { @{ source = $_ } }) } | ConvertTo-Json -Depth 5 | Set-Content plan.json -Encoding utf8
pdfconcat build --plan plan.json -o book.pdf
```


## Diagnostic evidence

Core diagnostics supply the explanation in `message` and, when one applies, a
separate `remedy`; both come from the [message catalog](#message-catalog). Text
output prints the remedy after the message, framed as `Remedy:`; the CLI never
chooses or adds a remedy. Lengths render with two decimals and their unit, and
counts agree in number ("1 page", "5 pages"). Native, backend and library error
text appears only in `detail`, which can also carry observations, measurements
or phase information. `pdf_location` can identify a positive `object` or `page` number,
or a dictionary `path`. Absent fields mean attribution is unavailable.
Source-page numbers refer to the original source, including after selection;
output-page numbers refer to the composed PDF. Source object numbers are captured
before selection and backend renumbering; they are not output object IDs. Paths
are anchored to that original object or its enclosing direct container. Document
collections, outline nodes and destination definitions omit `page` when they have
no owning page; a removed target's original page may instead appear in `detail`.
It is separate from `location`, which identifies plan text. Consumers should
branch on `code`, not backend text or a reported path. `source_validation_notice`
retains backend compatibility evidence, including phase and disposition in
`detail`. A skipped validation notice does not mean that content was removed;
explicitly reported repairs cause a separate `source_unsupported` refusal.

Navigation warnings identify changed bindings and their affected items. Build
combines equivalent inspection and assembly findings, using assembly evidence
when available. Distinct definitions and actions retain their own findings,
including matching entries in the destination dictionary and name tree.
`source_relative_action_context` identifies retained relative URI and remote
GoTo actions that may resolve differently at the packet location. A retained
relative URI with a nonempty source Base reports `source_uri_base_removed`.
Check reports these findings even without an output path. Their PDF locations
identify the action's original binding slot. See the [external action
policy](PDF-POLICY.md#external-action-context).

Check rename warnings identify known source scopes and definitions as
predictions. Build reports the original and assigned names. Layout findings
include a structured plan location when a specific authored value is implicated.
Each finding lists
distinct consuming items in first-seen order. Backend notices expose only
locations the backend supplies.

Warnings merge their consuming `items` only when their code, stable typed
cause/parameters, phase and file/site are equivalent. Message rendering and
opaque backend detail do not define identity; findings without sufficient stable
identity remain distinct. Different viewer entries therefore
remain different findings, including when a source is repeated. Full reports
retain all findings; stdout summaries group them and apply the documented caps.

`source_invalid` means parsing or validation failed. `source_unsupported` means
a supported-fidelity boundary was reached. `source_processing_failed` is a backend
failure, not proof of invalid input. Both invalid and unsupported input select
status `invalid`; a processing failure selects `failed`.

`source_xref_structure_reference_discarded` locates the original discarded
structure index and identifies the matching classic xref row. It accompanies
the structure-discard warning. Check and Build keep `source_invalid` and
exit 2 under preserve when a proved unwritten structure index prevents
admission. The refusal can name the plan discard setting and locate the
proved index. [Classic xref input policy](PDF-POLICY.md#narrow-classic-xref-input-tolerance)

## Diagnostic codes

The [diagnostic registry](../internal/core/diag/codes.go) is authoritative.
Warning class is empty (shown as —); warnings never select an error outcome.

<!-- codes -->

<!-- BEGIN GENERATED DIAGNOSTICS -->
| Code | Severity | Class | Meaning |
| --- | --- | --- | --- |
| `request_invalid` | error | invalid | invalid application request envelope |
| `source_selection_out_of_range` | error | invalid | selected page range exceeds the original source page count |
| `source_selection_form_unsupported` | error | invalid | partial page selection of a source with form fields or widgets is unsupported |
| `source_navigation_removed` | warning | — | navigation to omitted source pages was removed for affected occurrences |
| `source_outline_depth_unsupported` | error | invalid | authored sections and imported bookmarks exceed the supported outline hierarchy |
| `source_form_unsupported` | error | invalid | nonempty forms require identical resolved DR/DA/Q representations |
| `source_relative_action_context` | warning | — | a retained relative external action can resolve differently at the packet location |
| `source_uri_base_removed` | warning | — | source URI Base is removed; retained relative actions may resolve differently |
| `output_required` | error | invalid | build requires an output destination |
| `plan_unreadable` | error | failed | plan file or stdin could not be read for a reason other than the path |
| `plan_too_large` | error | invalid | plan exceeds 64 MiB |
| `plan_syntax` | error | invalid | not one valid JSON object in UTF-8 (incl. trailing data, invalid UTF-8, comments) |
| `plan_version_unsupported` | error | invalid | required plan version is missing or unsupported |
| `plan_unknown_member` | error | invalid | member not defined at that place (case-sensitive) |
| `plan_duplicate_member` | error | invalid | member repeated in one object |
| `plan_null` | error | invalid | `null` anywhere |
| `plan_type` | error | invalid | wrong JSON type |
| `plan_value` | error | invalid | value outside its grammar or range (length, colour, size, anchor, count, …) |
| `plan_item_shape` | error | invalid | an item object without exactly one supported source, page, group or contents shape |
| `plan_limit` | error | invalid | nesting, entries, count, authored text or total generated pages over the limit |
| `path_invalid` | error | invalid | empty path, NUL, Windows drive-relative (`C:x`), rooted-without-drive (`\x`), disallowed character, stream syntax (`name:stream`) or overlong name; for destinations also a trailing dot or space or a device name |
| `output_exists` | error | invalid | output exists and replacement was not authorized |
| `report_exists` | error | invalid | report exists and replacement was not authorized, or plan inputs are unknown |
| `output_parent_invalid` | error | invalid | output parent is absent or is not a directory |
| `report_parent_invalid` | error | invalid | report parent is absent or is not a directory |
| `output_not_regular` | error | invalid | output exists and is not a regular file (directory, symlink, device) |
| `report_not_regular` | error | invalid | same for the report |
| `output_is_input` | error | invalid | output is (or aliases) a plan, font or source file |
| `report_is_input` | error | invalid | report is (or aliases) an input |
| `report_is_output` | error | invalid | report and output are the same file |
| `font_unreadable` | error | failed | font file could not be read for a reason other than the path |
| `font_invalid` | error | invalid | unsupported/damaged static TrueType or CFF1 font, or unsafe PostScript name |
| `font_not_embeddable` | error | invalid | `OS/2.fsType` forbids embedding |
| `text_unsupported_character` | error | invalid | character outside the accepted scripts, right-to-left, control or format character |
| `text_glyph_missing` | error | invalid | the font cannot render a character sequence |
| `text_overflow` | error | invalid | unusable derived text width, or measured block/ink/word overflow with overflow: error |
| `page_size_required` | error | invalid | `inherit` with no source page to inherit from |
| `page_size_too_large` | error | invalid | inherited size above 14,400 pt; give an explicit size |
| `source_unreadable` | error | failed | source read or temporary snapshot I/O failed |
| `source_changed` | error | failed | source bytes or readability at assembly differ from inspection |
| `source_structure_partial` | warning | — | retained source content leaves a partially covered packet incomplete |
| `source_not_pdf` | error | invalid | source has no recognizable PDF header |
| `source_input_invalid` | error | invalid | source input is absent, denied, in use or nonregular |
| `plan_input_invalid` | error | invalid | plan input is absent, denied, in use or nonregular |
| `font_input_invalid` | error | invalid | font input is absent, denied, in use or nonregular |
| `source_xref_entry_ignored` | warning | — | unreferenced zero-offset classic xref entry ignored without changing original source bytes |
| `source_invalid` | error | invalid | PDF parsing or validation failed |
| `source_unsupported` | error | invalid | source structure cannot be composed with the supported fidelity guarantees |
| `source_processing_failed` | error | failed | unexpected inspection or PDF backend failure, including a recovered panic |
| `source_version_raised` | warning | — | source uses keys of a later PDF version than it declares; it is read, and the output written, at that version |
| `source_validation_notice` | warning | — | backend compatibility notice; skipped validation does not establish content removal |
| `source_viewer_settings_removed` | warning | — | source catalog PageLayout, PageMode or ViewerPreferences with a non-default value removed before validation |
| `source_damaged` | error | invalid | broken page tree, missing/malformed content streams, or validation changing page order or encoded contents |
| `source_encrypted` | error | invalid | encrypted, including empty-password encryption |
| `source_signature_discard_unsupported` | error | invalid | signature state cannot be discarded with proved ownership and appearance fidelity |
| `source_signature_discarded` | warning | — | supported source signature state is discarded during composition |
| `source_signed` | error | invalid | signature value, catalog permission structures (`/Perms`) or document timestamp |
| `source_dynamic_form` | error | invalid | source requests NeedsRendering true or contains XFA without a usable static form |
| `source_optional_content` | error | invalid | optional content is present outside the admitted policy |
| `source_optional_content_flattened` | warning | — | composition removes the proved layer's visibility controls and preserves the appearance of retained Form artwork |
| `fit_geometry_unsupported` | error | invalid | the required fitting affine lacks finite usable geometry or supported forward-placement accuracy |
| `fit_annotation_ownership_unsupported` | error | invalid | a multiply bound annotation dictionary belongs to at least one transformed page |
| `fit_print_box_omitted` | warning | — | fitting omits a page's optional printing box; output defaults apply |
| `fit_destination_unsupported` | error | invalid | a retained local destination cannot be mapped to its transformed target |
| `fit_destination_mapped` | warning | — | the fitting plan maps local destination coordinates to a fitted target |
| `source_structure_destination` | error | invalid | retained PDF structure destination cannot be preserved |
| `source_output_incompatible` | error | invalid | retained annotations lack appearances required by the effective PDF 2.0 output |
| `fit_annotation_unsupported` | error | invalid | fitting requires appearances for FreeText, Text icons, Caret, captioned Lines, rotated NoRotate or boundary-crossing artwork; interactive hit areas must stay inside the source frame |
| `fit_annotation_viewer_dependent` | warning | — | viewers can differ in NoRotate annotation placement or orientation when fitting bakes page rotation |
| `fit_form_unsupported` | error | invalid | a widget transforms or its page ownership is unresolved or conflicting while other pages transform |
| `assembly_failed` | error | failed | PDF/text backend failed during assembly or shaping (including recovered panics) |
| `output_write_failed` | error | failed | writing the staged output failed (disk full, permissions) |
| `output_invalid` | error | failed | the staged PDF failed structural or byte verification |
| `output_page_count_mismatch` | error | failed | written page count ≠ expected |
| `output_publish_failed` | error | failed | output publication or staged cleanup failed |
| `report_write_failed` | error | failed | report writing, publication or staged cleanup failed |
| `interrupted` | error | interrupted | cancelled by a signal |
| `text_overflow_allowed` | warning | — | `overflow: allow` and measured text extends past the page or block |
| `form_fields_renamed` | warning | — | pdfcpu namespaces later nonempty forms even without collisions; build reports actual names |
| `form_appearance_regeneration_requested` | warning | — | a source requests `NeedAppearances`; viewers may redraw all fields |
| `destinations_renamed` | warning | — | colliding named destinations were renamed for later occurrences |
| `destinations_dropped` | warning | — | named destinations whose target is not a page of the same document were omitted |
| `source_xfa_removed` | warning | — | XFA removed; the static AcroForm remains |
| `source_structure_orphaned` | warning | — | tree-less source semantic remnants ignored and ownership removed |
| `source_structure_emphasis_normalized` | warning | — | unmapped default-namespace emphasis becomes a generic span |
| `source_structure_aside_normalized` | warning | — | unmapped PDF 1.4 block aside becomes a generic group and loses its aside role |
| `source_structure_index_normalized` | warning | — | derived structure indexes normalized without changing retained semantics |
| `source_structure_removed` | warning | — | source structure claims or ownership discarded by explicit policy |
| `source_page_labels_removed` | warning | — | page labels removed |
| `source_output_intents_removed` | warning | — | output intents removed; output makes no PDF/A or PDF/X claim |
| `source_document_actions_removed` | warning | — | `/OpenAction`, catalog `/AA` or document JavaScript removed |
| `source_active_content_removed` | warning | — | JavaScript, Launch, ImportData, RichMediaExecute or scripted Rendition action removed from retained pages, annotations, fields or outlines |
| `source_attachments_removed` | warning | — | embedded-files name tree or catalog `/AF` removed (page attachments remain) |
| `working_directory_unavailable` | error | failed | The process working directory could not be determined |
| `output_inspection_failed` | error | failed | The output destination could not be inspected |
| `report_inspection_failed` | error | failed | The report destination could not be inspected |
| `output_unavailable` | error | invalid | the existing output is read-only, open in another program, or access to it or its folder is denied |
| `report_unavailable` | error | invalid | the existing report is read-only, open in another program, or access to it or its folder is denied |
| `source_optional_content_empty_removed` | warning | — | composition removes proved-empty optional-content settings |
| `source_optional_content_declaration_removed` | warning | — | composition removes a proved-unused always-on visibility-group declaration |
| `source_optional_content_wrappers_removed` | warning | — | composition removes proved undeclared whole-page visibility wrappers and preserves retained artwork |
| `source_xref_structure_reference_discarded` | warning | — | a discarded structure index referenced a proved zero-offset classic xref entry |
| `source_redundant_extgstate_type` | warning | — | identical ExtGState Type entries collapsed in a source dictionary |
| `source_repeated_trailer_info_removed` | warning | — | all repeated Info entries omitted from a single classic source trailer |
| `usage_unknown_command` | error | invalid | first argument is not a command |
| `usage_unknown_option` | error | invalid | option not defined for the command |
| `usage_missing_value` | error | invalid | option needs a value |
| `usage_invalid_value` | error | invalid | option value not allowed (`--fit-to`, `--fit-tolerance`, `schema` name, …) |
| `usage_conflict` | error | invalid | `--plan` with PDF or `--blank` operands; `--base-dir` without `--plan -`; repeated single-use option |
| `usage_missing_input` | error | invalid | neither `--plan` nor PDF or `--blank` operands |
<!-- END GENERATED DIAGNOSTICS -->

## Message catalog

The [message catalog](../internal/core/diag/catalog.go) owns every explanation
and remedy. Braced names are parameters filled from the finding; `#` is a count
whose sentence agrees in number. Integrators should branch on `code`, never on
this wording.

<!-- BEGIN GENERATED MESSAGES -->
| Message | Remedy |
| --- | --- |
| A page annotation must be an indirect reference to an annotation dictionary. | — |
| The NoRotate annotation on selected page {page} has no usable normal appearance; baking rotation cannot preserve viewer-generated bounds and pivot. | Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes. |
| The Text icon on selected page {page} has no usable normal appearance; its rectangle does not bound the viewer-generated icon, so fitting cannot preserve source clipping. | Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes. |
| The Caret on selected page {page} has no usable normal appearance; fitting cannot preserve its viewer-generated symbol through rectangle and inset changes alone. | Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes. |
| The captioned Line on selected page {page} has no usable normal appearance; fitting cannot preserve viewer-generated caption text layout. | Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes. |
| The FreeText annotation on selected page {page} has no usable normal appearance; fitting cannot preserve its text layout. | Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes. |
| An interactive annotation hit area on selected page {page} crosses the visible source boundary; fitting cannot preserve its clipped interaction region. | Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes. |
| An annotation without a usable normal appearance on selected page {page} crosses the visible source boundary; fitting cannot clip viewer-generated artwork or hit areas. | Supply complete normal appearances and keep interactive hit areas inside the source frame, or use original page sizes. |
| Viewers can differ in the placement or orientation of the "{subtype}" annotation after fitting bakes page rotation. | Use original page sizes to keep the source's viewer-dependent behavior. |
| The PDF 2.0 {subtype} annotation requires an appearance dictionary (AP); source "{source}" requires PDF 2.0 output. | Supply complete annotation appearances or assemble the affected source separately. |
| The operation was interrupted. | — |
| The font could not be prepared for embedding. | — |
| The font's licensing flags do not permit embedding. | Choose a font that permits embedding. |
| The existing destination could not be inspected. | — |
| PDF processing failed. | — |
| Writing the staged output failed. | — |
| Generated text could not be shaped. | — |
| The text contains characters that cannot be rendered. | Use left-to-right Latin, Greek or Cyrillic text with combining marks, U+0020 and U+00A0 spaces and line breaks. |
| The font has no glyph for some characters of the text. | Choose a font that covers every character of the text. |
| Generated text overflows its area. | Shorten or wrap the text, move it, or set overflow "allow". |
| Generated text overflows the width set by "{origin}". | Shorten or wrap the text, move it, or set overflow "allow". |
| The text block is wider than the page. | Reduce the effective text width and address any remaining overflow, or set overflow "allow" for deliberate off-page placement. |
| The text block width set by "{origin}" is wider than the page. | Reduce the effective text width and address any remaining overflow, or set overflow "allow" for deliberate off-page placement. |
| The page requires a fitting transform whose finite geometry or supported forward-placement accuracy cannot be established. | Use original page sizes. |
| An annotation dictionary has multiple retained bindings and at least one page transforms; fitting cannot preserve its coordinate ownership. | Use original page sizes or distinct annotation dictionaries. |
| A form widget transforms or has unresolved or conflicting page ownership while other pages transform. | Use original page sizes or establish kept widget ownership. |
| Source occurrence geometry does not match its resolved fitting owner. | — |
| The source graphics-state composition cannot preserve supported fitting accuracy. | Use original page sizes or a reviewed rebased source. |
| Fitting omits this page's {key} entry; the expected output uses default printing bounds. Production-print fidelity is unsupported. | — |
| An I/O operation failed. | — |
| Could not clean up the staged output PDF. | — |
| Could not clean up the staged report. | — |
| Cannot use temporary storage for a private source snapshot. | Choose a writable temporary directory with enough space. |
| An unreferenced zero-offset classic xref entry was ignored: object {object} generation {generation} in xref revision {revision} at offset {offset}. | — |
| The discarded structure index referenced zero-offset object {object} generation {generation} in xref revision {revision} at offset {offset}. | — |
| The page number has no painted glyphs. | — |
| The physical footer placement is invalid. | — |
| Page number {number} at {position} cannot fit its complete logical and ink bounds. | Reduce page_numbers.size or margin, or use a larger page. |
| Page number {number} at size {size} and margin {margin} cannot fit. | — |
| The page number exceeds the physical page width. | Reduce page_numbers.size or increase the sheet width. |
| The page number extends below the physical page. | — |
| The page number extends above the physical page. | — |
| The page number extends below and above the physical page. | — |
| Its complete logical and ink envelope is {height} high, exceeding the {sheet} sheet height, so a margin change alone cannot fit it. | Reduce page_numbers.size or increase the sheet height. |
| A larger margin fits the page number. | Increase page_numbers.margin to at least {margin}. |
| A smaller margin fits the page number. | Decrease page_numbers.margin to at most {margin}. |
| A larger margin may fit the page number. | Increase page_numbers.margin. If it still does not fit vertically, reduce page_numbers.size or increase the sheet height. |
| A smaller margin may fit the page number. | Decrease page_numbers.margin. If it still does not fit vertically, reduce page_numbers.size or increase the sheet height. |
| The measured footer bounds or physical viewport are invalid. | — |
| The page number belongs to physical page {page}. | — |
| The path is empty or contains a NUL character. | Give a nonempty path. |
| The path names a drive without a root, such as C:file, so it depends on that drive's current folder. | Use an absolute path such as C:\folder\file, or an ordinary relative path. |
| The path starts at the root of the current drive, such as \folder\file, without naming the drive. | Use an absolute path such as C:\folder\file, or an ordinary relative path. |
| The path contains a character that Windows does not allow in file names. | Remove < > " \| ? * and control characters from the names in the path. |
| The path uses alternate data stream syntax (name:stream), which does not name a separate file. | Remove the colon from the file name. |
| A name in the path ends with a dot or space, which Windows would silently remove. | Remove trailing dots and spaces from each name in the path. |
| A name in the path is reserved by Windows for a device, such as CON or NUL. | Choose a different file name. |
| The path or a name in it is too long for the file system. | Shorten the path or the names in it. |
| The file or a folder in its path does not exist. | Check the path for typing errors and that the file exists. |
| Access is denied, or the file or its folder is read-only. | Grant access, clear the read-only attribute, or choose another location. |
| Another program has the file open. | Close the file in the other program and run the command again. |
| A name in the path that must be a folder is a file. | Check the folders in the path. |
| The path does not name a regular file. | Name a regular file, not a folder, device or pipe. |
| The path could not be used. | — |
| A font path must be valid UTF-8 without NUL. | — |
| A page size must be inherit or 1 to 14400 points per side. | — |
| Text must be valid UTF-8 without NUL and at most 10000 characters. | — |
| Text geometry must be finite and within the point limits. | — |
| Text size and width must be at least 1 point, and leading must be 1 to 10. | — |
| A text style value is unknown. | — |
| Paths must be valid UTF-8 without NUL. | — |
| The timestamp must be Unix seconds from 0 through 253402300799. | — |
| Structure must be preserve or discard. | — |
| Signatures must be refuse or discard. | — |
| Optional content must be refuse or flatten-visible-content. | — |
| The page-number declaration is invalid. | — |
| The page-number position is unknown. | — |
| Page-number kinds must select source, page, divider or contents, each once. | — |
| The page-number mode must be physical or consecutive. | — |
| The page-number start must fit the positive page-index range. | — |
| The page-number margin must not be negative. | — |
| Authored text exceeds 64 MiB. | — |
| Group nesting exceeds 64 levels. | — |
| Items must not be empty. | — |
| The plan exceeds 100000 authored items. | — |
| An item must be a source item, page item, contents item or useful group; a divider requires a title. | — |
| The item graph contains a cycle. | — |
| Item identities must be nonempty, valid and unique. | — |
| A source pages selection must not be empty. | — |
| A source path must be valid and nonempty. | — |
| Source page ranges must be positive, ascending and disjoint. | — |
| The plan exceeds 100000 source selection pairs. | — |
| A generated page count exceeds 100000. | — |
| A generated page count must be at least 1. | — |
| Contents requires a valid title and size, and may occur only once. | — |
| A directory must be valid UTF-8 without NUL. | — |
| A group start must be any or odd. | — |
| A section title must be visible single-line text without control or format characters. | — |
| Authored and derived item identities must be unique. | — |
| Divider text is supplied by its section title. | — |
| A divider requires a titled section. | — |
| The plan exceeds 100000 generated pages. | — |
| Contents requires at least one titled section. | — |
| Metadata contains a character forbidden in XMP XML 1.0. | — |
| Metadata must be valid UTF-8 without NUL and at most 10000 characters per value. | — |
| The language must be a syntactically valid BCP 47 tag with unique variants and extension singletons. | — |
| Source physical dimensions must be finite and positive. | — |
| The page-number start exceeds the supported page-index range. | — |
| A length must be within ±14400 points. | — |
| A length is outside its point range; positive lengths must be at least 1 point. | — |
| Each page side must be 1 to 14400 points. | — |
| A colour must be #RGB or #RRGGBB. | — |
| The number is outside the supported finite range. | — |
| The plan has not been admitted. | — |
| Source inspection facts are unavailable. | — |
| Selected source ranges and page count disagree. | — |
| A source must contain at least one retained page. | — |
| The packet exceeds the supported page-index range. | — |
| The selected source page count exceeds the supported page-index range. | — |
| Generated pages exceed 100000, or the contents page count is unavailable. | — |
| A generated page has no page size: there is no source page to inherit from. | Give an explicit page size or a fitting size. |
| An inherited generated-page side is smaller than 1 point. | Give an explicit page size. |
| An inherited page exceeds 14400 points. | Give an explicit page size. |
| The preceding physical page cannot supply a supported odd-start blank. | Fit the packet or omit odd alignment. |
| The page geometry cannot be used for fitting. | — |
| The plan must be one JSON object; trailing data is not allowed. | — |
| The plan is empty. | Provide a JSON plan object. |
| The plan is not one valid JSON object in UTF-8. | — |
| A member is repeated in one object. | — |
| The value has the wrong JSON type. | — |
| null is not allowed. | — |
| An object member was expected. | — |
| The plan exceeds 64 MiB. | — |
| The plan has no version. | Set version to {version}. |
| The required member items is missing. | — |
| A packet may contain at most one contents item. | — |
| A title exceeds 10000 characters. | — |
| Titles must be single-line text without control or format characters. | — |
| A title must not be empty or whitespace-only. | — |
| Text exceeds 10000 characters. | — |
| Leading must be 1 to 10. | — |
| Source page indexes must be JSON integers. | — |
| Source page indexes must use positive integer tokens. | — |
| A source page index is outside the supported positive range. | — |
| Source page indexes start at 1. | — |
| Source page ranges must be ascending inclusive pairs. | — |
| count must be a JSON number. | — |
| count must use an integer token, such as 3 (not 3.0 or 3e0). | — |
| count exceeds 100000. | — |
| count must be at least 1. | — |
| Fitting requires a target member. | — |
| A font requires a file member. | — |
| Unknown member "{name}". | Member names are case-sensitive. |
| The plan version is not supported. | Set version to {version}. |
| The version must be a JSON integer. | Set version to {version}. |
| Expected {expected}, received {received}. | — |
| The value must be one of: {values}. | — |
| "{text}" is not a valid length. | Use a decimal number with pt, mm, cm or in. |
| "{text}" is not a valid page size. | Use a paper name or WIDTHxHEIGHT with an optional unit. |
| Fitting requires finite page sides from 1 through {limit}. | — |
| The fitting tolerance must be from 0 through {limit}. | — |
| Page numbering exceeds the limit at physical page {page}. | Set page_numbers.start to at most {start} in {mode} mode. |
| Unknown {kind} "{value}". | — |
| An unexpected failure occurred. | — |
| The destination is not a regular file. | Choose a different path. |
| The destination exists. | Choose a new path or authorize replacement. |
| The destination already exists. | Choose a new path. |
| The report destination exists and the plan inputs are unknown. | Choose a new report path. |
| The destination's file identity could not be established. | — |
| The destination folder "{parent}" does not exist or is not a directory. | Choose an existing directory or create it. |
| The destination is the same file as input "{input}". | Choose a different filename or directory. |
| The plan generates more than 100000 pages before contents and padding. | — |
| An item must be a source object, page object, contents object or group object. | For example: '{"source":"source.pdf"}'. |
| Cannot determine the working directory. | — |
| A contents title has a word wider than its column. | Shorten it or choose a larger canvas. |
| A contents title has no visible row. | — |
| A contents title's painted ink crosses its number column. | Shorten it or choose a larger canvas. |
| A destination outside its source document will be omitted. | — |
| A form-field reference is missing, free, or has the wrong object generation. | — |
| A page content stream is missing, has the wrong generation, or is not a stream. | — |
| A page content stream references a missing or free object, or the wrong object generation. | — |
| A Page has non-null Kids; readers may drop its content. | — |
| A page-tree reference is missing, free, or has the wrong object generation. | — |
| A populated signature field is unsupported because composition cannot preserve its signature assurance. Unsigned null fields are allowed. | Deliver the original separately. |
| A rectangle must contain four coordinates. | — |
| A resource dictionary shared with an annotation or field is unsupported; upstream validation would discard that role. | — |
| A structure bounding box has no page scope; fitting cannot preserve its geometry. | Use original page sizes or a reviewed source with explicit page association. |
| A whole contents row cannot fit beneath the heading and above the page-number exclusion. | Shorten the title, use a larger canvas or reduce page-number size/margin. |
| An absent IDTree is derived from unique validated structure IDs; retained semantics are unchanged. | — |
| An outline reference is missing, free, or has the wrong object generation. | — |
| An output destination is required for build. | Give an output path. |
| An unclaimed stale ParentTree entry is omitted; retained semantic ownership is unchanged. | — |
| Assembly facts do not match their owning parts. | — |
| Authored sections and imported bookmarks exceed the PDF backend's supported outline hierarchy. | Reduce section nesting or source bookmark depth. |
| Colliding destination names were renamed for this occurrence. | — |
| Composition facts do not match their owning parts. | — |
| Contents heading and page-number exclusion leave no room for entries. | Use a larger canvas or reduce page-number size/margin. |
| Contents heading does not fit its width. | Shorten it or choose a larger canvas. |
| Contents heading ink crosses its right margin. | Shorten it or choose a larger canvas. |
| Contents indentation and number column leave no usable title width. | Reduce section nesting or choose a larger canvas. |
| Contents margins leave no usable heading width. | Choose a larger canvas. |
| Contents requires at least one authored section. | — |
| Contents title and number bounds cannot fit in the available row. | Use a larger canvas or reduce page-number size/margin. |
| Cyclic form default resources are unsupported for compatibility comparison. | — |
| Default margins leave no usable text width. | Give an explicit width of at least 1 point or a wider page. |
| Destination name tree exceeds depth 64. | — |
| Destination name tree repeats a node. | — |
| Direct items exceed the authored item or generated-page budget. | — |
| Direct object nesting exceeds 128. | — |
| Document JavaScript will be removed. | — |
| Duplicate destination byte-string keys are unsupported. | — |
| Effective SOURCE_DATE_EPOCH must be Unix seconds from 0 through 253402300799. | — |
| Embedded-file indexes will be removed. | — |
| Encrypted sources are unsupported, including PDFs that open without a password. | Request an unrestricted, unencrypted assembly copy or deliver the originals separately. |
| The local destination coordinates cannot be represented after fitting. | — |
| Fitting cannot preserve the edge alignment of this destination on a rotated target. | — |
| The fitting plan maps local destination coordinates to the fitted target page. | — |
| The retained structure destination cannot be preserved. | — |
| Fitting source form widgets is unsupported. | — |
| Form default resources are nested too deeply for compatibility comparison. | — |
| A form field tree member must resolve to a dictionary. | — |
| Form field tree exceeds the supported depth of 64. | — |
| Form field tree repeats a node. | — |
| Invalid application request. | — |
| Navigation targets omitted from this source occurrence were removed. | — |
| No structure hierarchy is supplied; orphan structure claims/ownership are omitted and meaningful source content remains untagged. | — |
| Nonempty forms require identical resolved DR/DA/Q representations; these differ. | Assemble separately or flatten with a suitable PDF tool. |
| Odd destination name array. | — |
| Outline nodes must be distinct indirect objects. | — |
| PDF validation changed the page sequence or original encoded content streams. | — |
| Page content could not be decoded completely. | Obtain a reviewed repair or deliver the original separately. |
| Page content streams must be indirect references to existing streams. | — |
| Page content uses an unsupported encoding. | Supply a reviewed, readable PDF or deliver the original separately. |
| Page Contents must resolve to a stream or an array of existing streams. | — |
| Page Contents references a missing or free object, or the wrong object generation. | — |
| Page has no effective MediaBox. | — |
| Page must have finite positive displayed physical dimensions. | — |
| Page-number exclusion leaves no usable text height. | — |
| Page rotation must be a finite multiple of 90 degrees. | — |
| Page's effective CropBox–MediaBox frame must have finite positive dimensions. | — |
| Page tree contains a direct, repeated or cyclic node. | — |
| Page tree exceeds the supported depth of 64. | — |
| Page UserUnit must be a finite positive number. | — |
| Pages requires nonempty Kids. | — |
| Partial selection of sources containing form fields or widgets is unsupported. | Select the whole source or flatten it with a suitable PDF tool. |
| pdfcpu namespaced fields in this occurrence; the report contains the actual mapping. | — |
| Predicted: colliding destination names will be renamed for affected occurrences. | — |
| Predicted: pdfcpu may namespace this later form, including distinct names; build records actual mappings. | — |
| Report and output must be different files. | — |
| Resolved contents item is missing. | — |
| Retained source content has incomplete structural coverage; preservation does not invent missing semantics. | — |
| Selected ranges must be ascending and disjoint. | — |
| Signature values are not supported; unsigned signature fields are allowed. | — |
| Source inspection returned inconsistent occurrence ownership. | — |
| Source occurrence facts are unavailable. | — |
| Source structure claims and ownership are discarded by explicit policy. | — |
| Source URI Base is removed; retained relative URI actions may resolve differently. | — |
| Source viewer settings are omitted from composed output. | — |
| Sources for which the PDF validator reports repairs are unsupported. | Obtain a reviewed repair or deliver the original separately. |
| The composed PDF could not be verified. | — |
| The composed PDF failed final validation. | — |
| The composed PDF failed output verification. | — |
| The composed PDF required an unsupported repair. | — |
| The declared source structure cannot be preserved. | Use structure: "discard" for untagged output, obtain a reviewed repair, or deliver the original separately. |
| The original NeedAppearances request is retained as a viewer request, not regenerated artwork. | — |
| The original source entry is omitted by output policy. | — |
| The PDF backend could not be initialized. | — |
| The PDF backend failed during assembly. | — |
| The PDF backend failed unexpectedly. | — |
| The PDF could not be parsed or validated. | Obtain a reviewed repair or deliver the original separately. |
| The PDF validator reported a compatibility notice. | — |
| The same destination byte name has conflicting name-tree and legacy targets; this combination is unsupported. | — |
| The selected structure cannot preserve table header associations. | Include the referenced header pages, select the whole source, or explicitly discard structure. |
| The serialized PDF disagrees with the resolved contract. | — |
| The source declares a signature or timestamp value whose assurance composition cannot preserve. Signatures are not authenticated. | Deliver the original separately. |
| The source declares a signature or timestamp whose assurance composition cannot preserve. | Deliver the original separately. |
| The source is not a PDF: no recognizable PDF header was found. | — |
| The source requests dynamic rendering, whose generated appearance composition cannot preserve. | Deliver the original separately. |
| The source requests viewer-regenerated field appearances. | — |
| The source structure cannot be preserved. | — |
| The source structure is malformed or unsupported. | — |
| Unbound marked-content IDs supply no hierarchy; meaningful source content remains untagged. | — |
| Unbound source marked-content IDs are ignored by explicit structure discard; streams are unchanged. | — |
| PDF cross-reference entry zero must be free. | — |
| The navigation binding has an invalid value. | — |
| A local GoTo action requires a destination array or name. | — |
| The local destination has an invalid mode or operand list. | — |
| Unsupported destination coordinate value. | — |
| Unsupported literal-hash name identity; upstream may decode it twice. | — |
| Widget Rect must contain four coordinates. | — |
| XFA will be removed; static fields remain. | — |
| Output Form content could not be decoded completely. | — |
| The source declares catalog permission structures, which composition does not preserve. Certification is not authenticated. | Deliver the original separately. |
| Document timestamps are not supported. | — |
| The source has optional-content settings or bindings outside the composition policy for visibility layers. | Deliver the original separately. |
| The source does not match a supported always-on visibility layer profile. | — |
| The drawing stream contains an optional-content marked operator outside the admitted profiles. | — |
| The drawing stream could not be proved independent of optional content. | — |
| The drawing stream's encoded data ended before decoding completed. | — |
| The drawing stream could not be decoded completely for optional-content proof. | — |
| The drawing stream uses an unsupported encoding for optional-content proof. | — |
| Optional-content proof reached a byte limit while processing drawing data. | — |
| PDFConcat kept one Type entry because every occurrence in this dictionary named ExtGState. | — |
| PDFConcat omitted all repeated entries in the source trailer's Info slot. | — |
| The layer qualifies for flattening. The composition plan removes its visibility controls and preserves the appearance of Form artwork retained after page selection. | — |
| The original Fields collection is a possible rename scope; no actual new name is predicted. | — |
| A retained relative external action can resolve differently at the packet location. | — |
| The composition plan removes the source’s empty optional-content settings. | — |
| The composition plan removes a proved-unused, always-on visibility-group declaration. | — |
| The composition plan removes the source’s undeclared whole-page visibility wrappers and preserves the enclosed artwork on pages retained after selection. | — |
| The block Aside became a generic Div grouping. Its distinct aside role was lost. | — |
| Destination definition "{name}" has no page target in the original source. | — |
| Expected {expected, plural, one {# output page} other {# output pages}}; the output has {actual, plural, one {# page} other {# pages}}. | — |
| Target original source page {page} is object {object} {generation}. | — |
| Font PostScript name "{name}" contains a literal hash followed by two hexadecimal digits that the PDF backend may decode again. | Use a font with a different PostScript name. |
| Glyph ink crosses a physical page edge and can be clipped. Ink spans {axis} {start} to {end} on a sheet spanning 0 to {limit}. | — |
| Glyph ink exceeds the available text area. Its {axis} bounds span {start} to {end}, with {lower} to {upper} available. | — |
| Text layout exceeds the available text area. Its {axis} bounds span {start} to {end}, with {lower} to {upper} available. | — |
| Text exceeds the configured wrap width. | — |
| Original destination "{original}" is now "{replacement}". | — |
| Original field "{original}" is now "{replacement}". | — |
| Page-tree Count disagrees with {leaves, plural, one {# leaf} other {# leaves}}. | — |
| Page-tree node {object} has no supported Type. | — |
| Page-tree object {object} is missing or empty. | — |
| {site} is omitted. | — |
| {key} will be removed from the output catalog. | — |
| Selected range [{first},{last}] is outside the source's {pages, plural, one {# page} other {# pages}}. | — |
| The source file "{path}" changed after inspection. | — |
| A retained source reference points to undefined PDF object {object} {generation}. | — |
| The navigation binding references undefined PDF object {object} {generation}. | — |
| Unsupported literal-hash dictionary key "{key}"; upstream would change its identity. | — |
| The source has effective PDF version {effective}. These visibility controls require PDF {minimum} or later for composition. | Deliver the original separately. |
| The default policy refuses visibility layers. This source qualifies for the plan setting "optional_content": "{option}". | Deliver the original separately if its visibility controls must be preserved. |
| A reference reached from the repeated trailer Info entries points to undefined PDF object {object} {generation}. | — |
| Original visibility group "{name}". | — |
| The targetless outline leaf was omitted. Target original source page {page} is not retained. | — |
| The targetless outline leaf was omitted. | — |
| Destination definition "{name}" was omitted. Target original source page {page} is not retained. | — |
| Destination definition "{name}" was omitted. | — |
| The action edge was removed with its dependent Next subtree; invalid local target at source object {object} {generation} {path}. Target original source page {page} is not retained. | — |
| The action edge and dependent Next subtree were removed; the invalid local target is source object {object} {generation} {path}. | — |
| The source navigation binding was removed. Target original source page {page} is not retained. | — |
| The source navigation binding was removed. | — |
| Original destination "{name}" collides; no actual replacement name is predicted. | — |
| Detached {entries, plural, one {# structure claim or ownership entry} other {# structure claims or ownership entries}}; page and Form streams are unchanged. | — |
| Detached {entries, plural, one {# claim or ownership entry} other {# claims or ownership entries}} without changing page or Form streams. | — |
| Key {key}, target {target}: no source object claims this key; forward hierarchy and all live reverse bindings were validated. | — |
| Indexed {ids, plural, one {# existing structure ID} other {# existing structure IDs}}; no ID or content was invented. | — |
| Inspection found a retained relative action. URI Base at source object {object} {generation} {path} is omitted. | — |
| Assembly found a retained relative action. URI Base at source object {object} {generation} {path} is omitted. | — |
| Inspection found a retained relative {kind} action. | — |
| Assembly found a retained relative {kind} action. | — |
| Inspection found a retained relative {kind} action. The file specification uses {keys} for relative paths. | — |
| Assembly found a retained relative {kind} action. The file specification uses {keys} for relative paths. | — |
| The marked-content operator requires property "{name}" in its resource scope. | — |
| The Tf operator requires font "{name}" in its resource scope. | — |
| Operator "{operator}" at decoded byte {offset} violates the single outer optional-content wrapper profile. | — |
| The undeclared page wrapper qualifies for removal with the plan setting "optional_content": "{option}". The default policy refuses it. | — |
| The explicit {role} emphasis role becomes a generic span. Visible bold or italic painting stays the same. | — |
| A structure index refers to an unwritten object. | Use a v11 plan with "structure": "discard" only if untagged output for the whole packet is acceptable. |
| A {kind} action, which can run code or launch a program, is removed from retained content. | Deliver the original separately if its scripts or launch actions are needed. |
| The PDF declares version {declared} but uses keys of version {required}, so it is read as version {required}. | — |
| The source has signature state with an unproved or conflicting owner. | — |
| The source has a permission or validation structure that cannot be discarded safely. | — |
| The signature widget's normal screen and print visibility cannot be preserved as page artwork. | — |
| The printable signature widget has a degenerate rectangle and an appearance whose lack of ink cannot be proved in print mode. | — |
| The printable signature widget has a degenerate rectangle and its decoded appearance contains more than PDF whitespace and comments. | — |
| The printable degenerate signature widget has an appearance with damaged encoding or extra encoded data. | — |
| The printable degenerate signature widget has an appearance with an unproved stream length or malformed closing tokens. | — |
| The signature widget has no provably selected static normal appearance. | — |
| The form requests appearance regeneration or its regeneration setting cannot be proved inactive. | — |
| The signature widget has a malformed blend mode or alpha setting. | — |
| The signature widget could render differently as page artwork because of stacking or compositing. | — |
| The original page graphics state cannot be safely isolated from the signature artwork. | — |
| The signature appearance reaches the {limit}-byte closing-token lookahead limit. | — |
| The appearance slot references PDF object {object} with generation {generation}. | — |
| The source may qualify for an unsigned copy. | If you deliver the original separately and want an unsigned copy, set "{member}": "{policy}" in a plan and check that plan to see whether the source qualifies. |
| The source contains XFA form content without a usable static form. | Supply a PDF with a static form rendition. |
| Composition discards the listed source signature state. Any retained signature mark becomes static page artwork. | Use the original for authentication. |
| Removed state: {fields, plural, one {# populated signature field} other {# populated signature fields}}, {widgets, plural, one {# widget} other {# widgets}}, {values, plural, one {# signature value} other {# signature values}}, {timestamps, plural, one {# document timestamp} other {# document timestamps}}, {permissions, plural, one {# permission structure} other {# permission structures}}, {stores, plural, one {# validation store} other {# validation stores}} and {flags, plural, one {# signature flag entry} other {# signature flag entries}}. | — |
| The XFA declaration references undefined PDF object {object} {generation}. | — |
| Cannot read the plan. | — |
| Cannot read the font file. | — |
| Cannot read the source file. | — |
| The source file could not be read again for assembly. | — |
| Cannot write the output PDF. | — |
| Cannot verify the staged output PDF. | — |
| Publishing the output PDF failed. | — |
| Writing or publishing the report failed. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. The matrix must be an exact identity. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. Each prelude operator can appear once, with the matrix before the graphics state. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. The graphics-state resource could not be resolved in the effective page resources. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. The graphics-state resource must be a dictionary. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. The graphics state contains an entry other than /RI or /Type. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. The graphics state contains an explicit null entry. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. The graphics state's /Type must be /ExtGState when supplied. | — |
| The optional-content wrapper has a disallowed prelude operator "{operator}" at decoded byte {offset}. The graphics state requires a valid /RI rendering intent. | — |
<!-- END GENERATED MESSAGES -->
