package ui

import (
	"ads-systweak/pkg/native"
	"context"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func buildNativeTab() fyne.CanvasObject {
	names := []string{}
	ids := map[string]string{}
	for _, s := range native.Sections {
		names = append(names, s.Name)
		ids[s.Name] = s.ID
	}
	choice := widget.NewSelect(names, nil)
	choice.SetSelectedIndex(0)
	output := widget.NewLabel("Choose a diagnostic and scan. No settings are changed.")
	output.Wrapping = fyne.TextWrapWord
	progress := widget.NewProgressBarInfinite()
	progress.Hide()
	progress.Stop()
	status := widget.NewLabel("Ready")
	var cancel context.CancelFunc
	cancelButton := widget.NewButton("Cancel", func() {
		if cancel != nil {
			cancel()
		}
	})
	cancelButton.Disable()
	var scan *widget.Button
	scan = widget.NewButton("Scan", func() {
		id := ids[choice.Selected]
		ctx, c := context.WithCancel(context.Background())
		cancel = c
		scan.Disable()
		choice.Disable()
		cancelButton.Enable()
		progress.Show()
		progress.Start()
		status.SetText("Scanning " + choice.Selected + "…")
		output.SetText("")
		go func() {
			result, err := native.Collect(ctx, id)
			fyne.Do(func() {
				defer c()
				cancel = nil
				progress.Stop()
				progress.Hide()
				scan.Enable()
				choice.Enable()
				cancelButton.Disable()
				if err != nil {
					if ctx.Err() != nil {
						status.SetText("Scan canceled")
					} else {
						status.SetText("Scan failed")
						output.SetText(err.Error())
					}
					return
				}
				status.SetText("Scan complete — " + result.Status)
				output.SetText(native.Format(result))
			})
		}()
	})
	controls := container.NewVBox(widget.NewLabel("Read-only macOS diagnostics"), choice, container.NewHBox(scan, cancelButton), progress, status)
	return container.NewBorder(controls, nil, nil, nil, container.NewVScroll(output))
}
