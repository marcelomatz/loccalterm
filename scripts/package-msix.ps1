# Empacota o loccalTERM em MSIX (makeappx). Para a Microsoft Store o pacote vai SEM assinatura (a Store assina);
# para teste local use -SelfSign (certificado de desenvolvimento, so para sideload na sua maquina).
# Uso: powershell -File scripts\package-msix.ps1 -Version 0.1.0 -IdentityName <do Partner Center> -Publisher "CN=..." -PublisherDisplayName <nome>
param(
  [string]$Version = "0.1.0",
  [Parameter(Mandatory)][string]$IdentityName,
  [Parameter(Mandatory)][string]$Publisher,
  [Parameter(Mandatory)][string]$PublisherDisplayName,
  [string]$InputDir = "",      # pasta com loccalterm.exe e loccal.exe; vazio = compila aqui
  [string]$AssetsDir = "",     # icones finais; vazio = gera placeholders
  [switch]$SelfSign
)
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot)
if ($Version -notmatch '^\d+\.\d+\.\d+$') { throw "Version deve ser X.Y.Z" }
$msixVersion = "$Version.0"   # MSIX exige 4 partes; a Store reserva a quarta (deve ser 0)
# MAKEAPPX aponta para um makeappx.exe avulso (ex.: do pacote NuGet Microsoft.Windows.SDK.BuildTools); senao usa o Windows SDK.
$sdk = if ($env:MAKEAPPX -and (Test-Path $env:MAKEAPPX)) { Get-Item $env:MAKEAPPX } else { Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\makeappx.exe" -ErrorAction SilentlyContinue | Sort-Object FullName -Descending | Select-Object -First 1 }
if (-not $sdk) { throw "makeappx.exe nao encontrado. Instale o Windows SDK (winget install Microsoft.WindowsSDK.10.0.26100) ou aponte MAKEAPPX para um makeappx.exe." }
$stage = "dist\msix-stage"; Remove-Item $stage -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$stage\Assets" | Out-Null
if ($InputDir) {
  Copy-Item "$InputDir\loccalterm.exe", "$InputDir\loccal.exe" $stage
} else {
  & "$PSScriptRoot\gen-winres.ps1" -Version $Version
  go build -ldflags "-H windowsgui -s -w -X loccalterm/internal/presentation/wails.Version=$Version" -o "$stage\loccalterm.exe" .; if ($LASTEXITCODE) { throw "go build falhou" }
  go build -ldflags "-s -w" -o "$stage\loccal.exe" ./cmd/loccal; if ($LASTEXITCODE) { throw "go build do loccal falhou" }
}
if ($AssetsDir) { Copy-Item "$AssetsDir\*.png" "$stage\Assets" } else { & "$PSScriptRoot\new-msix-assets.ps1" -OutDir "$stage\Assets" }
$m = Get-Content packaging\msix\AppxManifest.xml.template -Raw -Encoding utf8
$m = $m.Replace("@IDENTITY_NAME@", $IdentityName).Replace("@PUBLISHER@", [Security.SecurityElement]::Escape($Publisher)).Replace("@VERSION@", $msixVersion).Replace("@PUBLISHER_DISPLAY_NAME@", [Security.SecurityElement]::Escape($PublisherDisplayName))
Set-Content "$stage\AppxManifest.xml" $m -Encoding utf8
$out = "dist\loccalterm-$Version-windows-x64.msix"; Remove-Item $out -ErrorAction SilentlyContinue
& $sdk.FullName pack /d $stage /p $out /o; if ($LASTEXITCODE) { throw "makeappx falhou" }
if ($SelfSign) {
  # O Subject do certificado deve ser igual ao Publisher do manifest.
  $cert = New-SelfSignedCertificate -Type Custom -Subject $Publisher -KeyUsage DigitalSignature -FriendlyName "loccalTERM dev" -CertStoreLocation Cert:\CurrentUser\My -TextExtension @("2.5.29.37={text}1.3.6.1.5.5.7.3.3", "2.5.29.19={text}")
  $signtool = Join-Path $sdk.Directory.FullName "signtool.exe"
  & $signtool sign /fd SHA256 /sha1 $cert.Thumbprint $out; if ($LASTEXITCODE) { throw "signtool falhou" }
  Write-Host "Assinado com certificado de DESENVOLVIMENTO ($($cert.Thumbprint)); instale-o em Pessoas Confiaveis para testar. Nao publique este arquivo."
}
Remove-Item $stage -Recurse -Force
Write-Host "MSIX: $out"
