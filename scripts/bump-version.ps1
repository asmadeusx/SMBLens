#requires -Version 5.1
<#
.SYNOPSIS
  Единая точка смены версии SMBLens.
.EXAMPLE
  .\scripts\bump-version.ps1 1.0.3
  .\scripts\bump-version.ps1 1.0.3 -Changelog
  .\scripts\bump-version.ps1 1.0.3 -DryRun
#>
param(
    [Parameter(Mandatory, Position = 0)]
    [ValidatePattern('^\d+\.\d+\.\d+$')]
    [string]$Version,

    [switch]$Changelog,   # добавить секцию ## [X.Y.Z] в CHANGELOG.md
    [switch]$DryRun       # только показать, что изменится, без записи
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
    if (-not (Test-Path $path)) { Write-Warning "пропущен (нет файла): $RelPath"; return }

    $text  = [System.IO.File]::ReadAllText($path)
    $count = [regex]::Matches($text, $Pattern).Count
    if ($count -eq 0) { Write-Warning "нет совпадений: $RelPath"; return }
    if ($Expected -gt 0 -and $count -ne $Expected) {
        Write-Warning "$RelPath ожидалось $Expected совпадений, найдено $count"
    }

    $new = [regex]::Replace($text, $Pattern, $Replacement)
    if ($new -eq $text) { Write-Host "без изменений: $RelPath"; return }
    if ($DryRun) { Write-Host "[dry] $RelPath ($count)" -ForegroundColor Yellow; return }

    [System.IO.File]::WriteAllText($path, $new, $utf8NoBom)
    Write-Host "обновлён: $RelPath ($count)" -ForegroundColor Green
}

Write-Host "SMBLens -> v$Version" -ForegroundColor Cyan

# 1. Go-константа (fallback, если не задан -ldflags)
Edit-File 'internal/version/version.go' `
    'const\s+Version\s*=\s*"[^"]*"' `
    ("const Version = `"$Version`"")

# 2. Wails metadata
Edit-File 'wails.json' `
    '"productVersion"\s*:\s*"[^"]*"' `
    ("`"productVersion`": `"$Version`"")

# 3. frontend/package.json (единственный ключ "version")
Edit-File 'frontend/package.json' `
    '"version"\s*:\s*"[^"]*"' `
    ("`"version`": `"$Version`"")

# 4. package-lock.json: root + packages[""], якорь по name,
#    чтобы НЕ задеть "version" у зависимостей
Edit-File 'frontend/package-lock.json' `
    '("name"\s*:\s*"smblens-frontend"\s*,\s*"version"\s*:\s*")[^"]*(")' `
    ('${1}' + $Version + '${2}') `
    2

# 5. Манифест exe (Windows-версия из 4 частей)
Edit-File 'build/windows/wails.exe.manifest' `
    '(<assemblyIdentity[^>]*?\bversion=")[^"]*(")' `
    ('${1}' + $Version + '.0${2}')

# 6. Лендинг: пилюля текущего релиза (RU + EN)
Edit-File 'docs/index.html' `
    '(id="releaseVersion"[^>]*>)[^<]*(</a>)' `
    ('${1}v' + $Version + '${2}')
Edit-File 'docs/en.html' `
    '(id="releaseVersion"[^>]*>)[^<]*(</a>)' `
    ('${1}v' + $Version + '${2}')

# 6. Опционально: секция в CHANGELOG (тело релиза берётся отсюда)
if ($Changelog) {
    $cl   = Join-Path $root 'CHANGELOG.md'
    $text = [System.IO.File]::ReadAllText($cl)
    if ($text -match ('(?m)^## \[' + [regex]::Escape($Version) + '\]')) {
        Write-Host "CHANGELOG: секция [$Version] уже есть"
    }
    else {
        $nl   = if ($text.Contains("`r`n")) { "`r`n" } else { "`n" }
        $date = Get-Date -Format 'yyyy-MM-dd'
        $section = (@(
            "## [$Version] - $date", '',
            '### Changed', '- '
        ) -join $nl)
        $new = [regex]::Replace($text, '(?m)^## \[Unreleased\][^\r\n]*',
            ('## [Unreleased]' + $nl + $nl + $section), 1)
        if ($DryRun) { Write-Host "[dry] CHANGELOG.md (+ секция [$Version])" -ForegroundColor Yellow }
        else {
            [System.IO.File]::WriteAllText($cl, $new, $utf8NoBom)
            Write-Host "обновлён: CHANGELOG.md (+ секция [$Version])" -ForegroundColor Green
        }
    }
}

Write-Host "`nГотово. Далее: git commit + tag v$Version" -ForegroundColor Cyan