package tweaks

import (
	"ads-systweak/pkg/execx"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// Use only disposable plist paths. Changing HOME alone does not isolate cfprefsd.
func TestDisposableDefaultsRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, tc := range []struct {
		kind     string
		value    any
		original string
	}{
		{"bool", true, "0"}, {"int", 96, "17"}, {"float", 0.2, "0.5"}, {"string", "left", "  right  "},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			domain := filepath.Join(t.TempDir(), "testprefs")
			d := NewDefaultsTweak("test", "test", "test", CategoryOther, RiskLow, domain, "Setting", tc.kind, tc.value, "")
			for _, exists := range []bool{false, true} {
				if exists {
					input := tc.original
					if tc.kind == "bool" {
						input = "false"
					}
					if _, err := RunCommand("/usr/bin/defaults", "write", domain, d.key, "-"+tc.kind, input); err != nil {
						t.Fatal(err)
					}
				}
				if p := d.Probe(); p.State != ProbeOff {
					t.Fatalf("before: %+v", p)
				}
				if err := d.Apply(); err != nil {
					t.Fatal(err)
				}
				if p := d.Probe(); !p.Applied {
					t.Fatalf("after: %+v", p)
				}
				if err := d.Revert(); err != nil {
					t.Fatal(err)
				}
				got, err := (execx.OSRunner{}).RunRaw(context.Background(), "/usr/bin/defaults", "read", domain, d.key)
				if exists && (err != nil || got != tc.original+"\n") {
					t.Fatalf("restored %q: %v", got, err)
				}
				if !exists && (err == nil || !strings.Contains(err.Error(), "does not exist")) {
					t.Fatalf("expected missing key: %q %v", got, err)
				}
			}
		})
	}
}
