package recovery

import (
	"ads-systweak/pkg/audit"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
)

type PortableConfig struct {
	Version int             `json:"version"`
	Desired map[string]bool `json:"desired_state"`
}
type ConfigChange struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Before        *bool            `json:"before"`
	After         *bool            `json:"after"`
	Risk          tweaks.RiskLevel `json:"risk"`
	Compatibility string           `json:"compatibility"`
}
type ConfigPlan struct {
	Revision string         `json:"revision"`
	Changes  []ConfigChange `json:"changes"`
	Mode     string         `json:"mode"`
}

func knownTweaks() map[string]tweaks.Tweak {
	m := map[string]tweaks.Tweak{}
	for _, t := range tweaks.Registry {
		m[t.ID()] = t
	}
	return m
}
func ExportConfig(cfg *state.Config) ([]byte, error) {
	desired := map[string]bool{}
	known := knownTweaks()
	for id, value := range cfg.DesiredState {
		if _, ok := known[id]; ok {
			desired[id] = value
		}
	}
	return json.MarshalIndent(PortableConfig{1, desired}, "", "  ")
}

// DecodeConfig rejects unknown fields, duplicate keys, non-booleans, preapprovals
// and unknown tweak IDs, rather than silently discarding or coercing them.
func DecodeConfig(data []byte) (PortableConfig, error) {
	var result PortableConfig
	if len(data) > 65536 {
		return result, errors.New("config exceeds 64 KiB")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var object func() (map[string]json.RawMessage, error)
	object = func() (map[string]json.RawMessage, error) {
		token, err := dec.Token()
		if err != nil || token != json.Delim('{') {
			return nil, errors.New("expected JSON object")
		}
		m := map[string]json.RawMessage{}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			k, ok := key.(string)
			if !ok {
				return nil, errors.New("invalid object key")
			}
			if _, ok = m[k]; ok {
				return nil, errors.New("duplicate JSON key")
			}
			var value json.RawMessage
			if err = dec.Decode(&value); err != nil {
				return nil, err
			}
			m[k] = value
		}
		_, err = dec.Token()
		return m, err
	}
	top, err := object()
	if err != nil {
		return result, err
	}
	if _, err = dec.Token(); err != io.EOF {
		return result, errors.New("extra JSON data")
	}
	if len(top) != 2 || string(top["version"]) != "1" || top["desired_state"] == nil {
		return result, errors.New("expected version 1 and desired_state only; preapprovals cannot be imported")
	}
	dec = json.NewDecoder(bytes.NewReader(top["desired_state"]))
	values, err := object()
	if err != nil {
		return result, err
	}
	result = PortableConfig{Version: 1, Desired: map[string]bool{}}
	known := knownTweaks()
	for id, raw := range values {
		if _, ok := known[id]; !ok {
			return result, fmt.Errorf("unknown tweak ID %q", id)
		}
		if string(raw) != "true" && string(raw) != "false" {
			return result, errors.New("desired states must be true or false")
		}
		result.Desired[id] = string(raw) == "true"
	}
	return result, nil
}
func PreviewConfig(cfg *state.Config, document []byte, mode string, host tweaks.Platform) (ConfigPlan, *state.Config, error) {
	portable, err := DecodeConfig(document)
	if err != nil {
		return ConfigPlan{}, nil, err
	}
	if mode != "merge" && mode != "replace" {
		return ConfigPlan{}, nil, errors.New("choose merge or replace")
	}
	next := &state.Config{DesiredState: map[string]bool{}, PreApproved: append([]string(nil), cfg.PreApproved...)}
	if mode == "merge" {
		for id, v := range cfg.DesiredState {
			next.DesiredState[id] = v
		}
	}
	for id, v := range portable.Desired {
		next.DesiredState[id] = v
	}
	keys := map[string]bool{}
	for id := range cfg.DesiredState {
		keys[id] = true
	}
	for id := range next.DesiredState {
		keys[id] = true
	}
	ids := []string{}
	for id := range keys {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	plan := ConfigPlan{Changes: []ConfigChange{}, Mode: mode}
	known := knownTweaks()
	for _, id := range ids {
		before, bok := cfg.DesiredState[id]
		after, aok := next.DesiredState[id]
		if bok == aok && before == after {
			continue
		}
		change := ConfigChange{ID: id, Name: id, Risk: tweaks.RiskHigh}
		if bok {
			change.Before = &before
		}
		if aok {
			change.After = &after
		}
		if t, ok := known[id]; ok {
			change.Name = t.Name()
			change.Risk = t.RiskLevel()
			change.Compatibility = tweaks.CompatibilityLabel(t, host)
		}
		plan.Changes = append(plan.Changes, change)
	}
	before := *cfg
	if before.DesiredState == nil {
		before.DesiredState = map[string]bool{}
	}
	if before.PreApproved == nil {
		before.PreApproved = []string{}
	}
	if next.PreApproved == nil {
		next.PreApproved = []string{}
	}
	raw, _ := json.Marshal(struct {
		Before *state.Config
		After  *state.Config
		Mode   string
	}{&before, next, mode})
	plan.Revision = audit.Reference(string(raw))
	return plan, next, nil
}
func ImportConfig(document []byte, mode, revision string, dry bool) (ConfigPlan, error) {
	cfg, err := state.LoadConfig()
	if err != nil {
		return ConfigPlan{}, err
	}
	host, err := tweaks.CurrentPlatform()
	if err != nil {
		return ConfigPlan{}, err
	}
	plan, next, err := PreviewConfig(cfg, document, mode, host)
	if err != nil {
		return plan, err
	}
	if revision == "" || revision != plan.Revision {
		return plan, errors.New("staged config changed; preview import again")
	}
	err = audit.Run("config_import", plan.Revision, dry, func() error { return state.SaveConfig(next) })
	return plan, err
}
