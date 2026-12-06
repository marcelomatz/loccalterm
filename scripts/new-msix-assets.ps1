# Gera os icones do MSIX (StoreLogo, Square44x44Logo, Square150x150Logo, Square310x310Logo) a partir da arte em scripts\icon-draw.ps1.
# Os quadrados vao sem cantos arredondados (o Windows e a Store aplicam a propria mascara).
# Uso: powershell -File scripts\new-msix-assets.ps1 -OutDir <pasta>
param([Parameter(Mandatory)][string]$OutDir)
$ErrorActionPreference = "Stop"
. (Join-Path $PSScriptRoot "icon-draw.ps1")
New-Item -ItemType Directory -Force $OutDir | Out-Null
foreach ($a in @(@("StoreLogo", 50), @("Square44x44Logo", 44), @("Square150x150Logo", 150), @("Square310x310Logo", 310))) {
  New-LoccalIcon -Size ([int]$a[1]) -Path (Join-Path $OutDir "$($a[0]).png") -Pad 0.06
}
Write-Host "Icones do MSIX em $OutDir"
