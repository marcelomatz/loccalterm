# Instalador por usuario do loccalTERM (sem administrador): copia o exe, cria atalho no Menu Iniciar e o desinstalador.
# Uso: powershell -ExecutionPolicy Bypass -File install.ps1 [-Uninstall] [-Dir <pasta>] [-KeepData]
param([switch]$Uninstall, [string]$Dir = "$env:LOCALAPPDATA\Programs\loccalTERM", [switch]$KeepData)
$ErrorActionPreference = "Stop"
$lnk = Join-Path ([Environment]::GetFolderPath("Programs")) "loccalTERM.lnk"
$reg = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\loccalTERM"
if ($Uninstall) {
  Get-Process loccalterm -ErrorAction SilentlyContinue | Stop-Process -Force
  Remove-Item $lnk -Force -ErrorAction SilentlyContinue
  Remove-Item $reg -Recurse -Force -ErrorAction SilentlyContinue
  Remove-Item $Dir -Recurse -Force -ErrorAction SilentlyContinue
  if (-not $KeepData) { Remove-Item (Join-Path $HOME ".matz\loccalterm") -Recurse -Force -ErrorAction SilentlyContinue }
  Write-Host "loccalTERM removido."
  return
}
$exe = Join-Path $PSScriptRoot "loccalterm.exe"
if (-not (Test-Path $exe)) { throw "loccalterm.exe nao encontrado ao lado do instalador." }
Get-Process loccalterm -ErrorAction SilentlyContinue | Stop-Process -Force
New-Item -ItemType Directory -Force $Dir | Out-Null
Copy-Item $exe $Dir -Force
# loccal.exe: comando `loccal <arquivo>`; o app o registra no PATH dos seus terminais (fica ao lado do loccalterm.exe).
$cli = Join-Path $PSScriptRoot "loccal.exe"
if (Test-Path $cli) { Copy-Item $cli $Dir -Force }
Copy-Item $PSCommandPath (Join-Path $Dir "install.ps1") -Force
$version = (Get-Item (Join-Path $Dir "loccalterm.exe")).VersionInfo.ProductVersion
$sh = New-Object -ComObject WScript.Shell
$s = $sh.CreateShortcut($lnk); $s.TargetPath = Join-Path $Dir "loccalterm.exe"; $s.WorkingDirectory = $Dir; $s.Save()
New-Item -Path $reg -Force | Out-Null
Set-ItemProperty $reg DisplayName "loccalTERM"
Set-ItemProperty $reg DisplayVersion "$version"
Set-ItemProperty $reg InstallLocation $Dir
Set-ItemProperty $reg UninstallString "powershell -ExecutionPolicy Bypass -File `"$(Join-Path $Dir 'install.ps1')`" -Uninstall -Dir `"$Dir`""
Write-Host "loccalTERM instalado em $Dir (atalho no Menu Iniciar)."
