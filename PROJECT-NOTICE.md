# PDFConcat licensing and source

Copyright © 2026 Ervins Strauhmanis. Contributors retain copyright in their contributions.

Original PDFConcat source, tests, tooling and accompanying documentation in this checkout are
licensed under the GNU Affero General Public License, version 3 only (`AGPL-3.0-only`), unless
separate terms are identified for a file. See the unmodified license text in [LICENSE](LICENSE).
You may copy, modify and convey this work under those terms. It comes WITHOUT ANY WARRANTY,
including the implied warranties of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE;
see sections 15–16. Third-party components retain their own licenses and notices. This notice
neither relicenses third-party material nor grants exceptions to its terms.

Commercial use is permitted by the AGPL. Charging money, internal business use or offering a
SaaS service does not, by itself, require a paid license. Sections 4–6 govern conveyance of
covered source and object code. Under section 13, a modified version that supports remote
network interaction must prominently offer all users interacting with it an opportunity to
receive its Corresponding Source, without charge, through a standard means of copying software.
The required scope follows the license's definitions; it is not automatically every unrelated
system, service or item of business data. Read the license for the actual conditions.

## Source for this build

Download `SOURCE.tar.gz` from the exact PDFConcat release that supplied the
binaries, or use the source archive accompanying the qualified build.
The archive contains the tracked working files and dependencies selected by
`go mod vendor` for the root module. It includes the build and install scripts.
General-purpose development tools and the Go toolchain are separate.
[Release assets](https://github.com/resoltico/pdfconcat/releases) ·
[Packaging instructions](CONTRIBUTING.md#local-packaging)

Keep the matching source available when conveying covered binaries. For modified
builds, update the source archive and affected notices, include the required
build and install inputs, and provide access under the license terms. The
license also defines the source offer for interacting users under section 13.
Keep private runtime configuration, credentials, customer records and database
backups out of source publications. See [LICENSE](LICENSE) for the applicable
conditions and the scope of Corresponding Source.

Upstream: https://github.com/resoltico/pdfconcat.
[Commercial licensing status](LICENSE-COMMERCIAL.md)

### Installer source

PDFConcat's `SOURCE.tar.gz` and Go SBOMs cover PDFConcat. The launchers and
engines have separate source and build records. Use the Tectrun release
identified by `release-plan.json` and build provenance. It provides the
matching source archive with editable templates, generator, engine sources,
licenses, notices and build inputs, plus the publisher and engine SBOMs.
[Current Tectrun release](https://github.com/resoltico/tectrun/releases/tag/v0.5.0)

When redistributing the launchers or engines, retain their applicable licenses
and notices and provide access to their matching Corresponding Source.
Include the PDFConcat profile and any changes needed to build your distributed
launchers. [Tectrun licensing and source](https://github.com/resoltico/tectrun/blob/v0.5.0/PROJECT-NOTICE.md)

## Contribution terms

By submitting a contribution (code, documentation, tests or other material) to this
repository, you:

- confirm that you wrote it or otherwise have the right to submit it on these terms;
- license it to everyone under this repository's public license, `AGPL-3.0-only`; and
- also grant Ervins Strauhmanis a perpetual, worldwide, non-exclusive, royalty-free,
  irrevocable license to use, reproduce, modify, distribute and sublicense it, and to license
  it under other terms, including the commercial terms described in
  [LICENSE-COMMERCIAL.md](LICENSE-COMMERCIAL.md).

You keep the copyright in your contribution. Do not submit material you cannot license on
these terms; third-party components keep their own licenses. Each pull request confirms these
terms with the checkbox in its template.
