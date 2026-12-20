package main

import (
	"encoding/json"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"jike-insight/internal/model"
)

const ndjson = "application/x-ndjson"

type syncResponse struct {
	w      http.ResponseWriter
	stream *json.Encoder
}

// Streaming is opt-in: ordinary fetch clients (Accept: */*) still receive JSON.
func newSyncResponse(w http.ResponseWriter, r *http.Request) syncResponse {
	out := syncResponse{w: w}
	w.Header().Add("Vary", "Accept")
	for _, value := range r.Header.Values("Accept") {
		for _, item := range strings.Split(value, ",") {
			typ, params, err := mime.ParseMediaType(strings.TrimSpace(item))
			if err != nil || typ != ndjson {
				continue
			}
			if q, ok := params["q"]; ok {
				v, err := strconv.ParseFloat(q, 64)
				if err != nil || !(v > 0 && v <= 1) {
					continue
				}
			}
			w.Header().Set("Content-Type", ndjson+"; charset=utf-8")
			out.stream = json.NewEncoder(w)
			return out
		}
	}
	return out
}

func (s syncResponse) emit(event any) error {
	if err := s.stream.Encode(event); err != nil {
		return err
	}
	return http.NewResponseController(s.w).Flush()
}
func (s syncResponse) progress(stage string, pages, records int) error {
	if s.stream == nil {
		return nil
	}
	return s.emit(map[string]any{"stage": stage, "pages": pages, "records": records})
}
func (s syncResponse) fail(status int, err error) {
	if s.stream == nil {
		fail(s.w, status, err)
		return
	}
	// HTTP headers are already committed; report the failure in the terminal event.
	_ = s.emit(map[string]any{"stage": "error", "error": err.Error(), "status": status})
}
func (s syncResponse) done(archive model.Archive, pages, records int, interactionErr error) {
	warning := ""
	if interactionErr != nil {
		warning = interactionErr.Error()
	}
	if s.stream == nil {
		writeJSON(s.w, http.StatusOK, map[string]any{"ok": true, "records": records, "archive": archive, "interactionWarning": warning})
		return
	}
	_ = s.emit(map[string]any{"stage": "done", "pages": pages, "records": records, "archive": archive, "interactionWarning": warning})
}
