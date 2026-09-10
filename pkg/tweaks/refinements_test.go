package tweaks

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"ads-systweak/pkg/backup"
	"ads-systweak/pkg/execx"
)

type recordedCommand struct {
	name string
	args []string
}

type recordingRunner struct {
	commands []recordedCommand
	output   string
	err      error
}

func (r *recordingRunner) Run(_ context.Context, name string, args ...string) (string, error) {
	r.commands = append(r.commands, recordedCommand{name, append([]string(nil), args...)})
	return r.output, r.err
}

func installRunner(t *testing.T, r execx.Runner) {
	t.Helper()
	old := commandRunner
	commandRunner = r
	t.Cleanup(func() { commandRunner = old })
}

func stubPreferenceReceipts(t *testing.T) {
	t.Helper()
	save, restore := saveDefaultsBackup, restoreDefaultsBackup
	saveDefaultsBackup = func(string, string) error { return nil }
	restoreDefaultsBackup = func(string, string) error { return nil }
	t.Cleanup(func() { saveDefaultsBackup, restoreDefaultsBackup = save, restore })
}

func TestDefaultsNumericProbes(t *testing.T) {
	for _, tc := range []struct {
		kind   string
		target any
		output string
		state  ProbeState
	}{
		{"float", 0.2, "0.2000000029802322", ProbeApplied},
		{"float", 0.1, "1e-1", ProbeApplied},
		{"float", 0.0, "0.000000", ProbeApplied},
		{"float", 0.2, "0.21", ProbeOff},
		{"float", 0.2, "NaN", ProbeError},
		{"float", 0.2, "+Inf", ProbeError},
		{"float", 0.2, "garbage", ProbeError},
		{"int", 2, "02", ProbeApplied},
		{"int", 2, "3", ProbeOff},
		{"int", 2, "2.5", ProbeError},
	} {
		t.Run(tc.kind+tc.output, func(t *testing.T) {
			installRunner(t, &recordingRunner{output: tc.output})
			d := NewDefaultsTweak("test", "Test", "Test", CategoryOther, RiskLow, "test", "key", tc.kind, tc.target, "")
			if p := d.Probe(); p.State != tc.state {
				t.Fatalf("Probe = %#v, want %s", p, tc.state)
			}
		})
	}
}

func TestDefaultsApplyPassesLiteralArguments(t *testing.T) {
	stubPreferenceReceipts(t)
	r := &recordingRunner{}
	installRunner(t, r)
	value := "quotes \" ' ; $(touch unwanted) `echo nope`"
	d := NewDefaultsTweak("test", "Test", "Test", CategoryOther, RiskLow, "com.example", "key with spaces", "string", value, "Google Chrome")
	if err := d.Apply(); err != nil {
		t.Fatal(err)
	}
	want := []recordedCommand{
		{"/usr/bin/defaults", []string{"write", "com.example", "key with spaces", "-string", value}},
		{"/usr/bin/killall", []string{"Google Chrome"}},
	}
	if !reflect.DeepEqual(r.commands, want) {
		t.Fatalf("commands = %#v", r.commands)
	}
}

func TestDefaultsRejectsInvalidTargetsBeforeBackup(t *testing.T) {
	old := saveDefaultsBackup
	saveDefaultsBackup = func(string, string) error { t.Fatal("unexpected backup"); return nil }
	t.Cleanup(func() { saveDefaultsBackup = old })
	for _, tc := range []struct {
		kind  string
		value any
	}{{"bogus", "x"}, {"bool", 1}, {"int", 1.5}, {"float", math.Inf(1)}, {"string", 1}} {
		d := NewDefaultsTweak("test", "Test", "Test", CategoryOther, RiskLow, "test", "key", tc.kind, tc.value, "")
		if err := d.Apply(); err == nil {
			t.Fatalf("accepted %#v", tc)
		}
	}
}

func TestDefaultsRevertWithoutReceiptDoesNotDelete(t *testing.T) {
	stubPreferenceReceipts(t)
	restoreDefaultsBackup = func(string, string) error { return backup.ErrNoBackup }
	r := &recordingRunner{}
	installRunner(t, r)
	d := NewDefaultsTweak("test", "Test", "Test", CategoryOther, RiskLow, "test", "key", "bool", true, "Finder")
	if err := d.Revert(); !errors.Is(err, backup.ErrNoBackup) {
		t.Fatalf("Revert = %v", err)
	}
	if len(r.commands) != 0 {
		t.Fatalf("unexpected mutation: %#v", r.commands)
	}
}

func TestMissingExecutableIsNotMissingPreference(t *testing.T) {
	p := classifyProbeError(&execx.CommandError{Name: "defaults", Err: errors.New("executable file not found in $PATH")}, true)
	if p.State != ProbeUnsupported {
		t.Fatalf("Probe = %#v", p)
	}
}

func TestRestartAbsentAppIsSuccessfulButOtherFailuresPropagate(t *testing.T) {
	for _, stderr := range []string{"No matching processes belonging to you were found", "Operation not permitted"} {
		t.Run(stderr, func(t *testing.T) {
			installRunner(t, &recordingRunner{err: &execx.CommandError{Stderr: stderr, Err: errors.New("exit status 1")}})
			err := RestartApp("Google Chrome")
			if (err == nil) != (stderr == "No matching processes belonging to you were found") {
				t.Fatalf("RestartApp = %v", err)
			}
		})
	}
}

func TestScreenshotLocationUsesExactPathAndReceipt(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	stubPreferenceReceipts(t)
	path := filepath.Join(home, "Pictures", "Screenshots")
	r := &recordingRunner{output: path + "-other"}
	installRunner(t, r)
	s := newScreenshotLocationTweak()
	if p := s.Probe(); p.State != ProbeOff {
		t.Fatalf("substring accepted: %#v", p)
	}
	r.output = path
	if p := s.Probe(); p.State != ProbeApplied {
		t.Fatalf("exact path rejected: %#v", p)
	}
	if err := s.Apply(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("directory: %v", err)
	}
	write := r.commands[2]
	if !reflect.DeepEqual(write.args, []string{"write", "com.apple.screencapture", "location", "-string", path}) {
		t.Fatalf("write = %#v", write)
	}
	restored := false
	restoreDefaultsBackup = func(domain, key string) error {
		restored = domain == "com.apple.screencapture" && key == "location"
		return nil
	}
	if err := s.Revert(); err != nil || !restored {
		t.Fatalf("restore = %v, called = %v", err, restored)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("rollback removed screenshot directory")
	}
}

func TestLibraryVisibilityFlagsAndRollback(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, tc := range []struct {
		output  string
		applied bool
	}{{"0", true}, {"2", true}, {"32768", false}, {"32770", false}} {
		r := &recordingRunner{output: tc.output}
		installRunner(t, r)
		p := newLibraryVisibilityTweak().Probe()
		if p.Err != nil || p.Applied != tc.applied {
			t.Fatalf("flags %s: %#v", tc.output, p)
		}
	}
	r := &recordingRunner{output: "32770"}
	installRunner(t, r)
	l := newLibraryVisibilityTweak()
	if err := l.Apply(); err != nil {
		t.Fatal(err)
	}
	if err := l.Revert(); err != nil {
		t.Fatal(err)
	}
	last := r.commands[len(r.commands)-1]
	if last.name != "/usr/bin/chflags" || last.args[0] != "hidden" {
		t.Fatalf("restore = %#v", last)
	}
	if err := l.Revert(); err == nil {
		t.Fatal("restored without receipt")
	}
}

func TestNewCatalogEntriesHaveValidTargetsAndRoundTrip(t *testing.T) {
	stubPreferenceReceipts(t)
	ids := []string{"finder-search-current", "finder-folders-first", "finder-posix-title", "finder-no-animations", "spring-loading", "spring-loading-delay", "dock-no-launch-animation", "spaces-stable-order", "keyboard-all-controls", "printer-auto-quit"}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			var d *DefaultsTweak
			for _, tw := range Registry {
				if tw.ID() == id {
					d, _ = Unwrap(tw).(*DefaultsTweak)
				}
			}
			if d == nil {
				t.Fatalf("missing defaults tweak %s", id)
			}
			args, err := d.writeArgs()
			if err != nil {
				t.Fatal(err)
			}
			r := &recordingRunner{output: args[len(args)-1]}
			installRunner(t, r)
			if err := d.Apply(); err != nil {
				t.Fatal(err)
			}
			if p := d.Probe(); p.State != ProbeApplied {
				t.Fatalf("probe = %#v", p)
			}
			if err := d.Revert(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRetiredTweaksBlockPlansAndExecution(t *testing.T) {
	r := &recordingRunner{}
	installRunner(t, r)
	for _, id := range []string{"safari-no-autoplay", "disable-sudden-motion"} {
		plan := BuildPlan(Registry, map[string]bool{id: true})
		if len(plan) != 1 || plan[0].Action != PlanBlocked {
			t.Fatalf("plan %s: %#v", id, plan)
		}
		if err := plan[0].Tweak.Apply(); err == nil {
			t.Fatal("retired apply accepted")
		}
		if err := plan[0].Tweak.Revert(); err == nil {
			t.Fatal("retired revert accepted")
		}
	}
	if len(r.commands) != 0 {
		t.Fatalf("executed retired tweak: %#v", r.commands)
	}
}

func TestCommandProbeRejectsUnexpectedOutput(t *testing.T) {
	installRunner(t, &recordingRunner{output: "unexpected diagnostic"})
	c := NewCommandTweak("test", "Test", "Test", CategoryOther, RiskLow, "test", "test", "test", false)
	if p := c.Probe(); p.State != ProbeError {
		t.Fatalf("Probe = %#v", p)
	}
}

// Exercise the real macOS tools only against disposable directories, never the
// user's Library. This catches incorrect executable paths and flag assumptions.
func TestLibraryVisibilityOnDarwin(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires macOS file flags")
	}
	for _, initialFlag := range []string{"hidden", "nohidden"} {
		t.Run(initialFlag, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			path, err := libraryPath()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(path, 0o700); err != nil {
				t.Fatal(err)
			}
			installRunner(t, execx.OSRunner{})
			if _, err := RunCommand("/usr/bin/chflags", initialFlag, path); err != nil {
				t.Fatal(err)
			}
			l := newLibraryVisibilityTweak()
			if err := l.Apply(); err != nil {
				t.Fatal(err)
			}
			if p := l.Probe(); p.Err != nil || !p.Applied {
				t.Fatalf("after apply: %#v", p)
			}
			if err := l.Revert(); err != nil {
				t.Fatal(err)
			}
			if p := l.Probe(); p.Err != nil || p.Applied != (initialFlag == "nohidden") {
				t.Fatalf("after revert: %#v", p)
			}
		})
	}
}
