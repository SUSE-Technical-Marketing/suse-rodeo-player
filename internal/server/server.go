// Package server is the player's HTTP side: the page, its API and the lab's lock.
//
// It listens on loopback, behind a front door that owns the public names. Moves
// (prepare, enter, check, next, skip) can take minutes, so they run in the
// background and the page asks for /api/state.
package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/files"
)

// The page loads nothing from other sites but the products in its tabs and the
// images a track links to. Tracks bring their own <style> blocks.
const pagePolicy = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; " +
	"frame-src 'self' https:; object-src 'none'; base-uri 'none'; form-action 'none'"

// A track's SVG opened on its own must not run scripts as the player.
const imagePolicy = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

// Another site cannot send this header without a preflight, which is never
// answered, so it cannot make a student's browser press Check.
const header = "X-Rodeo-Player"

var (
	fileTypes = map[string]string{
		".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
		".woff2": "font/woff2", ".txt": "text/plain; charset=utf-8",
	}
	imageTypes = map[string]string{
		".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".svg": "image/svg+xml",
		".webp": "image/webp", ".avif": "image/avif", ".ico": "image/x-icon", ".bmp": "image/bmp",
	}
)

type server struct {
	*player
	access *access
	page   fs.FS
	index  []byte
	files  *files.Files // root's
}

// New returns the player for this configuration, and starts the track's own
// setup when that did not run yet. page holds the built page.
func New(cfg *config.Config, page fs.FS) (http.Handler, error) {
	s, err := newServer(cfg, page)
	if err != nil {
		return nil, err
	}
	s.begin()
	return s, nil
}

func newServer(cfg *config.Config, page fs.FS) (*server, error) {
	index, err := fs.ReadFile(page, "index.html")
	if err != nil {
		return nil, fmt.Errorf("this program was built without the page (run `mise run build`): %w", err)
	}
	a, err := newAccess(cfg)
	if err != nil {
		return nil, err
	}
	p, err := newPlayer(cfg)
	if err != nil {
		return nil, err
	}
	index = bytes.ReplaceAll(index, []byte("{{TITLE}}"), []byte(html.EscapeString(cfg.Title)))
	sockets, err := os.MkdirTemp("", "rodeo-player-")
	if err != nil {
		return nil, err
	}
	return &server{p, a, page, index, files.AsRoot("ssh", sockets, cfg.Home, filepath.Join(cfg.StateDir, "files"))}, nil
}

// Listen opens the address, which must be on loopback: the front door is the
// only public listener.
func Listen(host string, port int) (net.Listener, error) {
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return nil, fmt.Errorf("the player listens on loopback only, not on %q", host)
	}
	return net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.access.handle(w, r) {
		return
	}
	if what, ok := strings.CutPrefix(r.URL.Path, filesPath+"/"); ok {
		files.Serve(s.files, w, r, "/"+what, s.editorFolder)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.get(w, r)
	case http.MethodPost:
		s.post(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "not allowed")
	}
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	switch p := r.URL.Path; {
	case p == "/":
		w.Header().Set("Content-Security-Policy", pagePolicy)
		send(w, http.StatusOK, "text/html; charset=utf-8", s.index)
	case p == "/healthz":
		send(w, http.StatusOK, "text/plain", []byte("ok\n"))
	case p == "/api/state":
		reply(w, http.StatusOK, s.state(s.translations.pick(r)))
	case p == "/api/health":
		reply(w, http.StatusOK, s.health.get())
	case p == "/api/credentials":
		reply(w, http.StatusOK, map[string]any{"credentials": s.credentials()})
	case strings.HasPrefix(p, "/api/chapter/"):
		s.getChapter(w, strings.TrimPrefix(p, "/api/chapter/"), s.translations.pick(r))
	case p == terminalPath:
		s.terminal(w, r)
	case p == troubleshootPath || strings.HasPrefix(p, troubleshootPath+"/"):
		s.troubleshoot(w, r, strings.TrimPrefix(strings.TrimPrefix(p, troubleshootPath), "/"))
	case strings.HasPrefix(p, "/static/"):
		s.getStatic(w, strings.TrimPrefix(p, "/static/"))
	case strings.HasPrefix(p, "/assets/"):
		s.getImage(w, strings.TrimPrefix(p, "/assets/"))
	default:
		fail(w, http.StatusNotFound, "not found")
	}
}

func (s *server) getChapter(w http.ResponseWriter, number, lang string) {
	index, err := strconv.Atoi(number)
	if err != nil {
		fail(w, http.StatusNotFound, errNoChapter.Error())
		return
	}
	switch view, err := s.chapter(index, lang); {
	case errors.Is(err, errNoChapter):
		fail(w, http.StatusNotFound, err.Error())
	case err != nil:
		slog.Error("a chapter cannot be shown", "chapter", index, "error", err)
		fail(w, http.StatusInternalServerError, "internal error; the lab's log says more")
	default:
		reply(w, http.StatusOK, view)
	}
}

// getStatic serves the page's own files, which all sit in one folder.
func (s *server) getStatic(w http.ResponseWriter, name string) {
	kind := fileTypes[path.Ext(name)]
	data, err := fs.ReadFile(s.page, name)
	if err != nil || kind == "" || strings.Contains(name, "/") {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	send(w, http.StatusOK, kind, data)
}

// getImage serves the track's images: ../assets/x in a chapter is /assets/x here.
func (s *server) getImage(w http.ResponseWriter, name string) {
	kind := imageTypes[strings.ToLower(path.Ext(name))]
	data, err := readBelow(filepath.Join(s.cfg.TrackDir, "assets"), name)
	if err != nil || kind == "" {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Content-Security-Policy", imagePolicy)
	send(w, http.StatusOK, kind, data)
}

// readBelow reads a file under dir. Neither .. nor a link leads out of it.
func readBelow(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close() //nolint:errcheck // only read
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // only read
	return io.ReadAll(f)
}

// post starts a move. There is no way back in the API: earlier chapters are read
// with GET, so a crafted request cannot rewind a solved lab.
func (s *server) post(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(header) != "1" {
		fail(w, http.StatusForbidden, "missing player header")
		return
	}
	action := strings.TrimPrefix(r.URL.Path, "/api/")
	switch action {
	case "prepare", "enter", "check", "next", "skip":
	default:
		fail(w, http.StatusNotFound, "not found")
		return
	}
	var body struct{ Chapter, Target *int }
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body)
	if err != nil && !errors.Is(err, io.EOF) {
		fail(w, http.StatusBadRequest, "bad request body")
		return
	}
	target := 0
	if action == "skip" {
		if body.Target == nil {
			fail(w, http.StatusBadRequest, "target chapter missing")
			return
		}
		target = *body.Target
	}
	if err := s.start(action, target, body.Chapter); err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	reply(w, http.StatusAccepted, map[string]string{"started": action})
}

// send writes a whole answer. It is not to be cached unless the caller said so.
func send(w http.ResponseWriter, status int, kind string, body []byte) {
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Length", strconv.Itoa(len(body)))
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "no-store")
	}
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	w.WriteHeader(status)
	_, _ = w.Write(body) // the browser may be gone
}

func reply(w http.ResponseWriter, status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		status, body = http.StatusInternalServerError, []byte(`{"error":"internal error"}`)
	}
	send(w, status, "application/json", body)
}

func fail(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"error": message})
}
