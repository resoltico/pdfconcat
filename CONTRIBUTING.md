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
- Installation and offline removal from the retained release archives on Linux,
  macOS and Windows. Release promotion also requires exact-tag update checks on
  Linux and Windows. [Installer verification](#installer-verification)

Targeted local-dependency tests exercise the modified reader and numeric parser/
serializer. Actual executable subprocesses exercise closed stdout and retained
publication state. The installer matrix covers native Windows x64 and ARM64.

Mutation testing, coverage percentages, full upstream dependency suites and fuzzing
campaigns are not CI gates. Fuzz seeds run as ordinary tests; short local fuzz runs
up to 30 seconds are permitted. Cross-compilation covers additional CPU targets;
it is not native execution proof.

A new check needs a concrete user-visible risk and the cheapest meaningful test
for it. Preserve failure visibility and expected test discovery. Do not create a
check mainly to satisfy another check.

## Installer verification

CI installs from the retained Tectrun bundle on Linux x86-64 and ARM64,
macOS 15 and 26 on Apple Silicon, macOS 15 on Intel, and Windows x64 and ARM64.
Each lane checks the native version, installation record, notices and data
preservation through offline removal. Check browser download prompts and
device policy in the environment where users will encounter them.
[Installation guide](docs/INSTALL.md)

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

Review the changes, release notes, licenses, notices and installation instructions.
Include one dated, nonempty changelog section for the intended version in the
release pull request. With maintainer authorization, merge after the required
PR checks pass.

Verify immutable releases with a GitHub CLI identity that has Administration
read access:

```sh
enabled=$(gh api repos/resoltico/pdfconcat/immutable-releases --jq .enabled) &&
  test "$enabled" = true
```

Proceed after the check succeeds. The workflow verifies the published release's
immutable flag. [GitHub immutability status endpoint](https://docs.github.com/en/rest/repos/repos#check-if-immutable-releases-are-enabled-for-a-repository)

With separate tag and publication authorization, tag the merged `main` commit as
`vX.Y.Z` and push that tag. Use three decimal components of at most nine digits,
with leading zeroes excluded. The [Release workflow](.github/workflows/release.yml)
qualifies the tag, stages the artifacts and runs the public installer checks
before changing Latest. Use the completed run summary as the release record.

### Retry a release run

- For a failed runner or artifact download, rerun the failed jobs in the original
  Release run. Successful producers retain their outputs and packaging keeps
  the first verified release build for 30 days.
- To qualify an unpublished tag under the reviewed workflow on `main`, dispatch
  Release with its `tag` input. The builds use the tagged product worktree.
  Bundle qualification and smoke tools use the workflow checkout. Both must
  declare the same Tectrun pins. If the pins differ, use the original reviewed
  workflow.
- To reuse a completed Release run whose `Required CI` passed, give its numeric
  ID as `qualified_run_id`. The committed CI and packaging workflows and the
  scripts tree must match. The artifact must still exist and identify the same
  tagged source files and executable version. Missing, expired or different
  artifacts stop the run. The workflow records reused artifact provenance.
- For an already staged release, rerun the same workflow revision with the
  matching release identity and asset inventory. Inspect incomplete drafts
  before retrying. Published assets and tags are immutable. An older tag cannot
  replace a newer Latest.

### Local packaging

Use the GoReleaser version pinned in the [package workflow](.github/workflows/package.yml).
Complete release packaging requires macOS and Python 3.11 or later. The
[signing hook](.github/scripts/sign-macos.sh) applies and verifies an ad hoc
signature on each Darwin executable. The package check inspects that signature
and the declared minimum of macOS 15.0.0.

Run `goreleaser release --snapshot --clean` only in an isolated clone: `--clean`
deletes its `dist` directory. Before packaging, stage intended new files in Git
and keep build inputs stable. The [source capture hook](.github/scripts/source-archive.py)
refuses untracked files and captures tracked working files, including edits,
plus `go mod vendor` output in temporary storage. It produces
`.tools/SOURCE.tar.gz`; see [source obligations](PROJECT-NOTICE.md#source-for-this-build).

After the build, copy the corresponding source archive beside the product archives.
Use the Tectrun release pinned in the [package workflow](.github/workflows/package.yml).
Verify its release, native publisher asset and build attestation before using
the publisher with [tectrun.toml](tectrun.toml). Pass the snapshot tag and exact
source SHA to both commands. [Verify the Tectrun publisher](https://github.com/resoltico/tectrun/blob/v0.5.0/RELEASE.md#build-with-the-cli)

```sh
cp .tools/SOURCE.tar.gz dist/
source_sha=$(git rev-parse HEAD)
tectrun build --profile tectrun.toml --tag v0.0.0 --product-revision "$source_sha" --archives dist --output dist/tectrun
tectrun verify --profile tectrun.toml --tag v0.0.0 --product-revision "$source_sha" --archives dist --output dist/tectrun
cp dist/pdfconcat_*.tar.gz dist/pdfconcat_*.zip dist/tectrun/
python3 .github/scripts/tectrun_smoke.py v0.0.0 "$source_sha" --mirror dist/tectrun
```

Snapshot success is local qualification. GoReleaser produces files for workflow
qualification with its publication disabled.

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

`SOURCE.tar.gz` contains the matching source, build scripts, notices and
vendored modules. It excludes the Go toolchain and unmodified general-purpose
development tools. To build its CLI without module downloads, extract it, enter
`pdfconcat-source`, then run:

```sh
GOPROXY=off GOSUMDB=off go build -mod=vendor ./cmd/pdfconcat
```

Retain the source archive with its corresponding binaries and replace it when
publishing modified code. The archive is a delivery aid; review the actual source
requirements in the [project notice](PROJECT-NOTICE.md#source-for-this-build).
The Tectrun launcher and engine materials are available separately from the
[matching Tectrun release](PROJECT-NOTICE.md#installer-source).

Two snapshot builds of the same commit and inputs must produce identical
`checksums.txt`. Archive members use fixed owners and commit timestamps. Use the
release tag to identify archives with unversioned names such as
`pdfconcat_linux_amd64.tar.gz`.

### Qualification and publication

The [package workflow](.github/workflows/package.yml) builds six binary archives,
six SBOMs and `SOURCE.tar.gz`. Non-tag builds use snapshot version `0.0.0`.
Tagged builds use the release tag for the executable and plan. GoReleaser runs
with publication disabled. The pinned Tectrun Action verifies the publisher
and builds and verifies the bundle against [tectrun.toml](tectrun.toml).

The [CI workflow](.github/workflows/ci.yml) verifies archive inventories and
hashes, SBOM targets, Linux static executables and macOS signatures. It scans
Darwin binaries with `govulncheck -mode=binary`. The installer jobs use the
same retained artifact, and the reproducibility job compares it with an
independent build. [Installer verification](#installer-verification)

Before creating a release draft, Release verifies the preceding immutable release
and selects a transition from the two plan formats. A compatible transition uses
the prior installed engine against the exact candidate tag. A protocol change
requires evidence for the old engine's refusal, a verified saved-installer
cutover and offline removal followed by reinstall. It also checks a compatible
update by repackaging the prior product archives with the candidate Tectrun
builder. The workflow verifies and retains this fixture before draft creation.

Release binds the candidate bytes to the tag, qualified source, workflow and
Tectrun inputs. It attests the assets, verifies the draft, and publishes with
`make_latest=false`. The Linux and Windows public checks verify fresh install,
the required transition routes, executable and legal files, managed PATH, data
preservation and offline removal. Latest moves only after both platforms pass.
A rerun for an already promoted tag verifies its public asset routes.

To rehearse a public transition, use the exact previous tag and candidate
values from the stage summary. Set `route` to `cutover` or `compatible`
according to the two release plans.

```sh
python3 .github/scripts/tectrun_smoke.py "$candidate_tag" "$candidate_source" \
  --digest "$launcher_sha256" --candidate-plan-digest "$plan_sha256" \
  --previous-release "$previous_tag" --route "$route" --evidence transition.json
```

Use the SHA-256 of `install.sh` on Unix or `install.ps1` on Windows. Run
Windows transitions under a disposable account because the smoke manages that
account's PATH. The public compatible-update check exercises GitHub's exact-tag
plan and engine acquisition.

To rehearse both routes before staging an immutable release, use the
controlled HTTPS harness. The historical bundle uses the previous immutable
release's exact files. The candidate bundle uses a higher canonical PDFConcat
version and its qualified build archives. The compatible bundle uses the
historical product archives with the verified candidate Tectrun builder.
Each bundle must include the native product archive. Use an empty, writable
evidence directory. Add `--route cutover` or `--route compatible` to run a
single route. Each successful route writes its record after checking isolation
again. The release gate still requires the applicable public reports.

On Linux, use a container with `--network none` and
`--add-host github.com:127.0.0.1`, Python 3.11 or later, curl and OpenSSL.
Mount the source and the three verified bundles. The harness creates a
certificate for the run and gives curl process-local trust.

```sh
python3 .github/scripts/tectrun_smoke_rehearsal.py \
  --candidate "$candidate_bundle" --historical "$historical_bundle" \
  --compatible "$compatible_bundle" --evidence-dir "$evidence_dir"
```

On Windows, use an isolated disposable guest with every non-loopback
interface disconnected and `github.com` mapped to `127.0.0.1` within that
guest. Use native Python 3.11 or later, Windows system curl 8.4.0 or later
with Schannel, available TCP port 443, and an account whose effective
PowerShell policy allows the verified saved launchers. The harness uses
PowerShell 7 when available and Windows PowerShell otherwise. Stage the
verified files on a local disk in the guest.

Supply a fixture certificate valid for the DNS name `github.com` and its
unencrypted PEM key. The certificate must already verify under the
disposable account's Schannel trust and revocation policy without Internet
access. Issue the certificate for `github.com` without an IP identity so the
harness can verify rejection of that hostname mismatch. Provision lab trust
only in the disposable guest. The harness uses the existing trust store and
PowerShell policy. [curl certificate verification](https://curl.se/docs/sslcerts.html)

When QA authorization permits a process-only policy, open Windows PowerShell
with `powershell.exe -NoProfile -ExecutionPolicy RemoteSigned` and run Python
from that session. The child PowerShell inherits the process setting, subject
to Group Policy. The harness reads the effective policy in the shell it uses.
[PowerShell execution policy](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies#execution-policy-scope-and-precedence)

```powershell
python .github/scripts/tectrun_smoke_rehearsal.py `
  --candidate $candidateBundle --historical $historicalBundle `
  --compatible $compatibleBundle --evidence-dir $evidenceDir `
  --tls-cert $fixtureCertificate --tls-key $fixtureKey
```

Both platforms run the production transition assertions and record exact-tag
requests and TLS trust in reports identified as controlled HTTPS. The Windows
reports also identify the system curl, PowerShell version and effective policy.
Use a disposable Windows account whose temporary directories stay inside the
fixture. The smoke removes a reported retirement after process exit only
when it is new, inside the workspace, and contains the verified previous image
and expected files. Unexpected files, outside paths and unresolved stages
fail the smoke. On transition failure, recovery restores the saved user PATH
value and registry type when only fixture entries changed. It preserves the
original failure and reports any separate cleanup failure.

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
