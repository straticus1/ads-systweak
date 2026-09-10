package recovery

import (
	"ads-systweak/pkg/backup"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func receiptFixture(t *testing.T, dir string, value string) string {
	t.Helper()
	id := backup.DefaultsReceiptID("", "com.example.fixture", "value")
	data, _ := json.Marshal(backup.BackupEntry{Domain: "com.example.fixture", Key: "value", Value: value, Exists: true, Type: backup.TypeString})
	if err := os.WriteFile(filepath.Join(dir, id), data, 0600); err != nil {
		t.Fatal(err)
	}
	return id
}
func testService(dir string, restore func(backup.Receipt) error) *ReceiptService {
	return &ReceiptService{Dir: dir, Platform: tweaks.Platform{OS: "darwin", Version: "15.7.4", Architecture: "amd64"}, RestoreDefaults: restore}
}
func TestReceiptListingRedactsAndExportSelects(t *testing.T) {
	dir := t.TempDir()
	id := receiptFixture(t, dir, "PRIVATE-ORIGINAL")
	s := testService(dir, nil)
	items, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(items)
	if strings.Contains(string(data), "PRIVATE-ORIGINAL") {
		t.Fatal("list leaked value")
	}
	exported, err := s.Export([]string{id})
	if err != nil || !strings.Contains(string(exported), "PRIVATE-ORIGINAL") {
		t.Fatalf("export: %s %v", exported, err)
	}
	if _, err = s.Export([]string{"../outside.json"}); err == nil {
		t.Fatal("traversal accepted")
	}
}
func TestRestoreRequiresCurrentPreviewAndHighRiskApproval(t *testing.T) {
	dir := t.TempDir()
	id := receiptFixture(t, dir, "first")
	calls := 0
	s := testService(dir, func(backup.Receipt) error { calls++; return nil })
	plan, err := s.Preview([]string{id})
	if err != nil {
		t.Fatal(err)
	}
	selection := Selection{IDs: []string{id}, Revision: plan.Revision}
	if _, err = s.Execute(context.Background(), selection, false, false, nil); err == nil {
		t.Fatal("unknown preference restored without high-risk acknowledgement")
	}
	if calls != 0 {
		t.Fatal("unexpected mutation")
	}
	receiptFixture(t, dir, "changed")
	if _, err = s.Execute(context.Background(), selection, true, false, nil); err == nil {
		t.Fatal("stale plan accepted")
	}
	if calls != 0 {
		t.Fatal("stale plan mutated")
	}
	plan, _ = s.Preview([]string{id})
	selection.Revision = plan.Revision
	outcomes, err := s.Execute(context.Background(), selection, true, true, nil)
	if err != nil || outcomes[0].Status != "dry_run" || calls != 0 {
		t.Fatalf("dry run mutated: %v %v", outcomes, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = s.Execute(ctx, selection, true, false, nil); err == nil || calls != 0 {
		t.Fatal("cancellation ignored")
	}
	outcomes, err = s.Execute(context.Background(), selection, true, false, nil)
	if err != nil || calls != 1 || outcomes[0].Status != "restored" {
		t.Fatalf("restore: %v %v", outcomes, err)
	}
}
func TestPortableConfigValidationAndDiff(t *testing.T) {
	for _, document := range []string{`{"version":1,"desired_state":{"show-extensions":null}}`, `{"version":1,"desired_state":{"show-extensions":true,"show-extensions":false}}`, `{"version":1,"version":1,"desired_state":{}}`, `{"version":1,"desired_state":{"unknown":true}}`, `{"version":1,"desired_state":{},"pre_approved":["System"]}`} {
		if _, err := DecodeConfig([]byte(document)); err == nil {
			t.Fatalf("accepted %s", document)
		}
	}
	cfg := &state.Config{DesiredState: map[string]bool{"show-extensions": false, "path-bar": true}, PreApproved: []string{"secret-approval"}}
	doc := []byte(`{"version":1,"desired_state":{"show-extensions":true}}`)
	host := tweaks.Platform{OS: "darwin", Version: "15.7.4", Architecture: "amd64"}
	merge, next, err := PreviewConfig(cfg, doc, "merge", host)
	if err != nil || len(merge.Changes) != 1 || !next.DesiredState["path-bar"] {
		t.Fatalf("merge: %+v %v", merge, err)
	}
	replace, next, err := PreviewConfig(cfg, doc, "replace", host)
	if err != nil || len(replace.Changes) != 2 || len(next.DesiredState) != 1 {
		t.Fatalf("replace: %+v %v", replace, err)
	}
	data, _ := ExportConfig(cfg)
	if strings.Contains(string(data), "secret-approval") || strings.Contains(string(data), "pre_approved") {
		t.Fatal("export leaked approvals")
	}
	cfg.DesiredState["path-bar"] = false
	changed, _, _ := PreviewConfig(cfg, doc, "merge", host)
	if merge.Revision == changed.Revision {
		t.Fatal("concurrent config change not detected")
	}
}
func TestImportDoesNotApplyAndRejectsStaleConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := &state.Config{DesiredState: map[string]bool{}}
	if err := state.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	doc := []byte(`{"version":1,"desired_state":{"show-extensions":true}}`)
	host, err := tweaks.CurrentPlatform()
	if err != nil {
		t.Skip(err)
	}
	plan, _, err := PreviewConfig(cfg, doc, "merge", host)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ImportConfig(doc, "merge", plan.Revision, true); err != nil {
		t.Fatal(err)
	}
	current, _ := state.LoadConfig()
	if len(current.DesiredState) != 0 {
		t.Fatal("dry run saved")
	}
	cfg.DesiredState["path-bar"] = true
	_ = state.SaveConfig(cfg)
	if _, err = ImportConfig(doc, "merge", plan.Revision, false); err == nil {
		t.Fatal("stale import accepted")
	}
	plan, _, _ = PreviewConfig(cfg, doc, "merge", host)
	if _, err = ImportConfig(doc, "merge", plan.Revision, false); err != nil {
		t.Fatal(err)
	}
	current, _ = state.LoadConfig()
	if !current.DesiredState["show-extensions"] {
		t.Fatal("import did not stage")
	}
}

func TestStopAfterCurrentRestoreKeepsRemainingReceipts(t *testing.T) {
	dir := t.TempDir()
	first := receiptFixture(t, dir, "first")
	second := backup.DefaultsReceiptID("", "com.example.fixture", "another")
	raw, _ := json.Marshal(backup.BackupEntry{Domain: "com.example.fixture", Key: "another", Exists: false})
	if err := os.WriteFile(filepath.Join(dir, second), raw, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	s := testService(dir, func(r backup.Receipt) error { calls++; cancel(); return os.Remove(filepath.Join(dir, r.ID)) })
	plan, err := s.Preview([]string{first, second})
	if err != nil {
		t.Fatal(err)
	}
	outcomes, err := s.Execute(ctx, Selection{IDs: []string{first, second}, Revision: plan.Revision}, true, false, nil)
	if err != context.Canceled || calls != 1 || len(outcomes) != 1 || outcomes[0].Status != "restored" {
		t.Fatalf("stop: %v %v calls=%d", outcomes, err, calls)
	}
	remaining := first
	if outcomes[0].ID == first {
		remaining = second
	}
	if _, err = os.Stat(filepath.Join(dir, remaining)); err != nil {
		t.Fatal("unattempted receipt lost")
	}
}
