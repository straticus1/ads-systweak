package api

import (
	"ads-systweak/pkg/recommend"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type wizardHandlers struct{ slots chan struct{} }

func newWizardHandlers() *wizardHandlers { return &wizardHandlers{slots: make(chan struct{}, 2)} }
func decodeStrict(r *http.Request, v any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("request must contain one JSON object")
	}
	return nil
}
func (h *wizardHandlers) scan(w http.ResponseWriter, r *http.Request) {
	var p recommend.Profile
	if err := decodeStrict(r, &p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := p.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	host, err := tweaks.CurrentPlatform()
	if err != nil || host.OS != "darwin" {
		http.Error(w, "macOS host could not be detected", http.StatusConflict)
		return
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		http.Error(w, "A scan is already running. Try again shortly.", http.StatusTooManyRequests)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	encoder := json.NewEncoder(w)
	err = recommend.Scan(ctx, p, tweaks.Registry, host, func(event recommend.Event) error {
		if err := encoder.Encode(event); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	})
	if err != nil && r.Context().Err() == nil {
		_ = encoder.Encode(map[string]string{"type": "error", "error": err.Error()})
		flusher.Flush()
	}
}
func (h *wizardHandlers) stage(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Profile recommend.Profile `json:"profile"`
		IDs     []string          `json:"ids"`
	}
	if err := decodeStrict(r, &request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	if err := recommend.ValidateSelection(ctx, request.Profile, request.IDs, tweaks.Registry); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	cfg, err := state.LoadConfig()
	if err != nil {
		http.Error(w, "Cannot read staged configuration: "+err.Error(), http.StatusInternalServerError)
		return
	}
	for _, id := range request.IDs {
		cfg.DesiredState[id] = true
	}
	if !tweaks.DryRun {
		if err := state.SaveConfig(cfg); err != nil {
			http.Error(w, "Cannot save plan: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"staged": request.IDs, "dryRun": tweaks.DryRun})
}
