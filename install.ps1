# Windows version of install.sh: builds the server and registers it to start
# at login (Task Scheduler). Safe to re-run after code changes.
# Run from PowerShell:  powershell -ExecutionPolicy Bypass -File .\install.ps1
$ErrorActionPreference = "Stop"

$AppDir = Join-Path $env:APPDATA "yt-rekordbox"
$Exe    = Join-Path $AppDir "yt-rekordbox.exe"
$Log    = Join-Path $AppDir "yt-rekordbox.log"

# yt-dlp needs ffmpeg for tags/artwork and deno to solve YouTube's JS challenges.
foreach ($tool in "yt-dlp", "ffmpeg", "deno") {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        throw "$tool not found on PATH. Install it (choco install $tool -y), reopen PowerShell, re-run."
    }
}

# Windows can't overwrite a running .exe, so stop the old server first.
Stop-ScheduledTask -TaskName "yt-rekordbox" -ErrorAction SilentlyContinue
Get-Process yt-rekordbox -ErrorAction SilentlyContinue | Stop-Process -Force

# windowsgui: no console window. The server writes its own log via -log.
New-Item -ItemType Directory -Force -Path $AppDir | Out-Null
go build -C $PSScriptRoot -ldflags "-H=windowsgui" -o $Exe .
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

# Default settings would kill the server after 3 days and on battery power.
$action   = New-ScheduledTaskAction -Execute $Exe -Argument "-log `"$Log`""
$trigger  = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit 0 -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName "yt-rekordbox" -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
Start-ScheduledTask -TaskName "yt-rekordbox"

Write-Host "Server started (and at every login). Check http://127.0.0.1:8765/health"
Write-Host "   Config: $AppDir\config.json"
Write-Host "   Log:    $Log"
