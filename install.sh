#!/bin/bash
# Builds the server, registers it as a login item (LaunchAgent) and starts it.
# Safe to re-run after code changes.
set -euo pipefail

REPO="$(cd "$(dirname "$0")" && pwd)"
APP_DIR="$HOME/Library/Application Support/yt-rekordbox"
LABEL="local.yt-rekordbox"
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"
LOG="$HOME/Library/Logs/yt-rekordbox.log"
export PATH="/opt/homebrew/bin:$PATH"

# yt-dlp needs ffmpeg for tags/artwork and deno to solve YouTube's JS challenges.
for tool in yt-dlp ffmpeg deno; do
  if ! command -v "$tool" >/dev/null; then
    echo "Installing $tool…"
    brew install "$tool"
  fi
done

echo "Building server…"
mkdir -p "$APP_DIR"
(cd "$REPO" && go build -o "$APP_DIR/yt-rekordbox" .)

cat > "$PLIST" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$LABEL</string>
  <key>ProgramArguments</key>
  <array><string>$APP_DIR/yt-rekordbox</string></array>
  <key>EnvironmentVariables</key>
  <dict><key>PATH</key><string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin</string></dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>$LOG</string>
  <key>StandardErrorPath</key><string>$LOG</string>
</dict>
</plist>
EOF

launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
launchctl bootstrap "gui/$(id -u)" "$PLIST"

for _ in {1..20}; do
  if curl -fsS "http://127.0.0.1:8765/health" >/dev/null 2>&1; then
    echo "✅ Server running (starts automatically at login)"
    echo "   Config: $APP_DIR/config.json"
    echo "   Log:    $LOG"
    exit 0
  fi
  sleep 0.25
done

echo "❌ Server did not start. Last log lines:"
tail -n 20 "$LOG"
exit 1
