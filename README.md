# YouTube → Rekordbox

A download icon next to Like/Share on YouTube. One click saves the track as
`Artist - Title.m4a` (tags + square artwork) into `~/DJ List`.

```
YouTube page ── userscript (Tampermonkey) ── POST 127.0.0.1:8765 ── Go server ── yt-dlp ── ~/DJ List
```

## Setup

1. Run `./install.sh`. It installs ffmpeg/deno if missing, builds the server and
   registers it to start at login.
2. In Chrome, install [Tampermonkey](https://chromewebstore.google.com/detail/tampermonkey/dhdgffkkebhmkfjojejmpbldmpobfkfo),
   then in `chrome://extensions` → Tampermonkey → **Details**, turn on **Allow User Scripts**.
3. Tampermonkey → **Create a new script**, paste `userscript.js`, save.

## Using it

| Icon | Meaning |
|---|---|
| ⬇ | Click to download |
| spinner | Downloading |
| ✓ green | Saved, or already downloaded before (hover for details) |
| ✕ red | Failed, hover for the reason, click to retry |

On YouTube Music and Shorts the icon floats in the bottom-left corner.

Already-downloaded videos are remembered by ID, so moving files into subfolders
won't trigger duplicates.

## Config

`~/Library/Application Support/yt-rekordbox/config.json`, restart with `./install.sh` after editing:

| Key | Default | |
|---|---|---|
| `output_dir` | `~/DJ List` | Where tracks land |
| `audio_format` | `m4a` | `m4a` keeps YouTube's audio untouched; `mp3` re-encodes |
| `cookies_from_browser` | empty | Set to `chrome` if YouTube asks to "confirm you're not a bot" |

## Troubleshooting

- **✕ "Local server is not running"**: run `./install.sh`, check `~/Library/Logs/yt-rekordbox.log`.
- **Downloads start failing after a while**: YouTube changed something, run `brew upgrade yt-dlp`.
- **Remove everything**: `./uninstall.sh`.
