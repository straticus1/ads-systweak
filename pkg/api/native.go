package api

import (
	"ads-systweak/pkg/native"
	"encoding/json"
	"net/http"
)

func handleNativeSections(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(native.Sections)
}
func handleNativeDiagnostic(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !native.Valid(id) {
		http.Error(w, "unknown native diagnostic", http.StatusNotFound)
		return
	}
	result, err := native.Collect(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(result)
}
