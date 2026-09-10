package api

import (
	"ads-systweak/pkg/native"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNativeRoutesAndTokenBoundary(t *testing.T) {
	handler, err := buildHandler("http://127.0.0.1:8080", "secret")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/native", nil))
	var sections []native.Section
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &sections) != nil || len(sections) != 8 {
		t.Fatalf("invalid section list: %s", w.Body.String())
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/native/power", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("unprotected native query: %d", w.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/native/unknown", nil)
	req.Header.Set(csrfHeader, "secret")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("invalid section accepted: %d", w.Code)
	}
}
