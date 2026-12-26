# Windows version of install.sh: builds the server, registers it to start at
# login (Task Scheduler) and starts it. Safe to re-run after code changes.
# Run from PowerShell:  powershell -ExecutionPolicy Bypass -File .\install.ps1
$ErrorActionPreference = "Stop"

$Repo   = $PSScriptRoot
$AppDir = Join-Path $env:APPDATA "yt-rekordbox"
$Exe    = Join-Path $AppDir "yt-rekordbox.exe"
$Log    = Join-Path $AppDir "yt-rekordbox.log"
$Task   = "yt-rekordbox"

# yt-dlp needs ffmpeg for tags/artwork and deno to solve YouTube's JS challenges.
$tools = @{ "yt-dlp" = "yt-dlp.yt-dlp"; "ffmpeg" = "Gyan.FFmpeg"; "deno" = "DenoLand.Deno" }
foreach ($tool in $tools.Keys) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        Write-Host "Installing $tool..."
        winget install --exact --id $tools[$tool] --accept-source-agreements --accept-package-agreements
    }
}

Write-Host "Building server..."
New-Item -ItemType Directory -Force -Path $AppDir | Out-Null
Stop-ScheduledTask -TaskName $Task -ErrorAction SilentlyContinue
Get-Process yt-rekordbox -ErrorAction SilentlyContinue | Stop-Process -Force
Push-Location $Repo
go build -o $Exe .
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "go build failed" }
Pop-Location

# "conhost --headless" runs cmd without a visible window; cmd is only there
# to redirect the server's output into the log file.
$action = New-ScheduledTaskAction -Execute "conhost.exe" `
    -Argument "--headless cmd /c `"`"$Exe`" >> `"$Log`" 2>&1`""
$trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
# No time limit (default kills it after 3 days) and restart if it crashes.
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit 0 `
    -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1) `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName $Task -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
Start-ScheduledTask -TaskName $Task

for ($i = 0; $i -lt 20; $i++) {
    try {
        Invoke-WebRequest -UseBasicParsing "http://127.0.0.1:8765/health" | Out-Null
        Write-Host "Server running (starts automatically at login)"
        Write-Host "   Config: $AppDir\config.json"
        Write-Host "   Log:    $Log"
        exit 0
    } catch { Start-Sleep -Milliseconds 250 }
}

Write-Host "Server did not start. Last log lines:"
if (Test-Path $Log) { Get-Content $Log -Tail 20 }
exit 1
