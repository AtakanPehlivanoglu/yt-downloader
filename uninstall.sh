#!/bin/bash
# Stops the server and removes the login item. Config and download history are kept.
set -euo pipefail

LABEL="local.yt-rekordbox"
launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
rm -f "$HOME/Library/LaunchAgents/$LABEL.plist" "$HOME/Library/Application Support/yt-rekordbox/yt-rekordbox"

echo "Removed. Config and history remain in ~/Library/Application Support/yt-rekordbox"
