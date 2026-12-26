// Local bridge between the YouTube userscript and yt-dlp. Listens on 127.0.0.1 only.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Must match SERVER in userscript.js.
const addr = "127.0.0.1:8765"

var videoIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

type Config struct {
	OutputDir          string `json:"output_dir"`
	AudioFormat        string `json:"audio_format"`
	CookiesFromBrowser string `json:"cookies_from_browser"`
}

type server struct {
	cfg       Config
	outputDir string
	archive   string
	tempDir   string

	mu   sync.Mutex
	busy map[string]bool
}

func main() {
	// On Windows the server runs without a console, so it logs to a file.
	logPath := flag.String("log", "", "append logs to this file instead of stderr")
	flag.Parse()
	if *logPath != "" {
		f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatal(err)
		}
		log.SetOutput(f)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	// macOS: ~/Library/Application Support, Windows: %AppData%.
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	appDir := filepath.Join(configDir, "yt-rekordbox")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		log.Fatal(err)
	}

	cfg, err := loadConfig(filepath.Join(appDir, "config.json"))
	if err != nil {
		log.Fatal(err)
	}

	s := &server{
		cfg:       cfg,
		outputDir: expandHome(cfg.OutputDir, home),
		archive:   filepath.Join(appDir, "archive.txt"),
		tempDir:   filepath.Join(appDir, "tmp"),
		busy:      map[string]bool{},
	}
	for _, dir := range []string{s.outputDir, s.tempDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /status", s.handleStatus)
	mux.HandleFunc("POST /download", requireScriptHeader(s.handleDownload))

	log.Printf("listening on http://%s, saving to %s", addr, s.outputDir)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// loadConfig reads config.json, writing one with defaults on first run.
func loadConfig(path string) (Config, error) {
	cfg := Config{OutputDir: "~/DJ List", AudioFormat: "m4a"}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		out, _ := json.MarshalIndent(cfg, "", "  ")
		return cfg, os.WriteFile(path, append(out, '\n'), 0o644)
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

func expandHome(path, home string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[1:])
	}
	return path
}

// requireScriptHeader blocks other websites from triggering downloads:
// browsers can't send custom headers to another origin without CORS approval.
func requireScriptHeader(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Requested-By") != "yt-rekordbox" {
			writeJSON(w, http.StatusForbidden, map[string]string{"status": "error", "message": "forbidden"})
			return
		}
		next(w, r)
	}
}

func (s *server) handleStatus(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if !videoIDPattern.MatchString(id) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "error", "message": "invalid video id"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"downloaded": s.isDownloaded(id)})
}

func (s *server) handleDownload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !videoIDPattern.MatchString(req.ID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"status": "error", "message": "invalid video id"})
		return
	}

	if s.isDownloaded(req.ID) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "exists"})
		return
	}

	s.mu.Lock()
	if s.busy[req.ID] {
		s.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"status": "busy"})
		return
	}
	s.busy[req.ID] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.busy, req.ID)
		s.mu.Unlock()
	}()

	log.Printf("downloading %s", req.ID)
	file, err := s.download(r.Context(), req.ID)
	if err != nil {
		log.Printf("failed %s: %v", req.ID, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"status": "error", "message": err.Error()})
		return
	}
	log.Printf("saved %s", file)
	writeJSON(w, http.StatusOK, map[string]string{"status": "done", "file": file})
}

// isDownloaded checks yt-dlp's download archive, so moving files into subfolders doesn't cause re-downloads.
func (s *server) isDownloaded(id string) bool {
	data, err := os.ReadFile(s.archive)
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(data)) {
		if strings.TrimSpace(line) == "youtube "+id {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
