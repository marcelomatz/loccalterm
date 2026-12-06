# Gera a arte opcional da Store em dist\store-assets: poster 9:16 (720x1080), caixa 1:1 (1080x1080) e logotipo 300x300.
# Uso: powershell -File scripts\new-store-art.ps1 [-HeroShot <captura.png>]
param([string]$HeroShot = "..\loccalTERMwebsite\public\shots\assistente.png")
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

# Super hero 16:9 (1920x1080, sem o titulo do produto, como a Store exige): a captura real do app sobre fundo escuro com brilho ambar.
if (Test-Path $HeroShot) {
  $HW = 1920; $HH = 1080
  $hb = New-Object System.Drawing.Bitmap $HW, $HH, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
  $hg = [System.Drawing.Graphics]::FromImage($hb); $hg.SmoothingMode = "AntiAlias"; $hg.InterpolationMode = "HighQualityBicubic"
  $hg.Clear([System.Drawing.ColorTranslator]::FromHtml("#0e0f11"))
  $glow = New-Object System.Drawing.Drawing2D.GraphicsPath; $glow.AddEllipse(-200, 150, 2320, 900)
  $pgb = New-Object System.Drawing.Drawing2D.PathGradientBrush $glow
  $pgb.CenterColor = [System.Drawing.Color]::FromArgb(70, 226, 179, 106); $pgb.SurroundColors = @([System.Drawing.Color]::FromArgb(0, 226, 179, 106))
  $hg.FillPath($pgb, $glow)
  $img = [System.Drawing.Image]::FromFile((Resolve-Path $HeroShot))
  $cut = 40; $cutB = 26   # recorta a barra de titulo e a de status do app (mostram o nome do produto, que a arte super hero nao pode ter)
  $w = 1560; $h = [int]($w * ($img.Height - $cut - $cutB) / $img.Width); $x = [int](($HW - $w) / 2); $y = [int](($HH - $h) / 2)
  for ($i = 14; $i -ge 1; $i--) { $hg.FillRectangle((New-Object System.Drawing.SolidBrush ([System.Drawing.Color]::FromArgb(9, 0, 0, 0))), $x - $i, $y - $i + 14, $w + 2 * $i, $h + 2 * $i) }
  $hg.DrawImage($img, (New-Object System.Drawing.Rectangle $x, $y, $w, $h), 0, $cut, $img.Width, ($img.Height - $cut - $cutB), [System.Drawing.GraphicsUnit]::Pixel); $img.Dispose()
  $hg.DrawRectangle((New-Object System.Drawing.Pen ([System.Drawing.Color]::FromArgb(90, 255, 255, 255)), 1), $x, $y, $w, $h)
  $hg.Dispose(); $hb.Save("$out\store-superhero-1920x1080.png", [System.Drawing.Imaging.ImageFormat]::Png); $hb.Dispose()
}
Write-Host "Arte da Store em $out"
