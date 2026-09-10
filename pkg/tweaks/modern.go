package tweaks

func init() {
	for _, setting := range []struct {
		id, name, desc, key string
		value               bool
	}{
		{"tiling-no-margins", "Tiling: Remove Window Margins", "Uses the available area without gaps between tiled windows.", "EnableTiledWindowMargins", false},
		{"tiling-no-edge-drag", "Tiling: Disable Edge Drag", "Prevents accidental tiling when dragging windows to screen edges.", "EnableTilingByEdgeDrag", false},
		{"tiling-no-top-fill", "Tiling: Disable Top-Edge Fill", "Stops dragging a window to the menu bar from filling the screen.", "EnableTopTilingByEdgeDrag", false},
		{"tiling-option-drag", "Tiling: Enable Option-Drag", "Enables holding Option while dragging to tile windows.", "EnableTilingOptionAccelerator", true},
		{"stage-manager-enable", "Enable Stage Manager", "Organizes application windows into Stage Manager groups.", "GloballyEnabled", true},
		{"stage-manager-hide-strip", "Stage Manager: Hide Recent Apps", "Automatically hides the recent-app strip while Stage Manager is enabled.", "AutoHide", true},
		{"stage-manager-all-windows", "Stage Manager: Show All App Windows", "Shows an application's windows together when selected in Stage Manager.", "AppWindowGroupingBehavior", true},
		{"desktop-no-click-reveal", "Desktop: Disable Wallpaper Click Reveal", "Limits click-to-reveal-desktop to Stage Manager instead of always moving windows aside.", "EnableStandardClickToShowDesktop", false},
		{"desktop-hide-widgets", "Desktop: Hide Widgets", "Hides widgets on the ordinary desktop; does not uninstall them.", "StandardHideWidgets", true},
	} {
		Register(NewDefaultsTweak(setting.id, setting.name, setting.desc, CategorySystem, RiskLow, "com.apple.WindowManager", setting.key, "bool", setting.value, ""))
	}
	Register(NewDefaultsTweak("screenshot-no-thumbnail", "Screenshots: Skip Floating Thumbnail", "Skips the editing thumbnail so file output is available without waiting for it to disappear.", CategorySystem, RiskLow, "com.apple.screencapture", "show-thumbnail", "bool", false, "SystemUIServer"))
	Register(NewDefaultsTweak("screenshot-remember-selection", "Screenshots: Remember Selection", "Keeps the previous capture selection for repeated screenshots.", CategorySystem, RiskLow, "com.apple.screencapture", "save-selections", "bool", true, "SystemUIServer"))
	Register(NewDefaultsTweak("finder-auto-size-columns", "Finder: Fit Columns to Filenames", "Requests automatic column sizing in Finder column view. Behavior can vary by release.", CategorySystem, RiskLow, "com.apple.finder", "_FXEnableColumnAutoSizing", "bool", true, "Finder"))
	Register(NewDefaultsTweak("desktop-folders-first", "Desktop: Sort Folders First", "Keeps folders ahead of files when desktop items are sorted by name.", CategorySystem, RiskLow, "com.apple.finder", "_FXSortFoldersFirstOnDesktop", "bool", true, "Finder"))
	Register(NewDefaultsTweak("always-show-scrollbars", "Always Show Scroll Bars", "Keeps scroll bars visible for easier navigation in supported apps.", CategorySystem, RiskLow, "NSGlobalDomain", "AppleShowScrollBars", "string", "Always", ""))
}
