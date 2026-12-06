# Gera a arte opcional da Store em dist\store-assets: poster 9:16 (720x1080), caixa 1:1 (1080x1080) e logotipo 300x300.
# Uso: powershell -File scripts\new-store-art.ps1
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot)
. (Join-Path $PSScriptRoot "icon-draw.ps1")
$out = "dist\store-assets"; New-Item -ItemType Directory -Force $out | Out-Null
New-LoccalIcon -Size 300 -Path "$out\store-logo-300.png" -Pad 0.06
New-LoccalIcon -Size 1080 -Path "$out\store-box-1080x1080.png" -Pad 0.06
# Poster 9:16: glifo grande no alto e o nome do app embaixo, sobre o mesmo grafite do icone (sem frase, para servir a todos os idiomas).
$W = 720; $H = 1080
$tile = Join-Path $env:TEMP "loccal-poster-glyph.png"; New-LoccalIcon -Size 520 -Path $tile -Pad 0.1
$bmp = New-Object System.Drawing.Bitmap $W, $H, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
$g = [System.Drawing.Graphics]::FromImage($bmp); $g.SmoothingMode = "AntiAlias"; $g.TextRenderingHint = "AntiAliasGridFit"
$g.Clear([System.Drawing.ColorTranslator]::FromHtml("#17181b"))
$glyph = [System.Drawing.Image]::FromFile($tile); $g.DrawImage($glyph, 100, 190, 520, 520); $glyph.Dispose()
$fmt = New-Object System.Drawing.StringFormat; $fmt.Alignment = "Center"; $fmt.LineAlignment = "Center"
$gold = New-Object System.Drawing.SolidBrush ([System.Drawing.ColorTranslator]::FromHtml("#e2b36a"))
$white = New-Object System.Drawing.SolidBrush ([System.Drawing.ColorTranslator]::FromHtml("#f4f4f5"))
$f1 = New-Object System.Drawing.Font("Segoe UI Semibold", 56, [System.Drawing.FontStyle]::Regular, [System.Drawing.GraphicsUnit]::Pixel)
$g.DrawString("loccalTERM", $f1, $white, (New-Object System.Drawing.RectangleF 0, 760, $W, 80), $fmt)
$g.Dispose(); $bmp.Save("$out\store-poster-720x1080.png", [System.Drawing.Imaging.ImageFormat]::Png); $bmp.Dispose()
Remove-Item $tile -Force
Write-Host "Arte da Store em $out"
