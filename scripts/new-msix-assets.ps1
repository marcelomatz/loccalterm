# Gera icones PLACEHOLDER (quadrado escuro com "L") para o MSIX. Troque por arte final antes de publicar na Store.
# Uso: powershell -File scripts\new-msix-assets.ps1 -OutDir <pasta>
param([Parameter(Mandatory)][string]$OutDir)
$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
New-Item -ItemType Directory -Force $OutDir | Out-Null
foreach ($a in @(@("StoreLogo", 50), @("Square44x44Logo", 44), @("Square150x150Logo", 150), @("Square310x310Logo", 310))) {
  $s = [int]$a[1]
  $bmp = New-Object System.Drawing.Bitmap $s, $s
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.Clear([System.Drawing.ColorTranslator]::FromHtml("#09090b"))
  $g.TextRenderingHint = "AntiAliasGridFit"
  $f = New-Object System.Drawing.Font("Consolas", [single]($s * 0.55), [System.Drawing.FontStyle]::Bold, [System.Drawing.GraphicsUnit]::Pixel)
  $fmt = New-Object System.Drawing.StringFormat; $fmt.Alignment = "Center"; $fmt.LineAlignment = "Center"
  $g.DrawString("L", $f, [System.Drawing.Brushes]::LimeGreen, (New-Object System.Drawing.RectangleF 0, 0, $s, $s), $fmt)
  $g.Dispose(); $bmp.Save((Join-Path $OutDir "$($a[0]).png"), [System.Drawing.Imaging.ImageFormat]::Png); $bmp.Dispose()
}
Write-Host "Icones placeholder em $OutDir"
