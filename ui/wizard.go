package ui

import (
	"ads-systweak/pkg/recommend"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"context"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"time"
)

func buildWizardTab(win fyne.Window, cfg *state.Config) fyne.CanvasObject {
	user := widget.NewSelect([]string{"general", "developer", "creative", "office"}, nil)
	user.SetSelected("general")
	priority := widget.NewSelect([]string{"navigation", "responsiveness", "focus"}, nil)
	priority.SetSelected("navigation")
	trackpad := widget.NewCheck("I use a trackpad", nil)
	network := widget.NewCheck("I use network file shares", nil)
	status := widget.NewLabel("Answer the questions, then scan. Scanning does not change preferences.")
	status.Wrapping = fyne.TextWrapWord
	progress := widget.NewProgressBar()
	results := container.NewVBox()
	var scan, stage, cancelButton *widget.Button
	var cancel context.CancelFunc
	var profile recommend.Profile
	selected := map[string]*widget.Check{}
	complete := false
	invalidate := func() {
		complete = false
		if stage != nil {
			stage.Disable()
		}
	}
	user.OnChanged = func(string) { invalidate() }
	priority.OnChanged = func(string) { invalidate() }
	trackpad.OnChanged = func(bool) { invalidate() }
	network.OnChanged = func(bool) { invalidate() }
	lock := func(b bool) {
		if b {
			user.Disable()
			priority.Disable()
			trackpad.Disable()
			network.Disable()
			scan.Disable()
		} else {
			user.Enable()
			priority.Enable()
			trackpad.Enable()
			network.Enable()
			scan.Enable()
		}
	}
	cancelButton = widget.NewButton("Cancel scan", func() {
		if cancel != nil {
			cancel()
		}
	})
	cancelButton.Disable()
	stage = widget.NewButton("Stage selected recommendations", func() {
		ids := []string{}
		for id, check := range selected {
			if check.Checked {
				ids = append(ids, id)
			}
		}
		if !complete || len(ids) == 0 {
			dialog.ShowInformation("Select recommendations", "Scan first and select at least one recommendation.", win)
			return
		}
		lock(true)
		stage.Disable()
		for _, check := range selected {
			check.Disable()
		}
		status.SetText("Rechecking selected settings…")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			err := recommend.ValidateSelection(ctx, profile, ids, tweaks.Registry)
			fyne.Do(func() {
				defer lock(false)
				if err != nil {
					complete = false
					status.SetText("Scan again: " + err.Error())
					return
				}
				// Build a copy first; a failed save must not silently alter the in-memory plan.
				next := *cfg
				next.DesiredState = map[string]bool{}
				for id, v := range cfg.DesiredState {
					next.DesiredState[id] = v
				}
				for _, id := range ids {
					next.DesiredState[id] = true
				}
				if !tweaks.DryRun {
					if err := state.SaveConfig(&next); err != nil {
						status.SetText("Cannot save plan: " + err.Error())
						return
					}
					cfg.DesiredState = next.DesiredState
				}
				complete = false
				status.SetText(fmt.Sprintf("Staged %d recommendations. Use Apply Staged Changes to review and apply. No preferences changed yet.", len(ids)))
				if tweaks.DryRun {
					status.SetText("Dry run: no plan was saved.")
				}
			})
		}()
	})
	stage.Disable()
	scan = widget.NewButton("Scan for enhancements", func() {
		profile = recommend.Profile{UserType: user.Selected, Priority: priority.Selected, Trackpad: trackpad.Checked, NetworkShares: network.Checked}
		ctx, c := context.WithTimeout(context.Background(), 3*time.Minute)
		cancel = c
		complete = false
		stage.Disable()
		lock(true)
		cancelButton.Enable()
		results.Objects = nil
		results.Refresh()
		selected = map[string]*widget.Check{}
		progress.SetValue(0)
		host, hostErr := tweaks.CurrentPlatform()
		go func() {
			err := hostErr
			if err == nil {
				err = recommend.Scan(ctx, profile, tweaks.Registry, host, func(event recommend.Event) error {
					fyne.Do(func() {
						if event.Total > 0 {
							progress.SetValue(float64(event.Completed) / float64(event.Total))
						}
						status.SetText(fmt.Sprintf("Checked %d of %d preferences", event.Completed, event.Total))
						if f := event.Finding; f != nil {
							label := widget.NewLabel(f.Name + " — " + string(f.State))
							label.Wrapping = fyne.TextWrapWord
							var title fyne.CanvasObject = label
							if f.Recommended {
								check := widget.NewCheck(f.Name, nil)
								check.SetChecked(true)
								selected[f.ID] = check
								title = check
							}
							description := widget.NewLabel(f.Reason + "\n" + f.Compatibility + "\nActivation: " + f.Restart + "\n" + f.Error)
							description.Wrapping = fyne.TextWrapWord
							results.Add(container.NewVBox(title, description, widget.NewSeparator()))
						}
					})
					return nil
				})
			}
			fyne.Do(func() {
				defer c()
				cancel = nil
				lock(false)
				cancelButton.Disable()
				if err != nil {
					status.SetText("Scan incomplete: " + err.Error())
					return
				}
				complete = true
				status.SetText(fmt.Sprintf("Scan complete: %d recommendations. Review them before staging.", len(selected)))
				if len(selected) > 0 {
					stage.Enable()
				}
			})
		}()
	})
	form := widget.NewForm(widget.NewFormItem("Main use", user), widget.NewFormItem("Priority", priority))
	return container.NewVScroll(container.NewPadded(container.NewVBox(widget.NewLabelWithStyle("Tweak Wizard", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), form, trackpad, network, container.NewHBox(scan, cancelButton), progress, status, results, stage)))
}
