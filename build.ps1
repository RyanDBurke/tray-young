<#
.SYNOPSIS
    Checks, tests and builds Tray Young into dist\tray-young.exe.

.DESCRIPTION
    Runs the same checks as CI (.github/workflows/ci.yml), then builds. It
    doesn't install or start anything.

.EXAMPLE
    .\build.ps1
#>
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

# Use Go from PATH, or from its default install folder if this shell
# started before Go was installed.
$go = (Get-Command go -ErrorAction SilentlyContinue).Source
if (-not $go) { $go = Join-Path $env:ProgramFiles 'Go\bin\go.exe' }
if (-not (Test-Path $go)) { throw 'Go is not installed. Run: winget install GoLang.Go' }

function Invoke-Go {
    & $go @args
    if ($LASTEXITCODE -ne 0) { throw "go $($args -join ' ') failed" }
}

$oldCgo = $env:CGO_ENABLED
Push-Location $PSScriptRoot
try {
    $env:CGO_ENABLED = '0'

    Write-Host 'Checking formatting, vet, staticcheck and tests...'
    $unformatted = & (Join-Path (Split-Path $go) 'gofmt.exe') -l .
    if ($LASTEXITCODE -ne 0) { throw 'gofmt failed' }
    if ($unformatted) { throw "Not gofmt-formatted:`n$($unformatted -join "`n")" }
    Invoke-Go vet ./...
    Invoke-Go tool staticcheck ./...
    Invoke-Go test ./...

    Write-Host 'Building...'
    Invoke-Go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist\tray-young.exe ./cmd/tray-young
    Write-Host "Built: $(Join-Path $PSScriptRoot 'dist\tray-young.exe')"
}
finally {
    $env:CGO_ENABLED = $oldCgo
    Pop-Location
}
