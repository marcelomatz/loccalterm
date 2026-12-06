# Gera packaging\icons\loccalterm.ico (16..256 px, PNG embutido) e a listagem da Store (300x300 e 1080x1080) em dist\store-assets.
# Uso: powershell -File scripts\new-app-icon.ps1
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot)
. (Join-Path $PSScriptRoot "icon-draw.ps1")
$tmp = Join-Path $env:TEMP "loccal-ico"; Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue; New-Item -ItemType Directory $tmp | Out-Null
$sizes = 16, 24, 32, 48, 64, 128, 256
$png = foreach ($s in $sizes) { $p = Join-Path $tmp "$s.png"; New-LoccalIcon -Size $s -Path $p -Rounded -Pad 0.0; ,[IO.File]::ReadAllBytes($p) }
$ms = New-Object IO.MemoryStream; $w = New-Object IO.BinaryWriter $ms
$w.Write([uint16]0); $w.Write([uint16]1); $w.Write([uint16]$sizes.Count)
$off = 6 + 16 * $sizes.Count
for ($i = 0; $i -lt $sizes.Count; $i++) {
  $s = $sizes[$i]; $b = $png[$i]
  $w.Write([byte]($(if ($s -ge 256) { 0 } else { $s }))); $w.Write([byte]($(if ($s -ge 256) { 0 } else { $s })))
  $w.Write([byte]0); $w.Write([byte]0); $w.Write([uint16]1); $w.Write([uint16]32); $w.Write([uint32]$b.Length); $w.Write([uint32]$off)
  $off += $b.Length
}
foreach ($b in $png) { $w.Write($b) }
New-Item -ItemType Directory -Force packaging\icons | Out-Null
[IO.File]::WriteAllBytes("packaging\icons\loccalterm.ico", $ms.ToArray())
New-Item -ItemType Directory -Force dist\store-assets | Out-Null
New-LoccalIcon -Size 300 -Path dist\store-assets\store-logo-300.png -Pad 0.06
New-LoccalIcon -Size 1080 -Path dist\store-assets\store-logo-1080.png -Pad 0.06
Remove-Item $tmp -Recurse -Force
Write-Host "packaging\icons\loccalterm.ico e dist\store-assets\ gerados."
