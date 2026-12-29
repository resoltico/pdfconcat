# Security

## Reporting a security issue

Use GitHub's [private vulnerability report form](https://github.com/resoltico/pdfconcat/security/advisories/new)
if private reporting is available for this repository. If the form is unavailable,
open a [contact request](https://github.com/resoltico/pdfconcat/issues/new?template=security_contact.yml)
asking the maintainer to arrange a private channel. That request is public: include
only the request for contact, with no vulnerability details, private paths or PDFs.

Once a private channel is established, include the PDFConcat version, platform,
command and a minimal synthetic reproduction where possible. Keep confidential
PDFs out of public issues and pull requests.

## Installation and release trust

For a Tectrun-managed release, verify the immutable release and saved launcher
with GitHub CLI before running it. The launcher checks the engine digest, and
the engine verifies the product archive and probes the executable's version
before installing it as the current user. See [release and launcher verification](docs/INSTALL.md#download-and-verify-latest)
and [Tectrun's trust and recovery contract](https://github.com/resoltico/tectrun/blob/v0.4.0/RELEASE.md#trust-and-recovery).

The [legacy standalone installers](docs/INSTALL.md#legacy-standalone-installers)
download the selected release's archive and `checksums.txt` over HTTPS, verify
one exact SHA-256 entry, and test-run the program as the current user before installation.
Redirects must stay HTTPS. They need no administrator access. They write the
program, a sibling private ownership directory and, unless disabled, exact owned
shell startup or user PATH entries. Use the installer and documentation from the
same build as the archive.

A receipt records managed file hashes and PATH ownership. Install/update/removal
refuses unowned files by default and refuses changed managed files. The installer
permits an explicit install-only replacement of a receiptless regular executable
when private installer state is absent, preserving the original in a reported
recovery backup. See [ownership and recovery](docs/INSTALL.md#ownership-and-recovery). No
version-string or marker-based adoption occurs. A per-directory lock serializes
cooperating installers. Private staging and rollback handling reduce accidental
damage but do not promise crash recovery or protection against a hostile process
with the same account's rights.
User edits and unrelated files remain outside installer ownership. `NoModifyPath`
also suppresses uninstall PATH cleanup; shared Windows directories may retain an
entry rather than breaking other programs.
Because the checksums come from the same release as the archive, a match detects
a damaged download, not a compromised release or repository. The release workflow
attests the archives, SBOMs, checksum manifest and both installers.
Per-executable CycloneDX SBOMs list the linked modules for dependency and license
audits. See the [asset verification command](docs/INSTALL.md#trust-and-verification).

Release CI compares the product files with an independent clean build and
qualifies the archives and Tectrun bundle in all seven native installer jobs.
The publisher attests the qualified bytes, stages an immutable release and
gates Latest on exact-tag smoke. See the [release procedure](CONTRIBUTING.md#release).

macOS executables have an [ad hoc signature](https://developer.apple.com/documentation/security/seccodesignatureflags/adhoc),
which does not identify the publisher. PDFConcat has no Apple Developer ID
signature or notarization, and Windows executables are not code-signed. The
installers do not disable Gatekeeper, SmartScreen or other protections. Browser
downloads may carry the operating system's internet mark. A matching checksum
does not override device policy; inspect the installer's candidate diagnostic.
Managed devices and features such as Windows Smart App Control may still refuse
execution. See [platform troubleshooting](docs/INSTALL.md#troubleshooting).

## Input and PDF behaviour

PDFConcat is for trusted local files. It is not a sandbox or sanitizer. It performs
no network I/O and launches no processes: the build links no `net`, HTTP, TLS or process
package, which a [dependency-graph test](internal/architecture/network_test.go) enforces. Malformed
or highly compressed PDFs can exhaust memory/CPU or trigger fatal runtime limits;
ordinary panic recovery cannot cover those failures. Use OS resource limits for
untrusted/large inputs. Actions that run scripts or launch programs are removed
from retained content with a warning; other retained actions, such as links and
form submission, can still act in a PDF viewer, which performs target lookup.
Removing scripts and attachments provides no sanitization guarantee. See the
[active content policy](docs/PDF-POLICY.md#active-content). Relative external action warnings identify location dependence in
the original action operands. See the
[external action policy](docs/PDF-POLICY.md#external-action-context).

Recognized encrypted sources are refused before backend password validation,
key derivation or decryption. Header/xref/trailer parsing still runs first and
can fail before that refusal; this does not remove parser/resource risks.
The backend retains its format-specific cryptographic implementations, but
PDFConcat supplies no password interface and does not create encrypted output.

Dynamic forms, XFA without a usable static form and known content-dropping
page-tree shapes are refused. Populated signature values, catalog permissions and
document timestamps are refused by default. A plan can explicitly
[discard supported signature state](docs/PDF-POLICY.md#signatures). PDFConcat
preserves eligible marks as static page artwork. Signature authentication
requires the original and a separate validator.

PDFConcat removes proved-empty optional-content settings by default. A plan can
opt in to removing a proved-unused always-on group declaration, controls for a
proved always-visible Form layer, or a proved bare undeclared page wrapper.
Other confirmed visibility bindings and operators are refused. The
[optional-content policy](docs/PDF-POLICY.md#optional-content) specifies the
whole-source proof and the checks on reopened output.
Viewer directives are removed from imported catalogs after original-file checks;
this does not sanitize retained content. Serialized output is checked separately
with strict validation and without source normalization before publication.
The [structure policy](docs/PDF-POLICY.md#structure-ownership) distinguishes supported
preserved semantics, untagged content and explicit structure discard. Discard does
not bypass page, content, encoding, signature, encryption or form safeguards.
Its [classic-xref exception](docs/PDF-POLICY.md#narrow-classic-xref-input-tolerance)
requires original-file proof that a zero-offset reference belongs exclusively
to a discarded structure index.
Source parsing uses strict mode with bounded
[source syntax exceptions](docs/PDF-POLICY.md#parsing-and-numeric-precision).
Compatibility validation of the parsed PDF uses relaxed mode.
Every original page-content stream must decode before selection, including
omitted pages. Truncated/corrupt Flate programs are refused using independent
EOF/checksum checks; encoded source data is not silently repaired. Decoder
per-stream, combined-page and cumulative limits apply; intermediate filter
buffers are conservatively charged too. This does not validate every image
payload or arbitrary content-operator grammar.
Page order and encoded content-stream identity are checked around validation;
these checks do not establish arbitrary PDF semantic or rendering equivalence.
Backend notices are incomplete evidence of repairs; their wording does not select
admission policy. Lower-level reader recovery can still occur; see the
[feature policy and limitations](docs/PDF-POLICY.md).

Page selection is visible-page composition, not redaction. It does not promise
removal of every private object or byte associated with omitted pages. Every
original source remains subject to whole-file safety checks and hashing. Page
numbers are overlays and may cover existing content.

## Filesystem and saved outputs

Named input plans, fonts and PDFs must be regular files; input symlinks to regular
files are supported. Filesystem checks assume trusted local namespaces and do not
claim protection against concurrent adversarial path substitution.

Output and report destinations need an existing parent directory, reject
nonregular targets and protect known plans, fonts and sources by native file
identity and a conservative comparison for absent names. The same role check
keeps output and report separate. Existing regular destinations require
`--overwrite`. Reports are rechecked after PDF publication and report serialization.
With undecoded plans, a report can only create a new path even if
overwrite was requested. A trailing error does not erase the fact that an output
has already been saved; do not blindly retry a result with `output.published: true`.

PDFConcat stages output next to its destination and checks the staged PDF and
its emitted byte identity through the owned file handle. PDF and report cleanup
use the original parent directory. An observed parent replacement prevents
publication. Large source snapshots can spill into the operating system's
temporary directory. Forced termination can leave stages or snapshots containing
document bytes. Publication requires native rename semantics and, on Unix,
directory sync. Without an atomic no-replace rename or hard links (exFAT on
macOS), no-replace publication reserves the destination exclusively first and
then renames over it, which a concurrent process could race. Network shares may lack those guarantees. Output and
report publication are independent. See the platform permission details and
private-workspace guidance under [saved outputs and reports](docs/CLI.md#reports-and-committed-state).

Whole-source admission applies before selective fitting. For PDF 2.0 output,
PDF 2.0 compatibility checks apply to the composed document. The
[fitting policy](docs/PDF-POLICY.md#fitting) defines destination and annotation
ownership checks, source clipping, omitted printing boxes, and the exact
geometry checks at publication.
