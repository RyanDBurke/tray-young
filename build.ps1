<#
.SYNOPSIS
    Checks, tests and builds Tray Young for x64 and ARM64.

.DESCRIPTION
    Runs the same checks as CI (.github/workflows/ci.yml), then builds
    dist\x64\tray-young.exe and dist\arm64\tray-young.exe. It doesn't install
    or start anything.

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

$oldCgo, $oldArch = $env:CGO_ENABLED, $env:GOARCH
Push-Location $PSScriptRoot
try {
    $env:CGO_ENABLED = '0'
    $env:GOARCH = $null # check and test for this PC's processor

    Write-Host 'Checking formatting, vet, staticcheck and tests...'
    $unformatted = & (Join-Path (Split-Path $go) 'gofmt.exe') -l .
    if ($LASTEXITCODE -ne 0) { throw 'gofmt failed' }
    if ($unformatted) { throw "Not gofmt-formatted:`n$($unformatted -join "`n")" }
    Invoke-Go vet ./...
    Invoke-Go tool staticcheck ./...
    Invoke-Go test ./...

    Write-Host 'Building...'
    foreach ($arch in 'x64', 'arm64') {
        $env:GOARCH = @{ x64 = 'amd64'; arm64 = 'arm64' }[$arch]
        $exe = "dist\$arch\tray-young.exe"
        Invoke-Go build -trimpath -ldflags '-s -w -H=windowsgui' -o $exe ./cmd/tray-young
        Write-Host "Built: $(Join-Path $PSScriptRoot $exe)"
    }
}
finally {
    $env:CGO_ENABLED, $env:GOARCH = $oldCgo, $oldArch
    Pop-Location
}
