package sdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

// WriteJSON writes a JSON response with no-store caching headers.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// WriteError writes a standardized {"ok": false, "error": "..."} JSON response.
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]any{
		"ok":    false,
		"error": msg,
	})
}

// DecodeJSONLimit decodes a JSON request body bounded by maxBytes.
func DecodeJSONLimit(r *http.Request, dst any, maxBytes int64) error {
	if maxBytes <= 0 {
		maxBytes = 16384
	}
	return json.NewDecoder(io.LimitReader(r.Body, maxBytes)).Decode(dst)
}

// WriteJSONFileAtomic marshals v as indented JSON and writes it atomically via rename.
func WriteJSONFileAtomic(path string, v any) error {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// PatchJSONField reads a JSON object file, creates a one-time .bak backup if missing,
// mutates the map, and atomically writes it back.
func PatchJSONField(path string, mutate func(doc map[string]any)) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	bak := path + ".bak"
	if _, err := os.Stat(bak); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(bak, raw, 0644); err != nil {
			return fmt.Errorf("write backup %s: %w", bak, err)
		}
	}
	mutate(doc)
	return WriteJSONFileAtomic(path, doc)
}
