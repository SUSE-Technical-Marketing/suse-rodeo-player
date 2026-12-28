package files

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

// Prefix is where the service answers.
const Prefix = "/files"

// Another site cannot send this header without a preflight, which is never answered.
const header = "X-Rodeo-Player"

const maxBody = 8 * maxFile // JSON escapes can make text several times longer

// Handler is the service's HTTP API.
func Handler(f *Files) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := answer(f, w, r)
		status := http.StatusOK
		if err != nil {
			refusal := &Error{http.StatusInternalServerError, "internal error"}
			errors.As(err, &refusal)
			status, data = refusal.Status, map[string]string{"error": refusal.Message}
		}
		h := w.Header()
		h.Set("Content-Type", "application/json")
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(data) // the browser may be gone
	})
}

func answer(f *Files, w http.ResponseWriter, r *http.Request) (any, error) {
	if r.URL.Path == Prefix+"/healthz" {
		return map[string]bool{"ok": true}, nil
	}
	if r.Header.Get(header) != "1" {
		return nil, &Error{http.StatusForbidden, "missing player header"}
	}
	query := r.URL.Query()
	folder, err := NewFolder(query.Get("machine"), query.Get("root"))
	if err != nil {
		return nil, err
	}
	path := query.Get("path")
	switch r.Method + " " + strings.TrimPrefix(r.URL.Path, Prefix) {
	case "GET /list":
		return f.List(r.Context(), folder, path)
	case "GET /file":
		return f.Read(r.Context(), folder, path)
	case "PUT /file":
		text, from, err := saveRequest(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			return nil, err
		}
		to, err := f.Write(r.Context(), folder, path, text, from)
		return map[string]string{"version": to}, err
	}
	return nil, &Error{http.StatusNotFound, "not found"}
}

func saveRequest(body io.Reader) (text, from string, err error) {
	raw, err := io.ReadAll(body)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return "", "", failures[43]
	}
	var req struct{ Text, Version *string }
	if err != nil || !utf8.Valid(raw) || json.Unmarshal(raw, &req) != nil || req.Text == nil || req.Version == nil ||
		alteredByJSON(string(raw), *req.Text) {
		return "", "", &Error{http.StatusBadRequest, "bad request body"}
	}
	return *req.Text, *req.Version, nil
}

// alteredByJSON reports text with half a surrogate pair in it. No file can hold
// that, and encoding/json puts U+FFFD there instead of refusing.
func alteredByJSON(raw, text string) bool {
	return strings.Count(text, "\uFFFD") > strings.Count(raw, "\uFFFD")+strings.Count(strings.ToLower(raw), `\ufffd`)
}
