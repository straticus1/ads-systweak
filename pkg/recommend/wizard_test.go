package recommend

import (
	"ads-systweak/pkg/tweaks"
	"context"
	"errors"
	"testing"
)

func TestProfilesOnlySelectReversibleLowRiskPreferences(t *testing.T) {
	for _, user := range []string{"general", "developer", "creative", "office"} {
		for _, priority := range []string{"navigation", "responsiveness", "focus"} {
			candidates, err := Candidates(Profile{UserType: user, Priority: priority, Trackpad: true, NetworkShares: true}, tweaks.Registry)
			if err != nil || len(candidates) < 4 {
				t.Fatalf("%s/%s: %v (%d candidates)", user, priority, err, len(candidates))
			}
			seen := map[string]bool{}
			for _, c := range candidates {
				if seen[c.Tweak.ID()] || c.Reason == "" || c.Tweak.RiskLevel() != tweaks.RiskLow {
					t.Fatalf("unsafe or duplicate candidate: %+v", c)
				}
				seen[c.Tweak.ID()] = true
				switch tweaks.Unwrap(c.Tweak).(type) {
				case *tweaks.DefaultsTweak, *tweaks.DefaultsGroup:
				default:
					t.Fatalf("unexpected implementation %T", c.Tweak)
				}
			}
		}
	}
	if _, err := Candidates(Profile{UserType: "root", Priority: "focus"}, tweaks.Registry); err == nil {
		t.Fatal("invalid profile accepted")
	}
}

func TestScanProgressUnknownStateAndCancellation(t *testing.T) {
	p := Profile{UserType: "general", Priority: "focus"}
	count := 0
	events := []Event{}
	probe := func(context.Context, tweaks.Tweak) tweaks.ProbeResult {
		count++
		if count == 1 {
			return tweaks.ProbeResult{State: tweaks.ProbeOff}
		}
		return tweaks.ProbeResult{State: tweaks.ProbeError, Err: errors.New("denied")}
	}
	err := scan(context.Background(), p, tweaks.Registry, tweaks.Platform{}, func(e Event) error { events = append(events, e); return nil }, probe)
	if err != nil || len(events) != count+2 || events[len(events)-1].Type != "complete" {
		t.Fatalf("incomplete stream: %v %+v", err, events)
	}
	for i, e := range events[1 : len(events)-1] {
		if e.Completed != i+1 || e.Finding.Recommended != (i == 0) {
			t.Fatalf("incorrect finding: %+v", e)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	count = 0
	err = scan(ctx, p, tweaks.Registry, tweaks.Platform{}, func(e Event) error {
		if e.Finding != nil {
			cancel()
		}
		if e.Type == "complete" {
			t.Fatal("canceled scan completed")
		}
		return nil
	}, probe)
	if !errors.Is(err, context.Canceled) || count != 1 {
		t.Fatalf("cancel: %v, probes %d", err, count)
	}
	want := errors.New("disconnected")
	err = scan(context.Background(), p, tweaks.Registry, tweaks.Platform{}, func(Event) error { return want }, probe)
	if !errors.Is(err, want) {
		t.Fatalf("lost stream failure: %v", err)
	}
}

func TestSelectionRejectsForgedDuplicateAndStaleIDs(t *testing.T) {
	p := Profile{UserType: "general", Priority: "focus"}
	off := func(context.Context, tweaks.Tweak) tweaks.ProbeResult {
		return tweaks.ProbeResult{State: tweaks.ProbeOff}
	}
	for _, ids := range [][]string{nil, {"gatekeeper"}, {"show-extensions", "show-extensions"}, {"does-not-exist"}} {
		if err := validateSelection(context.Background(), p, ids, tweaks.Registry, off); err == nil {
			t.Fatalf("accepted %v", ids)
		}
	}
	if err := validateSelection(context.Background(), p, []string{"show-extensions"}, tweaks.Registry, off); err != nil {
		t.Fatal(err)
	}
	on := func(context.Context, tweaks.Tweak) tweaks.ProbeResult {
		return tweaks.ProbeResult{State: tweaks.ProbeApplied, Applied: true}
	}
	if err := validateSelection(context.Background(), p, []string{"show-extensions"}, tweaks.Registry, on); err == nil {
		t.Fatal("stale selection accepted")
	}
}
