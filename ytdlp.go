package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Bracketed noise in video titles. Mix names like "(Extended Mix)" are kept.
const titleJunk = `(?i)\s*[\(\[][^\)\]]*\b(official|video|audio|visuali[sz]er|lyrics?|hd|hq|4k|free download|out now)\b[^\)\]]*[\)\]]`

// Crops the 16:9 YouTube thumbnail to a centered square for Rekordbox artwork.
const squareThumbnail = `ThumbnailsConvertor+ffmpeg_o:-c:v mjpeg -vf crop="'if(gt(ih,iw),iw,ih)':'if(gt(iw,ih),ih,iw)'"`

const downloadTimeout = 10 * time.Minute

func (s *server) download(ctx context.Context, id string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "yt-dlp", s.ytdlpArgs(id)...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	hideWindow(cmd)

	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("timed out after %s", downloadTimeout)
		}
		return "", errors.New(lastError(stderr.String(), err))
	}

	file := lastLine(stdout.String())
	if file == "" {
		return "", errors.New("yt-dlp finished but reported no file")
	}
	return filepath.Base(file), nil
}

func (s *server) ytdlpArgs(id string) []string {
	format := s.cfg.AudioFormat
	args := []string{
		"--ignore-config",
		"--no-playlist",
		"--no-progress",
		"-f", "bestaudio[ext=" + format + "]/bestaudio",
		"-x", "--audio-format", format,
		"--embed-metadata",
		"--embed-thumbnail", "--convert-thumbnails", "jpg",
		"--ppa", squareThumbnail,

		// Artist/title: clean the title, prefer "Artist - Title" from it,
		// otherwise fall back to YouTube Music's fields or the channel name.
		"--replace-in-metadata", "title", titleJunk, "",
		"--replace-in-metadata", "uploader", ` - Topic$`, "",
		"--parse-metadata", "%(artist,uploader)s:%(meta_artist)s",
		"--parse-metadata", "%(track,title)s:%(meta_title)s",
		"--parse-metadata", "title:(?P<meta_artist>.+?) - (?P<meta_title>.+)",
		// Drop the long video description; the comment tag keeps the YouTube link.
		"--parse-metadata", ":(?P<meta_description>)",
		"--parse-metadata", ":(?P<meta_synopsis>)",

		"--download-archive", s.archive,
		"-P", s.outputDir,
		"-P", "temp:" + s.tempDir,
		"-o", "%(meta_artist)s - %(meta_title)s.%(ext)s",
		"--print", "after_move:filepath",
	}
	if format == "mp3" {
		args = append(args, "--audio-quality", "0")
	}
	if s.cfg.CookiesFromBrowser != "" {
		args = append(args, "--cookies-from-browser", s.cfg.CookiesFromBrowser)
	}
	return append(args, "--", "https://www.youtube.com/watch?v="+id)
}

func lastError(stderr string, fallback error) string {
	msg := fallback.Error()
	for line := range strings.Lines(stderr) {
		if after, ok := strings.CutPrefix(strings.TrimSpace(line), "ERROR: "); ok {
			msg = after
		}
	}
	return msg
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
