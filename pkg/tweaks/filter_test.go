package tweaks

import (
	"errors"
	"testing"
)

func TestFilterAndPreferenceTargets(t *testing.T) {
	platform := Platform{OS: "darwin", Version: "15", Architecture: "amd64"}
	f := Filter{Search: "showHIDDEN", Category: "system", Risk: "low", Availability: "available", Restart: "dock", Tested: "none"}
	if !f.Matches(registered(t, "dock-dim-hidden"), platform) || f.Matches(registered(t, "dock-left"), platform) {
		t.Fatal("filter mismatch")
	}
	if !(Filter{Tested: "15"}).Matches(registered(t, "show-library"), platform) {
		t.Fatal("version prefix")
	}
	for _, tw := range Registry {
		if MetadataFor(tw).Rollback == "" {
			t.Fatal(tw.ID())
		}
		d, ok := Unwrap(tw).(*DefaultsTweak)
		if !ok || MetadataFor(tw).Retired {
			continue
		}
		args, err := d.writeArgs()
		if err != nil {
			t.Fatal(err)
		}
		if len(ReceiptOwners(d.ReceiptIDs()[0])) != 1 {
			t.Fatalf("overlap: %s", tw.ID())
		}
		installRunner(t, &recordingRunner{output: args[len(args)-1]})
		if !d.Probe().Applied {
			t.Fatalf("target mismatch for %s", tw.ID())
		}
	}
}
func TestSwitchReadErrorsAndReceipts(t *testing.T) {
	for _, id := range []string{"wifi-power", "mute-chime", "firewall-stealth"} {
		sw := Unwrap(registered(t, id)).(*switchTweak)
		installRunner(t, &recordingRunner{err: errors.New("permission denied")})
		if p := sw.Probe(); p.State != ProbePermissionDenied {
			t.Fatalf("%s: %+v", id, p)
		}
		if ValidateCommandReceipt(sw, "unexpected") == nil {
			t.Fatal(id)
		}
	}
	for out, state := range map[string]ProbeState{"Firewall stealth mode is off": ProbeOff, "Firewall stealth mode is on": ProbeApplied, "Firewall stealth mode is enabled": ProbeApplied, "Firewall stealth mode is disabled": ProbeOff, "unrecognized": ProbeError} {
		installRunner(t, &recordingRunner{output: out})
		if p := Unwrap(registered(t, "firewall-stealth")).Probe(); p.State != state {
			t.Fatalf("%s: %+v", out, p)
		}
	}
}

func TestManagedRestoresRejectBadReceipts(t *testing.T) {
	for id, bad := range map[string]string{"google-dns": "not an IP", "low-power-mode": "AC Power:\n lowpowermode 3", "tm-no-throttle": "2", "verbose-boot": "read failed", "cli-plistbuddy": "__NON_SYMLINK__"} {
		if ValidateCommandReceipt(registered(t, id), bad) == nil {
			t.Errorf("accepted invalid receipt for %s", id)
		}
	}
	m := Unwrap(registered(t, "low-power-mode")).(*managedCommand)
	cmds, err := m.commands("Battery Power:\n lowpowermode 1\nAC Power:\n lowpowermode 0", true)
	if err != nil || len(cmds) != 2 || cmds[0][3] != "0" || cmds[1][3] != "1" {
		t.Fatalf("%v %v", cmds, err)
	}
}
func TestWifiRollback(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	r := &queueRunner{}
	for _, state := range []string{"Off", "On", "Off"} {
		if state == "On" || len(r.outputs) > 0 {
			r.outputs = append(r.outputs, "Hardware Port: Wi-Fi\nDevice: en2", "")
		}
		r.outputs = append(r.outputs, "Hardware Port: Wi-Fi\nDevice: en2", "Wi-Fi Power (en2): "+state)
	}
	installRunner(t, r)
	sw := Unwrap(registered(t, "wifi-power"))
	if err := sw.Apply(); err != nil {
		t.Fatal(err)
	}
	if err := sw.Revert(); err != nil {
		t.Fatal(err)
	}
	if r.calls[3][3] != "on" || r.calls[7][3] != "off" {
		t.Fatal(r.calls)
	}
	if err := sw.Revert(); err == nil {
		t.Fatal("reverted without receipt")
	}
}

func TestReadOnlyIndexAndDeniedNetwork(t *testing.T) {
	for _, tc := range []struct {
		id, out string
		state   ProbeState
	}{
		{"disable-spotlight", "/:\n Index is read-only.", ProbeUnsupported},
		{"wifi-power", "AuthorizationCreate() failed: -60008", ProbePermissionDenied},
		{"google-dns", "AuthorizationCreate() failed: -60008", ProbePermissionDenied},
	} {
		installRunner(t, &recordingRunner{output: tc.out})
		if p := Unwrap(registered(t, tc.id)).Probe(); p.State != tc.state {
			t.Fatalf("%s: %+v", tc.id, p)
		}
	}
}
