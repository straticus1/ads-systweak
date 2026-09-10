package ui

import (
	"ads-systweak/pkg/audit"
	"ads-systweak/pkg/recovery"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"context"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"io"
	"os"
	"strings"
)

func saveRecoveryJSON(win fyne.Window, name string, data []byte) {
	d := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		if writer == nil {
			return
		}
		if writer.URI().Scheme() == "file" {
			if err = os.Chmod(writer.URI().Path(), 0600); err != nil {
				writer.Close()
				dialog.ShowError(err, win)
				return
			}
		}
		_, err = writer.Write(data)
		closeErr := writer.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			dialog.ShowError(err, win)
		}
	}, win)
	d.SetFileName(name)
	d.Show()
}
func buildRecoveryTab(win fyne.Window, cfg *state.Config, danger *DangerZoneState) fyne.CanvasObject {
	status := widget.NewLabel("Load receipts to begin.")
	status.Wrapping = fyne.TextWrapWord
	receipts := container.NewVBox()
	selected := map[string]*widget.Check{}
	restorable := map[string]bool{}
	previewText := widget.NewLabel("")
	previewText.Wrapping = fyne.TextWrapWord
	var plan recovery.Plan
	var cancel context.CancelFunc
	progress := widget.NewProgressBar()
	var confirm, refresh, preview, selectAll, inspect, export *widget.Button
	stop := widget.NewButton("Stop after current restore", func() {
		if cancel != nil {
			cancel()
			status.SetText("Stopping after the current restore…")
		}
	})
	stop.Disable()
	ids := func() []string {
		result := []string{}
		for id, c := range selected {
			if c.Checked {
				result = append(result, id)
			}
		}
		return result
	}
	invalidate := func() {
		plan = recovery.Plan{}
		previewText.SetText("")
		if confirm != nil {
			confirm.Disable()
		}
	}
	lock := func(locked bool) {
		for _, b := range []*widget.Button{refresh, preview, selectAll, inspect, export} {
			if locked {
				b.Disable()
			} else {
				b.Enable()
			}
		}
		for _, c := range selected {
			if locked {
				c.Disable()
			} else {
				c.Enable()
			}
		}
	}
	refresh = widget.NewButton("Load / refresh receipts", func() {
		invalidate()
		status.SetText("Reading receipts…")
		refresh.Disable()
		go func() {
			s, err := recovery.NewReceipts()
			var items []recovery.Item
			if err == nil {
				items, err = s.List()
			}
			fyne.Do(func() {
				refresh.Enable()
				if err != nil {
					status.SetText(err.Error())
					return
				}
				receipts.Objects = nil
				selected = map[string]*widget.Check{}
				restorable = map[string]bool{}
				for _, item := range items {
					label := widget.NewLabel(fmt.Sprintf("%s\n%s · %s · %s\n%s\n%s", item.Name, item.Kind, item.Timestamp, item.Risk, item.Action, item.Activation))
					label.Wrapping = fyne.TextWrapWord
					if item.Valid {
						check := widget.NewCheck("Select receipt", func(bool) { invalidate() })
						selected[item.ID] = check
						restorable[item.ID] = item.CanRestore
						receipts.Add(check)
					}
					if item.Problem != "" {
						label.SetText(label.Text + "\nBlocked: " + item.Problem)
					}
					receipts.Add(label)
					receipts.Add(widget.NewSeparator())
				}
				receipts.Refresh()
				status.SetText(fmt.Sprintf("%d receipts. Saved values stay hidden until you inspect selected originals.", len(items)))
			})
		}()
	})
	selectAll = widget.NewButton("Select all restorable", func() {
		for id, c := range selected {
			c.SetChecked(restorable[id])
		}
	})
	inspect = widget.NewButton("Inspect selected originals", func() {
		s, err := recovery.NewReceipts()
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		data, err := s.Export(ids())
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		text := widget.NewLabel(string(data))
		text.Wrapping = fyne.TextWrapWord
		d := dialog.NewCustom("Selected originals — may contain personal values", "Close", container.NewVScroll(text), win)
		d.Resize(fyne.NewSize(700, 480))
		d.Show()
	})
	export = widget.NewButton("Export selected receipts", func() {
		selection := ids()
		dialog.ShowConfirm("Export original values", "The selected receipts may contain personal values. Export these receipts?", func(ok bool) {
			if !ok {
				return
			}
			s, err := recovery.NewReceipts()
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			data, err := s.Export(selection)
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			saveRecoveryJSON(win, "selected-receipts.json", data)
		}, win)
	})
	preview = widget.NewButton("Preview selected restores", func() {
		invalidate()
		s, err := recovery.NewReceipts()
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		plan, err = s.Preview(ids())
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		lines := []string{}
		for _, i := range plan.Items {
			lines = append(lines, fmt.Sprintf("%s: %s [%s]\n%s", i.Name, i.Action, i.Risk, i.Activation))
		}
		previewText.SetText(strings.Join(lines, "\n\n") + "\n\nStaged configuration is unchanged by restoring receipts.")
		confirm.Enable()
	})
	confirm = widget.NewButton("Confirm restore", func() {
		selection := recovery.Selection{Revision: plan.Revision}
		for _, i := range plan.Items {
			selection.IDs = append(selection.IDs, i.ID)
		}
		dialog.ShowConfirm("Restore selected originals", fmt.Sprintf("Restore %d receipts exactly as previewed?", len(selection.IDs)), func(ok bool) {
			if !ok {
				return
			}
			allowHigh := danger.Unlocked()
			ctx, c := context.WithCancel(context.Background())
			cancel = c
			lock(true)
			confirm.Disable()
			stop.Enable()
			progress.SetValue(0)
			runningProgress := widget.NewProgressBar()
			runningStatus := widget.NewLabel("Restoring saved originals…")
			running := dialog.NewCustomWithoutButtons("Restoring selected receipts", container.NewVBox(runningStatus, runningProgress, widget.NewButton("Stop after current restore", func() { c(); runningStatus.SetText("Stopping after current restore…") })), win)
			running.Show()
			go func() {
				s, err := recovery.NewReceipts()
				var outcomes []recovery.Outcome
				count := 0
				if err == nil {
					outcomes, err = s.Execute(ctx, selection, allowHigh, tweaks.DryRun, func(o recovery.Outcome) {
						count++
						done := count
						fyne.Do(func() {
							progress.SetValue(float64(done) / float64(len(selection.IDs)))
							runningProgress.SetValue(float64(done) / float64(len(selection.IDs)))
							runningStatus.SetText(fmt.Sprintf("%d of %d: %s", done, len(selection.IDs), o.Status))
							status.SetText(fmt.Sprintf("%d of %d: %s", done, len(selection.IDs), o.Status))
						})
					})
				}
				fyne.Do(func() {
					defer c()
					running.Hide()
					cancel = nil
					lock(false)
					stop.Disable()
					plan = recovery.Plan{}
					lines := []string{}
					for _, o := range outcomes {
						lines = append(lines, o.ID+": "+o.Status+" "+o.Error)
					}
					previewText.SetText(strings.Join(lines, "\n"))
					if err != nil {
						status.SetText("Restore stopped or failed: " + err.Error())
					} else {
						status.SetText("Restore attempts finished. Review outcomes and refresh receipts before retrying.")
					}
				})
			}()
		}, win)
	})
	confirm.Disable()
	activity := widget.NewLabel("")
	activity.Wrapping = fyne.TextWrapWord
	activityButton := widget.NewButton("Refresh activity", func() {
		events, err := audit.Recent()
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		lines := []string{}
		for i := len(events) - 1; i >= 0; i-- {
			e := events[i]
			lines = append(lines, fmt.Sprintf("%s · %s · %s\n%s", e.Time, e.Operation, e.Outcome, e.Reference))
		}
		if len(lines) == 0 {
			lines = append(lines, "No recorded activity.")
		}
		activity.SetText(strings.Join(lines, "\n"))
	})
	body := container.NewVBox(status, container.NewHBox(refresh, selectAll), container.NewHBox(inspect, export), receipts, preview, previewText, container.NewHBox(confirm, stop), progress, widget.NewSeparator(), buildConfigTransfer(win, cfg), widget.NewSeparator(), widget.NewLabel("Activity — metadata only; no values or command output"), activityButton, activity)
	return container.NewVScroll(body)
}
func buildConfigTransfer(win fyne.Window, cfg *state.Config) fyne.CanvasObject {
	var document []byte
	var plan recovery.ConfigPlan
	status := widget.NewLabel("Import only stages settings; it does not apply preferences or grant approvals.")
	status.Wrapping = fyne.TextWrapWord
	diff := widget.NewLabel("")
	diff.Wrapping = fyne.TextWrapWord
	var confirm *widget.Button
	invalidate := func() {
		plan = recovery.ConfigPlan{}
		diff.SetText("")
		if confirm != nil {
			confirm.Disable()
		}
	}
	mode := widget.NewSelect([]string{"merge", "replace"}, func(string) { invalidate() })
	mode.SetSelected("merge")
	export := widget.NewButton("Export staged config", func() {
		current, err := state.LoadConfig()
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		data, err := recovery.ExportConfig(current)
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		saveRecoveryJSON(win, "staged-config.json", data)
	})
	open := widget.NewButton("Open config JSON", func() {
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			if reader == nil {
				return
			}
			defer reader.Close()
			invalidate()
			document = nil
			data, err := io.ReadAll(io.LimitReader(reader, 65537))
			if err == nil {
				_, err = recovery.DecodeConfig(data)
			}
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			document = data
			status.SetText("Config loaded. Preview the staged-state diff.")
		}, win).Show()
	})
	preview := widget.NewButton("Preview config diff", func() {
		invalidate()
		current, err := state.LoadConfig()
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		host, err := tweaks.CurrentPlatform()
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		plan, _, err = recovery.PreviewConfig(current, document, mode.Selected, host)
		if err != nil {
			dialog.ShowError(err, win)
			return
		}
		lines := []string{}
		value := func(v *bool) string {
			if v == nil {
				return "not staged"
			}
			if *v {
				return "on"
			}
			return "off"
		}
		for _, c := range plan.Changes {
			lines = append(lines, fmt.Sprintf("%s: %s → %s [%s]\n%s", c.Name, value(c.Before), value(c.After), c.Risk, c.Compatibility))
		}
		if len(lines) == 0 {
			lines = append(lines, "No changes.")
		}
		diff.SetText(strings.Join(lines, "\n\n"))
		confirm.Enable()
	})
	confirm = widget.NewButton("Confirm staging", func() {
		dialog.ShowConfirm("Import staged configuration", "Save exactly the previewed configuration changes? No preferences will be applied.", func(ok bool) {
			if !ok {
				return
			}
			_, err := recovery.ImportConfig(document, mode.Selected, plan.Revision, tweaks.DryRun)
			invalidate()
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			if tweaks.DryRun {
				status.SetText("Dry run: no config saved.")
				return
			}
			next, err := state.LoadConfig()
			if err != nil {
				dialog.ShowError(err, win)
				return
			}
			*cfg = *next
			win.SetContent(BuildLayout(win))
			dialog.ShowInformation("Configuration staged", "Review the normal execution plan before applying. Danger Zone is locked after refreshing the view.", win)
		}, win)
	})
	confirm.Disable()
	return container.NewVBox(widget.NewLabel("Staged configuration"), status, container.NewHBox(export, open), widget.NewLabel("Merge preserves existing selections; replace removes selections absent from the file."), mode, preview, diff, confirm)
}
