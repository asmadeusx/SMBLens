param(
    [Parameter(Mandatory=$true)]
    [string]$Version
)

# Validate semver
if ($Version -notmatch '^\d+\.\d+\.\d+$') {
    Write-Error "Version must be semver (e.g. 1.0.2)"
    exit 1
}

# 1. internal/version/version.go
$verFile = "internal/version/version.go"
$content = Get-Content -Raw $verFile
$updated = $content -replace 'const Version = "[^"]*"', "const Version = `"$Version`""
Set-Content -Path $verFile -Value $updated -Encoding utf8
Write-Host "Updated $verFile -> $Version"

# 2. wails.json
$wailsFile = "wails.json"
$wails = Get-Content -Raw $wailsFile | ConvertFrom-Json
if ($wails.info) {
    $wails.info.productVersion = $Version
    $wails.info.productVersion = $Version
} else {
    $wails | Add-Member -NotePropertyName info -NotePropertyValue ([PSCustomObject]@{productVersion=$Version})
}
$wails | ConvertTo-Json -Depth 10 | Set-Content -Path $wailsFile -Encoding utf8
Write-Host "Updated $wailsFile -> $Version"

# 3. frontend/package.json
$pkgFile = "frontend/package.json"
$pkg = Get-Content -Raw $pkgFile | ConvertFrom-Json
$pkg.version = $Version
$pkg | ConvertTo-Json -Depth 10 | Set-Content -Path $pkgFile -Encoding utf8
Write-Host "Updated $pkgFile -> $Version"

Write-Host ""
Write-Host "Done. Next: git add + commit + tag v$Version"