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

Verify the immutable release and saved launcher with GitHub CLI before running
the installer. The launcher checks the engine digest. The engine verifies the
archive and probes the executable's version before installing for the current
user. [Installation verification](docs/INSTALL.md#download-and-verify-latest) ·
[Tectrun's trust and recovery contract](https://github.com/resoltico/tectrun/blob/v0.5.0/RELEASE.md#trust-and-recovery)

The release attestation covers asset membership. Build provenance binds the
assets to their product source and Tectrun inputs. Release CI compares independent
build outputs and exercises the retained bundle on native runners. Exact-tag
Linux and Windows installer checks gate promotion to Latest.
[Release procedure](CONTRIBUTING.md#release) ·
[Installer source](PROJECT-NOTICE.md#installer-source)

macOS executables use an ad hoc signature and ship without notarization.
Windows executables are unsigned. The installers respect Gatekeeper, SmartScreen,
PowerShell policy and other device controls. Browser downloads may carry the
operating system's internet mark. If the device refuses execution, read the
installer or operating-system diagnostic and follow the device's policy.
[Platform troubleshooting](docs/INSTALL.md#troubleshooting)

## Input and PDF behaviour

Use PDFConcat with trusted local files. Malformed or highly compressed PDFs can
exhaust memory or CPU or terminate the process. Use OS resource limits when
processing large or untrusted inputs. The CLI works offline and launches no
child processes. [Dependency-graph test](internal/architecture/network_test.go)

PDFConcat removes retained scripts and program-launch actions with a warning.
Retained links and form submissions can still act when a viewer resolves their
targets. Warnings identify relative external actions that depend on the source
location. Treat saved PDFs as composed documents that may retain active content.
[Active content policy](docs/PDF-POLICY.md#active-content) ·
[External action policy](docs/PDF-POLICY.md#external-action-context)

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

Page selection composes visible pages. Private objects or bytes associated with
omitted pages may survive. Whole-file safety checks and hashing cover every
original source. Page-number overlays may cover existing content.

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
