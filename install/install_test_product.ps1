# SPDX-License-Identifier: AGPL-3.0-only
# Product expectations and smoke inputs for the shared Windows installer harness.
@{
    Command = 'pdfconcat'
    Environment = 'PDFCONCAT'
    Checksums = 'checksums.txt'
    BlockingArguments = 'check --plan -'
    Smoke = {
        param([string]$Executable, [string]$Workspace)
        $info = (Get-Item -LiteralPath $Executable).VersionInfo
        Check 'Windows version resources exist' ($info.ProductName -eq 'PDFConcat' -and $info.LegalCopyright -match 'AGPL-3.0-only' -and [bool]$info.FileVersion)
        $pdf = Join-Path $Workspace 'blank.pdf'
        & $Executable build -o $pdf --blank --fit-to A4 | Out-Null
        Check 'installed executable builds a PDF' ($LASTEXITCODE -eq 0 -and (Test-Path -LiteralPath $pdf))
    }
}
