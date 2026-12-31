package tweaks

import (
	"errors"
	"reflect"
	"testing"

	"ads-systweak/pkg/backup"
)

func registered(t *testing.T, id string) Tweak {
	t.Helper()
	for _, tw := range Registry {
		if tw.ID() == id {
			return tw
		}
	}
	t.Fatalf("missing %s", id)
	return nil
}
func hostVersion(t *testing.T, version, arch string) {
	t.Helper()
	old := currentPlatform
	currentPlatform = func() (Platform, error) { return Platform{OS: "darwin", Version: version, Architecture: arch}, nil }
	t.Cleanup(func() { currentPlatform = old })
}
func TestOSVersionParsingAndOrdering(t *testing.T) {
	for _, s := range []string{"", "26.beta", "26.1.2.3", "-1", "0", " 26", "26."} {
		if _, err := ParseOSVersion(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	for _, pair := range [][2]string{{"10.15.7", "11"}, {"15.7.4", "26"}, {"26.6.2", "26.10"}, {"26.6.2", "27"}} {
		a, _ := ParseOSVersion(pair[0])
		b, _ := ParseOSVersion(pair[1])
		if !a.less(b) {
			t.Errorf("%s should precede %s", pair[0], pair[1])
		}
	}
}
func TestCatalogVersionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		id, version, arch string
		allowed           bool
	}{
		{"launchpad-reset-grid", "15.7.4", "amd64", true}, {"launchpad-reset-grid", "26", "amd64", false},
		{"tiling-no-margins", "14.7", "arm64", false}, {"tiling-no-margins", "15", "arm64", true}, {"tiling-no-margins", "26.6.2", "arm64", true},
		{"stage-manager-enable", "12.7", "amd64", false}, {"stage-manager-enable", "13", "amd64", true},
		{"desktop-no-click-reveal", "13.7", "arm64", false}, {"desktop-no-click-reveal", "14", "arm64", true},
		{"disable-gatekeeper", "15", "amd64", false}, {"verbose-boot", "26", "arm64", false},
		{"battery-percent", "26.6.2", "arm64", true}, {"xcode-faster-build", "26", "arm64", false},
	} {
		m := MetadataFor(registered(t, tc.id))
		err := m.Check(Platform{OS: "darwin", Version: tc.version, Architecture: tc.arch})
		if (err == nil) != tc.allowed {
			t.Errorf("%s on %s/%s: %v", tc.id, tc.version, tc.arch, err)
		}
	}
}
func TestUnsupportedCatalogOperationsNeverExecute(t *testing.T) {
	hostVersion(t, "26.6.2", "arm64")
	r := &recordingRunner{}
	installRunner(t, r)
	for _, id := range []string{"launchpad-reset-grid", "disable-gatekeeper", "verbose-boot", "xcode-faster-build", "disable-captive"} {
		tw := registered(t, id)
		if p := tw.Probe(); p.State != ProbeUnsupported {
			t.Errorf("%s probe: %#v", id, p)
		}
		if err := tw.Apply(); err == nil {
			t.Errorf("%s applied", id)
		}
		if err := tw.Revert(); err == nil {
			t.Errorf("%s reverted", id)
		}
		plan := BuildPlan([]Tweak{tw}, map[string]bool{id: true})
		if len(plan) != 1 || plan[0].Action != PlanBlocked {
			t.Errorf("%s plan: %#v", id, plan)
		}
	}
	if len(r.commands) != 0 {
		t.Fatalf("commands executed: %#v", r.commands)
	}
}
func TestUnknownHostFailsClosed(t *testing.T) {
	old := currentPlatform
	t.Cleanup(func() { currentPlatform = old })
	for _, p := range []Platform{{OS: "linux", Version: "26", Architecture: "amd64"}, {OS: "darwin", Version: "", Architecture: "amd64"}} {
		currentPlatform = func() (Platform, error) { return p, nil }
		if err := registered(t, "show-hidden-files").Apply(); err == nil {
			t.Fatal("unknown host applied")
		}
	}
	currentPlatform = func() (Platform, error) { return Platform{}, errors.New("sw_vers failed") }
	if p := registered(t, "show-hidden-files").Probe(); p.State != ProbeUnsupported {
		t.Fatalf("probe %#v", p)
	}
}
func TestAllCatalogEntriesHaveVersionEvidence(t *testing.T) {
	for _, tw := range Registry {
		m := MetadataFor(tw)
		if len(m.Sources) == 0 || m.ReviewedOn == "" || m.Notes == "" || len(m.Versions) != 6 {
			t.Errorf("incomplete metadata for %s: %#v", tw.ID(), m)
		}
		for _, e := range m.Versions {
			if e.Status != "unsupported" && e.Status != "unverified" {
				t.Errorf("unsubstantiated UI test claim for %s", tw.ID())
			}
		}
	}
	for _, p := range Presets {
		for _, id := range p.TweakIDs {
			if MetadataFor(registered(t, id)).Retired {
				t.Errorf("preset %s includes retired %s", p.Name, id)
			}
		}
	}
}
func TestHostScopedBatteryArgumentsAndReceipt(t *testing.T) {
	d, ok := Unwrap(registered(t, "battery-percent")).(*DefaultsTweak)
	if !ok {
		t.Fatal("not defaults")
	}
	oldSave, oldRestore := saveHostBackup, restoreHostBackup
	defer func() { saveHostBackup, restoreHostBackup = oldSave, oldRestore }()
	saved, restored := false, false
	saveHostBackup = func(domain, key string) error {
		saved = domain == "com.apple.controlcenter" && key == "BatteryShowPercentage"
		return nil
	}
	restoreHostBackup = func(domain, key string) error {
		restored = domain == "com.apple.controlcenter" && key == "BatteryShowPercentage"
		return nil
	}
	r := &recordingRunner{output: "1"}
	installRunner(t, r)
	if err := d.Apply(); err != nil {
		t.Fatal(err)
	}
	if !saved || !reflect.DeepEqual(r.commands[0].args, []string{"-currentHost", "write", "com.apple.controlcenter", "BatteryShowPercentage", "-bool", "true"}) {
		t.Fatalf("write %#v", r.commands)
	}
	if p := d.Probe(); !p.Applied {
		t.Fatalf("probe %#v", p)
	}
	if err := d.Revert(); err != nil || !restored {
		t.Fatalf("restore %v", err)
	}
}
func TestTrackpadGroupPartialStateAndBackupFailure(t *testing.T) {
	g := newTrackpadGroup("test", "Test", "Clicking", true)
	oldSave, oldHost := saveDefaultsBackup, saveHostBackup
	defer func() { saveDefaultsBackup, saveHostBackup = oldSave, oldHost }()
	saveDefaultsBackup = func(string, string) error { return nil }
	saveHostBackup = func(string, string) error { return errors.New("backup failed") }
	r := &recordingRunner{}
	installRunner(t, r)
	if err := g.Apply(); err == nil {
		t.Fatal("applied after backup failure")
	}
	if len(r.commands) != 0 {
		t.Fatal("mutated before all receipts saved")
	}
}
func TestGroupRestoreRetriesRemainingReceipts(t *testing.T) {
	g := newTrackpadGroup("test", "Test", "TrackpadThreeFingerDrag", false)
	old := restoreDefaultsBackup
	defer func() { restoreDefaultsBackup = old }()
	calls := 0
	restoreDefaultsBackup = func(string, string) error {
		calls++
		if calls == 1 {
			return backup.ErrNoBackup
		}
		return nil
	}
	if err := g.Revert(); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls=%d", calls)
	}
}
func TestModernDefaultsTargetsAndProbe(t *testing.T) {
	count := 0
	for _, tw := range Registry {
		d, ok := Unwrap(tw).(*DefaultsTweak)
		if !ok {
			continue
		}
		if d.domain != "com.apple.WindowManager" && d.id != "screenshot-no-thumbnail" && d.id != "screenshot-remember-selection" && d.id != "finder-auto-size-columns" && d.id != "desktop-folders-first" && d.id != "always-show-scrollbars" {
			continue
		}
		count++
		args, err := d.writeArgs()
		if err != nil {
			t.Fatal(err)
		}
		installRunner(t, &recordingRunner{output: args[len(args)-1]})
		if p := d.Probe(); !p.Applied {
			t.Fatalf("%s probe %#v", d.id, p)
		}
	}
	if count != 17 {
		t.Fatalf("new tweaks=%d", count)
	}
}
func TestAuditedCommandProbes(t *testing.T) {
	for _, tc := range []struct {
		id, out string
		state   ProbeState
	}{
		{"cloudflare-dns", "1.1.1.1\n1.0.0.1", ProbeApplied}, {"cloudflare-dns", "1.1.1.1", ProbeOff}, {"google-dns", "8.8.8.8\n8.8.4.4", ProbeApplied}, {"google-dns", "Wi-Fi is not a recognized network service.", ProbeError},
		{"low-power-mode", "Battery Power:\n lowpowermode 1\nAC Power:\n lowpowermode 0", ProbeOff}, {"low-power-mode", "AC Power:\n sleep 1", ProbeUnsupported},
		{"tm-no-throttle", "0", ProbeApplied}, {"tm-no-throttle", "unexpected", ProbeError},
	} {
		installRunner(t, &recordingRunner{output: tc.out})
		if p := Unwrap(registered(t, tc.id)).Probe(); p.State != tc.state {
			t.Errorf("%s: %#v", tc.id, p)
		}
	}
}
