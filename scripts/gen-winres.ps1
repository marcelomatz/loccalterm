# Gera os recursos do Windows (icone + informacoes de versao) como rsrc_windows_amd64.syso para loccalterm.exe e loccal.exe.
# O go build os embute sozinho; o .syso fica versionado, entao quem so compila nao precisa desta ferramenta.
# Uso: powershell -File scripts\gen-winres.ps1 -Version 0.1.0
param([string]$Version = "0.1.0")
$ErrorActionPreference = "Stop"
if ($Version -notmatch '^\d+\.\d+\.\d+$') { throw "Version deve ser X.Y.Z" }
Set-Location (Split-Path $PSScriptRoot)
$v4 = "$Version.0"
function New-WinresJson($name, $desc, $orig) {
  $o = [ordered]@{
    RT_GROUP_ICON = [ordered]@{ APP = [ordered]@{ "0000" = "icon.ico" } }
    RT_VERSION = [ordered]@{ "#1" = [ordered]@{ "0000" = [ordered]@{
      fixed = [ordered]@{ file_version = $v4; product_version = $v4 }
      info = [ordered]@{ "0409" = [ordered]@{ FileDescription = $desc; FileVersion = $Version; ProductName = "loccalTERM"; ProductVersion = $Version; LegalCopyright = "Copyright (c) 2026 Marcelo Matzembacher"; OriginalFilename = $orig } }
    } } }
  }
  # Sem BOM: o go-winres rejeita JSON com BOM (o Windows PowerShell 5.1 poe BOM em -Encoding utf8).
  [IO.File]::WriteAllText((Join-Path (Get-Location) "winres\$name.json"), ($o | ConvertTo-Json -Depth 8), (New-Object Text.UTF8Encoding($false)))
}
New-WinresJson "loccalterm" "loccalTERM" "loccalterm.exe"
New-WinresJson "loccal" "loccal - abre arquivos no loccalTERM" "loccal.exe"
$tool = "github.com/tc-hib/go-winres@v0.3.3"
go run $tool make --in winres\loccalterm.json --out rsrc --arch amd64; if ($LASTEXITCODE) { throw "go-winres falhou (loccalterm)" }
go run $tool make --in winres\loccal.json --out cmd\loccal\rsrc --arch amd64; if ($LASTEXITCODE) { throw "go-winres falhou (loccal)" }
Write-Host "rsrc_windows_amd64.syso gerado (versao $Version)."
