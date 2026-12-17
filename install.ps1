# LoveForge installer for Windows (PowerShell).
#
#   irm https://raw.githubusercontent.com/wayback09/LoveForge/main/install.ps1 | iex
#
# Downloads the latest release .exe into $env:LOCALAPPDATA\Programs\LoveForge
# (override with $env:LOVEFORGE_INSTALL_DIR) and adds it to your user PATH.
# Requires LÖVE 11.5 on PATH for playtests/exports (https://love2d.org).
$ErrorActionPreference = "Stop"

$Repo = if ($env:LOVEFORGE_REPO) { $env:LOVEFORGE_REPO } else { "wayback09/LoveForge" }
$InstallDir = if ($env:LOVEFORGE_INSTALL_DIR) { $env:LOVEFORGE_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "Programs\LoveForge" }
$Asset = "loveforge-windows-amd64.exe"
$Url = "https://github.com/$Repo/releases/latest/download/$Asset"

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$Dest = Join-Path $InstallDir "loveforge.exe"

Write-Host "Downloading $Asset ..."
Invoke-WebRequest -Uri $Url -OutFile $Dest -UseBasicParsing

# Verify checksum when the release ships one.
try {
    $sums = Join-Path $env:TEMP "loveforge-SHA256SUMS.txt"
    Invoke-WebRequest -Uri "https://github.com/$Repo/releases/latest/download/SHA256SUMS.txt" -OutFile $sums -UseBasicParsing
    $line = Get-Content $sums | Where-Object { $_ -match " $Asset`$" } | Select-Object -First 1
    if ($line) {
        $expected = ($line -split '\s+')[0]
        $actual = (Get-FileHash $Dest -Algorithm SHA256).Hash.ToLower()
        if ($expected -ne $actual) {
            Remove-Item $Dest -Force
            throw "Checksum mismatch for $Asset (download may be corrupt)."
        }
        Write-Host "Checksum OK."
    }
} catch {
    if ($_.Exception.Message -like "Checksum mismatch*") { throw }
    Write-Warning "Could not verify checksum: $($_.Exception.Message)"
}

$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$InstallDir", "User")
    $env:Path = "$env:Path;$InstallDir"
}

Write-Host "Installed: $Dest"
if (-not (Get-Command love -ErrorAction SilentlyContinue)) {
    Write-Host "Note: LOVE 11.5 was not found on PATH. Install it from https://love2d.org"
    Write-Host "to playtest and export games (or set the LOVE environment variable)."
}
Write-Host ""
Write-Host "Run:  loveforge doctor"
Write-Host "      loveforge new my-game -template topdown-rpg"
Write-Host "      cd my-game; loveforge ."
