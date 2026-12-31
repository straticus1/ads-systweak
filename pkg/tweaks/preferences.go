package tweaks

// Only scalar settings with independent receipt identities belong here.
func init() {
	for _, group := range []struct {
		domain, restart, source string
		settings                []preference
	}{
		{"com.apple.dock", "Dock", "dock", []preference{
			{"dock-dim-hidden", "Dock: Dim Hidden Apps", "Makes icons translucent when their app is hidden.", "showhidden", true},
			{"dock-scroll-open", "Dock: Scroll to Open", "Scroll up over an icon to see app windows or open a stack.", "scroll-to-open", true},
			{"dock-stack-highlight", "Dock: Highlight Stack Items", "Highlights the item under the pointer in grid stacks.", "mouse-over-hilite-stack", true},
			{"dock-group-windows", "Mission Control: Group by App", "Groups windows belonging to the same application.", "expose-group-apps", true},
			{"dock-all-displays", "App Switcher on Every Display", "Shows the Command-Tab switcher across displays.", "appswitcher-all-displays", true},
			{"dock-running-only", "Dock: Running Apps Only", "Hides pinned apps while closed. Saved pins remain in preferences.", "static-only", true},
			{"dock-indicators", "Dock: Running App Indicators", "Shows a dot under each running app.", "show-process-indicators", true},
			{"dock-magnify", "Dock: Magnify Icons", "Enlarges icons under the pointer.", "magnification", true},
			{"dock-magnify-size", "Dock: Magnify to 96 Pixels", "Sets the enlarged size when magnification is enabled.", "largesize", 96},
			{"dock-left", "Dock: Position on Left", "Moves the Dock to the left edge of the screen.", "orientation", "left"},
			{"dock-spring-load", "Dock: Spring Loading", "Allows dragging items over Dock icons to activate the destination.", "enable-spring-load-actions-on-all-items", true},
			{"dock-slow-motion", "Dock: Slow Motion with Shift", "Requests slow animations when holding Shift during supported operations.", "slow-motion-allowed", true},
			{"corner-mission-control", "Top Left Corner: Mission Control", "Moving the pointer to the top left shows open windows. Existing corner modifiers still apply.", "wvous-tl-corner", 2},
			{"corner-desktop", "Bottom Right Corner: Desktop", "Moving the pointer to the bottom right reveals the desktop. Existing corner modifiers still apply.", "wvous-br-corner", 4},
		}},
		{"com.apple.finder", "Finder", "finder", []preference{
			{"finder-hide-desktop", "Finder: Hide Desktop Icons", "Hides desktop items. Files remain available in the Desktop folder.", "CreateDesktop", false},
			{"finder-desktop-disks", "Finder: Internal Disks on Desktop", "Shows internal volumes when desktop icons are visible.", "ShowHardDrivesOnDesktop", true},
			{"finder-desktop-external", "Finder: External Disks on Desktop", "Shows external drives when desktop icons are visible.", "ShowExternalHardDrivesOnDesktop", true},
			{"finder-desktop-servers", "Finder: Servers on Desktop", "Shows mounted network shares when desktop icons are visible.", "ShowMountedServersOnDesktop", true},
			{"finder-desktop-media", "Finder: Removable Media on Desktop", "Shows mounted removable media when desktop icons are visible.", "ShowRemovableMediaOnDesktop", true},
		}},
		{"NSGlobalDomain", "", "NSGlobalDomain", []preference{
			{"window-drag-anywhere", "Windows: Drag from Anywhere", "Try Control-Command-drag inside a window to move it without grabbing its title bar.", "NSWindowShouldDragOnGesture", true},
			{"window-prefer-tabs", "Windows: Prefer Tabs", "Requests tabs for new documents in apps supporting window tabs.", "AppleWindowTabbingMode", "always"},
			{"spaces-no-switch", "Spaces: Stay on Current Desktop", "Stops automatic Space switching when activating an app with windows elsewhere.", "AppleSpacesSwitchOnActivate", false},
			{"scroll-jump", "Scroll Bars: Jump to Click", "Click the scroll bar track to jump directly to that position.", "AppleScrollerPagingBehavior", true},
			{"scroll-no-animation", "Scrolling: Disable Animation", "Requests immediate scrolling in supported views.", "NSScrollAnimationEnabled", false},
			{"focus-no-animation", "Keyboard: Static Focus Ring", "Disables focus ring animation in supported controls.", "NSUseAnimatedFocusRing", false},
			{"disable-inline-prediction", "Typing: Disable Inline Predictions", "Stops inline text suggestions in supported apps.", "NSAutomaticInlinePredictionEnabled", false},
			{"sidebar-small", "Sidebar: Small Icons", "Requests compact sidebar rows in Finder and other supported apps.", "NSTableViewDefaultSizeMode", 1},
			{"clock-24-hour", "Time: Use 24-Hour Clock", "Requests 24-hour time formatting in apps that follow the system locale.", "AppleICUForce24HourTime", true},
			{"window-reduce-tint", "Windows: Reduce Wallpaper Tint", "Reduces wallpaper color tinting on window surfaces.", "AppleReduceDesktopTinting", true},
			{"expand-print-dialog", "Print: Expand Modern Dialog", "Requests expanded print options in apps using the second print panel preference.", "PMPrintingExpandedStateForPrint2", true},
			{"text-control-characters", "Text: Show Control Characters", "Requests visible control characters in compatible text views.", "NSTextShowsControlCharacters", true},
			{"menu-icons", "Menus: Action Icons", "Requests icons for supported menu actions.", "NSMenuEnableActionImages", true},
		}},
		{"com.apple.WindowManager", "", "WindowManager", []preference{
			{"stage-manager-hide-desktop", "Stage Manager: Hide Desktop Files", "Hides desktop items while Stage Manager is active.", "HideDesktop", true},
			{"stage-manager-hide-widgets", "Stage Manager: Hide Widgets", "Hides widgets while Stage Manager is active.", "StageManagerHideWidgets", true},
			{"desktop-hide-icons", "Desktop: Hide Files Outside Stage Manager", "Hides desktop files in standard desktop mode.", "StandardHideDesktopIcons", true},
		}},
		{"com.apple.screencapture", "SystemUIServer", "screencapture", []preference{
			{"screenshot-clipboard", "Screenshots: Copy to Clipboard", "Sends supported captures to the clipboard instead of saving a file. Paste before copying something else.", "target", "clipboard"},
		}},
	} {
		for _, s := range group.settings {
			kind := "bool"
			switch s.value.(type) {
			case int:
				kind = "int"
			case string:
				kind = "string"
			}
			d := NewDefaultsTweak(s.id, s.name, s.description, CategorySystem, RiskLow, group.domain, s.key, kind, s.value, group.restart)
			m := catalogMetadata(d)
			m.Sources = []string{nixDefaults + group.source + ".nix"}
			m.ReviewedOn = "2026-12-31"
			m.Notes = "Source reviewed. A matching preference does not verify visible behavior on this macOS release."
			Registry = append(Registry, &CatalogTweak{Tweak: d, metadata: m})
		}
	}
}

type preference struct {
	id, name, description, key string
	value                      any
}
