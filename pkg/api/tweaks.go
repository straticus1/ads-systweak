package api

import (
	"context"
	"encoding/json"
	"net/http"

	"ads-systweak/pkg/tweaks"
)

type TweakInfo struct {
	Remediation   string               `json:"remediation,omitempty"`
	LastTested    string               `json:"lastTested"`
	Available     bool                 `json:"available"`
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Category      tweaks.TweakCategory `json:"category"`
	RiskLevel     tweaks.RiskLevel     `json:"riskLevel"`
	Metadata      tweaks.Metadata      `json:"metadata"`
	Compatibility string               `json:"compatibility"`
	Applied       bool                 `json:"applied"`
	State         tweaks.ProbeState    `json:"state"`
	Error         string               `json:"error,omitempty"`
}

func handleGetTweaks(w http.ResponseWriter, r *http.Request) {
	writeTweakList(r.Context(), w, tweaks.VisibleTweaks(tweaks.Registry, false))
}

func handleGetDangerousTweaks(w http.ResponseWriter, r *http.Request) {
	writeTweakList(r.Context(), w, tweaks.DangerousTweaks(tweaks.Registry))
}

func writeTweakList(ctx context.Context, w http.ResponseWriter, registry []tweaks.Tweak) {
	list := make([]TweakInfo, 0, len(registry))
	platform, platformErr := tweaks.CurrentPlatform()
	for _, tw := range registry {
		if ctx.Err() != nil {
			return
		}
		probe := tweaks.ProbeContext(ctx, tw)
		errorText := ""
		if probe.Err != nil {
			errorText = probe.Err.Error()
		}
		compatibility := tweaks.CompatibilityLabel(tw, platform)
		if platformErr != nil {
			compatibility = "Unsupported: " + platformErr.Error()
		}
		list = append(list, TweakInfo{
			Metadata:    tweaks.MetadataFor(tw),
			Remediation: tweaks.Remediation(probe.State), LastTested: tweaks.MetadataFor(tw).LastTested(), Available: platformErr == nil && tweaks.MetadataFor(tw).Check(platform) == nil,
			Compatibility: compatibility,
			ID:            tw.ID(),
			Name:          tw.Name(),
			Description:   tw.Description(),
			Category:      tw.Category(),
			RiskLevel:     tw.RiskLevel(),
			Applied:       probe.Applied,
			State:         probe.State,
			Error:         errorText,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func handleApplyTweak(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	for _, tw := range tweaks.Registry {
		if tw.ID() == id {
			probe := tweaks.ProbeContext(r.Context(), tw)
			if probe.State != tweaks.ProbeApplied && probe.State != tweaks.ProbeOff {
				http.Error(w, "Cannot mutate tweak with state "+string(probe.State)+": "+probeError(probe), http.StatusConflict)
				return
			}
			err := tw.Apply()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeTweakList(r.Context(), w, []tweaks.Tweak{tw})
			return
		}
	}
	http.Error(w, "Tweak not found", http.StatusNotFound)
}

func handleRevertTweak(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	for _, tw := range tweaks.Registry {
		if tw.ID() == id {
			probe := tweaks.ProbeContext(r.Context(), tw)
			if probe.State != tweaks.ProbeApplied && probe.State != tweaks.ProbeOff {
				http.Error(w, "Cannot mutate tweak with state "+string(probe.State)+": "+probeError(probe), http.StatusConflict)
				return
			}
			err := tw.Revert()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeTweakList(r.Context(), w, []tweaks.Tweak{tw})
			return
		}
	}
	http.Error(w, "Tweak not found", http.StatusNotFound)
}

func probeError(probe tweaks.ProbeResult) string {
	if probe.Err == nil {
		return "state could not be determined"
	}
	return probe.Err.Error()
}
