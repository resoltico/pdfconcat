# Install, update and uninstall the CLI

Install PDFConcat for your user account, or [build from source](../README.md#build-from-source).
The installer manages the program and its installation files. Your PDFs, plans
and reports stay outside its scope.

## Tectrun-managed releases

PDFConcat releases include Tectrun launchers and `release-plan.json`.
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
release it came from. [Release and asset verification](https://github.com/resoltico/tectrun/blob/v0.4.1/RELEASE.md#verify-a-saved-installer)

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

### Update with the installed engine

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

### Uninstall

For offline removal, use the same installed engine path:

```sh
"$engine" uninstall
```

```powershell
& $engine uninstall
```

Uninstall removes managed files and PATH edits it can verify, and keeps the
persistent product lock. On Windows, read any reported cleanup paths after the
engine exits. [Tectrun update and uninstall](https://github.com/resoltico/tectrun/tree/v0.4.1#update)

### Troubleshooting

If `pdfconcat` resolves to another copy, check `command -v pdfconcat` on Unix or
`Get-Command pdfconcat.exe` in PowerShell, then use the installed full path.
For an unmanaged executable, choose a different directory or follow the
launcher's instructions for explicit replacement and backup.
For PATH, PowerShell policy, Gatekeeper and mirror diagnostics, see
[Tectrun troubleshooting](https://github.com/resoltico/tectrun/tree/v0.4.1#mirrors-and-troubleshooting).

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
