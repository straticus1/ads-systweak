package api

import (
	"ads-systweak/pkg/audit"
	"ads-systweak/pkg/recovery"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
)

type recoveryAPI struct {
	danger *dangerSession
	mu     sync.Mutex
	jobs   map[string]context.CancelFunc
}

var newReceiptService = recovery.NewReceipts

func newRecoveryAPI(d *dangerSession) *recoveryAPI {
	return &recoveryAPI{danger: d, jobs: map[string]context.CancelFunc{}}
}
func recoveryJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}
func recoveryError(w http.ResponseWriter, err error) { http.Error(w, err.Error(), http.StatusConflict) }
func (a *recoveryAPI) list(w http.ResponseWriter, r *http.Request) {
	s, err := newReceiptService()
	if err != nil {
		recoveryError(w, err)
		return
	}
	items, err := s.List()
	if err != nil {
		recoveryError(w, err)
		return
	}
	recoveryJSON(w, items)
}
func (a *recoveryAPI) export(w http.ResponseWriter, r *http.Request) {
	var selection recovery.Selection
	if err := decodeStrict(r, &selection); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s, err := newReceiptService()
	if err != nil {
		recoveryError(w, err)
		return
	}
	data, err := s.Export(selection.IDs)
	if err != nil {
		recoveryError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="selected-receipts.json"`)
	w.Write(data)
}
func (a *recoveryAPI) preview(w http.ResponseWriter, r *http.Request) {
	var selection recovery.Selection
	if err := decodeStrict(r, &selection); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s, err := newReceiptService()
	if err != nil {
		recoveryError(w, err)
		return
	}
	plan, err := s.Preview(selection.IDs)
	if err != nil {
		recoveryError(w, err)
		return
	}
	recoveryJSON(w, plan)
}
func (a *recoveryAPI) restore(w http.ResponseWriter, r *http.Request) {
	var selection recovery.Selection
	if err := decodeStrict(r, &selection); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s, err := newReceiptService()
	if err != nil {
		recoveryError(w, err)
		return
	}
	plan, err := s.Preview(selection.IDs)
	if err != nil {
		recoveryError(w, err)
		return
	}
	if plan.Revision != selection.Revision {
		recoveryError(w, errors.New("restore plan changed; preview again"))
		return
	}
	for _, i := range plan.Items {
		if i.Risk == tweaks.RiskHigh && !a.danger.authorized(r) {
			http.Error(w, "Danger Zone is locked for a selected receipt", 403)
			return
		}
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unavailable", 500)
		return
	}
	id, err := generateCSRFToken()
	if err != nil {
		recoveryError(w, err)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	a.mu.Lock()
	a.jobs[id] = cancel
	a.mu.Unlock()
	defer func() { a.mu.Lock(); delete(a.jobs, id); a.mu.Unlock() }()
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	encoder := json.NewEncoder(w)
	send := func(v any) {
		if encoder.Encode(v) != nil {
			cancel()
		}
		flusher.Flush()
	}
	send(map[string]any{"type": "progress", "job": id, "completed": 0, "total": len(plan.Items)})
	count := 0
	outcomes, err := s.Execute(ctx, selection, a.danger.authorized(r), tweaks.DryRun, func(o recovery.Outcome) {
		count++
		send(map[string]any{"type": "progress", "completed": count, "total": len(plan.Items), "outcome": o})
	})
	message := ""
	if err != nil {
		message = err.Error()
	}
	send(map[string]any{"type": "complete", "completed": count, "total": len(plan.Items), "outcomes": outcomes, "canceled": errors.Is(err, context.Canceled), "message": message})
}
func (a *recoveryAPI) stop(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	cancel := a.jobs[r.PathValue("job")]
	a.mu.Unlock()
	if cancel == nil {
		http.Error(w, "restore job is no longer running", 404)
		return
	}
	cancel()
	recoveryJSON(w, map[string]bool{"stopRequested": true})
}
func handleActivity(w http.ResponseWriter, r *http.Request) {
	events, err := audit.Recent()
	if err != nil {
		recoveryError(w, err)
		return
	}
	recoveryJSON(w, events)
}
func handleConfigExport(w http.ResponseWriter, r *http.Request) {
	cfg, err := state.LoadConfig()
	if err != nil {
		recoveryError(w, err)
		return
	}
	data, err := recovery.ExportConfig(cfg)
	if err != nil {
		recoveryError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="staged-config.json"`)
	w.Write(data)
}

type configRequest struct {
	Document json.RawMessage `json:"document"`
	Mode     string          `json:"mode"`
	Revision string          `json:"revision"`
}

func handleConfigPreview(w http.ResponseWriter, r *http.Request) {
	var request configRequest
	if err := decodeStrict(r, &request); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	cfg, err := state.LoadConfig()
	if err != nil {
		recoveryError(w, err)
		return
	}
	host, err := tweaks.CurrentPlatform()
	if err != nil {
		recoveryError(w, err)
		return
	}
	plan, _, err := recovery.PreviewConfig(cfg, request.Document, request.Mode, host)
	if err != nil {
		recoveryError(w, err)
		return
	}
	recoveryJSON(w, plan)
}
func handleConfigImport(w http.ResponseWriter, r *http.Request) {
	var request configRequest
	if err := decodeStrict(r, &request); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	plan, err := recovery.ImportConfig(request.Document, request.Mode, request.Revision, tweaks.DryRun)
	if err != nil {
		recoveryError(w, err)
		return
	}
	recoveryJSON(w, map[string]any{"plan": plan, "dryRun": tweaks.DryRun})
}
