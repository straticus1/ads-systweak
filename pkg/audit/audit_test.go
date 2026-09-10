package audit

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRedactedPrivateLogAndFailureOutcomes(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	Enable()
	t.Cleanup(func() { enabled.Store(false) })
	secret := "password or /Users/private/path"
	err := Run("apply", secret, false, func() error { return errors.New(secret) })
	if err == nil {
		t.Fatal("lost failure")
	}
	p, _ := path()
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), secret) {
		t.Fatal("secret leaked")
	}
	info, _ := os.Stat(p)
	if info.Mode().Perm() != 0600 {
		t.Fatal("log not private")
	}
	events, err := Recent()
	if err != nil || len(events) != 2 || events[1].Outcome != "failed" {
		t.Fatalf("events: %+v %v", events, err)
	}
	called := false
	if err := Run("restore", "id", true, func() error { called = true; return nil }); err != nil || called {
		t.Fatal("dry run executed")
	}
}
func TestLogFailurePreventsMutation(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	Enable()
	t.Cleanup(func() { enabled.Store(false) })
	p, _ := path()
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	called := false
	err := Run("apply", "id", false, func() error { called = true; return nil })
	if err == nil || called {
		t.Fatal("mutation proceeded without intent record")
	}
}
