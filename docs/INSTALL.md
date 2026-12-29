# Install, update and uninstall the CLI

Install PDFConcat for your user account, or [build from source](../README.md#build-from-source).
The installer manages the program and its installation files. Your PDFs, plans
and reports stay outside its scope.

## Tectrun-managed releases

Use this section when the release includes `release-plan.json`. For a copy
installed by an earlier standalone installer, [uninstall the legacy copy](#uninstall)
with its original exact-tag installer before installing the Tectrun-managed release.
The product supports macOS 15 or later, Linux and Windows 10/11 on x86-64 or
ARM64. The launcher selects the native CPU.

### Download and verify Latest

Online installation requires `curl` on macOS and Linux or the system `curl.exe`
on Windows. The Unix launcher also needs `sha256sum`, `shasum` or `openssl`.
Use Windows PowerShell 5.1 or PowerShell 7 on Windows. The commands below use
GitHub CLI to resolve Latest once, verify the release and save its verified
launcher. Run them in a directory that does not already contain the installer.

On macOS or Linux:

```sh
tag=$(gh release view --repo resoltico/pdfconcat --json tagName --jq .tagName) &&
  gh release verify "$tag" --repo resoltico/pdfconcat &&
  gh release download "$tag" --repo resoltico/pdfconcat --pattern install.sh &&
  gh release verify-asset "$tag" ./install.sh --repo resoltico/pdfconcat
```

On Windows:

```powershell
$tag = gh release view --repo resoltico/pdfconcat --json tagName --jq .tagName
if ($LASTEXITCODE -ne 0) { throw 'Could not resolve Latest.' }
gh release verify $tag --repo resoltico/pdfconcat
if ($LASTEXITCODE -ne 0) { throw 'Release verification failed.' }
gh release download $tag --repo resoltico/pdfconcat --pattern install.ps1
if ($LASTEXITCODE -ne 0) { throw 'Installer download failed.' }
gh release verify-asset $tag .\install.ps1 --repo resoltico/pdfconcat
if ($LASTEXITCODE -ne 0) { throw 'Installer verification failed.' }
```

To choose a specific Tectrun-managed release, set `tag` or `$tag` to its exact
`vX.Y.Z` tag in place of the Latest lookup. The saved launcher installs the
release it came from. [Release and asset verification](https://github.com/resoltico/tectrun/blob/v0.4.0/RELEASE.md#verify-a-saved-installer)

### Install from the verified launcher

After verification succeeds, review the saved script and then run it:

```sh
sh ./install.sh
```

```powershell
.\install.ps1
```

Both launchers accept `--install-dir`, `--no-modify-path` and `--help`. For an
absolute custom directory without PATH changes:

```sh
sh ./install.sh --install-dir "$HOME/my tools" --no-modify-path
```

```powershell
.\install.ps1 --install-dir "$env:LOCALAPPDATA\My Tools" --no-modify-path
```

The default directory is `$XDG_BIN_HOME` when set and otherwise `~/.local/bin`
on Unix, or `%LOCALAPPDATA%\Programs\PDFConcat` on Windows. Open a new terminal
after PATH changes, or use the full executable path printed by the launcher.
Run `pdfconcat --version` to confirm the installed release.

### Update and uninstall with the installed engine

Run the engine inside `.pdfconcat-install/engine/` under the install directory.
Substitute your actual install directory if you used a custom one. Use `update`
for Latest, or `update --version vX.Y.Z` for an exact Tectrun-managed release.
Update needs HTTPS access.

```sh
engine="${XDG_BIN_HOME:-$HOME/.local/bin}/.pdfconcat-install/engine/tectrun-engine"
"$engine" update
```

```powershell
$engine = "$env:LOCALAPPDATA\Programs\PDFConcat\.pdfconcat-install\engine\tectrun-engine.exe"
& $engine update
```

For offline removal, use the same engine path and run:

```sh
"$engine" uninstall
```

```powershell
& $engine uninstall
```

Uninstall removes managed files and PATH edits it can verify, and keeps the
persistent product lock. On Windows, read any reported cleanup paths after the
engine exits. [Tectrun update and uninstall](https://github.com/resoltico/tectrun/tree/v0.4.0#update)

### Troubleshooting

If `pdfconcat` resolves to another copy, check `command -v pdfconcat` on Unix or
`Get-Command pdfconcat.exe` in PowerShell, then use the installed full path.
For an unmanaged executable, choose a different directory or follow the
launcher's instructions for explicit replacement and backup. For an existing
legacy receipt, use the matching standalone installer to remove it first.
For PATH, PowerShell policy, Gatekeeper and mirror diagnostics, see
[Tectrun troubleshooting](https://github.com/resoltico/tectrun/tree/v0.4.0#mirrors-and-troubleshooting).

## Legacy standalone installers

The rest of this guide applies to the standalone scripts from earlier releases.
Their switches, receipts and recovery instructions are specific to those scripts.
Use the [original v0.24.1 release](https://github.com/resoltico/pdfconcat/releases/tag/v0.24.1)
for a v0.24.1 copy, or consult the documentation at the tag of the copy you
installed. The shared standalone sources and qualification harness remain in
[the install directory of the source tree](../install/).

### Existing executable without an installer receipt

`Existing executable has no installer receipt` means a file already exists at
the printed path, but this installer has no record of managing it. It does not
establish how that file was installed. No program or PATH entry was changed by
this refusal.

**Replace the existing executable:** use the complete command printed by the
installer. It preserves your selected directory, explicit release pin and
no-PATH option. The original executable is kept in a recovery backup outside
the install directory; the installer prints its exact location. Keep that backup
until you have verified the replacement. Existing PATH entries and directories
are not adopted.

For the saved installer and default directory, the replacement commands are:

```sh
sh ./install-pdfconcat.sh --install-dir "$HOME/.local/bin" --replace-unmanaged
```

```powershell
powershell -NoProfile -ExecutionPolicy ByPass -File (Join-Path $HOME 'install-pdfconcat.ps1') -InstallDir "$env:LOCALAPPDATA\Programs\PDFConcat" -ReplaceUnmanaged
if ($LASTEXITCODE -ne 0) { throw "Installer failed ($LASTEXITCODE)." }
```

Use your printed directory if it differs, including when `XDG_BIN_HOME` is set.
Retain any `--version` / `-Version` and `--no-modify-path` / `-NoModifyPath`
choices. If you ran the installer through stdin or a script expression, first
save and review the matching installer using the download instructions below;
the fallback example is not an automatically located saved file.

**Keep the existing executable:** install into a different absolute directory
with `--install-dir` / `-InstallDir` and `--no-modify-path` / `-NoModifyPath`.
Use the new program's printed full path so the existing command remains selected.

After replacement, run the new executable's printed full path with `--version`
and `--help`. To restore the original later, first uninstall the new managed
copy using the same saved installer and install directory. Then move the exact
reported backup to the original executable path, after confirming that path is
vacant. Review PATH separately. Uninstall does not remove the recovery backup.

For an **uninstall refusal**, use the method that installed the existing file
to remove it. If its origin is unknown, preserve it and inspect the exact file
before deciding what to remove; installing a replacement is not required.

Replacement is install-only and cannot bypass changed managed files, corrupt
state, symlinks or inaccessible targets. If activation reports incomplete
restoration, preserve all reported recovery paths and inspect them before
retrying. See [ownership and recovery](#ownership-and-recovery) for details.

### Update and choose a release

Use the same exact tag for the standalone installer and its payload. The
examples below save the original `v0.24.1` scripts. For an earlier copy,
substitute the version of that copy. The URL adds the leading `v`.

```sh
version=0.24.1
curl --proto '=https' --proto-redir '=https' -fL -o ./install-pdfconcat.sh \
  "https://github.com/resoltico/pdfconcat/releases/download/v${version}/install.sh" &&
  less ./install-pdfconcat.sh
```

After a successful download and review, install the pinned release:

```sh
sh ./install-pdfconcat.sh --version "$version"
```

On Windows, set `$version` before downloading and reviewing the pinned installer:

```powershell
$version = '0.24.1'
& {
    $ErrorActionPreference = 'Stop'
    $uri = "https://github.com/resoltico/pdfconcat/releases/download/v${version}/install.ps1"
    $installer = Join-Path $HOME 'install-pdfconcat.ps1'
    Invoke-WebRequest -UseBasicParsing -Uri $uri -OutFile $installer
    Get-Content -LiteralPath $installer
}
```

Once you have reviewed the successful download, run the pinned installer:

```powershell
powershell -NoProfile -ExecutionPolicy ByPass -File (Join-Path $HOME 'install-pdfconcat.ps1') -Version $version
if ($LASTEXITCODE -ne 0) { throw "Installer failed ($LASTEXITCODE)." }
```

Re-running these commands with the same pin reinstalls the selected release.

Keep the explicit version when installing from a legacy release. The archive
and its `checksums.txt` come from that exact tag.
A failed download, checksum or candidate test happens before replacing the active
program. An update requires intact ownership state and every remaining managed
file to match its receipt. An intact receipt with a missing executable can be
repaired by reinstalling; remaining owned files must verify.

Alternatively, `PDFCONCAT_VERSION` supplies the release for install or update
when no version argument is given. Uninstall uses the local receipt. To clear
an inherited version pin:

```sh
unset PDFCONCAT_VERSION
```

```powershell
Remove-Item Env:PDFCONCAT_VERSION -ErrorAction SilentlyContinue
```

Keep the reviewed installer with the matching release documentation for later
update or removal.

The installer stages files privately on the destination filesystem and uses a
per-product, per-directory exclusive lock. A held lock fails promptly; there are
no automatic lock retries. It attempts to restore the prior owned state if
activation fails. Errors describe any remaining state; an interruption or failed
PATH write is not a promise that nothing was installed. Inspect the reported
paths before trying again.

Unix PATH writes are part of activation: only
completed additions enter the active receipt. A failed transaction attempts to
restore the prior executable and receipt, including an executable's prior
absence. Rollback removes only this transaction's verified additions, preserving
later user content. If a partial write or concurrent edit prevents exact cleanup,
the diagnostic names retained staging evidence; keep it and inspect the reported
startup file before retrying. Later deliberate edits or removals of a successfully
recorded entry are preserved instead of silently re-added.

Unix uninstall and rollback preserve private recovery images before rewriting
startup files in place, retaining their symlink and hardlink identities. A failed
write or handled interruption attempts to restore only attributable changes.
When restoration is unsafe or fails, keep the reported staging directory: each
`rewrite.N` records the startup path and identity, exact `preimage` and intended
`postimage`, plus any captured `observed` contents and `restore-image`. These
files may contain private shell configuration. Inspect them privately against
the current startup file before restoring anything or removing recovery evidence;
a subsequent attempt refuses retained staging rather than guessing how to recover.

PowerShell records exact recovery paths before activation. Cancellation attempts
to undo only this transaction's files and new PATH entry; after a validated
commit, the new installation remains active. If restoration cannot be verified,
keep the retained transaction evidence named by the next attempt. Ctrl-C can
suppress console output, so a quiet cancellation is not proof of cleanup.
Uninstall and rollback preserve a user-edited PATH value type instead of deleting
that edited value merely because the install originally created it.

On Windows an update can retain one uniquely named, receipt-owned running
executable. Close processes using it before another update or uninstall if
cleanup is refused. The installer never adopts or deletes arbitrary `.old` files.

### Custom directory and PATH

Use the saved, reviewed installer with an absolute directory, for example:

```sh
sh ./install-pdfconcat.sh --install-dir "$HOME/my tools" --no-modify-path
```

```powershell
powershell -NoProfile -ExecutionPolicy ByPass -File (Join-Path $HOME 'install-pdfconcat.ps1') -InstallDir "$env:LOCALAPPDATA\My Tools" -NoModifyPath
if ($LASTEXITCODE -ne 0) { throw "Installer failed ($LASTEXITCODE)." }
```

Omit the no-PATH option to enable normal PATH setup. With it, use the full
executable path printed by the installer; neither persistent nor current-session
PATH changes. Reuse the same custom directory for update and uninstall.

### Ownership and recovery

The installer requires a supported receipt and its complete managed-file
inventory. It refuses incompatible receipts without changes. Use the installer
matching the receipt for removal, or choose a fresh directory.

The installer stores ownership receipts and managed data in `.pdfconcat-install`
beside the executable. Before update or removal, it verifies the hashes in the
receipt. Unowned files are refused by default, and changed managed files are
refused. Ownership comes from the receipt.

Never delete an entire shared bin directory, copy a receipt from another
directory or edit hashes to bypass an ownership refusal.

- A receiptless regular executable with no private installer state is
  refused by default. Explicit `--replace-unmanaged` / `-ReplaceUnmanaged` on
  install authorizes replacing only that executable. The installer reports its
  scope, verifies the new candidate and rechecks the target under its lock.
- The original executable is preserved in a unique recovery location in the
  install directory's parent, outside the bin directory being managed. Its exact
  path is printed. Keep it until you have verified the replacement. Normal
  uninstall does not delete it or treat it as another active tool that requires
  retaining a PATH entry. Pre-existing PATH entries and directories are not adopted.
- A valid receipt with only the managed executable missing can be repaired by
  re-running install, or cleaned up with uninstall. Remaining owned files must
  still verify. Repeating uninstall after complete cleanup is harmless.
- Changed managed files, corrupt or incomplete state, inaccessible files, and
  symlinks or other nonregular executable/state targets remain conservative refusals; the
  replacement option cannot bypass them. Inspect the exact path and cause in
  the diagnostic, preserve valuable files and use a fresh directory if needed.
- Unix directory aliases are accepted only when requested and recorded paths
  still resolve to the same physical directory. Windows accepts normalized
  spellings but refuses a reparse-point install directory. Moved receipts are not
  adopted; use the recorded path shown in a location-mismatch diagnostic.

For replacement commands and the choice to keep the existing executable, see
[existing executable without an installer receipt](#existing-executable-without-an-installer-receipt).

The flag is install-only, takes no stdin consent and does not authorize an
unmanaged uninstall. It does not execute the old executable to identify it.
If activation fails, the installer attempts to restore the original executable
and prior state, including prior absence. If restoration fails, keep all reported
recovery paths and inspect them before retrying; do not discard evidence based
on a successful earlier download. An operation reporting incomplete restoration
has not restored the prior installation.

Pre-existing directories may be shared with other tools. They are never removed
merely because they became empty. Unrelated files are preserved.

### Uninstall

Use the reviewed installer matching the installed release. Run the exact
installed executable with `--version` to identify its release. The examples
above download the original `v0.24.1` installer. Follow the matching
[download and review steps](#update-and-choose-a-release). Use the printed
install directory when there are several installations or the default directory
has changed.
Run the saved installer as shown below to remove an unchanged installation and
only the PATH entries it owns.

```sh
sh ./install-pdfconcat.sh --uninstall
```

```powershell
powershell -NoProfile -ExecutionPolicy ByPass -File (Join-Path $HOME 'install-pdfconcat.ps1') -Uninstall
if ($LASTEXITCODE -ne 0) { throw "Uninstall failed ($LASTEXITCODE)." }
```

Pass the same custom install directory used for installation, for example
`sh ./install-pdfconcat.sh --uninstall --install-dir '/absolute/my tools'` or
`powershell -NoProfile -ExecutionPolicy ByPass -File (Join-Path $HOME 'install-pdfconcat.ps1') -Uninstall -InstallDir 'C:\My Tools'`.
Removal does not need a download of the program. An offline saved copy of the installer can be
run with the same uninstall option.

Changed or unowned managed files are refused rather than silently deleted. For
manual cleanup, inspect the executable and its private `.pdfconcat-install`
directory, then remove only the files you intend to remove. An installer-created
directory is removed only if empty and never if it is a filesystem root.

Unix PATH cleanup uses the exact recorded startup path and generated line or Fish
entry for this install directory. Identical duplicate entries are kept with the
startup filename reported for inspection. A separator added to a file without
a final newline is removed when the original content can be verified and no
user content follows the entry. Symlinked startup files remain symlinks. Windows removes only its exact added user
PATH entry, preserving raw text, empty segments, environment references and value
kind. A PATH entry can be conservatively retained with a warning if unrelated
files remain in the shared install directory; removing it could break other tools.
`NoModifyPath` also suppresses PATH cleanup during
uninstall and reports the entry left for manual removal.

Windows uninstall removes an owned PATH entry before deleting
the executable or receipt. A failed PATH write leaves those files intact for
retry. A later file-removal failure can leave partial progress. Use the same
uninstall command to finish pending cleanup after resolving the reported cause.
Preserve any reported transaction directory while diagnosing a failure.

Your PDFs, plans and reports are not installer-managed files.

### Options and mirrors

| macOS/Linux | Windows | Environment | Effect |
|---|---|---|---|
| `--version X.Y.Z` | `-Version X.Y.Z` | `PDFCONCAT_VERSION` | Choose a stable release; one leading `v` is allowed. |
| `--install-dir DIR` | `-InstallDir DIR` | `PDFCONCAT_INSTALL_DIR` | Choose an absolute directory. |
| `--no-modify-path` | `-NoModifyPath` | `PDFCONCAT_NO_MODIFY_PATH=1` | Do not change PATH or shell startup files. |
| `--replace-unmanaged` | `-ReplaceUnmanaged` | | Explicitly back up and replace a receiptless regular executable; install only. |
| `--uninstall` | `-Uninstall` | `PDFCONCAT_UNINSTALL=1` (Windows) | Remove unchanged owned files. |
| `--help` | `-Help` | | Show usage. |

Pass options to the saved, reviewed script as shown above. The Windows environment
variables also work when the script runs in the current PowerShell session.

`PDFCONCAT_DOWNLOAD_BASE` selects an HTTPS release mirror or an absolute local
directory containing the release's archive and `checksums.txt`. HTTPS is required
at every redirect hop. A mirror is explicitly trusted as the release source;
its checksums do not authenticate its publisher. Mirror URL bases must be directory
URLs without credentials, queries or fragments; use an absolute local release
directory if authenticated downloads are handled separately. A local snapshot archive can be tested without a stable release pin.

A PATH entry cannot represent a Unix colon or a Windows semicolon in a directory
name. The installer reports unsupported persistence rather than claiming PATH
was configured. Use the printed, correctly quoted full executable path or choose
another directory. Startup/registry write failures are reported.

### What the installer changes

- The executable at the selected install directory.
- The private `.pdfconcat-install` ownership directory. Its receipt is data, not
  an executable shell configuration file.
- An explicit receiptless replacement also leaves a recovery backup outside the
  install directory; its printed path is preserved by later uninstall.
- PDFConcat embeds its license notices (`pdfconcat licenses`) and schemas
  (`pdfconcat schema plan` / `pdfconcat schema result`); no external legal files
  are needed by the installed program.
- Only the exact startup entry or user PATH entry added by this installation.

The Unix lock is the sibling `.pdfconcat-install.lock`; a normal run removes its
own lock. Locks serialize cooperating installer operations, not hostile processes.
Do not remove a lock while another installer is running. The CLI does not require
installer receipts to run.

### Trust and verification

Both installer and program are code from this repository's release. SHA-256
verification detects damaged or incomplete downloads, not a compromised repository
or mirror. A candidate is executed as the current user only after checksum
verification. A receipt prevents accidental replacement/removal of other files;
it is not protection from a hostile process with your account's permissions.

To verify an asset's GitHub build provenance before running or extracting it,
substitute its local filename in this command. The installer performs its own
checksum check.

```sh
gh attestation verify ./install-pdfconcat.sh --repo resoltico/pdfconcat \
  --signer-workflow resoltico/pdfconcat/.github/workflows/release.yml
```

Mac executables are ad hoc signed without Developer ID or notarization. Windows
executables are unsigned. Gatekeeper, SmartScreen, Smart App Control and
managed-device policy remain in effect after checksum verification. Browser
downloads can carry internet markings that affect execution.

### Legacy troubleshooting

If an ownership check fails, inspect the selected path and private directory.
Use the state-specific diagnosis under [ownership and recovery](#ownership-and-recovery);
a version string is not proof that this installer owns a file. If a lock remains after a crash,
first establish that no installer is using it before manual cleanup.

If the verified candidate cannot run, use its reported diagnostic to check the
CPU, minimum OS/runtime and device policy. Do not bypass checksum verification.
Open a new terminal after a saved PATH change.

On Windows 11, an Application Control policy message in the candidate diagnostic
can indicate a Smart App Control block. Look for the policy in Event Viewer under
**Applications and Services Logs → Microsoft → Windows → CodeIntegrity →
Operational**. [Microsoft's App Control event guide](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/operations/event-id-explanations)

Smart App Control can block an unsigned executable when it cannot establish
trust through reputation. It offers no per-app exception.
The install command's PowerShell execution policy applies to the script. Windows
evaluates the executable separately, including when you extract the archive
yourself. If device policy blocks the executable, use a system where your policy
permits it or contact the device administrator.
[Microsoft's Smart App Control FAQ](https://support.microsoft.com/en-us/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions)

When another executable comes first on the installer's PATH, the installer
reports its path. Use the quoted full path printed by the installer to run the
new copy. On Windows, the check uses the installer session's PATH after any
session update. Windows also checks whether a machine PATH copy can take
precedence when a new environment is built. To check what your terminal resolves,
use `command -v pdfconcat` on macOS or Linux, or `Get-Command pdfconcat.exe` in
PowerShell. Remove a conflicting installation using the method that installed it.

On macOS, the installer reports a recognizable system-managed copy at
`/usr/local/bin/pdfconcat` even when it is absent from PATH. A candidate warning
means a parent directory failed its trust checks or the executable could not
be verified against its receipt. The installer may skip unrecognizable layouts
or a receipt whose digest fails verification. It reports a verified version if
the executable matches the receipt and prints a removal command only after
also verifying the removal helper. The advisory only reports findings. If the
installer gives no removal command, have an administrator inspect the system
installation before using a removal helper.

## Manual installation

For manual downloads, open [Releases](https://github.com/resoltico/pdfconcat/releases),
choose the native CPU archive on the matching release tag,
verify its entry in `checksums.txt`, then extract into a fresh directory. Keep the
archive's legal material with any copy you redistribute.

## Archive names

Choose the release tag first because the archive names are unversioned.

| System | Archive |
|---|---|
| macOS Apple Silicon | `pdfconcat_darwin_arm64.tar.gz` |
| macOS Intel | `pdfconcat_darwin_amd64.tar.gz` |
| Linux ARM64 | `pdfconcat_linux_arm64.tar.gz` |
| Linux x86-64 | `pdfconcat_linux_amd64.tar.gz` |
| Windows ARM64 | `pdfconcat_windows_arm64.zip` |
| Windows x64 | `pdfconcat_windows_amd64.zip` |

The native installers select the hardware CPU, including when the current shell
is translated. On a Mac, About This Mac shows a Chip entry for Apple Silicon and
an Intel Processor entry for Intel. Manual downloads must match that hardware.
