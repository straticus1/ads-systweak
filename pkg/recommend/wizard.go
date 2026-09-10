// Package recommend creates explainable, read-only recommendations from a small
// curated set of reversible low-risk preferences. It does not score Mac health.
package recommend

import (
	"ads-systweak/pkg/tweaks"
	"context"
	"fmt"
	"strings"
)

type Profile struct {
	UserType      string `json:"userType"`
	Priority      string `json:"priority"`
	Trackpad      bool   `json:"trackpad"`
	NetworkShares bool   `json:"networkShares"`
}

func (p Profile) Validate() error {
	if !contains([]string{"general", "developer", "creative", "office"}, p.UserType) {
		return fmt.Errorf("choose a valid user type")
	}
	if !contains([]string{"navigation", "responsiveness", "focus"}, p.Priority) {
		return fmt.Errorf("choose a valid priority")
	}
	return nil
}
func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

type Candidate struct {
	Tweak  tweaks.Tweak
	Reason string
}
type Finding struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Reason        string            `json:"reason"`
	State         tweaks.ProbeState `json:"state"`
	Recommended   bool              `json:"recommended"`
	Error         string            `json:"error,omitempty"`
	Compatibility string            `json:"compatibility"`
	Restart       string            `json:"restart"`
}
type Event struct {
	Type      string   `json:"type"`
	Completed int      `json:"completed"`
	Total     int      `json:"total"`
	Finding   *Finding `json:"finding,omitempty"`
}

func Candidates(p Profile, registry []tweaks.Tweak) ([]Candidate, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	reasons := map[string][]string{}
	add := func(reason string, ids ...string) {
		for _, id := range ids {
			reasons[id] = append(reasons[id], reason)
		}
	}
	add("Makes file names and folder locations easier to identify.", "show-extensions", "path-bar")
	switch p.UserType {
	case "developer":
		add("Makes code-oriented navigation and text editing more predictable.", "show-hidden-files", "finder-search-current", "finder-posix-title", "textedit-plain", "disable-smart-quotes", "disable-smart-dashes")
	case "creative":
		add("Reduces friction when capturing and organizing reference images.", "screenshot-no-thumbnail", "screenshot-remember-selection", "finder-auto-size-columns", "finder-folders-first")
	case "office":
		add("Keeps common navigation controls visible and documents on local disk by default.", "always-show-scrollbars", "keyboard-all-controls", "save-panel-expanded", "save-to-disk")
	case "general":
		add("Makes Finder easier to browse.", "status-bar", "finder-folders-first")
	}
	switch p.Priority {
	case "navigation":
		add("Keeps folder search and desktop navigation predictable.", "finder-search-current", "finder-folders-first", "spaces-stable-order", "keyboard-all-controls")
	case "responsiveness":
		add("Reduces interface delays and animation; this is not a CPU or disk speedup.", "dock-nodly", "dock-fastanim", "dock-no-launch-animation", "screenshot-no-thumbnail")
	case "focus":
		add("Reduces interface clutter and accidental window movement.", "dock-show-recent", "dock-minimize-to-app", "desktop-no-click-reveal", "spaces-stable-order")
	}
	if p.Trackpad {
		add("You said this Mac uses a trackpad; tap-to-click may simplify pointer input.", "trackpad-tap-click")
	}
	if p.NetworkShares {
		add("You use network shares; suppressing Finder metadata avoids writing .DS_Store files there.", "ds-store-network")
	}
	result := []Candidate{}
	for _, tw := range registry {
		reason := reasons[tw.ID()]
		if len(reason) == 0 || tw.RiskLevel() != tweaks.RiskLow {
			continue
		}
		// Restrict recommendations to implementations with typed preference receipts.
		switch tweaks.Unwrap(tw).(type) {
		case *tweaks.DefaultsTweak, *tweaks.DefaultsGroup:
		default:
			continue
		}
		if tweaks.MetadataFor(tw).Retired {
			continue
		}
		result = append(result, Candidate{tw, strings.Join(reason, " ")})
	}
	return result, nil
}
func Scan(ctx context.Context, p Profile, registry []tweaks.Tweak, host tweaks.Platform, emit func(Event) error) error {
	return scan(ctx, p, registry, host, emit, tweaks.ProbeContext)
}

func scan(ctx context.Context, p Profile, registry []tweaks.Tweak, host tweaks.Platform, emit func(Event) error, probeState func(context.Context, tweaks.Tweak) tweaks.ProbeResult) error {
	candidates, err := Candidates(p, registry)
	if err != nil {
		return err
	}
	if err := emit(Event{Type: "progress", Total: len(candidates)}); err != nil {
		return err
	}
	for i, c := range candidates {
		if err := ctx.Err(); err != nil {
			return err
		}
		probe := probeState(ctx, c.Tweak)
		if err := ctx.Err(); err != nil {
			return err
		}
		m := tweaks.MetadataFor(c.Tweak)
		f := Finding{ID: c.Tweak.ID(), Name: c.Tweak.Name(), Reason: c.Reason, State: probe.State, Recommended: probe.State == tweaks.ProbeOff && probe.Err == nil, Compatibility: tweaks.CompatibilityLabel(c.Tweak, host), Restart: m.Restart}
		if probe.Err != nil {
			f.Error = probe.Err.Error()
		}
		if err := emit(Event{Type: "progress", Completed: i + 1, Total: len(candidates), Finding: &f}); err != nil {
			return err
		}
	}
	return emit(Event{Type: "complete", Completed: len(candidates), Total: len(candidates)})
}

// ValidateSelection rechecks current state; forged, duplicate, stale or dangerous
// IDs never become staged changes through the wizard.
func ValidateSelection(ctx context.Context, p Profile, ids []string, registry []tweaks.Tweak) error {
	return validateSelection(ctx, p, ids, registry, tweaks.ProbeContext)
}

func validateSelection(ctx context.Context, p Profile, ids []string, registry []tweaks.Tweak, probeState func(context.Context, tweaks.Tweak) tweaks.ProbeResult) error {
	if len(ids) == 0 || len(ids) > 32 {
		return fmt.Errorf("select between 1 and 32 recommendations")
	}
	candidates, err := Candidates(p, registry)
	if err != nil {
		return err
	}
	allowed := map[string]tweaks.Tweak{}
	for _, c := range candidates {
		allowed[c.Tweak.ID()] = c.Tweak
	}
	seen := map[string]bool{}
	for _, id := range ids {
		tw, ok := allowed[id]
		if !ok || seen[id] {
			return fmt.Errorf("invalid recommendation %q", id)
		}
		seen[id] = true
		if err := ctx.Err(); err != nil {
			return err
		}
		probe := probeState(ctx, tw)
		if probe.State != tweaks.ProbeOff || probe.Err != nil {
			return fmt.Errorf("recommendation %s changed or cannot be checked; scan again", id)
		}
	}
	return ctx.Err()
}
