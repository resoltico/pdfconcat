# Install, update and uninstall the CLI

Install PDFConcat for your user account with the saved Tectrun installer.
You can also [extract a verified release archive](#manual-installation) or
[build from source](../README.md#build-from-source). Keep your PDFs, plans and
reports outside the installer's reserved files and directories.

## Tectrun-managed releases

PDFConcat releases include Tectrun launchers and `release-plan.json`.
The product supports macOS 15 or later, Linux and Windows 10/11 on x86-64 or
ARM64. The launcher selects the native CPU.

### Download and verify Latest

Install [GitHub CLI](https://cli.github.com/) for the commands below. They
resolve Latest once, verify the release and save its verified launcher. Run
them in a directory that does not already contain the installer.

Online installation requires `curl` on macOS and Linux and system `curl.exe`
8.4.0 or later on Windows. The Unix launcher needs `sha256sum`, `shasum` or
`openssl`. The Windows launcher requires Windows PowerShell 5.1 or PowerShell
7 and an execution policy that permits the saved script. A
[verified local mirror](#install-from-a-local-mirror) can supply the installer
payload without launcher HTTPS.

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

To choose a specific release, set `tag` or `$tag` to its exact
`vX.Y.Z` tag in place of the Latest lookup. The saved launcher installs the
release it came from. [Release and asset verification](https://github.com/resoltico/tectrun/blob/v0.5.0/RELEASE.md#verify-a-saved-installer)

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

The launcher uses `--install-dir` ahead of `PDFCONCAT_INSTALL_DIR`. With neither
set, it uses nonempty `$XDG_BIN_HOME` or `~/.local/bin` on Unix, and
`%LOCALAPPDATA%\Programs\PDFConcat` on Windows. The installer leaves PATH alone
when other files share the directory. Open a new terminal after a PATH change,
or use the full executable path printed by the launcher. Run
`pdfconcat --version` to confirm the installed release.

### Update with the installed engine

The installed engine can verify your installation, update it or remove it.
Use `status` for the installed versions and recorded PATH edits, `status --online`
to check Latest, and `update` to install Latest. Use `update --version vX.Y.Z`
for a specific release. Updates require HTTPS and a release plan the
installed engine can read. Use the [saved installer](#switch-from-pdfconcat-v0242)
if your engine cannot read the target release.

Run the engine under `.pdfconcat-install/engine/` in your installation directory.
Replace the default directory with the one you selected if you use a custom path.

```sh
engine="${XDG_BIN_HOME:-$HOME/.local/bin}/.pdfconcat-install/engine/tectrun-engine"
"$engine" update
```

```powershell
$engine = "$env:LOCALAPPDATA\Programs\PDFConcat\.pdfconcat-install\engine\tectrun-engine.exe"
& $engine update
```

[Installed engine status](https://github.com/resoltico/tectrun/tree/v0.5.0#inspect-installation-status)

<a id="switch-from-pdfconcat-v0242"></a>

### Update with a saved installer

Use the [verified saved installer](#download-and-verify-latest) for the target
release if the installed engine rejects the target launcher with `TooLarge`
or the release plan with `UnsupportedFormat`.

Use your original installation directory. Add `--no-modify-path` to retain
your preference if you installed without PATH changes.

On macOS or Linux, set `destination` to the original directory before running
the verified launcher:

```sh
destination="${XDG_BIN_HOME:-$HOME/.local/bin}"
sh ./install.sh --install-dir "$destination"
```

On Windows, set `$destination` to the original directory and run the verified
launcher under your account's PowerShell policy:

```powershell
$destination = "$env:LOCALAPPDATA\Programs\PDFConcat"
.\install.ps1 --install-dir $destination
```

If the saved installer cannot verify the existing installation, use its
installed engine to remove it offline. Leave the installer record and any
reported recovery files in place for the engine.

```sh
"$destination/.pdfconcat-install/engine/tectrun-engine" uninstall
```

```powershell
& "$destination\.pdfconcat-install\engine\tectrun-engine.exe" uninstall
```

After removal succeeds, rerun the same verified installer with the same
destination and PATH choice. If removal reports a failure or pending cleanup,
resolve the engine's diagnosis before proceeding. Check the installed
`pdfconcat --version` and your PDFs, plans and reports. The installer and the
offline removal operate on the managed installation and preserve those user
files. [Tectrun protocol compatibility and fallback](https://github.com/resoltico/tectrun/blob/v0.5.0/RELEASE.md#update-protocol-compatibility)

### Uninstall

To remove a managed installation offline, run the engine inside the installation
directory. Substitute your actual directory if you use a custom path.

```sh
engine="${XDG_BIN_HOME:-$HOME/.local/bin}/.pdfconcat-install/engine/tectrun-engine"
"$engine" uninstall
```

```powershell
$engine = "$env:LOCALAPPDATA\Programs\PDFConcat\.pdfconcat-install\engine\tectrun-engine.exe"
& $engine uninstall
```

Uninstall removes managed files and PATH edits it can verify, and keeps the
persistent product lock. On Windows, read any reported cleanup paths after the
engine exits. [Tectrun uninstall](https://github.com/resoltico/tectrun/tree/v0.5.0#uninstall)

### Troubleshooting

If `pdfconcat` resolves to another copy, check `command -v pdfconcat` on Unix or
`Get-Command pdfconcat.exe` in PowerShell, then use the installed full path.
For an unmanaged executable, choose a different directory or follow the
launcher's instructions for explicit replacement and backup. If the launcher
refuses an unsupported installation record, choose a different directory or
use the installer that created the record to remove the existing copy.
If Windows PowerShell refuses to run the verified script, check
`Get-ExecutionPolicy -List` and follow the procedure for reviewed scripts on
your device.
For PATH, PowerShell policy, Gatekeeper and mirror diagnostics, see
[Tectrun troubleshooting](https://github.com/resoltico/tectrun/tree/v0.5.0#mirrors-and-troubleshooting).

For the launcher and engine sources and licenses, see the
[project notice](../PROJECT-NOTICE.md#installer-source).

### Install from a local mirror

When launcher HTTPS is unavailable, obtain the saved launcher, native engine and
product archive from the same PDFConcat release. Verify the release and each
downloaded file with GitHub CLI. Put the engine and archive in a local directory
and keep their published filenames. In a terminal with the verified launcher,
set `PDFCONCAT_DOWNLOAD_BASE` to the absolute path of that directory:

```sh
PDFCONCAT_DOWNLOAD_BASE="$HOME/verified-assets" sh ./install.sh
```

```powershell
$env:PDFCONCAT_DOWNLOAD_BASE = "$HOME\verified-assets"
.\install.ps1
```

[Mirrors and offline use](https://github.com/resoltico/tectrun/blob/v0.5.0/RELEASE.md#mirrors-and-offline-use)

## Manual installation

Choose an exact tag from [Releases](https://github.com/resoltico/pdfconcat/releases)
and download the [archive for your system and native CPU](#archive-names). In
this example, replace `vX.Y.Z` and the archive filename with your selections:

```text
gh release verify vX.Y.Z --repo resoltico/pdfconcat
gh release verify-asset vX.Y.Z pdfconcat_linux_amd64.tar.gz --repo resoltico/pdfconcat
```

After both commands pass, extract the archive into a fresh directory and use
the executable's full path or add that directory to PATH. For removal, remove
your extracted files and any PATH entry you added. Keep the archive's legal
material with any copy you redistribute.

## Archive names

Choose the release tag first because the archive names are unversioned.

| System | Archive |
|---|---|
| macOS Apple Silicon | `pdfconcat_darwin_arm64.tar.gz` |
| macOS Intel | `pdfconcat_darwin_amd64.tar.gz` |
| Linux ARM64 | `pdfconcat_linux_arm64.tar.gz` |
| Linux x86-64 | `pdfconcat_linux_amd64.tar.gz` |
| Windows ARM64 | `pdfconcat_windows_arm64.zip` |
| Windows x86-64 | `pdfconcat_windows_amd64.zip` |

The native installers select the hardware CPU, including when the current shell
is translated. On a Mac, About This Mac shows a Chip entry for Apple Silicon and
an Intel Processor entry for Intel. Manual downloads must match that hardware.
