# Gera dist\loccalterm-<versao>-windows-x64.zip com loccalterm.exe, loccal.exe (comando de visualizacao), instalador e SHA-256.
# Uso: powershell -ExecutionPolicy Bypass -File scripts\release.ps1 -Version 0.1.0
param([string]$Version = "0.1.0")
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot)
Push-Location frontend; npm run build; if ($LASTEXITCODE) { throw "build do frontend falhou" }; Pop-Location
go vet ./...; if ($LASTEXITCODE) { throw "go vet falhou" }
go test -count=1 ./...; if ($LASTEXITCODE) { throw "testes falharam" }
$stage = "dist\stage"; Remove-Item dist -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory -Force $stage | Out-Null
& "$PSScriptRoot\gen-winres.ps1" -Version $Version   # icone e versao dentro dos .exe
go build -ldflags "-H windowsgui -s -w -X loccalterm/internal/presentation/wails.Version=$Version" -o "$stage\loccalterm.exe" .
if ($LASTEXITCODE) { throw "go build falhou" }
go build -ldflags "-s -w" -o "$stage\loccal.exe" ./cmd/loccal
if ($LASTEXITCODE) { throw "go build do loccal falhou" }
Copy-Item scripts\install.ps1 $stage
$zip = "dist\loccalterm-$Version-windows-x64.zip"
Compress-Archive "$stage\*" $zip
$hash = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
"$hash  $(Split-Path $zip -Leaf)" | Set-Content "$zip.sha256" -Encoding ascii
Remove-Item $stage -Recurse -Force
Write-Host "$zip  sha256=$hash"
