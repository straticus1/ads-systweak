package tweaks

import (
	"context"
	"errors"
)

// PlanAction is the operation required to reach desired state.
type PlanAction string

const (
	PlanApply   PlanAction = "apply"
	PlanRevert  PlanAction = "revert"
	PlanBlocked PlanAction = "blocked"
)

// PlanItem is one required or blocked change.
type PlanItem struct {
	Tweak   Tweak
	Desired bool
	Probe   ProbeResult
	Action  PlanAction
}

// BuildPlan compares desired state with observed state and retains blocked probes.
func BuildPlan(registry []Tweak, desired map[string]bool) []PlanItem {
	plan, _ := BuildPlanContext(context.Background(), registry, desired, nil)
	return plan
}

// BuildPlanContext reports completed probes and discards incomplete plans on cancellation.
func BuildPlanContext(ctx context.Context, registry []Tweak, desired map[string]bool, progress func(int, int)) ([]PlanItem, error) {
	var plan []PlanItem
	total, completed := 0, 0
	for _, tw := range registry {
		if _, ok := desired[tw.ID()]; ok {
			total++
		}
	}
	if progress != nil {
		progress(0, total)
	}
	for _, tweak := range registry {
		want, configured := desired[tweak.ID()]
		if !configured {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		probe := ProbeContext(ctx, tweak)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		completed++
		if progress != nil {
			progress(completed, total)
		}
		if want && (tweak.ID() == "google-dns" || tweak.ID() == "cloudflare-dns") && desired["google-dns"] && desired["cloudflare-dns"] {
			probe = ProbeResult{State: ProbeError, Err: errors.New("choose only one Wi-Fi DNS provider")}
		}
		if want && MetadataFor(tweak).OneShot {
			probe = ProbeResult{State: ProbeError, Err: errors.New("remove this one-shot action from staged state and run it individually")}
		}
		if probe.State != ProbeApplied && probe.State != ProbeOff {
			plan = append(plan, PlanItem{Tweak: tweak, Desired: want, Probe: probe, Action: PlanBlocked})
			continue
		}
		if want == probe.Applied {
			continue
		}
		action := PlanApply
		if !want {
			action = PlanRevert
		}
		plan = append(plan, PlanItem{Tweak: tweak, Desired: want, Probe: probe, Action: action})
	}
	return plan, ctx.Err()
}
