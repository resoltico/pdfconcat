# Contributing

For commands and packet plans, start with the [README](README.md). This guide
covers development from a source checkout; binary release archives do not contain
the test sources or corpus.

The README describes the [product scope and boundaries](README.md#scope-and-boundaries)
and compares the available merge workflows.

- [Build and ordinary tests](#build-and-ordinary-tests)
- [Install with Go](#install-with-go)
- [Stock tools](#stock-tools)
- [Test scope](#what-we-test-and-what-we-do-not)
- [Installer verification](#installer-verification)
- [Corpus investigations and regeneration](#permanent-corpus)
- [Optional scale measurements](#scale)
- [Release procedure](#release)

Before submitting, read the [contribution terms](PROJECT-NOTICE.md#contribution-terms).
Confirm your agreement using the checkbox in the pull request template.
You retain copyright while granting the public AGPL license and the additional
relicensing rights described there. The owner reviews and merges changes;
passing checks do not authorize merging, tagging or publishing.

## Build and ordinary tests

Use Go at the version declared in [go.mod](go.mod). Shell snippets use bash/zsh;
adapt environment assignments and paths when using another shell. From a clean
checkout:

```sh
go build -o bin/pdfconcat ./cmd/pdfconcat
go vet ./...
go test -timeout 25m -count=1 ./...
(cd tools && go mod tidy -diff)
```

The explicit timeout covers the independent PDF tests on the slowest CI
runners; `internal/pdf` alone takes a few minutes on Windows. A hang then
fails with goroutine stacks instead of being cut off by the CI job.

Independent PDF tests use qpdf and Poppler (`pdftotext`, `pdftoppm`, `pdfinfo`,
`pdffonts`, `pdftohtml`). Use qpdf at or above the minimum in
[`internal/oracle/qpdf.version`](internal/oracle/qpdf.version). Install `qpdf`
and `poppler` with Homebrew. On Linux, install `poppler-utils` with apt and use
the [official qpdf releases](https://github.com/qpdf/qpdf/releases) if you need
a newer qpdf than your distribution provides. On Windows, use the qpdf `msvc64`
release archive and the [Poppler for Windows](https://github.com/oschwartz10612/poppler-windows/releases)
build that [CI](.github/workflows/ci.yml) pins, with their `bin` folders on `PATH`.
Tests run every tool through one [runner](internal/oracle/runner.go), which
gives text output LF line ends and ignores the standard-error lines a tool
writes for every document on that host, such as Poppler on Windows reporting
missing substitute fonts.

Tagged-output machine tests also use veraPDF at the version declared in
[`internal/oracle/verapdf.version`](internal/oracle/verapdf.version), with Java 17
or later. [Linux CI](.github/workflows/ci.yml) downloads qpdf and veraPDF with
pinned checksums, Windows CI downloads qpdf and Poppler likewise, and Linux CI
installs the veraPDF CLI using
[its unattended configuration](.github/scripts/verapdf-install.xml). Updating a
downloaded version requires updating its checksum too. These are test tools, not
PDFConcat runtime dependencies.

Missing or unsupported tools skip their tests locally. The two requirement
switches are independent: `PDFCONCAT_REQUIRE_ORACLE=1` requires qpdf and Poppler;
`PDFCONCAT_REQUIRE_VERAPDF=1` requires veraPDF. Linux CI sets both, and
Windows CI sets `PDFCONCAT_REQUIRE_ORACLE=1`:

```sh
PDFCONCAT_REQUIRE_VERAPDF=1 PDFCONCAT_REQUIRE_ORACLE=1 go test -race -timeout 25m -count=1 ./...
```

To run only the authored PDF/UA machine fixture and its removed-structure
negative control with the pinned `verapdf` on `PATH`:

```sh
PDFCONCAT_REQUIRE_VERAPDF=1 go test -count=1 ./internal/pdf -run '^TestPDFUAMachineFixture$'
```

Machine reports are retained as test artifacts. Passing these tests does not
replace visual, reading-order or screen-reader review of actual packets.

Pull requests trigger snapshot CI. A pushed version tag runs release
qualification against the tagged commit.
Race tests run on Linux/macOS; Windows runs ordinary tests. CI gates lint,
tests on those three operating systems, cross-builds, release packaging and
native installation through `Required CI`. That aggregate name is a required repository
context; do not casually rename it.

## Install with Go

To install the current checkout into Go's executable directory:

```sh
go install ./cmd/pdfconcat
```

To install from a release, replace `vX.Y.Z` with a tag from
[Releases](https://github.com/resoltico/pdfconcat/releases). Run the command from
that checkout so the root module selects the required in-tree pdfcpu source.

```sh
git clone --branch vX.Y.Z --depth 1 https://github.com/resoltico/pdfconcat.git &&
  cd pdfconcat &&
  go install ./cmd/pdfconcat
```

Use the Go version declared in [go.mod](go.mod). The executable goes into the
directory printed by `go env GOBIN`, or `bin` beneath the first directory printed
by `go env GOPATH` when GOBIN is empty. Use that executable's absolute path or
add its directory to your development shell's PATH.

Keep development executables separate from the installed release in
`~/.local/bin` or `%LOCALAPPDATA%\Programs\PDFConcat`. Check which copy a bare
`pdfconcat` selects with `command -v pdfconcat` on macOS or Linux. Use
`Get-Command pdfconcat.exe` to check executable resolution in PowerShell.

## Stock tools

Tool versions live in `tools/go.mod`. Build one native linter, then run that
executable with each target GOOS. Setting GOOS on `go tool` would cross-build the
tool itself and fail to execute it.

```sh
go build -modfile=tools/go.mod -o /tmp/pdfconcat-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint
(for goos in linux darwin windows; do GOOS="$goos" /tmp/pdfconcat-lint run ./... || exit; done)
go tool -modfile=tools/go.mod govulncheck ./...
actionlint_version=$(go list -modfile=tools/go.mod -m -f '{{.Version}}' github.com/rhysd/actionlint)
go run "github.com/rhysd/actionlint/cmd/actionlint@$actionlint_version"
go mod tidy -diff
(cd tools && go mod tidy -diff)
```

Use a writable scratch executable path on Windows. Actionlint uses isolated
`@version` execution with its version derived from the tool module: its YAML API
is incompatible with the combined linter-tool dependency graph. Its parser
relies on source locations from the earlier YAML error types.
[Upstream YAML parser issue](https://github.com/yaml/go-yaml/issues/288)
Actionlint uses shellcheck when it is available.

The compiler confines adapters and domain packages beneath
`internal/`. Depguard confines third-party adapters and keeps file,
process and network I/O out of production CLI code. See
[architecture](docs/ARCHITECTURE.md) for the package graph.

Lint is standard plus a curated list. No inline lint suppressions are allowed.
Every exception belongs in `.golangci.yml` with its reason. Do not run an all-
linter autofix. A narrow `--fix --enable-only=LINTER` needs manual diff review;
formatters (`golangci-lint fmt`) only run the configured gofmt/goimports pair.

## What we test and what we do not

We test behavior at the boundary where users rely on it:

- Plan decoding, layout, text/font rules and result rendering with ordinary tests.
- PDF behavior with small synthetic fixtures and independent qpdf/Poppler checks.
  Poppler byte-name lookup complements decoded qpdf JSON; pixels complement
  structural font/pruning checks.
- File publication natively on Linux, macOS and Windows; core report safety
  and cancellation use small product tests.
- Removable-media publication on exFAT and FAT32. On macOS, one job runs both
  cases on separate disk images and reports each result. Linux runs each case
  on its own runner. Required CI requires both macOS cases and both Linux jobs.
- Installation, update and removal from the exact release archives on Linux,
  macOS and Windows; see [installer verification](#installer-verification).

Targeted local-dependency tests exercise the modified reader and numeric parser/
serializer. Actual executable subprocesses exercise closed stdout and retained
publication state. The installer matrix includes native Windows ACL, registry,
console and running-image cases.

Mutation testing, coverage percentages, full upstream dependency suites and fuzzing
campaigns are not CI gates. Fuzz seeds run as ordinary tests; short local fuzz runs
up to 30 seconds are permitted. Cross-compilation covers additional CPU targets;
it is not native execution proof.

A new check needs a concrete user-visible risk and the cheapest meaningful test
for it. Preserve failure visibility and expected test discovery. Do not create a
check mainly to satisfy another check.

## Installer verification

The user contract is in [the installation guide](docs/INSTALL.md).
`install/install.sh` serves macOS and Linux and must stay POSIX `sh` for shells
such as dash on Ubuntu. Keep `install/install.ps1` ASCII-compatible for Windows
PowerShell 5.1 and compatible with PowerShell 7. Reserve `exit` for the final
handler to support invocation in an existing PowerShell session.
Published legacy releases carry both as standalone assets. Keep these sources and
the qualification drivers available while the three projects below use them.
Latest is resolved once to a stable tag before downloading archive/checksum data;
version and archive identity must agree. Keep network and mirror paths subject
to the same checksum, regular-file and ownership checks. Explicit release pins
are stable versions; local snapshot fixtures may report canonical SemVer suffixes.

PDFConcat owns the common engine bodies used by
[EML Attachment Remover](https://github.com/resoltico/EMLAttachmentRemover/blob/main/install/engine-source.txt),
[Auditory Lab](https://github.com/resoltico/AuditoryLab/blob/main/install/engine-source.txt)
and [HTMLCut](https://github.com/resoltico/HTMLCut/blob/main/install/engine-source.txt).
The standalone installers differ only in the bounded literal product settings.
The Bash and PowerShell harnesses share their qualification drivers, with local
`install_test_product.sh` and `install_test_product.ps1` fixtures for product cases.
The public smoke scripts are also shared and receive the release manifest name
from their workflow. The published installers are self-contained.

Commit changes to shared files in PDFConcat first. Copy the reviewed files into
each consumer, preserve its installer settings and product fixtures, and update
each `install/engine-source.txt` to the same full commit. Run the native
qualification checks in each repository. From a consumer checkout run:

```sh
python3 install/check-sync.py /absolute/path/to/PDFConcat
```

The offline check reads the pinned Git object, not uncommitted files. Without a
checkout argument the checker fetches the pinned files over HTTPS for development
or CI; this is not an installation-time dependency. PDF CI checks its canonical
behavior without depending on the consumers' default branches.

The test harnesses install, update and uninstall real archives from a
GoReleaser dist directory. Unix signal-boundary tests require Python 3.8 or later
to isolate process groups; the delivered installer has no Python dependency.
They use a temporary `HOME` or install folder; the Unix harness never reads or
edits your own startup files:

```sh
cp .tools/installers/install.sh .tools/installers/install.ps1 dist/
bash install/install_test.sh "$PWD/dist"
```

```powershell
Copy-Item .tools/installers/install.sh, .tools/installers/install.ps1 dist/
./install/install_test.ps1 -Dist "$PWD\dist"
```

The harnesses execute the staged `dist/install.sh` / `dist/install.ps1`, not a
source fallback, and check them against the primary manifest before the cases.
The checksum manifest binds the generated `.tools/installers/install.sh` and
`.tools/installers/install.ps1` bytes shown above. The before hook stamps their Help
links with the build's full Git commit,
leaving source installers unchanged. Source staging with `--revision main` is for
locally prepared archive sets whose checksums are generated after staging.

The PowerShell harness runs each case under `powershell` and `pwsh` when both
exist. Portable cancellation probes use real files, actual `Runspace.Stop` and
an in-memory PATH record. Windows CI also runs those boundaries against the real
registry in both shells, alongside ACL and running-image cases. Registry cases
edit and then restore `HKCU\Environment`, so they run only when `CI` is set. Restore raw PATH text, value kind and original absence,
including on failures. Test owned/unowned targets, tampered receipts/binaries,
locked operations, exact PATH ownership, unsafe archives, checksum/version
failures and activation rollback. Never run these tests against a developer's
actual startup files or user registry. Lint both installers with the commands in the Lint job:
`shellcheck` (exceptions in `.shellcheckrc`) and PSScriptAnalyzer (exceptions in
`install/PSScriptAnalyzerSettings.psd1`).

CI builds the release files once on macOS, where Darwin executables are ad hoc
signed, then runs the harnesses on Linux x86-64 and arm64, macOS 15 and 26 on
Apple silicon, macOS 15 on Intel, and Windows x64 and Arm64. Automated runs do
not cover browser downloads, Gatekeeper or SmartScreen prompts, managed-device
policies, or proxies. Before releasing an installer change, also run the
documented command by hand in a fresh account on at least one system per
operating system, and check that the output reads well in a light and a dark
terminal theme. Release qualification exercises the exact Tectrun bundle in each
native lane. The migration gate checks both the uninstall-first path and whether
a refused Tectrun install leaves exact-tag legacy uninstall usable. Before
promotion, the public Linux and Windows jobs use the exact tagged launcher and
run offline uninstall through the installed engine.

## Permanent corpus

Frozen, fictional producer exports, authored sources and font notices live in
`internal/app/testdata/corpus` in a source checkout. Authoritative ordinary Go
case tables are in `internal/app/corpus*_test.go`; no producer or external-network
access is needed by tests. A bounded loopback HTTP canary verifies that the CLI
retains URI annotations without fetching them. This is finite pairwise/higher-order capability coverage,
not exhaustive arbitrary PDF permutations. Binary archives do not include the
source-only corpus; these commands and paths refer to a source checkout. See the
[corpus guide](internal/app/testdata/corpus/README.md)
for asset provenance and producer recipes.

### Retain investigation output

Use an unused absolute output directory outside the checkout for retention:

```sh
mkdir -p /absolute/fresh/pdfconcat-artifacts
PDFCONCAT_REQUIRE_ORACLE=1 go test -count=1 ./internal/app -run '^TestCorpus' -artifacts -outputdir /absolute/fresh/pdfconcat-artifacts
PDFCONCAT_SCALE=1 PDFCONCAT_REQUIRE_ORACLE=1 go test -count=1 ./internal/app -run '^TestScale$' -artifacts -outputdir /absolute/fresh/pdfconcat-artifacts
```

The large scale and staged-build workloads are opt-in; ordinary tests and CI
exclude them.

### Read retained output and signal checks

`t.ArtifactDir` provides actual unique case paths; child directories are siblings,
not children of the suite directory. Derived matrices record those paths. Each
case stages copies of selected inputs and consumed fonts; canonical corpus bytes
are never writable product inputs/collision targets. Product/schema/publication
checks run without optional PDF tools; only nested oracle checks skip locally.
Linux CI requires the tools. Ordinary subprocess tests compile fresh normal children;
a race parent does not instrument such children. The Linux/macOS stdin test
explicitly builds both normal/race children and proves pipe consumption before SIGINT. The
opt-in staging test observes an owned stage before signaling and verifies cleanup.
Scale profiles have no timing threshold. Existing unit/context tests remain
supporting checks, not substitutes for real signal boundaries.

### Regenerate source assets

Follow the corpus guide's recipes in fresh paths outside the checkout. Regeneration
is reviewed authoring, not CI setup. Inspect every source page,
metadata/action/attachment content and prior form revision, retain complete font
notices, and refresh independent facts/hashes only after visual/structural review.
If an authoring script changes without changing the frozen assets, refresh its
`AuthoredSourcesSHA256` entry without replacing the reviewed PDF bytes.

## Scale

`TestScale` is the opt-in runner for source-and-generated measurements, corpus
scale profiles, and staged-build SIGINT checks. The signal subtest runs on
Linux/macOS and skips on Windows. Run it when investigating a concrete scale or
staging question:

```sh
go test -c -o /tmp/pdfconcat-scale.test ./internal/app
PDFCONCAT_SCALE=1 PDFCONCAT_REQUIRE_ORACLE=1 /usr/bin/time -l /tmp/pdfconcat-scale.test -test.run '^TestScale$' -test.v
```

The external timer syntax shown is macOS. The test prints fixture and complete
build durations and requires independent page counts. `BenchmarkBuild` is a small
optional benchmark, and `BenchmarkPacket` builds a representative packet from
the frozen corpus; no timing threshold gates builds.

## Release

Release settings changes, the merge, the tag push and publication require
maintainer authorization. Review the intended changes, changelog, linked
licenses and notices, and installation instructions.
Include the matching dated, nonempty changelog section in the release pull request.
Merge it after the required PR checks pass.

Before pushing any release tag, verify that immutable releases are enabled in
the repository settings. With a maintainer's GitHub CLI credentials, run:

```sh
enabled=$(gh api repos/resoltico/pdfconcat/immutable-releases --jq .enabled) &&
  test "$enabled" = true
```

Proceed only if the check succeeds. The status route requires Administration
read access. The release workflow uses the built-in `GITHUB_TOKEN` with its
existing permissions and verifies the published release's immutable flag.
[GitHub immutability status endpoint](https://docs.github.com/en/rest/repos/repos#check-if-immutable-releases-are-enabled-for-a-repository)

Tag the authorized `main` commit as `vX.Y.Z` and push that tag. Keep the existing
Latest release in place through smoke. The [release workflow](.github/workflows/release.yml)
qualifies the tagged source and stages its artifacts after `Required CI` passes.
Only canonical stable tags are accepted. Use three decimal components of at most
nine digits, each without leading zeroes except zero itself. Pre-release suffixes
and build metadata are refused before qualification. Follow the run through
promotion and use its summary as the release record.

For a runner assignment or artifact download failure, re-run the failed job
in the original Release run. Packaging retains its verified first build for
30 days. The reproducibility job compares an independent clean build against
that artifact, and each installer job downloads the same artifact by ID.
Targeted re-runs keep successful producers and their outputs. A failed
packaging job with no retained output must build its own output again.

To retry qualification for an existing unpublished tag after a workflow repair,
run the **Release** workflow manually from `main` with its `tag` input. It resolves
the tag once, checks out that exact source commit in every qualification and
publication job, and uses the explicit tag for both nonpublishing builds. Both
public smoke jobs check out the reviewed release workflow SHA. `release-identity.json`
and the build provenance record the exact tag, candidate source SHA and smoke SHA.
Before retrying a staged release, check that its identity and inventory match.
Re-run the same workflow revision after a staging failure. An incomplete draft
requires maintainer review before retrying. Published assets and tags are never
overwritten, and an older retry cannot replace a newer Latest.

If only publication failed after `Required CI` passed, supply that Release run's
numeric ID as `qualified_run_id`. The workflow verifies its completed Release
identity, main ancestry, unchanged CI definition, successful aggregate and retained
artifact before reuse. It checks source-file identity and executable commit/version
against the tag. Missing, expired or mismatched evidence fails visibly; there is
no rebuild fallback. The already-qualified first assets are published unchanged; provenance records
the prior qualification run and its immutable artifact digest.

### Local packaging

Use the exact GoReleaser version in [CI](.github/workflows/ci.yml). Complete release
packaging requires macOS and Python 3.8 or later for source capture. The
[signing hook](.github/scripts/sign-macos.sh) applies and verifies an ad hoc
signature on each Darwin executable. It needs no Developer ID credential or
notarization service. Darwin executables declare macOS 15.0.0 as their minimum;
cross-compilation alone does not verify that metadata or their signatures.

Run `goreleaser release --snapshot --clean` only in an isolated clone: `--clean`
deletes its `dist` directory. Before packaging, stage intended new files in Git
and keep build inputs stable. The [source capture hook](.github/scripts/source-archive.py)
refuses untracked files and captures tracked working files, including edits,
plus `go mod vendor` output in temporary storage. It produces
`.tools/SOURCE.tar.gz`; see [source obligations](PROJECT-NOTICE.md#source-for-this-build).

After the build, stage the exact standalone files for the installer harnesses:

```sh
cp .tools/installers/install.sh .tools/installers/install.ps1 .tools/SOURCE.tar.gz dist/
```

Inspect the archives, checksums, native version invocations and
`pdfconcat licenses`, then run the [installer harnesses](#installer-verification)
against that `dist` directory. Snapshot success is not release publication.
GoReleaser publication is disabled; it produces files for workflow qualification.

### Build and artifact contracts

[GoReleaser configuration](.goreleaser.yml) is authoritative for target platforms,
archive contents, build flags and hooks. Binary archives contain the program,
`LICENSE`, `PROJECT-NOTICE.md`, `LICENSE-COMMERCIAL.md`, third-party notices and
license texts. The notices in `internal/legal/` are embedded in the executable.
`cmd/pdfconcat/notices_test.go` checks linked-module licenses and embedded assets.

Release builds use `-trimpath` and linker flag `-w`, keeping the Go symbol table
without DWARF data so binary vulnerability scanners can identify linked packages.
Keep the symbol table by omitting `-s`. Clean release builds use the compiler's
default optimization settings, with no checked-in profile for profile-guided
optimization.

Before hooks generate the Windows file properties and `asInvoker` manifest with
the pinned `go-winres`, writing ignored `cmd/pdfconcat/rsrc_windows_*.syso` files.
They also build the pinned `cyclonedx-gomod` into `.tools/bin`. It writes a
CycloneDX SBOM per executable from the embedded module list, without serial
numbers or timestamps. Main-module license detection downloads the tagged
release through the Go proxy, so snapshot SBOMs omit that license with a warning.

`SOURCE.tar.gz` contains the matching source, build/install scripts, notices and
vendored modules. It excludes the Go toolchain and unmodified general-purpose
development tools. To build its CLI without module downloads, extract it, enter
`pdfconcat-source`, then run:

```sh
GOPROXY=off GOSUMDB=off go build -mod=vendor ./cmd/pdfconcat
```

Retain the source archive with its corresponding binaries and replace it when
publishing modified code. The archive is a delivery aid; review the actual source
requirements in the [project notice](PROJECT-NOTICE.md#source-for-this-build).

Two snapshot builds of the same commit and stable inputs must produce identical
`checksums.txt`. Archive members use fixed owners and commit timestamps. Archive
names carry no version, for example `pdfconcat_linux_amd64.tar.gz`.

### Qualification and publication

The CI producer uses `release --snapshot --clean` for non-tag builds and
`release --clean --skip=publish` for the canonical stable tag. Both modes stage six
binary archives, `SOURCE.tar.gz`, six SBOMs, two legacy installers and a qualification
checksum manifest. The pinned Tectrun action builds and verifies the bundle in
the same artifact using [tectrun.toml](tectrun.toml). PR snapshots report `0.0.0`
so the native lanes can exercise the exact-version probe and legacy migration.
The probe uses `v0.0.0` as a disposable Tectrun plan input. CI creates no Git tag
or GitHub release for a snapshot, and records the source SHA to distinguish
snapshots. Tagged builds use the actual release tag for the executable and plan.
The archives keep the individual notices and add `NOTICES.txt` from `pdfconcat licenses`.

CI verifies hashes, archive contents, SBOM platforms, Linux ELF architecture and
static linkage, Darwin ad hoc signatures and minimum OS; scans Darwin binaries with `govulncheck -mode=binary`; and runs
all seven native installer jobs against those exact staged files. Each job
reports the standalone installer checks and the Tectrun checks in separate
steps. Tectrun qualification includes a refused install over the real `v0.24.1`
receipt, removal with the original exact-tag installer, and a fresh install.
Both steps must pass. The publisher
waits for reusable CI, binds its retained asset set to the tag and checks the
Tectrun plan against the qualified archives and engines. It publishes the verified
Tectrun launchers, engines and release plan alongside the archives, source,
SBOMs, release identity and final `checksums.txt`. The legacy scripts in the
qualification artifact serve as a baseline for the archive tests.

One Release run at a time can publish and promote. It attests the final assets,
downloads and checks every remote draft asset, then publishes the draft with
`make_latest=false`. The workflow checks the exact tag, immutable flag, signed
release attestation and downloaded bytes before starting public smoke. The staged
tag is already public by its exact URL. Both fresh-install jobs must explicitly
pass for that tag before Latest can move. Before the first Tectrun promotion,
the Linux installed-engine update rehearsal must also pass. Promotion checks its
evidence against the exact tag, candidate source SHA and `install.sh` digest.
The promotion job checks the prior Latest
again, then verifies the promoted tag and each launcher route. The workflow uses
the built-in `GITHUB_TOKEN` throughout.

The first cutover uses the same pinned packaging workflow to build a disposable
older `v0.0.0` fixture from the candidate source and retains it as
`installed-update-fixture`. A read-only job downloads that exact artifact,
verifies its digest, and exercises installation and offline uninstall before
the release can be staged. The public update job then uses the same artifact
against the staged tag and records its ID alongside the update evidence. Each
run can build its own fixture without depending on an expiring PR artifact.
A failed or unavailable fixture blocks staging. A failed or unverified update
leaves the prior Latest in place. Releases after an immutable Tectrun-backed
Latest skip the cutover fixture and still require both fresh-install smokes.

For a separate local installed-engine rehearsal, retain the older PR qualification
artifact and record its SHA-256, PR head, packaged source SHA and plan tag. The
packaged source SHA is the PR merge commit. In a separate local mirror, put the older
`tectrun/` bundle and all six product archives side by side. Once the candidate
passes immutable exact-tag verification, run from a native host with the
candidate's tag, source SHA and platform launcher digest from the stage summary.

```sh
python3 .github/scripts/tectrun_smoke.py "$candidate_tag" "$candidate_source" \
  --digest "$launcher_sha256" --previous-mirror "$older_fixture_mirror" \
  --installed-engine-update
```

Use the SHA-256 of `install.sh` on Unix or `install.ps1` on Windows. The harness
installs the snapshot from the mirror, then runs its installed engine with
`update --version` against the staged exact tag over HTTPS. It checks the new
executable, sealed receipt, PATH, user file and offline uninstall. Record saved-
launcher upgrades separately from installed-engine updates.

## Contracts and source delivery

Run `go generate ./internal/plan` to regenerate semantic schema fragments and the
CLI diagnostic registry reference. `go run ./internal/contractgen -check` refuses
stale generated values; owner tests retain independent semantic and lexical cases.
Typed requests use `app.Declared` and the core declaration/item/style types. They
require no JSON exchange. Supply a positive `Request.InspectionWorkers`; the
process host supplies its GOMAXPROCS-derived default. Prepared plans return owned
snapshots and font byte views are copies.

Use the **Generated contracts and dependency source** step in
[CI](.github/workflows/ci.yml) to check the in-tree pdfcpu source, including the
reader, encryption admission and numeric round-trip cases. The root module uses
that source directly. Source capture verifies that the vendor tree contains the
same code.

`go run ./internal/releasecheck -dir dist` checks complete configured deliverables
against the independently required six targets, hashes and archive members.
`-compare /absolute/second/dist` also compares delivered checksums from another
clean checkout of the identical commit. Both builds require identical pinned
tools and effective environment. CI qualifies only the first build's assets and
native installers consume those bytes. The separate reproducibility job downloads
the same artifact and compares an independent build. Neither source delivery nor reproducibility authorizes publication.
