// Package recovery coordinates inspect/preview/execute workflows. No scan mutates
// preferences, and execution revalidates every selected receipt before starting.
package recovery

import (
	"ads-systweak/pkg/audit"
	"ads-systweak/pkg/backup"
	"ads-systweak/pkg/tweaks"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

type Item struct {
	backup.Receipt
	Name       string           `json:"name"`
	Risk       tweaks.RiskLevel `json:"risk"`
	Action     string           `json:"action"`
	Activation string           `json:"activation"`
	CanRestore bool             `json:"canRestore"`
}
type Plan struct {
	Revision string `json:"revision"`
	Items    []Item `json:"items"`
}
type Selection struct {
	IDs      []string `json:"ids"`
	Revision string   `json:"revision"`
}
type Outcome struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}
type ReceiptService struct {
	Dir             string
	Platform        tweaks.Platform
	RestoreDefaults func(backup.Receipt) error
	RestoreCommand  func(tweaks.Tweak) error
}

func NewReceipts() (*ReceiptService, error) {
	dir, err := backup.Directory()
	if err != nil {
		return nil, err
	}
	host, err := tweaks.CurrentPlatform()
	if err != nil {
		return nil, err
	}
	return &ReceiptService{dir, host, backup.RestoreReceipt, func(t tweaks.Tweak) error { return t.Revert() }}, nil
}
func (s *ReceiptService) List() ([]Item, error) {
	receipts, err := backup.Inspect(s.Dir)
	if err != nil {
		return nil, err
	}
	items := []Item{}
	for _, r := range receipts {
		item := Item{Receipt: r, Name: r.ID, Risk: tweaks.RiskHigh, Activation: "Reopen affected applications or sign out/in after restoration."}
		if !r.Valid {
			items = append(items, item)
			continue
		}
		owners := tweaks.ReceiptOwners(r.ID)
		if r.Kind == "command" {
			for _, t := range tweaks.Registry {
				if t.ID() == r.TweakID {
					owners = []tweaks.Tweak{t}
					break
				}
			}
			item.Action = "Restore captured command state"
		} else if r.Exists {
			item.Action = "Restore saved " + string(r.Type) + " value"
		} else {
			item.Action = "Delete key (absent before the original change)"
		}
		if r.Kind == "defaults" {
			item.Name = r.Domain + " / " + r.Key
			if r.Scope != "" {
				item.Name += " (" + r.Scope + ")"
			}
			item.CanRestore = true
		}
		if len(owners) > 0 {
			item.Risk = tweaks.RiskLow
			for _, t := range owners {
				if r.Kind == "command" {
					item.Name = t.Name()
					if err := tweaks.ValidateCommandReceipt(t, r.Original); err != nil {
						item.Problem = "No valid typed restore path for this command receipt"
					} else {
						item.CanRestore = true
					}
				}
				if t.RiskLevel() == tweaks.RiskHigh || (t.RiskLevel() == tweaks.RiskMedium && item.Risk != tweaks.RiskHigh) {
					item.Risk = t.RiskLevel()
				}
				m := tweaks.MetadataFor(t)
				item.Activation = m.Restart
				if err := m.Check(s.Platform); err != nil {
					item.Problem = err.Error()
					item.CanRestore = false
				}
			}
		} else if r.Kind == "command" {
			item.Problem = "Tweak is missing from the current catalog; no command will be inferred"
		}
		items = append(items, item)
	}
	return items, nil
}
func (s *ReceiptService) Preview(ids []string) (Plan, error) {
	if len(ids) == 0 || len(ids) > 256 {
		return Plan{}, errors.New("select between 1 and 256 receipts")
	}
	items, err := s.List()
	if err != nil {
		return Plan{}, err
	}
	byID := map[string]Item{}
	for _, i := range items {
		byID[i.ID] = i
	}
	plan := Plan{Items: []Item{}}
	seen := map[string]bool{}
	for _, id := range ids {
		i, ok := byID[id]
		if !ok || seen[id] {
			return Plan{}, errors.New("invalid or duplicate receipt selection")
		}
		seen[id] = true
		if !i.CanRestore {
			return Plan{}, fmt.Errorf("receipt %s cannot be restored: %s", id, i.Problem)
		}
		plan.Items = append(plan.Items, i)
	}
	sort.Slice(plan.Items, func(i, j int) bool { return plan.Items[i].ID < plan.Items[j].ID })
	raw, _ := json.Marshal(plan.Items)
	plan.Revision = audit.Reference(string(raw))
	return plan, nil
}
func (s *ReceiptService) Execute(ctx context.Context, selection Selection, allowHigh, dry bool, emit func(Outcome)) ([]Outcome, error) {
	plan, err := s.Preview(selection.IDs)
	if err != nil {
		return nil, err
	}
	if selection.Revision == "" || plan.Revision != selection.Revision {
		return nil, errors.New("restore plan changed; preview again")
	}
	for _, i := range plan.Items {
		if i.Risk == tweaks.RiskHigh && !allowHigh {
			return nil, errors.New("Danger Zone is locked for a selected receipt")
		}
	}
	if err := audit.Record("restore_plan", "started", plan.Revision); err != nil {
		return nil, err
	}
	outcomes := []Outcome{}
	for _, i := range plan.Items {
		if err := ctx.Err(); err != nil {
			_ = audit.Record("restore_plan", "canceled", plan.Revision)
			return outcomes, err
		}
		current, err := backup.ReadReceipt(s.Dir, i.ID)
		if err == nil && current.Revision != i.Revision {
			err = errors.New("receipt changed; preview again")
		}
		if err == nil {
			err = audit.Run("restore", i.ID, dry, func() error {
				if i.Kind == "defaults" {
					return s.RestoreDefaults(current)
				}
				for _, t := range tweaks.Registry {
					if t.ID() == i.TweakID {
						return s.RestoreCommand(t)
					}
				}
				return errors.New("tweak disappeared from catalog")
			})
		}
		outcome := Outcome{ID: i.ID, Status: "restored"}
		if dry {
			outcome.Status = "dry_run"
		}
		if err != nil {
			outcome.Status = "failed"
			outcome.Error = err.Error()
		}
		outcomes = append(outcomes, outcome)
		if emit != nil {
			emit(outcome)
		}
	}
	status := "succeeded"
	for _, o := range outcomes {
		if o.Status == "failed" {
			status = "failed"
		}
	}
	if dry {
		status = "dry_run"
	}
	if err := audit.Record("restore_plan", status, plan.Revision); err != nil {
		return outcomes, fmt.Errorf("restore finished but activity log failed: %w", err)
	}
	return outcomes, nil
}

// Export only explicitly selected receipts, including their original values.
// Redacted listings and activity logs never include this field.
func (s *ReceiptService) Export(ids []string) ([]byte, error) {
	if len(ids) == 0 || len(ids) > 256 {
		return nil, errors.New("select between 1 and 256 receipts")
	}
	type exported struct {
		backup.Receipt
		Original string `json:"original"`
	}
	result := []exported{}
	totalBytes := 0
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return nil, errors.New("duplicate receipt")
		}
		seen[id] = true
		r, err := backup.ReadReceipt(s.Dir, id)
		if err != nil {
			return nil, err
		}
		totalBytes += len(r.Original)
		if totalBytes > 4*1024*1024 {
			return nil, errors.New("selected export exceeds 4 MiB; select fewer receipts")
		}
		result = append(result, exported{r, r.Original})
	}
	return json.MarshalIndent(struct {
		Version  int        `json:"version"`
		Receipts []exported `json:"receipts"`
	}{1, result}, "", "  ")
}
