# Desenho do icone do loccalTERM (prompt ">_" em ambar sobre grafite). Mesma arte de packaging/icons/loccalterm.svg.
# Uso (dot-source): . scripts\icon-draw.ps1; New-LoccalIcon -Size 256 -Path out.png [-Rounded]
Add-Type -AssemblyName System.Drawing
function New-LoccalIcon {
  param([Parameter(Mandatory)][int]$Size, [Parameter(Mandatory)][string]$Path, [switch]$Rounded, [double]$Pad = 0)
  # Renderiza em 4x e reduz: bordas suaves em qualquer tamanho pequeno.
  $S = $Size * 4
  $bmp = New-Object System.Drawing.Bitmap $S, $S, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.SmoothingMode = "AntiAlias"; $g.Clear([System.Drawing.Color]::Transparent)
  $bg = [System.Drawing.ColorTranslator]::FromHtml("#17181b"); $fg = [System.Drawing.ColorTranslator]::FromHtml("#e2b36a")
  if ($Rounded) {
    $r = $S * 7 / 32 * 2; $gp = New-Object System.Drawing.Drawing2D.GraphicsPath
    $gp.AddArc(0, 0, $r, $r, 180, 90); $gp.AddArc($S - $r, 0, $r, $r, 270, 90); $gp.AddArc($S - $r, $S - $r, $r, $r, 0, 90); $gp.AddArc(0, $S - $r, $r, $r, 90, 90); $gp.CloseFigure()
    $g.FillPath((New-Object System.Drawing.SolidBrush $bg), $gp)
  } else { $g.Clear($bg) }
  # Glifo desenhado na grade 32x32 do SVG, com margem opcional ($Pad = fracao do lado).
  $k = $S * (1 - 2 * $Pad) / 32; $o = $S * $Pad
  $pen = New-Object System.Drawing.Pen $fg, ([single](3 * $k)); $pen.StartCap = "Round"; $pen.EndCap = "Round"; $pen.LineJoin = "Round"
  $pt = { param($x, $y) New-Object System.Drawing.PointF ([single]($o + $x * $k)), ([single]($o + $y * $k)) }
  $g.DrawLines($pen, [System.Drawing.PointF[]]@((& $pt 8 10), (& $pt 15 16), (& $pt 8 22)))
  $g.DrawLine($pen, (& $pt 18 22), (& $pt 25 22))
  $g.Dispose()
  $out = New-Object System.Drawing.Bitmap $Size, $Size, ([System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
  $g2 = [System.Drawing.Graphics]::FromImage($out); $g2.InterpolationMode = "HighQualityBicubic"; $g2.PixelOffsetMode = "HighQuality"; $g2.CompositingMode = "SourceCopy"
  $g2.DrawImage($bmp, 0, 0, $Size, $Size); $g2.Dispose(); $bmp.Dispose()
  $out.Save($Path, [System.Drawing.Imaging.ImageFormat]::Png); $out.Dispose()
}
