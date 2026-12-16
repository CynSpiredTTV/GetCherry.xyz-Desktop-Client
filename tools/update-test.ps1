# Tries the whole update flow on this PC, with no GitHub and no changes to version.txt.
#
#   powershell -ExecutionPolicy Bypass -File tools\update-test.ps1
#
# It builds a fake release (version 1.0.1) out of the current build, serves it from 127.0.0.1, starts a test copy
# of the app pointed at it, and prints what to do. The test copy has its own data folder, so your real sign-in,
# settings and runs are not touched. Nothing outside tools\.update-test is written.
param(
  [int]$Port = 8787,
  [string]$Version = "1.0.1",
  # -Auto presses Update now itself, so the whole update can run without a person clicking. Used to check it works.
  [switch]$Auto
)

$ErrorActionPreference = "Stop"
$source = Split-Path -Parent $PSScriptRoot
$root = Join-Path $PSScriptRoot ".update-test"
$appDir = Join-Path $root "app"
$releaseDir = Join-Path $root "releases\download\v$Version"
$dataDir = Join-Path $root "data"

$appExe = Join-Path $source "build\bin\CherryDesktop.exe"
$helperExe = Join-Path $source "build\bin\CherryUpdater.exe"
$key = Join-Path $source "release.key"
foreach ($f in @($appExe, $helperExe)) {
  if (-not (Test-Path $f)) { throw "missing $f - build the app (wails build) and CherryUpdater.exe first, see README" }
}
if (-not (Test-Path $key)) { throw "missing release.key - the app only installs releases signed with it" }

Write-Host "Clearing the last test..." -ForegroundColor DarkGray
Get-Process CherryDesktop -ErrorAction SilentlyContinue |
  Where-Object { $_.Path -and $_.Path.StartsWith($root, [StringComparison]::OrdinalIgnoreCase) } |
  Stop-Process -Force -ErrorAction SilentlyContinue
Get-Process node -ErrorAction SilentlyContinue |
  Where-Object { $_.CommandLine -like "*$root*" } |
  Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 600
Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory $appDir, $releaseDir, $dataDir -Force | Out-Null

# The test copy is the real app, so the update swaps a real CherryDesktop.exe for a real CherryDesktop.exe.
Copy-Item $appExe (Join-Path $appDir "CherryDesktop.exe")
Copy-Item $helperExe (Join-Path $appDir "CherryUpdater.exe")

Write-Host "Building the fake release $Version..." -ForegroundColor DarkGray
$stage = Join-Path $root "stage"
New-Item -ItemType Directory $stage -Force | Out-Null
# A real build of the app that reports itself as $Version, so after the update the app really says the new version.
# It goes through wails build like a release does (a plain go build is missing Wails' build tags). The signer is
# the same public key as the shipped build.
Push-Location $source
try {
  $signer = (Select-String -Path ".github\workflows\release.yml" -Pattern "update\.Signer=([^`" ]+)" | Select-Object -First 1).Matches[0].Groups[1].Value
  if (-not $signer) { throw "could not read the signing key from .github\workflows\release.yml" }
  $fakeName = "CherryDesktop-$Version.exe"
  & wails build -skipbindings -o $fakeName -ldflags "-X main.version=$Version -X cherry-desktop/internal/update.Signer=$signer" 2>&1 |
    Where-Object { $_ -match "Built|ERROR|error" } | ForEach-Object { Write-Host "  $_" }
  $fakeExe = Join-Path $source "build\bin\$fakeName"
  if (-not (Test-Path $fakeExe)) { throw "wails did not build the fake release at $fakeExe" }
  Copy-Item $fakeExe (Join-Path $stage "CherryDesktop.exe")
  Remove-Item $fakeExe -ErrorAction SilentlyContinue
} finally {
  Pop-Location
}
Copy-Item $helperExe (Join-Path $stage "CherryUpdater.exe")
Copy-Item (Join-Path $source "release\README.txt") (Join-Path $stage "README.txt")
$zip = Join-Path $releaseDir "CherryDesktop-windows-amd64.zip"
Compress-Archive -Path (Join-Path $stage "*") -DestinationPath $zip -Force
Remove-Item $stage -Recurse -Force

Push-Location $source
try {
  go run ./cmd/signrelease -key $key -zip $zip | Out-Null
} finally {
  Pop-Location
}
if (-not (Test-Path "$zip.sig")) { throw "signing did not produce $zip.sig" }
Set-Content (Join-Path $root "version.txt") "$Version`n" -NoNewline

Write-Host "Serving it on http://127.0.0.1:$Port ..." -ForegroundColor DarkGray
$server = Start-Process node -ArgumentList @("`"$(Join-Path $PSScriptRoot 'serve.mjs')`"", "`"$root`"", "$Port") `
  -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $root "server.log")
Start-Sleep -Milliseconds 900
if ($server.HasExited) { throw "the local server did not start: $(Get-Content (Join-Path $root 'server.log') -Raw)" }

# The app only honours these two settings for a test copy (CHERRY_DESKTOP_DATA_DIR set), never for the real app.
$env:CHERRY_DESKTOP_DATA_DIR = $dataDir
$env:CHERRY_DESKTOP_UPDATE_URL = "http://127.0.0.1:$Port/version.txt"
$env:CHERRY_DESKTOP_UPDATE_BASE = "http://127.0.0.1:$Port"
if ($Auto) { $env:CHERRY_DESKTOP_UPDATE_NOW = "1" }
try {
  $app = Start-Process (Join-Path $appDir "CherryDesktop.exe") -PassThru
} finally {
  Remove-Item Env:\CHERRY_DESKTOP_DATA_DIR, Env:\CHERRY_DESKTOP_UPDATE_URL, Env:\CHERRY_DESKTOP_UPDATE_BASE, Env:\CHERRY_DESKTOP_UPDATE_NOW -ErrorAction SilentlyContinue
}

Write-Host ""
Write-Host "Test copy running as PID $($app.Id)." -ForegroundColor Green

if ($Auto) {
  # The whole flow runs by itself: the app finds $Version, presses Update now, the helper swaps the exe, the new
  # app starts and logs that it is on $Version.
  $log = Join-Path $dataDir "cherry.log"
  Write-Host "Watching for the update to finish (up to 90 s)..." -ForegroundColor DarkGray
  $deadline = (Get-Date).AddSeconds(90)
  $ok = $false
  while ((Get-Date) -lt $deadline) {
    Start-Sleep -Milliseconds 500
    if (-not (Test-Path $log)) { continue }
    $text = Get-Content $log -Raw -ErrorAction SilentlyContinue
    if ($text -match "updated to $([regex]::Escape($Version))" -or $text -match "start, version $([regex]::Escape($Version))") {
      # Wait for the startup line (logged just after the toast) so the whole sequence is in the log.
      Start-Sleep -Seconds 2
      $ok = $true
      break
    }
    if ($text -match "failed:") { break }
  }
  $procs = Get-Process CherryDesktop -ErrorAction SilentlyContinue | Where-Object { $_.Path -like "$appDir*" }
  Write-Host ""
  Write-Host "--- cherry.log ---"
  Get-Content $log -ErrorAction SilentlyContinue | Select-Object -Last 12
  Write-Host "--- result ---"
  if ($ok) {
    Write-Host "PASS: the update ran and Cherry Desktop restarted on $Version." -ForegroundColor Green
  } else {
    Write-Host "FAIL: the update did not finish. See the log above." -ForegroundColor Red
  }
  $exe = Get-Item (Join-Path $appDir "CherryDesktop.exe") -ErrorAction SilentlyContinue
  if ($exe) { Write-Host ("app exe now: {0} bytes, changed {1}" -f $exe.Length, $exe.LastWriteTime) }
  Write-Host ("left behind: " + ((Get-ChildItem $appDir | ForEach-Object Name) -join ", "))
  Write-Host ("running: " + (($procs | ForEach-Object { "$($_.Id) (started $($_.StartTime.ToString('HH:mm:ss')))" }) -join ", "))
  Get-Process CherryDesktop -ErrorAction SilentlyContinue | Where-Object { $_.Path -like "$appDir*" } | Stop-Process -Force -ErrorAction SilentlyContinue
  $server | Stop-Process -Force -ErrorAction SilentlyContinue
  if (-not $ok) { exit 1 }
  exit 0
}

Write-Host ""
Write-Host "  1. In the window: Settings. It should say $Version is out."
Write-Host "  2. Press 'Update now'. The Cherry Updater window should appear, then Cherry Desktop restarts"
Write-Host "     and says it was updated."
Write-Host "  3. Try it again with the wrong key to see the refusal: run"
Write-Host "       go run ./cmd/signrelease -gen -key wrong.key"
Write-Host "     then sign the zip with wrong.key and press Update now in a fresh copy."
Write-Host ""
Write-Host "Opened files these test copies only. Nothing on GitHub or in version.txt was touched."
Write-Host "To stop the server and the test copy: close the test window, then"
Write-Host "  Get-CimInstance Win32_Process -Filter `"Name='node.exe'`" | Where-Object { `$_.CommandLine -like '*serve.mjs*' } | ForEach-Object { Stop-Process -Id `$_.ProcessId -Force }"
Write-Host "Everything it made is under: $root"
$server | Select-Object Id, ProcessName
