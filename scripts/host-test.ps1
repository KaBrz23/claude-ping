# Teste real de hosts (Windows): abre cada terminal, roda `doctor` (rótulo detectado) e `test stop`
# (um aviso por host). Uso: powershell -File scripts/host-test.ps1 -Out <pasta>
param([string]$Out = "$env:TEMP\ping-hosts")
New-Item -ItemType Directory -Force $Out | Out-Null
$exe = (Resolve-Path "$PSScriptRoot\..\plugins\claude-ping\bin\claude-ping-windows.exe").Path
$env:CLAUDE_PING_DIR = "$Out\data"
$env:CLAUDE_PING_NOHOST = "1"
$cwd = (Resolve-Path "$PSScriptRoot\..").Path

function Wait-File($f, $secs) { $t = 0; while (-not (Test-Path $f) -and $t -lt $secs) { Start-Sleep -Milliseconds 300; $t += 0.3 } }
function Run-Host($name, $launch) {
  $f = "$Out\$name.txt"; Remove-Item $f -ErrorAction SilentlyContinue
  & $launch $f
  Wait-File $f 15
  Start-Sleep -Seconds 4
  Write-Host "== $name"; if (Test-Path $f) { Get-Content $f | Select-String "Janela de origem|Detected origin|test|teste" } else { "(sem saida)" }
}

$inner = "`"$exe`" doctor > `"{F}`" 2>&1; `"$exe`" test stop >> `"{F}`" 2>&1; sleep 4"

Run-Host "powershell" { param($f) $c = "& '$exe' doctor *> '$f'; & '$exe' test stop *>> '$f'; Start-Sleep 4; exit"; Start-Process powershell -ArgumentList "-NoProfile", "-Command", $c -WorkingDirectory $cwd }
Run-Host "cmd" { param($f) Start-Process cmd -ArgumentList "/c", "`"`"$exe`" doctor > `"$f`" 2>&1 & `"$exe`" test stop >> `"$f`" 2>&1 & timeout /t 4 >nul`"" -WorkingDirectory $cwd }
Run-Host "gitbash-mintty" { param($f) $mt = "C:\Program Files\Git\usr\bin\mintty.exe"; $fm = $f -replace '\\', '/'; $em = $exe -replace '\\', '/'; Start-Process $mt -ArgumentList "-e", "/usr/bin/bash", "-c", "`"'$em' doctor > '$fm' 2>&1; '$em' test stop >> '$fm' 2>&1; sleep 4`"" -WorkingDirectory $cwd }
if (Get-Command wt -ErrorAction SilentlyContinue) {
  Run-Host "windows-terminal" { param($f) Start-Process wt -ArgumentList "-w", "new", "powershell", "-NoProfile", "-Command", "`"& '$exe' doctor *> '$f'; & '$exe' test stop *>> '$f'; Start-Sleep 4; exit`"" }
}
