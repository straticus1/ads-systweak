package api

import (
	"ads-systweak/pkg/backup"
	"ads-systweak/pkg/recovery"
	"ads-systweak/pkg/tweaks"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecoveryAPIPreviewAndConfirmedStream(t *testing.T) {
	dir := t.TempDir()
	id := backup.DefaultsReceiptID("", "NSGlobalDomain", "AppleShowAllExtensions")
	raw, _ := json.Marshal(backup.BackupEntry{Domain: "NSGlobalDomain", Key: "AppleShowAllExtensions", Type: backup.TypeBool, Value: "0", Exists: true})
	if err := os.WriteFile(filepath.Join(dir, id), raw, 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	service := &recovery.ReceiptService{Dir: dir, Platform: tweaks.Platform{OS: "darwin", Version: "15.7.4", Architecture: "amd64"}, RestoreDefaults: func(backup.Receipt) error { calls++; return nil }}
	old := newReceiptService
	newReceiptService = func() (*recovery.ReceiptService, error) { return service, nil }
	t.Cleanup(func() { newReceiptService = old })
	handler, err := buildHandler("http://127.0.0.1:8080", "secret")
	if err != nil {
		t.Fatal(err)
	}
	request := func(path string, body any, token bool) *httptest.ResponseRecorder {
		data, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080"+path, bytes.NewReader(data))
		if token {
			req.Header.Set(csrfHeader, "secret")
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}
	w := request("/api/recovery/export", recovery.Selection{IDs: []string{id}}, false)
	if w.Code != 403 {
		t.Fatal("raw export missing CSRF guard")
	}
	w = request("/api/recovery/preview", recovery.Selection{IDs: []string{id}}, true)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	var plan recovery.Plan
	if err = json.Unmarshal(w.Body.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("preview mutated")
	}
	w = request("/api/recovery/restore", recovery.Selection{IDs: []string{id}, Revision: "stale"}, true)
	if w.Code != 409 || calls != 0 {
		t.Fatal("stale plan executed")
	}
	w = request("/api/recovery/restore", recovery.Selection{IDs: []string{id}, Revision: plan.Revision}, true)
	if w.Code != 200 || calls != 1 || !strings.Contains(w.Body.String(), `"type":"complete"`) {
		t.Fatalf("stream: %d %s calls=%d", w.Code, w.Body.String(), calls)
	}
	w = request("/api/defaults/restore", nil, true)
	if w.Code != 409 || calls != 1 {
		t.Fatal("legacy restore bypassed preview")
	}
}
func TestConfigAPIRejectsDuplicateAndPreapprovalImports(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	handler, err := buildHandler("http://127.0.0.1:8080", "secret")
	if err != nil {
		t.Fatal(err)
	}
	for _, document := range []string{`{"version":1,"desired_state":{"show-extensions":true,"show-extensions":false}}`, `{"version":1,"desired_state":{},"pre_approved":["System"]}`} {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/config/preview", strings.NewReader(`{"mode":"merge","document":`+document+`}`))
		req.Header.Set(csrfHeader, "secret")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != 409 {
			t.Fatalf("accepted invalid document: %s", w.Body.String())
		}
	}
}
