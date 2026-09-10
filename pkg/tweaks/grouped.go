package tweaks

import (
	"ads-systweak/pkg/backup"
	"context"
	"errors"
	"fmt"
)

// DefaultsGroup checks every component and captures all originals before writing.
// A failed restore retains remaining receipts and can be retried.
type DefaultsGroup struct {
	*DefaultsTweak
	parts []*DefaultsTweak
}

func newTrackpadGroup(id, name, key string, tap bool) *DefaultsGroup {
	first := NewDefaultsTweak(id, name, "Updates internal and Bluetooth trackpad preferences together. Sign out/in if needed; requires trackpad hardware.", CategorySystem, RiskLow, "com.apple.AppleMultitouchTrackpad", key, "bool", true, "")
	parts := []*DefaultsTweak{first, NewDefaultsTweak(id, name, first.desc, CategorySystem, RiskLow, "com.apple.driver.AppleBluetoothMultitouch.trackpad", key, "bool", true, "")}
	if tap {
		parts = append(parts, ForCurrentHost(NewDefaultsTweak(id, name, first.desc, CategorySystem, RiskLow, "NSGlobalDomain", "com.apple.mouse.tapBehavior", "int", 1, "")), NewDefaultsTweak(id, name, first.desc, CategorySystem, RiskLow, "NSGlobalDomain", "com.apple.mouse.tapBehavior", "int", 1, ""))
	}
	return &DefaultsGroup{first, parts}
}
func (g *DefaultsGroup) Probe() ProbeResult { return g.ProbeContext(context.Background()) }
func (g *DefaultsGroup) ProbeContext(ctx context.Context) ProbeResult {
	applied := true
	for _, part := range g.parts {
		p := part.ProbeContext(ctx)
		if p.State != ProbeApplied && p.State != ProbeOff {
			return p
		}
		applied = applied && p.Applied
	}
	return appliedProbe(applied)
}
func (g *DefaultsGroup) IsApplied() (bool, error) { p := g.Probe(); return p.Applied, p.Err }
func (g *DefaultsGroup) Apply() error {
	if !DryRun {
		for _, part := range g.parts {
			if err := part.save(); err != nil {
				return err
			}
		}
	}
	for _, part := range g.parts {
		if err := part.Apply(); err != nil {
			return err
		}
	}
	return nil
}
func (g *DefaultsGroup) Revert() error {
	if DryRun {
		fmt.Printf("[DRY RUN] Restore preference group %s\n", g.id)
		return nil
	}
	restored := false
	var failures []error
	for _, part := range g.parts {
		err := part.restore()
		if errors.Is(err, backup.ErrNoBackup) {
			continue
		}
		if err != nil {
			failures = append(failures, err)
		} else {
			restored = true
		}
	}
	if len(failures) > 0 {
		return errors.Join(failures...)
	}
	if !restored {
		return backup.ErrNoBackup
	}
	return nil
}
