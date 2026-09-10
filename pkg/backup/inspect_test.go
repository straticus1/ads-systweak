package backup

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectionRejectsMismatchesSymlinksAndInvalidTypes(t *testing.T) {
	dir := t.TempDir()
	id := DefaultsReceiptID("", "domain", "key")
	for _, entry := range []BackupEntry{{Domain: "wrong", Key: "key"}, {Domain: "domain", Key: "key", Exists: true, Type: TypeInt, Value: "1; touch /tmp/no"}, {Domain: "domain", Key: "key", Scope: "invalid"}} {
		data, _ := json.Marshal(entry)
		_ = os.WriteFile(filepath.Join(dir, id), data, 0600)
		if _, err := ReadReceipt(dir, id); err == nil {
			t.Fatalf("accepted %+v", entry)
		}
	}
	_ = os.Remove(filepath.Join(dir, id))
	target := filepath.Join(t.TempDir(), "outside")
	_ = os.WriteFile(target, []byte(`{}`), 0600)
	if err := os.Symlink(target, filepath.Join(dir, id)); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadReceipt(dir, id); err == nil {
		t.Fatal("followed symlink")
	}
	items, err := Inspect(dir)
	if err != nil || len(items) != 1 || items[0].Valid {
		t.Fatalf("invalid receipt not reported: %+v %v", items, err)
	}
}

func TestInspectedRestoreWritesExactValueThenConsumes(t *testing.T) {
	dir := t.TempDir()
	id := DefaultsReceiptID("", "domain", "key")
	for _, entry := range []BackupEntry{{Domain: "domain", Key: "key", Exists: true, Type: TypeString, Value: "  exact saved value  "}, {Domain: "domain", Key: "key", Exists: false}} {
		data, _ := json.Marshal(entry)
		if err := os.WriteFile(filepath.Join(dir, id), data, 0600); err != nil {
			t.Fatal(err)
		}
		r, err := ReadReceipt(dir, id)
		if err != nil {
			t.Fatal(err)
		}
		client := &fakeDefaults{}
		if err = restoreInspectedReceipt(dir, r, client); err != nil {
			t.Fatal(err)
		}
		if entry.Exists {
			if len(client.writes) != 1 || client.writes[0].value != entry.Value {
				t.Fatal("saved value was altered")
			}
		} else if client.deleteCalls != 1 {
			t.Fatal("missing original was not deleted")
		}
		if _, err = os.Stat(filepath.Join(dir, id)); !os.IsNotExist(err) {
			t.Fatal("successful receipt not consumed")
		}
	}
}

type rawPreferenceRunner struct{}

func (rawPreferenceRunner) Run(context.Context, string, ...string) (string, error) {
	return "Type is string", nil
}
func (rawPreferenceRunner) RunRaw(context.Context, string, ...string) (string, error) {
	return "  original with a trailing newline\n\n", nil
}
func TestCapturePreservesStringWhitespace(t *testing.T) {
	value, kind, err := (commandDefaultsClient{runner: rawPreferenceRunner{}}).Read("domain", "key")
	if err != nil || kind != TypeString || value != "  original with a trailing newline\n" {
		t.Fatalf("capture changed original: %q %v", value, err)
	}
}
