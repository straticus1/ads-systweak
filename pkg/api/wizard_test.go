package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWizardRejectsMalformedProfilesAndSelections(t *testing.T) {
	h := newWizardHandlers()
	for _, body := range []string{`{}`, `{"userType":"general","priority":"focus","extra":true}`, `{"userType":"general","priority":"focus"} {}`, `{"userType":"superuser","priority":"focus"}`} {
		w := httptest.NewRecorder()
		h.scan(w, httptest.NewRequest(http.MethodPost, "/api/wizard/scan", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("scan %s: status %d", body, w.Code)
		}
	}
	for _, body := range []string{`{"profile":{"userType":"general","priority":"focus"},"ids":["gatekeeper"]}`, `{"profile":{"userType":"general","priority":"focus"},"ids":[]}`} {
		w := httptest.NewRecorder()
		h.stage(w, httptest.NewRequest(http.MethodPost, "/api/wizard/stage", strings.NewReader(body)))
		if w.Code != http.StatusConflict {
			t.Fatalf("stage %s: status %d", body, w.Code)
		}
	}
}
func TestWizardRequiresMutationTokenEvenForScan(t *testing.T) {
	for _, path := range []string{"/api/wizard/scan", "/api/wizard/stage"} {
		handler := mutationSecurity("http://127.0.0.1:8080", "secret", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("unauthenticated wizard reached handler") }))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080"+path, strings.NewReader(`{}`)))
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}
