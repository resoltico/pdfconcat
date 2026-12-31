# Changelog

## [Unreleased]

## [0.24.3] - 2026-12-31

### Action required

- Use the verified saved installer when updating from PDFConcat v0.24.2. [Cutover](docs/INSTALL.md#switch-from-pdfconcat-v0242)
- Use system curl.exe 8.4.0 or later for Windows launcher HTTPS, or a verified local mirror. [Installation](docs/INSTALL.md#download-and-verify-latest)

### Changes

- Run the installed engine's `status` to verify versions and recorded PATH edits. [Updates](docs/INSTALL.md#update-with-the-installed-engine)

### Contributors

- Use the native Tectrun smoke harness for release checks. Source archives omit the standalone installers and their tests. [Qualification](CONTRIBUTING.md#qualification-and-publication)
- Package release artifacts with GoReleaser 2.20.7.

## [0.24.2] - 2026-12-29

### Action required

- Use `pdfconcat version` for text build metadata. `pdfconcat --version` prints only the command and version for installer checks. [Command line](docs/CLI.md)
- Uninstall a legacy-managed copy with its exact release installer before installing the Tectrun-managed release. [Installation](docs/INSTALL.md#tectrun-managed-releases)
- Use curl for HTTPS installation on macOS and Linux, or the system curl.exe on Windows. [Installation](docs/INSTALL.md#download-and-verify-latest)
- Pass `--install-dir` and `--no-modify-path` to the Tectrun PowerShell launcher. Use the installed engine for removal. [Installation](docs/INSTALL.md#tectrun-managed-releases)

### Changes

- Use the installed Tectrun engine to update or uninstall PDFConcat. Uninstall works offline. [Installation](docs/INSTALL.md#tectrun-managed-releases)

### Contributors

- Verify shared installer harnesses against the existing source pin. Native Windows tests require a live prior executable during an update.
- PR snapshots use version `0.0.0` so all seven native lanes can qualify the exact Tectrun bundle and legacy migration before merge. [Qualification](CONTRIBUTING.md#qualification-and-publication)
- Enable immutable releases and use a canonical stable tag for publication. The Linux and Windows exact-tag installer checks gate Latest. [Release procedure](CONTRIBUTING.md#release)
- The Tectrun cutover also holds Latest until the installed engine updates to the staged tag from a verified older fixture. [Qualification](CONTRIBUTING.md#qualification-and-publication)

## [0.24.1] - 2026-12-18

### Fixed

- On Windows, report that the archive SHA-256 matches its checksum entry. On all platforms, name the checksum file when verification fails. ([#89](https://github.com/resoltico/pdfconcat/issues/89))

### Contributors

- Fail installer qualification if the Bash harness exits before completing the requested checks.

## [0.24.0] - 2026-12-17

### Action required

- Deliver originals separately if scripts or launch actions matter. PDFConcat removes these actions with warnings and omits their successor arrays. [Active content](docs/PDF-POLICY.md#active-content)
- Accept result `format_version` 12: summaries group repeated findings with `occurrences`, `pdf_pages` and `pdf_objects`; full reports keep every occurrence. [Output](docs/CLI.md#output)
- Treat exit 2 as the result of any path problem: missing, denied, in-use, nonregular or refused paths in every role are now `invalid` with typed causes, never exit 1. [Exit status](docs/CLI.md#output)
- On Windows, rename paths using `< > " | ? *`, control characters or `name:stream`, and destinations ending in a dot or space or named like `CON`. [Paths](docs/PLAN.md#members-and-paths)

### Changes

- Install and uninstall report the target, planned PATH edits and any backup before activation or removal. [Installation](docs/INSTALL.md)
- `help build` and `help check` list options, size syntax and one example, and link to the documentation for plans, output and PDF policy instead of repeating policy prose.
- On Windows, staged `.pdfconcat.*.tmp` files are hidden and temporary until publication. See [cleanup after forced termination](docs/CLI.md).
- Paper names match in any letter case and cover ISO 216 A0–A10 and B0–B10, besides Letter, Legal and Tabloid, in plans and `--fit-to`. See [plan sizes](docs/PLAN.md).
- Untagged packets no longer warn per source: `source_structure_partial` appears only with `partial` coverage, and removed viewer settings warn only when they differ from the PDF default.
- Text output prints findings first, one line per group, shows paths verbatim with only control and bidi characters escaped, omits unknown facts and names `check` destinations `Planned output`.
- An existing destination that is read-only or open in another program is refused before the build as `output_unavailable` or `report_unavailable`.
- Diagnostics carry their next step in a new `remedy` field, printed after the message as `Remedy:` in text output. [Diagnostic evidence](docs/CLI.md#diagnostic-evidence)
- Every diagnostic message now comes from one catalog of whole sentences, with counts that agree in number and lengths shown to two decimals. [Message catalog](docs/CLI.md#message-catalog)
- Native, backend and library error text moved from `message` to `detail`, so `message` no longer varies with the operating system or locale.
- Plan syntax and type errors no longer repeat the JSON library's own error text; their code, JSON pointer and line and column locate the problem.
- A failed write to standard output prints `error: Writing to standard output failed.` on stderr with the native error as detail. [CLI](docs/CLI.md#output)
- The `destination_exists` and `source_signature_discard_guidance` remedies name the capability, not command-line syntax. [Message catalog](docs/CLI.md#message-catalog)

### Fixed

- Retry Windows uninstall after a failure removing the ownership receipt. [Uninstall](docs/INSTALL.md#uninstall)
- Warn when a Windows machine PATH copy can take precedence in a fresh session. Treat Unix PATH aliases of the installed file as the same copy. [Installation](docs/INSTALL.md#troubleshooting)
- Preserve duplicate Unix startup entries and restore an installer-added separator when the original bytes still match. [Uninstall](docs/INSTALL.md#uninstall)
- Detect the native macOS processor even when PATH omits `/usr/sbin`.
- Ignore inherited release pins during offline uninstall on macOS and Linux. [Uninstall](docs/INSTALL.md#uninstall)
- Accept sources that use keys newer than their declared version, such as AFRelationship under 1.3, reading them at the required version with a `source_version_raised` warning.
- Accept zero-length encoded page contents, Form XObjects and tiling patterns as empty content instead of refusing them as truncated.
- Publish and clean up output on macOS exFAT and FAT32, where file identity changes once written; exFAT, lacking hard links, reserves the name. ([#81](https://github.com/resoltico/pdfconcat/issues/81))
- A failed report write shows the native cause in `detail`, without the JSON encoder's `jsontext: write error:` prefix. ([#84](https://github.com/resoltico/pdfconcat/issues/84))

### Security

- The executable no longer links package `net`, HTTP, TLS or process-launching code; pdfcpu's network and certificate code compiles only with opt-in tags. [Security](SECURITY.md#input-and-pdf-behaviour)

### Contributors

- Tests run qpdf and Poppler through one runner that gives LF text and ignores per-host stderr noise, so the oracle suite passes on Windows; Windows CI now requires it.
- Run tests with `-timeout 25m`, as CI does. See [CONTRIBUTING.md](CONTRIBUTING.md#build-and-ordinary-tests).
- Build with Go 1.27.5 and refreshed dependencies, including golangci-lint 2.16 and govulncheck 1.11.
- Package with GoReleaser 2.20.6, which addresses GHSA-5gw7-cgm7-rvfg and GHSA-79fr-fm79-p6hc.
- Release checks verify static Linux executables on x86-64 and ARM64, and smoke-test the public installer after publication. [Release procedure](CONTRIBUTING.md#release)
- Retry release qualification using the original verified assets after a runner or download failure. [Release procedure](CONTRIBUTING.md#release)
- Test pdfcpu's network code with `-tags pdfcpu_network` and its certificate and signature code with `-tags pdfcpu_signatures`. [Provenance](third_party/pdfcpu/PROVENANCE.md)
- `verify-dependency.py --complete` checks that the pdfcpu patch manifest lists exactly the files the fork changes; CI runs it. [Provenance](third_party/pdfcpu/PROVENANCE.md)

## [0.23.0] - 2026-12-02

- Preserve the standard roles of pre-1.5 PDFs when composing them, including in packets with later effective versions. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Preserve eligible PDF 1.4 block asides as generic groups and warn about the lost aside role. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Refuse a declared null structure root or element K in effective PDF 2.0. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Treat null optional structure fields and unused class-map entries as omitted, including during fitting and strict reopening. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Resolve live PDF 2.0 role-map target namespaces without requiring list membership unless a structure element names them. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Treat null role-map targets as absent and accept PDF 2.0 namespace dictionaries with optional Type. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Preserve tags from sources with unmapped default-namespace Strong or Em by warning and converting those elements to Span. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Validate role bindings against the terminal PDF 1.7 or PDF 2.0 standard namespace. [PDF policy](docs/PDF-POLICY.md#structure-ownership)
- Opt in to remove a proved-unused always-on visibility group at any supported source version while preserving drawing streams. [PDF policy](docs/PDF-POLICY.md#optional-content)
- Remove proved-empty visibility settings below effective PDF 1.5. Locate version refusals for otherwise eligible Form controls and page wrappers. [PDF policy](docs/PDF-POLICY.md#optional-content)
- Identify the original drawing stream and decoding reason when optional-content proof encounters damaged data or an unsupported encoding. [PDF policy](docs/PDF-POLICY.md#optional-content)
- Collapse identical ExtGState Type entries on unrecovered xrefs when the enclosing object has a literal header at its xref offset. [PDF policy](docs/PDF-POLICY.md#parsing-and-numeric-precision)
- Omit repeated indirect Info entries from a single classic source trailer after checking every original reference. [PDF policy](docs/PDF-POLICY.md#parsing-and-numeric-precision)
- Refuse xref stream rows whose identities conflict with the parsed stream header, including after a displaced seek. [PDF policy](docs/PDF-POLICY.md#parsing-and-numeric-precision)
- Handle separator comments in indirect-object headers without interpreting digits or keywords within the comments. [PDF policy](docs/PDF-POLICY.md#parsing-and-numeric-precision)
- Verify the local pdfcpu patch against the module requirement and use its verified identity in release SBOMs. Refresh reader and development dependencies.
- Require successful package-index refreshes in Linux installer CI and retry Ubuntu ARM64 index failures on a consistent Ports mirror.

## [0.22.0] - 2026-11-23

- Update JSON clients to result v11. Signature-discard findings now include seven typed counts. Plans still use v11. [CLI output](docs/CLI.md#output)
- Refuse direct annotation dictionaries in page annotation arrays and report their original slots in Check and Build. [PDF policy](docs/PDF-POLICY.md#admission-and-viewer-settings)
- Discard proved-empty printable degenerate widgets while preserving page transparency. Refuse active appearance regeneration even without an AP entry. [Policy](docs/PDF-POLICY.md#signatures)
- Preserve page transparency and knockout behavior during fitting. [Fitting policy](docs/PDF-POLICY.md#fitting)
- Warn when baking rotation can change NoRotate display, including hover-only annotations. Refuse hover-enabled hit areas crossing the source frame. [Fitting policy](docs/PDF-POLICY.md#fitting)
- Report the first argument fault the CLI encounters, even when a later argument contains invalid UTF-8. [CLI output](docs/CLI.md#output)
- Treat live indirect null viewer settings as absent and omit their removal warnings. [Policy](docs/PDF-POLICY.md#admission-and-viewer-settings)

## [0.21.0] - 2026-11-23

- Admit printable degenerate signature widgets whose local Form appearances decode to only PDF whitespace and comments. [Signature policy](docs/PDF-POLICY.md#signatures)
- Locate the affected signature appearance and distinguish nonempty content, damaged encoding, malformed stream boundaries and lookahead limits. [Signature policy](docs/PDF-POLICY.md#signatures)
- Warn when retained relative URI or remote GoTo actions may resolve differently from the packet location. [Command line](docs/CLI.md)
- Report relative-action warnings at their original source slots after page selection and action pruning.
- Verify each local destination's owning route and shared action links before publishing the staged PDF. [Architecture](docs/ARCHITECTURE.md#pdf-validation-boundary)
- Keep the known command when a later argument contains invalid UTF-8. Locate conflicting inputs, disallowed base directories and surplus schema selectors.

## [0.20.0] - 2026-11-23

- Update plan version tokens to 11. Plan v10 now fails with `plan_version_unsupported`. [Plan](docs/PLAN.md)
- Refuse XFA sources without a visible static data widget. Keep the static form in supported hybrid PDFs. [PDF policy](docs/PDF-POLICY.md#source-policy)
- Set `signatures: discard` to compose copies from supported signed or timestamped PDFs. A warning lists the state removed from each source. [Signature policy](docs/PDF-POLICY.md#signatures)
- Signature discard keeps supported marks as static artwork and empty signature fields interactive. Keep originals for authentication. [Signature policy](docs/PDF-POLICY.md#signatures)
- Refuse printable signature widgets with a degenerate rectangle and a live appearance under signature discard. [Signature policy](docs/PDF-POLICY.md#signatures)
- Default signature refusals explain how to check eligibility for an unsigned copy. [Command line](docs/CLI.md)

## [0.19.0] - 2026-11-23

- Suggest packet-wide `structure: discard` for a proved unwritten structure index when the source passes discard admission. [PDF policy](docs/PDF-POLICY.md#narrow-classic-xref-input-tolerance)
- Refuse missing fonts selected by `Tf` during source admission. Preserve page fonts used by Forms without their own resources.
- Refuse to publish a staged PDF whose size or SHA-256 differs from the assembler’s output.
- Clean up PDF and report stages through their original directories. Refuse publication after an observed parent replacement and report cleanup failures separately.
- The Windows installer reports when another PDFConcat executable comes first on its PATH. [Installation](docs/INSTALL.md#troubleshooting)

## [0.18.0] - 2026-11-22

- Accept proved bare wrappers with an optional identity `cm` followed by an optional rendering-intent-only `gs`. Default refusals name `flatten-visible-content` for proved candidates.
- Explain the failed condition for a refused wrapper prelude and identify its operator and decoded byte position.
- Under `structure: discard`, accept proved zero-offset `ParentTree` and `IDTree` references and report `source_xref_structure_reference_discarded`. [PDF policy](docs/PDF-POLICY.md)
- Identify retired macOS installs in either PATH order. Flag receipt mismatches and show the removal command only after verification. [Installation](docs/INSTALL.md#troubleshooting)

## [0.17.0] - 2026-11-22

- Use plan version 10 and replace `flatten-visible-forms` with `flatten-visible-content`. [Plan](docs/PLAN.md#optional-content)
- Remove proved-empty optional-content settings by default and report a source warning. [PDF policy](docs/PDF-POLICY.md#optional-content)
- Opt in to remove proved bare undeclared whole-page wrappers. Preserve retained artwork and check the saved stage for surviving layer operators, including on fitted and repeated pages.
- Refuse confirmed unsupported optional-content operators, including in nested artwork and omitted source pages. Withhold the Form opt-in hint when inspection finds conflicting evidence.
- Compose exact-length inline images, including PDF 2.0 images with explicit lengths, without mistaking their bytes for content operators.
- Remove links made targetless by page selection and their tagged object references while retaining independent actions.
- Refuse missing named marked-content properties at the original PDF location in Check and Build. Preserve page properties borrowed by legacy Forms.
- Report each navigation consequence once across inspection and assembly, keeping distinct actions and consuming items.

## [0.16.0] - 2026-11-22

- Use plan version 9. Review earlier plans against the current contract before updating their version. [Plan](docs/PLAN.md)
- Fit supported local bookmarks, links and named destinations to transformed pages. Numeric FitH, FitV, FitBH and FitBV require unrotated targets.
- Opt in with `optional_content: "flatten-visible-forms"` to retain a proved always-visible Form layer’s artwork and remove its controls. [Plan](docs/PLAN.md#optional-content)
- Default layer refusals suggest flattening for candidates that pass static checks. Check and Build refuse orphan layer bindings even on omitted pages.
- Check and Build refuse malformed local GoTo targets, undefined enclosing navigation references, and retained PDF 2.0 local structure destinations.
- Check and Build refuse undefined references in retained objects, null AcroForm field nodes, occupied xref entry zero, and undefined catalog version references.
- Source and output readers reject reachable object header mismatches, active xref stream header mismatches, and compressed entries that select a different object.
- Staged output verification checks reachable references. Live indirect null objects survive composition. [PDF policy](docs/PDF-POLICY.md#source-policy)
- No-replace races return exit 2 with `output_exists` or `report_exists` and advise choosing a fresh path. [CLI](docs/CLI.md#reports-and-committed-state)
- PDF and report replacements use permissions observed at the final check. Output verification supports write-only and mode-zero PDF replacements.
- Fitting and layer diagnostics describe planned changes. Overflow diagnostics show measurements once.
- The exported plan schema supports Unicode title validation in Python jsonschema and Ajv.
- Quick install leaves no downloaded script after success on macOS, Linux or Windows. Save a matching installer for offline uninstall. [Installation](docs/INSTALL.md)

## [0.15.0] - 2026-11-18

- Choose distinct output, report and input paths. Even absent names can conflict. Output and report parents must be existing directories. [CLI](docs/CLI.md#reports-and-committed-state)
- Preflight reports `output_parent_invalid` or `report_parent_invalid` when a destination parent is missing or is not a directory.
- Large source PDFs use less memory and need writable temporary storage. Snapshot I/O failures report `source_unreadable` with scratch-operation details. [CLI](docs/CLI.md#reports-and-committed-state)
- Layout findings can identify authored settings by file and byte location. Diagnostic previews count each consuming item once.
- Painted page numbers use a thin white outline for dark backgrounds. Margins and text clearance account for the outline.
- Use `pdfconcat COMMAND --help` or `pdfconcat help COMMAND` for the same command topic.
- Check and build reuse inspection of identical page selections and do less processing for large plans, generated packets and numbering.
- Save large JSON reports with less memory. Full report records stream to staging and ordinary CLI summaries materialize only the records they show.

## [0.14.0] - 2026-11-18

- Use plan version 8 and replace root `fit_to` with `fitting.target`. Update result, report and version JSON readers to format 10. [Plan](docs/PLAN.md#selective-fitting-and-source-geometry)
- Set an absolute fitting tolerance in physical units. It defaults to .01 pt, zero requires exact dimensions, and 1 pt keeps integer-rounded A4 sheets.
- Equivalent unit spellings resolve to the same fitting tolerance. Negative nonzero tolerances are refused even when they would round to zero.
- Use `--fit-tolerance` with `--fit-to`. The CLI replaces the whole plan policy after validation and uses .01 pt when only the target is supplied.
- Reports give expected generated page sizes after layout resolves and retain established counts and geometry through later refusals. Source geometry stays in exact `page_sizes` runs.
- Imported tagged pages retain their inherited source language when their PDF starts the packet.
- Generated blanks accept page numbers that fit the sheet. Contents layout keeps custom-font unnumbered labels inside their own section links.
- Fitting help shows metric syntax. Publication, URI Base, text overflow and numbering diagnostics identify the applicable remedy, stage or measured limit.
- Release retries can publish previously qualified artifacts for the same immutable tag. [Release workflow](CONTRIBUTING.md#release)
- Contributor tooling uses govulncheck 1.10.0, regexp2 2.13.1 and go-shellwords 1.0.17.

## [0.13.0] - 2026-11-17

- Recognized encrypted inputs are refused before password validation, key derivation or decryption; header, xref and trailer parsing still run first.
- Plans require version 7. Review earlier plans against current language and fitting behavior before updating their version; no migration is provided.
- Results, reports and JSON version objects require format 9; source page_sizes records original ranges, established source and expected output dimensions, retained through later failures.
- Rename facts are null when unestablished or inapplicable; an observed empty mapping is an empty array.
- Fitting keeps native boxes, rotation, UserUnit and clipping when both ordered displayed sides match the target within .01 pt.
- Transformed pages use zero-origin target frames and omit optional printing boxes with located warnings; numbering, contents and padding use actual expected dimensions.
- Numeric destinations may target kept pages, and widgets need proved kept owners; multiply bound annotation dictionaries refuse when any binding transforms.
- Fitting checks forward and invoked graphics/text/pattern compositions before publication; unproved accuracy refuses while kept pages retain native execution.
- PDF reals retain decimal syntax and round-trip precision in objects and content; oversized integers and nonfinite numbers refuse without zero substitution.
- Unreferenced zero-offset classic xref entries can be admitted with located warnings and revision tombstones; referenced entries and exceptional hybrid chains remain refused.
- Output and report destinations protect every effective input, including contents-only external fonts and existing-file aliases, through one shared inventory.
- Authored language selects generated body, divider and contents glyphs, with explicit neutral fallback for unmatched well-formed tags.
- Full typed declarations and JSON plans share semantic admission; prepared plans, traversal and font views own mutable data, and inspection takes an explicit worker budget.
- Core vocabulary and outcomes, I/O orchestration, PDF processing and wire projection have separate owners; the CLI alone maps complete outcomes to process exits.
- Cancellation and deadlines report interruption consistently; annotation refusals retain original PDF sites and use typed causes rather than backend wording.
- Generated contract checks reject stale schema/reference values; release checks require all supported targets and compare deliverables from two clean builds.
- Source delivery retains the modified pdfcpu reader, upstream licenses and exact patch provenance, and verifies that offline vendoring uses the patched source.
- Stdout write failures, including closed pipes, return exit 1 with a diagnostic when stderr works; already-published PDFs and reports remain saved.
- CI uses setup-go 7.1.0 and go-diff 1.4.5, including Unicode diff fixes; protected PR and release qualification avoid redundant main-push runs.

## [0.12.0] - 2026-11-16

- Installers require the complete current receipt inventory. Remove incompatible installations with their matching installer or use a fresh directory; receipts are not converted.
- Installer ownership refusals explain replacement or removal, link directly to matching Help, and offer quoted rerun commands preserving release and PATH choices.
- Corpus contributors maintain behavioral tests directly; the duplicate field-disposition ledger is removed.

## [0.11.0] - 2026-11-15

- Installers offer explicit backed-up replacement of receiptless executables; use `--replace-unmanaged` or `-ReplaceUnmanaged`. Changed or unverifiable targets remain protected.
- Reinstall or uninstall intact managed installations with missing executables; local ownership and lock conflicts are diagnosed before downloads.
- Unix uninstall and rollback preserve startup-file bytes and link identity through failed or interrupted rewrites; uncertain recovery retains private complete images for review.
- PowerShell pipeline cancellation restores uncommitted owned files and attributable PATH changes; cleanup preserves user-edited PATH value types and retains unresolved recovery evidence.

## [0.10.0] - 2026-11-15

- **Breaking:** Original PDFConcat work is AGPL-3.0-only; existing MPL grants and third-party licenses are unchanged. See [licensing](PROJECT-NOTICE.md).
- **Breaking:** Plans require version 5; results, reports and JSON version objects use format 7. Update consumers to the [contracts](docs/PLAN.md).
- **Breaking:** Tagged source structure is preserved by default; malformed declared tags can be refused. Use `structure: "discard"` for untagged output.
- **Breaking:** Contents inherits root `page_defaults.text.font`, which can reflow output or fail glyph checks. Keep the root font `default` for Noto Sans contents.
- **Breaking:** Installers refuse unowned or modified targets. Remove older/manual receiptless installations yourself, or choose a fresh directory.
- **Breaking:** Mirror bases must be HTTPS directories without credentials, queries or fragments; use a local release directory for separately authenticated downloads.
- Contributions require agreement to standing terms permitting Ervins Strauhmanis to relicense them commercially; contributors retain copyright.
- Releases include `SOURCE.tar.gz` with vendored modules; executable archives and `licenses` include the project license and notices.
- Plans set title, author, subject and BCP 47 language in XMP; PDF 1.7 Info stays synchronized, PDF 2.0 uses XMP, and authored title/language guide viewers.
- PDF bytes are reproducible for the same executable and effective inputs. Dates are absent unless supplied by plan timestamp or effective `SOURCE_DATE_EPOCH`.
- Numbering supports physical or consecutive labels, start offsets, kind filters, inherited suppression and six placements; contents and PageLabels share resolved labels.
- Generated text supports static OpenType CFF1 fonts, including Source Serif 4 OTF, with full-glyph embedding and enforced embedding permissions.
- Generated text and contents links are tagged; selected, repeated and fitted sources retain supported semantics. Coverage reports do not certify PDF/UA.
- Structure discard precedes tag validation while retaining page, content, encoding, signature, encryption, form and publication safeguards.
- Tree-less sources remain usable as untagged; validated stale or absent structure indexes normalize with warnings, while conflicting ownership remains refused.
- Preserved table selections must retain referenced headers; otherwise include the header pages, select the whole source, or explicitly discard structure.
- Missing, denied or nonregular plan/source/font inputs are invalid (exit 2); unexpected reads and sources changed after inspection remain failures (exit 1).
- Source warnings retain available original object/page/path evidence through selection, fitting and merging; distinct affected bindings remain separate.
- URI Base warnings reflect retained relative actions; unrelated or omitted actions and absent or empty bases do not warn.
- Non-PDF files get `source_not_pdf`; `help --help` and `help -h` succeed. Empty or whitespace-only plans explain that a JSON object is required.
- Source builds use Go 1.27.4; updated runtime/tool dependencies and GoReleaser accompany pinned veraPDF checks for tagged output.
- Installer downloads stay on one stable release and HTTPS redirects, verify exact checksums and test the program before activating a private staged update.
- Receipts track file/PATH ownership; uninstall preserves user edits, aliased startup files and pre-existing directories. Disabling PATH changes also applies to uninstall.
- Windows updates track one owned running executable; close it before retrying refused cleanup. Uninstall retains the executable and receipt if owned PATH removal fails.
- Installer engines are shared with EML Attachment Remover and Auditory Lab; common changes require synchronized consumer updates.
- Tag releases publish the exact CI-qualified archives, installers, source and SBOMs, with verified checksums and build-provenance attestations.

## [0.9.0] - 2026-11-06

- Every source page, including omitted pages, must have finite positive physical dimensions; empty effective frames are refused with page/object diagnostics.
- Fitting can refuse annotations accepted by 0.8.0; FreeText with nonempty Rect, Text icons, Carets and captioned Lines need normal appearances. Supply reviewed appearances or use original sizes.
- Fitting requires normal appearances for rotated NoRotate and boundary-crossing annotations; use original sizes when appearances cannot be supplied.
- Fitting refuses interactive annotation hit areas crossing the source frame, including activation, hover and focus actions; use original sizes.
- Fitting accepts ReadOnly non-widget annotations with complete appearances crossing the source frame, preserving clipping, flags and actions.
- Fitting transforms Caret insets with supplied appearances and preserves reversed rectangle corners; legal reversed page boxes are accepted.
- Fitting retains zero-area FreeText without requiring an appearance; Text icons and path annotations keep their distinct rules.
- Fitting preserves pattern scale, phase and orientation, including shared resources and nested Forms.
- Fitting transforms annotation paths, insets and borders; appearance states retain their displayed orientation when page rotation is baked.
- Fitting clips artwork to the CropBox–MediaBox intersection and uses that frame for scaling, keeping hidden marks out of new margins.
- Staged output verification checks Form stream integrity, including the original artwork carried by fitted pages.
- Legal long PDF and report destination names no longer fail because staging extends their basenames.
- Large PDFs avoid repeated full page-tree scans during inspection, selection, fitting and footer placement.
- CLI JSON errors respect a literal `--` consumed as an option value; fitting help explains annotation limits.
- Release tooling uses GoReleaser 2.20.0 and YAML v4; contributor dependencies include go-git, x/net and cryptographic verification fixes.

## [0.8.0] - 2026-11-02

- **Breaking:** results, reports and JSON version objects use `format_version: 6`; update schema consumers. Plans remain version 4.
- **Breaking:** `output_required` replaces `usage_missing_output`; unsupported shapes use `source_unsupported`, and unexpected backend faults use `source_processing_failed` with status `failed`.
- **Breaking:** strict source reading and content checks reject covered syntax defects, incomplete Flate and damaged references, including omitted pages. Original files stay unchanged.
- **Breaking:** publication failures lead diagnostics, followed by interruption, other failures, invalid input and warnings. Peer stage/first-use order remains stable.
- **Breaking:** archives contain the program, `LICENSE`, `THIRD_PARTY_NOTICES.md` and `licenses/`. Read docs/examples at the release tag; `pdfconcat schema` prints the schemas.
- Source page layout, page mode and viewer preferences are removed with `source_viewer_settings_removed` warnings; PDFs with `PDLayoutDontCare` can be composed.
- Encoding failures identify files, pages, streams and items. Validated decoded caches preserve original encoded data; repeated content-array members count toward page limits.
- Filter stages share the existing cumulative decoder allowance; intermediate buffers are conservatively charged, so large multi-filter inputs may be refused earlier.
- Output verification checks catalog/page policy, expected page count and encodings in strict mode; validation must preserve page order, content references and encoded bytes.
- Diagnostics retain backend `detail` and optional `pdf_location`. Distinct warnings and findings preceding later source failures remain in complete reports.
- Reported repairs are refused; `source_validation_notice` preserves other backend evidence without interpreting message text as proof of content removal.
- Report omission hints reflect report availability. I/O messages identify the public operation/cause, with native staging evidence retained in `detail`.
- Encrypted, signed/permission-structure, visibility-layer and dynamic-rendering refusals explain preservation limits and suggest delivering originals separately.
- `pdfconcat licenses` prints the notices embedded in the executable, including when installed without its archive.
- Notices cover go-text’s HarfBuzz port, pdfcpu’s `pkcs7` package and Roboto font, and Adobe Core 14 font metrics.
- Release executables retain Go symbol data for package-aware vulnerability scans; DWARF is omitted and binaries are larger.
- Archive members use fixed owners and commit timestamps for reproducible release archives.
- Windows executables include product/version properties and an `asInvoker` manifest.
- Each release publishes a CycloneDX SBOM per executable with linked-module versions, detected licenses and build provenance.

## [0.7.0] - 2026-11-02

- **Breaking:** the macOS `/usr/local` setup from 0.6.1 and 0.6.2 is replaced. Remove it with `/bin/bash /usr/local/libexec/pdfconcat/current/setup.sh uninstall`, then use the new installer.
- **Breaking:** release archive names no longer contain the version (`pdfconcat_linux_amd64.tar.gz`), giving stable `releases/latest/download/` links. Update scripts that build versioned names.
- Per-user installers, `install.sh` (macOS, Linux) and `install.ps1` (Windows), need no admin access; see [installation](https://github.com/resoltico/pdfconcat/blob/v0.7.0/docs/INSTALL.md).
- Installers verify the archive's SHA-256 checksum and test-run the program before replacing a working copy. They add one marked PATH line or user PATH entry that uninstall removes.
- Installers are published beside the archives and covered by `checksums.txt` and build-provenance attestations. Archives include `docs/INSTALL.md` instead of `docs/MACOS.md`.
- CI installs, updates and uninstalls the exact release archives on Linux x86-64 and arm64, macOS Apple silicon and Intel, and Windows x64 and Arm64.

## [0.6.2] - 2026-11-02

- macOS setup shows the managed command's full path for verification, avoiding misleading advice when an alias, function or another executable shadows `pdfconcat`.
- Native install checks cover zsh autoload functions, aliases and alternate commands, including preservation after uninstall.

## [0.6.1] - 2026-11-02

- macOS binaries require macOS 15+. One setup tool installs, updates and removes the ad hoc signed command, including offline uninstall; see [macOS setup](https://github.com/resoltico/pdfconcat/blob/v0.6.1/docs/MACOS.md).
- Setup displays unusual paths with escaped control characters so preservation errors identify filenames without splitting lines or changing Terminal display.
- Native macOS CI installs and removes archives built from current source and tests privileged setup safeguards for lock files and destination permissions.

## [0.6.0] - 2026-11-01

- Consumers using `text.wrap` need a binary whose plan v4 schema includes it; 0.5.0 rejects the field. PDF extraction may include visual line breaks; canonical metadata stays caller-owned.
- Generated pages and title dividers support opt-in `text.wrap: "emergency"` for long tokens; safe grapheme/shaping boundaries preserve text, and genuine overflow still fails by default.
- Updated pdfcpu to 0.16.4 with security fixes, including cumulative stream decoding limits; oversized or pathological PDFs may now be refused.
- Updated compatible development dependencies and GoReleaser to 2.19.0.

## [0.5.0] - 2026-10-23

### Changed

- **Breaking:** plans require `"version": 4`, and the plan-wide default page style moves from root `page` to `page_defaults`. Item `page`, `count` and source `pages` are unchanged. Update saved plans; see [PLAN](https://github.com/resoltico/pdfconcat/blob/v0.5.0/docs/PLAN.md).
- **Breaking:** results, reports and JSON version objects use `format_version: 5`. The diagnostic code `report_identity_unverified` is removed; `working_directory_unavailable`, `output_inspection_failed` and `report_inspection_failed` are added. A missing working directory no longer reports `plan_unreadable`, and destination inspection failures no longer report `output_write_failed`/`report_write_failed`. Update JSON and diagnostic-code consumers; see [CLI](https://github.com/resoltico/pdfconcat/blob/v0.5.0/docs/CLI.md#diagnostic-codes).
- **Breaking:** the CLI prints human-readable text by default, with diagnostics on stderr. `--json` prints one JSON result on stdout and replaces `--format json|text`, which is removed. Scripts that parsed default stdout must add `--json`; text-mode usage errors leave stdout empty and include a help hint on stderr.
- **Breaking:** failure or cancellation while acquiring a plan from standard input returns `plan_unreadable` or `interrupted` without writing a requested report. Plan decoding failures after successful acquisition still support reports.
- Report destinations are checked against existing inputs and the output by file identity, and against missing inputs by cleaned path spelling only. Alternative spellings of missing paths are not reserved. Reports can no longer be refused because separation from a missing input could not be proven; reports are rechecked after PDF publication. See [publication limits](https://github.com/resoltico/pdfconcat/blob/v0.5.0/docs/CLI.md#reports-and-committed-state).
- Distinct source paths are inspected concurrently with at most `GOMAXPROCS` workers and findings merged in first-use order. Font preparation and PDF assembly remain sequential; parsing and assembly still have no universal time or memory bound.
- Updated the PDF engine to pdfcpu v0.16.3 and its selected dependency versions.
- Source and development-tool builds require Go 1.27.3. Upgrade the Go toolchain before building.
- Editor-schema source paths are `internal/plan/plan.schema.json` and `internal/wire/result.schema.json`. Update source-tree schema URLs, or obtain matching schemas with `pdfconcat schema plan|result`; binary archives still contain them under `schemas/`.

### Removed

- The optional pdfcpu comparison script.

### Fixed

- Valid page and annotation JavaScript actions are retained instead of being falsely refused as `source_damaged`. Document-level actions are still removed; output is not sanitized. See [PDF policy](https://github.com/resoltico/pdfconcat/blob/v0.5.0/docs/PDF-POLICY.md#source-policy).

### Internal

- Packet adapters are confined to the core tree by Go's nested `internal/` rules. Stock depguard checks enforce third-party adapter and CLI I/O boundaries, replacing the custom architecture command. Diagnostic codes use one ordered typed registry.
- Opt-in scale and staged-build signal workloads use `TestScale`; ordinary tests and CI exclude these workloads. Use the commands in [CONTRIBUTING](https://github.com/resoltico/pdfconcat/blob/v0.5.0/CONTRIBUTING.md#scale).

## [0.4.0] - 2026-10-16

### Changed

- **Breaking:** plans require `version: 3` and source objects such as `{"source":"chapter.pdf"}` instead of source strings. Results and full reports use `format_version: 4`, adding original-page counts, selection spans, sections, divider/contents/padding parts and packet numbering settings. Update saved plans and JSON consumers using the current [plan](https://github.com/resoltico/pdfconcat/blob/v0.4.0/docs/PLAN.md) and [result](https://github.com/resoltico/pdfconcat/blob/v0.4.0/docs/CLI.md#output) contracts.
- **Breaking:** failure reports can be refused as `report_identity_unverified` when separation from a known missing plan, source or consumed external font cannot be established; choose a different existing report directory. Only effective consumed fonts reserve input paths, including fonts selected for empty text; unused defaults do not. Native identity failures retain the queried operation/path and never authorize replacement.
- **Breaking:** generated fonts require complete consumed `post` and `OS/2` headers with supported versions; missing, short or unsupported metadata is `font_invalid`. Choose a compatible static TrueType font; see [font requirements](https://github.com/resoltico/pdfconcat/blob/v0.4.0/docs/DESIGN.md#text-and-pruning).
- **Breaking:** generated text refuses a font whose sanitized PostScript name contains a literal `#` followed by two hexadecimal digits (`font_invalid`), because the backend cannot preserve that name. Choose a font with an unambiguous PostScript name; other literal hashes remain supported.
- **Breaking:** fitting refuses retained internal page destinations with numeric position coordinates as `fit_destination_unsupported`. Use original page sizes for those sources; whole-page and valid null-position or zoom-only destinations remain supported.
- **Breaking:** when individually valid sources combine into PDF 2.0 output with a missing required retained annotation appearance, `check` and `build` refuse the known conflict before assembly as `source_output_incompatible`. Supply complete appearances or assemble the affected source separately; other merge/write failures can still occur.
- **Breaking:** the viewer-regeneration warning `form_appearances_regenerated` is renamed to `form_appearance_regeneration_requested`; update diagnostic-code consumers. PDFConcat retains the request and does not generate field appearances.
- Independent contributor PDF checks require qpdf 12.4.2 or newer for corrected linearization checking. Upgrade older distribution packages; Linux CI uses a checksum-pinned official binary. qpdf remains a test tool and is not required to run PDFConcat.

### Added

- Packet plans select ascending disjoint source-page ranges and use separate occurrences to repeat or reorder excerpts. Local navigation to omitted pages is pruned within its own occurrence with `source_navigation_removed`. Whole-source validation, version and hash checks still apply, and genuinely partial sources with fields/widgets are refused as `source_selection_form_unsupported`. Selection composes visible pages; it is not redaction.
- Nested titled sections create authored bookmarks, optional title dividers and odd physical starts with automatic blank padding. Imported source bookmarks remain beneath the nearest authored section. See [sections and page positions](https://github.com/resoltico/pdfconcat/blob/v0.4.0/docs/PLAN.md#sections-title-dividers-and-odd-starts).
- Linked contents pages and optional physical Arabic footer numbers use final packet page positions. Automatic padding counts but stays unpainted and unnumbered. Footers can cover existing source content; no overlap detector or content shifting is provided. See [contents](https://github.com/resoltico/pdfconcat/blob/v0.4.0/docs/PLAN.md#linked-contents) and [numbering](https://github.com/resoltico/pdfconcat/blob/v0.4.0/docs/PLAN.md#physical-footer-numbers).

### Fixed

- **Breaking fix:** required CLI values no longer consume recognized option tokens as separate arguments, avoiding unintended source/report I/O. Use equals syntax or a `./` prefix for option-like filenames. Usage errors honor a single valid `--format` regardless of option order; invalid or repeated format requests use JSON.
- Glyph-pruned fonts use consistent deterministic subset names across their PDF font dictionaries and descriptors, avoiding imported subset prefixes and tag-like names of generated full fonts. Full-font embedding preserves supported original names and programs.
- Generated font descriptors preserve original italic/oblique style, signed fractional angle and fixed-pitch traits across full and pruned resources.
- Human-readable diagnostics include source files, plan locations and consuming items, with omission counts. Paths and message controls are escaped while printable Unicode remains readable.
- Release automation honors supplied `--release-notes` files instead of publishing empty GitHub release notes.

### Internal

- A transport-neutral application core owns declaration admission, checking, composition, publication and complete results; the CLI adapts arguments, process input and presentation.
- Contributor checks enforce the complete physical-source import/ownership graph through the pinned depguard analyzer, including inactive, hidden and ignored Go source, with rejection controls in the existing Lint job.
- Source distributions include a permanent fictional producer corpus, authored inputs and font notices, with ordinary Go interaction/workflow tests and independent PDF checks. Authoritative CI runs are uncached; stock Go artifacts and explicit native/scale scenarios preserve replay evidence without adding producer/runtime dependencies.

## [0.3.0] - 2026-10-15

### Changed

- **Breaking:** plan v2 requires `version: 2` and renames top-level/item `blank` to `page`; migrate existing plans. Counts must use integer tokens from 1 to 100,000, so spell `3.0` or `3e0` as `3`; total generated pages are limited to 100,000 instead of 1,000,000. The CLI `--blank` operand remains supported. See [plan migration and limits](https://github.com/resoltico/pdfconcat/blob/v0.3.0/docs/PLAN.md).
- **Breaking:** result/report v3 replaces the previous response/report contract. Stdout caps diagnostics at 20 and consumer pointers at 20 per diagnostic, with omission counts; `--report` retains full parts, ranges, known hashes/byte counts and actual field mappings. Update JSON consumers to the [result contract](https://github.com/resoltico/pdfconcat/blob/v0.3.0/docs/CLI.md#output) and use `schema result` instead of `schema response` or `schema report`.
- **Breaking:** the `report` query command and its selectors, `--progress`, `--jobs` and `--plan-json` are removed. Use `--plan FILE` or `--plan -` for plans and consume the full `--report` JSON directly; source inspection and assembly are sequential.
- **Breaking:** paths resolve lexically, and output/report permissions follow umask instead of private-by-default ACLs; replacements retain their permission bits. Private ACLs, captured source/font workspaces and report-recovery copies are removed; source bytes are re-read and digest-checked before assembly. Use stable, trusted local paths and inspect `output.published` before retrying after a late failure; network-filesystem durability is not guaranteed. See [file-safety limits](https://github.com/resoltico/pdfconcat/blob/v0.3.0/SECURITY.md).
- **Breaking:** unmodified upstream pdfcpu v0.16.2 replaces the maintained forks and their strict malformed-token/duplicate-key/free-head refusals and parser work/resource budgets. Relaxed parsing can accept repairs or malformed syntax; finite dictionary reals may serialize to twelve fractional digits, and arbitrary numeric/dictionary identity is not promised. Specific unsafe canonical-name and shared resource/annotation shapes are refused. See [PDF policy and limits](https://github.com/resoltico/pdfconcat/blob/v0.3.0/docs/DESIGN.md#pdf-policy).
- **Breaking:** multiple nonempty static forms require identical resolved `/DR`, `/DA` and `/Q` representations; conflicting defaults are refused instead of using the former appearance/resource engine. `NeedAppearances` remains a viewer-regeneration request with a warning, not a promise of generated appearances. Widgets without appearance dictionaries can fail assembly when any source raises the output to PDF 2.0; provide complete appearances or assemble separately. Widgets remain unsupported for fitting. See [form limits](https://github.com/resoltico/pdfconcat/blob/v0.3.0/docs/DESIGN.md#forms-fitting-and-catalog).
- **Breaking fidelity boundary:** fitting uses upstream resize. Destination page targets survive, but scroll coordinates are not transformed; former print-box, content-analysis and appearance guarantees are removed. UserUnit is normalized to preserve physical target sheet dimensions. Coordinate destinations can now be accepted within the documented limitation; review [fitting limits](https://github.com/resoltico/pdfconcat/blob/v0.3.0/docs/CLI.md#build-check-and-fitting) before relying on print or imposition fidelity.
- Fitting accepts the full sheet-size grammar, including explicit landscape dimensions, beyond the previous `A4`/`Legal` choices.
- Generated PDFs normally embed glyph-pruned TrueType fonts with stable glyph IDs and shared job-wide resources. Embeddable fonts that prohibit subsetting retain their complete original programs.

### Added

- Source bookmarks are preserved, including occurrence-specific direct and named destinations.
- Repeated legacy `/Dests` sources retain per-occurrence targets. Existing repeated named-destination and damaged-page-tree protections remain in place.
- Release packaging includes executable archives for macOS, Linux and Windows on amd64 and arm64, documentation, schemas and third-party notices/licenses. Tagged release publication provides checksums and build provenance for the archives. Runtime modules no longer use local replacements, enabling module-based installation of a compatible published tag; `v0.2.0` and earlier published releases contain source only.

### Internal

- The bespoke verification platform is replaced by stock Go tests, curated lint/depguard, actionlint and govulncheck with pinned tooling. Six-job CI retains `Required CI`; independent qpdf/Poppler checks cover destinations, forms, font extraction/pruning, fitting and publication/report state.

## [0.2.0] - 2026-10-09

### Changed

- Source builds and contributor checks require Go 1.27.2; update the SDK before rebuilding to include standard-library security fixes. The required version is declared in `go.mod`.
- Breaking JSON contract: responses and complete reports use `format_version: 2`, replacing `v0.1.0`'s `report_version: 1`. Diagnostics carry severity and scoped error/warning counts; queries distinguish their own outcome from the captured run. Plans remain version 1. Update consumers to the current schemas. Unsupported saved reports are rejected without modification; keep historical evidence and run a fresh `check` to a new report target when current evidence is needed.
- Breaking source policy: signed, certified, usage-rights-signed and document-timestamped inputs are refused before assembly rewrites signed bytes. Assemble suitable unsigned inputs and sign the final PDF externally. Ordinary assembly still permits supported empty unsigned signature fields; fitting refuses widgets. PDFConcat does not authenticate signatures.
- Breaking source policy: a source `/Page` with effective non-null `/Kids` is refused in ordinary and fitted assembly, including empty arrays, because readers can discard its content. Repair the conflicting page tree and recheck; absent and null entries remain supported.
- Breaking source policy: duplicate decoded dictionary keys and unsupported, malformed or unrepresentable numeric instructions are rejected rather than concealing earlier values or substituting zero. Finite real dictionary numbers retain exponent-free binary64 precision.
- Contributor fuzz runs require macOS or Linux for owned-worker cleanup; Windows refuses to launch fuzz targets. Budgets must be positive, missing/skipped targets fail, and deliberately detached descendants are unsupported. See [contributor verification](https://github.com/resoltico/pdfconcat/blob/v0.2.0/CONTRIBUTING.md).

### Added

- `build` and `check` accept `--fit-to A4|Legal` and plan `fit_to` to enlarge or shrink every page proportionally onto centered portrait sheets, preserving displayed orientation without an extra landscape rotation. CLI overrides the plan. Original clipping, supported print boxes, page order and occurrence-specific link coordinates are preserved in the one-pass assembly; no rasterization is used. See [fitting](https://github.com/resoltico/pdfconcat/blob/v0.2.0/docs/CLI.md#fitting-every-sheet).
- Fitting supports static content and narrowly defined unpainted links with stable absolute, nonmapped URI targets or local coordinate-free `Fit` destinations. Editable forms/widgets, painted or cropped hotspots, coordinate destinations and unsupported coordinate/resource state are refused. Explicit generated canvases retain authored overflow checks; implicit/inherited canvases use the target. Reports and queries expose original/final geometry and final text bounds/font size. Fitting does not preserve every bleed/imposition workflow or guarantee every reader's numeric range; [the fitting contract](https://github.com/resoltico/pdfconcat/blob/v0.2.0/docs/CLI.md#fitting-every-sheet) defines these limits.
- Opt-in `--progress json` emits attempt-bound NDJSON, real scoped counters and ten-second liveness on stderr; `auto` retains interactive text and `none` disables telemetry. Owned native transport controls backpressure and shutdown, with structured cleanup/committed-state facts. An aborted write can leave one unterminated terminal suffix and disable the channel; an unavailable sink cannot guarantee delivery. Windows waits for actual writer completion, so arbitrary drivers have no universal cancellation return-time guarantee. Progress never replaces the final result or saved report. See [progress output](https://github.com/resoltico/pdfconcat/blob/v0.2.0/docs/CLI.md#output).
- `schema response`, unique attempt identities and `report --expect-attempt` support structured agent workflows. Help, exact argv continuations and recovery guidance preserve full values when bounded previews are insufficient. Attempt checks guard correlation, not integrity or current PDF contents.
- Allowed generated-text overflow and material source-feature effects produce aggregated warnings with exact consumers and predicted/committed context. Saved queries retain historical severity and scoped counts. Catalog removal is distinguished from retained page-local actions and attachments; output is not sanitized, and retained script behavior is not verified. See [PDF feature policy](https://github.com/resoltico/pdfconcat/blob/v0.2.0/docs/ARCHITECTURE.md#pdf-backend-behavior).

### Fixed

- Ordinary assembly preserves supported AcroForm appearance and subsequent editing when imported default-resource names conflict. Requested regeneration supports qualified text, choice, checkbox and radio appearances while retaining down/rollover states and unrelated scopes. Breaking fix: unsupported regeneration semantics are refused; supply a supported static form. [Form limitations](https://github.com/resoltico/pdfconcat/blob/v0.2.0/docs/ARCHITECTURE.md#pdf-backend-behavior) describe the supported defaults and field behavior.
- Source dictionaries and object/generation references retain exact identity through validation, inheritance and cloning, preserving original page boxes, paint and links in shared resource dictionaries. Missing references cannot become generated objects or expose wrong-generation content. Indirect `/DecodeParms` arrays retain predictors, and null optional catalog versions preserve the header version.
- Retained relative URI actions using an omitted nonempty catalog URI base warn once per source with all affected occurrences. Keeping action bytes does not guarantee external URI resolution; no network destination is tested or rewritten.
- `check` and `build` share source-known restrictions, locating unsupported legacy destinations and excessive output-page totals before rendering or assembly. Report selectors, paging and attempt expectations are validated before saved-file access.
- Fixed-width generated-text overflow identifies the effective width declaration and recommends reducing it. Logical block bounds are distinguished from glyph ink; ordinary placement, word and vertical overflow keep their declaration locations and consumers.
- A safe, distinct failure report records an unusable PDF target without inventing report-target advice. Publication retains no-clobber/alias checks and truthful committed-output recovery; overlong paths have lossless recovery references, and complete reports stream into staged files without another report-sized serialized buffer.

### Internal

- Maintained PDF dependency copies have pinned upstream source/patch/license provenance and bounded cooperative parsing/decoding controls. Foreign-package verification uses independently pinned upstream fixtures in isolated modules; the runtime remains standalone and offline.
- Strict contributor checks cover physical owned source, tagged/generated files, aliases and generic types, with defended central exemptions and compiler-selected ownership across six targets. The pinned linter checks source attribution and concrete field reads; known corrupt-font and real linter rejection controls remain, with isolated fixture caches.
- The pinned mutation executor retains complete discovery/execution receipts and bounded cleanup across native exit transitions. Targeted nonintegration single-package runs limit baseline work to the selected package without changing root-relative mutation identities or exempting uncovered mutants. Scale acceptance retains native collector/compiler provenance and fails missing or live-error resource samples; descriptor samples are lower bounds, separate from enforced kernel ceilings.

## [0.1.0] - 2026-10-07

- First release.
