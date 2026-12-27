#requires -Version 5.1
<#
.SYNOPSIS
  Single place to bump the SMBLens version across project files.
.EXAMPLE
  .\scripts\bump-version.ps1 1.0.3
  .\scripts\bump-version.ps1 1.0.3 -Changelog
  .\scripts\bump-version.ps1 1.0.3 -DryRun
#>
param(
    [Parameter(Mandatory, Position = 0)]
    [ValidatePattern('^\d+\.\d+\.\d+$')]
    [string]$Version,

    [switch]$Changelog,   # add a ## [X.Y.Z] section to CHANGELOG.md
    [switch]$DryRun       # print changes without writing files
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$utf8NoBom = New-Object System.Text.UTF8Encoding $false

function Edit-File {
    param(
        [string]$RelPath,
        [string]$Pattern,
        [string]$Replacement,
        [int]$Expected = 1
    )
    $path = Join-Path $root $RelPath
    if (-not (Test-Path $path)) { throw "Missing file: $RelPath" }

    $text  = [System.IO.File]::ReadAllText($path)
    $count = [regex]::Matches($text, $Pattern).Count
    if ($count -eq 0) { throw "Pattern not found: $RelPath" }
    if ($Expected -gt 0 -and $count -ne $Expected) {
        throw "$RelPath expects $Expected match(es), found $count"
    }

    $new = [regex]::Replace($text, $Pattern, $Replacement)
    if ($new -eq $text) { Write-Host "unchanged: $RelPath"; return }
    if ($DryRun) { Write-Host "[dry] $RelPath ($count)" -ForegroundColor Yellow; return }

    [System.IO.File]::WriteAllText($path, $new, $utf8NoBom)
    Write-Host "updated: $RelPath ($count)" -ForegroundColor Green
}

Write-Host "SMBLens -> v$Version" -ForegroundColor Cyan

# 1. Go constant (fallback when -ldflags is not set)
Edit-File 'internal/version/version.go' `
    'const\s+Version\s*=\s*"[^"]*"' `
    ("const Version = `"$Version`"")

# 2. Wails metadata (drives Windows version resource via build/windows/info.json)
Edit-File 'wails.json' `
    '"productVersion"\s*:\s*"[^"]*"' `
    ("`"productVersion`": `"$Version`"")

# 3. frontend/package.json (single "version" key)
Edit-File 'frontend/package.json' `
    '"version"\s*:\s*"[^"]*"' `
    ("`"version`": `"$Version`"")

# 4. package-lock.json: root + packages[""], anchored by package name
Edit-File 'frontend/package-lock.json' `
    '("name"\s*:\s*"smblens-frontend"\s*,\s*"version"\s*:\s*")[^"]*(")' `
    ('${1}' + $Version + '${2}') `
    2

# 5. Windows manifest identity (4-part version)
Edit-File 'build/windows/wails.exe.manifest' `
    '(<assemblyIdentity[^>]*?\bversion=")[^"]*(")' `
    ('${1}' + $Version + '.0${2}')

# 6. Landing release pill (RU + EN)
Edit-File 'docs/index.html' `
    '(id="releaseVersion"[^>]*>)[^<]*(</a>)' `
    ('${1}v' + $Version + '${2}')
Edit-File 'docs/en.html' `
    '(id="releaseVersion"[^>]*>)[^<]*(</a>)' `
    ('${1}v' + $Version + '${2}')

# 7. Optional CHANGELOG section (release body is extracted from it)
if ($Changelog) {
    $cl   = Join-Path $root 'CHANGELOG.md'
    if (-not (Test-Path $cl)) { throw 'Missing file: CHANGELOG.md' }
    $text = [System.IO.File]::ReadAllText($cl)
    if ($text -match ('(?m)^## \[' + [regex]::Escape($Version) + '\]')) {
        Write-Host "CHANGELOG: section [$Version] already exists"
    }
    else {
        if ($text -notmatch '(?m)^## \[Unreleased\]') { throw 'CHANGELOG.md: missing ## [Unreleased] anchor' }
        $nl   = if ($text.Contains("`r`n")) { "`r`n" } else { "`n" }
        $date = Get-Date -Format 'yyyy-MM-dd'
        $section = (@(
            "## [$Version] - $date", '',
            '### Changed'
        ) -join $nl)
        $new = [regex]::Replace($text, '(?m)^## \[Unreleased\][^\r\n]*',
            ('## [Unreleased]' + $nl + $nl + $section), 1)
        if ($DryRun) { Write-Host "[dry] CHANGELOG.md (+ section [$Version])" -ForegroundColor Yellow }
        else {
            [System.IO.File]::WriteAllText($cl, $new, $utf8NoBom)
            Write-Host "updated: CHANGELOG.md (+ section [$Version])" -ForegroundColor Green
        }
    }
}

Write-Host "`nDone. Next: fill CHANGELOG, commit and tag v$Version" -ForegroundColor Cyan
