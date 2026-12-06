# Gera os manifests do Winget (3 arquivos YAML) e do Scoop a partir do zip da release, com SHA-256 real.
# Nao publica nada: revise e envie por PR (winget-pkgs) ou bucket (Scoop) manualmente ou pelo workflow.
# Uso: scripts\gen-manifests.ps1 -Version 0.1.0 -Zip dist\loccalterm-0.1.0-windows-x64.zip -BaseUrl https://github.com/<dono>/<repo>/releases/download/v0.1.0 -PackageId <Publisher.loccalTERM> -Publisher <nome>
param(
  [Parameter(Mandatory)][string]$Version, [Parameter(Mandatory)][string]$Zip, [Parameter(Mandatory)][string]$BaseUrl,
  [Parameter(Mandatory)][string]$PackageId, [Parameter(Mandatory)][string]$Publisher,
  [string]$RepoUrl = "", [string]$OutDir = "dist\manifests"
)
$ErrorActionPreference = "Stop"
$hash = (Get-FileHash $Zip -Algorithm SHA256).Hash.ToUpper()
$name = Split-Path $Zip -Leaf
$url = "$BaseUrl/$name"
$w = Join-Path $OutDir "winget\$Version"; New-Item -ItemType Directory -Force $w | Out-Null
$schema = "1.6.0"
@"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.version.$schema.schema.json
PackageIdentifier: $PackageId
PackageVersion: $Version
DefaultLocale: en-US
ManifestType: version
ManifestVersion: $schema
"@ | Set-Content "$w\$PackageId.yaml" -Encoding utf8
@"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.defaultLocale.$schema.schema.json
PackageIdentifier: $PackageId
PackageVersion: $Version
PackageLocale: en-US
Publisher: $Publisher
PackageName: loccalTERM
License: MIT
ShortDescription: Desktop terminal with file explorer, viewer/editor and local AI assistant (Ollama).
Moniker: loccalterm
$(if ($RepoUrl) { "PackageUrl: $RepoUrl" })
ManifestType: defaultLocale
ManifestVersion: $schema
"@ | Set-Content "$w\$PackageId.locale.en-US.yaml" -Encoding utf8
@"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.installer.$schema.schema.json
PackageIdentifier: $PackageId
PackageVersion: $Version
InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
  - RelativeFilePath: loccalterm.exe
    PortableCommandAlias: loccalterm
  - RelativeFilePath: loccal.exe
    PortableCommandAlias: loccal
Installers:
  - Architecture: x64
    InstallerUrl: $url
    InstallerSha256: $hash
ManifestType: installer
ManifestVersion: $schema
"@ | Set-Content "$w\$PackageId.installer.yaml" -Encoding utf8
$s = Join-Path $OutDir "scoop"; New-Item -ItemType Directory -Force $s | Out-Null
[ordered]@{
  version = $Version; description = "Desktop terminal with file explorer, viewer/editor and local AI assistant"
  homepage = $RepoUrl; license = "MIT"
  architecture = @{ "64bit" = @{ url = $url; hash = $hash.ToLower() } }
  bin = @("loccalterm.exe", "loccal.exe"); shortcuts = @(, @("loccalterm.exe", "loccalTERM"))
  checkver = "github"; autoupdate = @{ architecture = @{ "64bit" = @{ url = "$($BaseUrl -replace [regex]::Escape("v$Version"), 'v$version')/loccalterm-`$version-windows-x64.zip" } } }
} | ConvertTo-Json -Depth 6 | Set-Content "$s\loccalterm.json" -Encoding utf8
Write-Host "Manifests em $OutDir (sha256=$hash)"
