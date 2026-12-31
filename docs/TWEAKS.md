# Tweak reference

Generated from the built-in catalog. Version bounds describe eligibility. A successful read confirms stored state only. Review the [compatibility matrix](COMPATIBILITY-MATRIX.md) before use.

## Always Show Scroll Bars (`always-show-scrollbars`)

Keeps scroll bars visible for easier navigation in supported apps.

- Target `NSGlobalDomain AppleShowScrollBars (string) = Always`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Activity Monitor: Show Main Window (`am-main-window`)

Always opens the main window when launching Activity Monitor.

- Target `com.apple.ActivityMonitor OpenMainWindow (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Activity Monitor: Show All Processes (`am-show-all-processes`)

Shows all processes by default, not just current user.

- Target `com.apple.ActivityMonitor ShowCategory (int) = 100`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Activity Monitor: Sort by CPU Usage (`am-sort-cpu`)

Sorts Activity Monitor results by CPU usage by default.

- Target `com.apple.ActivityMonitor SortColumn (string) = CPUUsage`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Activity Monitor: Sort Descending (`am-sort-desc`)

Sorts Activity Monitor lists in descending order.

- Target `com.apple.ActivityMonitor SortDirection (int) = 0`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Activity Monitor: Fast Update Frequency (`am-update-fast`)

Updates Activity Monitor stats every 1 second (default is 5).

- Target `com.apple.ActivityMonitor UpdatePeriod (int) = 1`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Battery: Show Percentage (`battery-percent`)

Requests battery percentage in Control Center/menu bar. Battery hardware required; sign out/in if needed.

- Target `Current host: com.apple.controlcenter BatteryShowPercentage (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Uses the Control Center boolean preference rather than the obsolete menuextra string. Battery hardware required. Tahoe UI effect needs testing.
- Activation — ControlCenter is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Chrome: Disable Swipe Navigation (`chrome-no-swipe`)

Prevents accidentally navigating back/forward using trackpad swipes in Chrome.

- Target `com.google.Chrome AppleEnableSwipeNavigateWithScrolls (bool) = false`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Clear All Quarantine Attributes (`clear-quarantine`)

Removes quarantine attributes from ~/Downloads (one-time action).

- Medium risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/xattr`
- One-shot security-attribute removal; not a performance optimization.
- Activation — May require reopening the affected app or signing out.
- Rollback — One-shot action. Cannot be undone.

## Symlink 'kickstart' CLI (`cli-kickstart`)

Symlinks the Apple Remote Desktop 'kickstart' utility to /usr/local/bin/kickstart (requires Admin).

- Medium risk · Hidden CLI Tools · macOS 11+ · amd64, arm64
- Requires `/System/Library/CoreServices/RemoteManagement/ARDAgent.app/Contents/Resources/kickstart`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Symlink 'lsregister' CLI (`cli-lsregister`)

Symlinks the Launch Services 'lsregister' utility to /usr/local/bin/lsregister (requires Admin).

- Medium risk · Hidden CLI Tools · macOS 11+ · amd64, arm64
- Requires `/System/Library/Frameworks/CoreServices.framework/Versions/A/Frameworks/LaunchServices.framework/Versions/A/Support/lsregister`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Symlink 'PlistBuddy' CLI (`cli-plistbuddy`)

Symlinks the hidden plutil companion 'PlistBuddy' to /usr/local/bin/PlistBuddy (requires Admin).

- Medium risk · Hidden CLI Tools · macOS 11+ · amd64, arm64
- Requires `/usr/libexec/PlistBuddy`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Time: Use 24-Hour Clock (`clock-24-hour`)

Requests 24-hour time formatting in apps that follow the system locale.

- Target `NSGlobalDomain AppleICUForce24HourTime (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Use Cloudflare DNS (1.1.1.1) (`cloudflare-dns`)

Sets your Wi-Fi DNS servers to Cloudflare's fast resolvers (Requires Admin).

- Low risk · Network · macOS 11+ · amd64, arm64
- Requires `/usr/sbin/networksetup`
- Wi-Fi hardware/service and administrator permissions are required. DNS entries target the service named Wi-Fi; renamed services are not inferred.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Console: Show Debug Messages (`console-show-debug`)

Enables debug-level log messages in Console.app.

- Target `com.apple.Console ShowDebugMessages (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Bottom Right Corner: Desktop (`corner-desktop`)

Moving the pointer to the bottom right reveals the desktop. Existing corner modifiers still apply.

- Target `com.apple.dock wvous-br-corner (int) = 4`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Top Left Corner: Mission Control (`corner-mission-control`)

Moving the pointer to the top left shows open windows. Existing corner modifiers still apply.

- Target `com.apple.dock wvous-tl-corner (int) = 2`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Crash Reporter (`crash-reporter`)

Disables the 'Application quit unexpectedly' dialog box.

- Target `com.apple.CrashReporter DialogType (string) = none`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Desktop: Sort Folders First (`desktop-folders-first`)

Keeps folders ahead of files when desktop items are sorted by name.

- Target `com.apple.finder _FXSortFoldersFirstOnDesktop (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Desktop: Hide Files Outside Stage Manager (`desktop-hide-icons`)

Hides desktop files in standard desktop mode.

- Target `com.apple.WindowManager StandardHideDesktopIcons (bool) = true`
- Low risk · System · macOS 14+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Desktop: Hide Widgets (`desktop-hide-widgets`)

Hides widgets on the ordinary desktop; does not uninstall them.

- Target `com.apple.WindowManager StandardHideWidgets (bool) = true`
- Low risk · System · macOS 14+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Sonoma desktop behavior preference; source-reviewed, visible effect unverified.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Desktop: Disable Wallpaper Click Reveal (`desktop-no-click-reveal`)

Limits click-to-reveal-desktop to Stage Manager instead of always moving windows aside.

- Target `com.apple.WindowManager EnableStandardClickToShowDesktop (bool) = false`
- Low risk · System · macOS 14+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Sonoma desktop behavior preference; source-reviewed, visible effect unverified.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Auto-Capitalization (`disable-autocapitalize`)

Prevents automatic capitalization of first letters.

- Target `NSGlobalDomain NSAutomaticCapitalizationEnabled (bool) = false`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Auto-Correct (`disable-autocorrect`)

Turns off automatic spelling correction system-wide.

- Target `NSGlobalDomain NSAutomaticSpellingCorrectionEnabled (bool) = false`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Captive Portal (`disable-captive`)

Prevents macOS from automatically detecting and launching the captive portal login (useful for spoofing).

- Target `/Library/Preferences/SystemConfiguration/com.apple.captive.control Active (bool) = false`
- Medium risk · Network · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- System preference requires privileged writes but the old implementation used user defaults and had no privileged receipt restoration. Use network settings; automatic mutation is disabled.
- Activation — May require reopening the affected app or signing out.
- Rollback — Retired. No operations available.

## Disable Gatekeeper (`disable-gatekeeper`)

Allows applications from anywhere to run seamlessly. Use cautiously! (requires Admin).

- High risk · System · macOS 11+, before 15 · amd64, arm64
- Global spctl assessment changes are unavailable from Sequoia onward. Use Privacy & Security for individual applications.
- Activation — May require reopening the affected app or signing out.
- Rollback — Enables assessment. No original state captured.

## Disable Help Viewer on Top (`disable-help-viewer`)

Prevents Help Viewer from always floating on top of other windows.

- Target `com.apple.helpviewer DevMode (bool) = true`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Typing: Disable Inline Predictions (`disable-inline-prediction`)

Stops inline text suggestions in supported apps.

- Target `NSGlobalDomain NSAutomaticInlinePredictionEnabled (bool) = false`
- Low risk · System · macOS 14+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Period Substitution (`disable-period-substitution`)

Disables double-space to period conversion.

- Target `NSGlobalDomain NSAutomaticPeriodSubstitutionEnabled (bool) = false`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Power Adapter Chime (`disable-power-chime`)

Requests no power-adapter chime on supported hardware.

- Target `com.apple.PowerChime ChimeOnAllHardware (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — PowerChime is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Press-and-Hold (`disable-press-and-hold`)

Disables press-and-hold for special characters, favoring key repeat.

- Target `NSGlobalDomain ApplePressAndHoldEnabled (bool) = false`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Smart Dashes (`disable-smart-dashes`)

Uses regular hyphens instead of em/en dashes.

- Target `NSGlobalDomain NSAutomaticDashSubstitutionEnabled (bool) = false`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Smart Quotes (`disable-smart-quotes`)

Uses straight quotes instead of curly quotes.

- Target `NSGlobalDomain NSAutomaticQuoteSubstitutionEnabled (bool) = false`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Spotlight Indexing (`disable-spotlight`)

Globally turns off all mdutil Spotlight file indexing everywhere (requires Admin).

- High risk · Disk · macOS 11+ · amd64, arm64
- Requires `/usr/bin/mdutil`
- Legacy all-volume operation lacks exact per-volume rollback. Particularly disruptive to Tahoe's Spotlight app browser.
- Activation — May require reopening the affected app or signing out.
- Rollback — Enables indexing on all volumes. No original state captured.

## Disable Sudden Motion Sensor (`disable-sudden-motion`)

Retired: this preference does not configure the hardware motion sensor and has no demonstrated SSD performance benefit.

- Target `com.apple.PowerManagement Sudden-Motion-Sensor (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Retired: this preference does not configure the hardware motion sensor and has no demonstrated SSD performance benefit.
- Activation — May require reopening the affected app or signing out.
- Rollback — Retired. No operations available.

## Disable Disk Image Verification (`disk-verify`)

Skips integrity verification before mounting disk images. This trades safety for speed.

- Target `com.apple.frameworks.diskimages skip-verify (bool) = true`
- Medium risk · Disk · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## App Switcher on Every Display (`dock-all-displays`)

Shows the Command-Tab switcher across displays.

- Target `com.apple.dock appswitcher-all-displays (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Auto-hide Dock (`dock-autohide`)

Automatically hides and shows the Dock.

- Target `com.apple.dock autohide (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Dim Hidden Apps (`dock-dim-hidden`)

Makes icons translucent when their app is hidden.

- Target `com.apple.dock showhidden (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Fast Dock Animation (`dock-fastanim`)

Speeds up the Dock sliding animation.

- Target `com.apple.dock autohide-time-modifier (float) = 0.2`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Mission Control: Group by App (`dock-group-windows`)

Groups windows belonging to the same application.

- Target `com.apple.dock expose-group-apps (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Small Icon Size (`dock-icon-size-small`)

Sets Dock icon size to 36 pixels (compact).

- Target `com.apple.dock tilesize (int) = 36`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Running App Indicators (`dock-indicators`)

Shows a dot under each running app.

- Target `com.apple.dock show-process-indicators (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Position on Left (`dock-left`)

Moves the Dock to the left edge of the screen.

- Target `com.apple.dock orientation (string) = left`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Magnify Icons (`dock-magnify`)

Enlarges icons under the pointer.

- Target `com.apple.dock magnification (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Magnify to 96 Pixels (`dock-magnify-size`)

Sets the enlarged size when magnification is enabled.

- Target `com.apple.dock largesize (int) = 96`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Minimize Into App Icon (`dock-minimize-to-app`)

Minimizes windows into their application icon instead of the right side.

- Target `com.apple.dock minimize-to-application (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Disable Launch Animation (`dock-no-launch-animation`)

Disables the icon launch animation. Does not change application startup time.

- Target `com.apple.dock launchanim (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Remove Auto-hide Delay (`dock-nodly`)

Removes the hover delay before the Dock appears.

- Target `com.apple.dock autohide-delay (float) = 0`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Running Apps Only (`dock-running-only`)

Hides pinned apps while closed. Saved pins remain in preferences.

- Target `com.apple.dock static-only (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Use Scale Effect (`dock-scale-effect`)

Changes the minimize effect from Genie to Scale (faster).

- Target `com.apple.dock mineffect (string) = scale`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Scroll to Open (`dock-scroll-open`)

Scroll up over an icon to see app windows or open a stack.

- Target `com.apple.dock scroll-to-open (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Hide Recent Apps (`dock-show-recent`)

Hides the recent applications section in the Dock.

- Target `com.apple.dock show-recents (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Slow Motion with Shift (`dock-slow-motion`)

Requests slow animations when holding Shift during supported operations.

- Target `com.apple.dock slow-motion-allowed (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Spring Loading (`dock-spring-load`)

Allows dragging items over Dock icons to activate the destination.

- Target `com.apple.dock enable-spring-load-actions-on-all-items (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Dock: Highlight Stack Items (`dock-stack-highlight`)

Highlights the item under the pointer in grid stacks.

- Target `com.apple.dock mouse-over-hilite-stack (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable .DS_Store on Network Volumes (`ds-store-network`)

Prevents the creation of .DS_Store files on SMB/NFS mounts.

- Target `com.apple.desktopservices DSDontWriteNetworkStores (bool) = true`
- Low risk · Network Storage · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable .DS_Store on USB Volumes (`ds-store-usb`)

Prevents the creation of .DS_Store files on removable USB media.

- Target `com.apple.desktopservices DSDontWriteUSBStores (bool) = true`
- Low risk · Disk · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Print: Expand Modern Dialog (`expand-print-dialog`)

Requests expanded print options in apps using the second print panel preference.

- Target `NSGlobalDomain PMPrintingExpandedStateForPrint2 (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Always Expand Save/Open Dialogs (`expand-save-dialog`)

Shows expanded file picker dialogs by default.

- Target `NSGlobalDomain NSNavPanelExpandedStateForSaveMode2 (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Fast Mission Control (`expose-fast`)

Speeds up Mission Control animations.

- Target `com.apple.dock expose-animation-duration (float) = 0.1`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Fast Key Repeat Rate (`fast-key-repeat`)

Sets a very fast key repeat rate.

- Target `NSGlobalDomain KeyRepeat (int) = 2`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Fit Columns to Filenames (`finder-auto-size-columns`)

Requests automatic column sizing in Finder column view. Behavior can vary by release.

- Target `com.apple.finder _FXEnableColumnAutoSizing (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Open Home on New Window (`finder-default-path`)

Sets new Finder windows to open to your home directory instead of Recents.

- Target `com.apple.finder NewWindowTarget (string) = PfHm`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Internal Disks on Desktop (`finder-desktop-disks`)

Shows internal volumes when desktop icons are visible.

- Target `com.apple.finder ShowHardDrivesOnDesktop (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: External Disks on Desktop (`finder-desktop-external`)

Shows external drives when desktop icons are visible.

- Target `com.apple.finder ShowExternalHardDrivesOnDesktop (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Removable Media on Desktop (`finder-desktop-media`)

Shows mounted removable media when desktop icons are visible.

- Target `com.apple.finder ShowRemovableMediaOnDesktop (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Servers on Desktop (`finder-desktop-servers`)

Shows mounted network shares when desktop icons are visible.

- Target `com.apple.finder ShowMountedServersOnDesktop (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Keep Folders First (`finder-folders-first`)

Places folders before files when sorting by name.

- Target `com.apple.finder _FXSortFoldersFirst (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Hide Desktop Icons (`finder-hide-desktop`)

Hides desktop items. Files remain available in the Desktop folder.

- Target `com.apple.finder CreateDesktop (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Default to List View (`finder-list-view`)

Sets the default view style for all Finder folders to List View.

- Target `com.apple.finder FXPreferredViewStyle (string) = Nlsv`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Disable Window Animations (`finder-no-animations`)

Requests reduced Finder window and Get Info animations. Effect varies by macOS release.

- Target `com.apple.finder DisableAllAnimations (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Full Path in Window Title (`finder-posix-title`)

Shows the POSIX folder path in Finder window titles.

- Target `com.apple.finder _FXShowPosixPathInTitle (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Enable Finder Quit Menu (`finder-quit`)

Adds 'Quit' to Finder's menu so you can close all windows.

- Target `com.apple.finder QuitMenuItem (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Finder: Search Current Folder (`finder-search-current`)

Starts Finder searches in the current folder. Choose This Mac when a wider search is needed.

- Target `com.apple.finder FXDefaultSearchScope (string) = SCcf`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Enable Firewall Stealth Mode (`firewall-stealth`)

Drops ICMP ping requests and doesn't answer closed TCP/UDP ports (requires Admin).

- Medium risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/libexec/ApplicationFirewall/socketfilterfw`
- Stealth mode requires an enabled application firewall to provide protection; this tweak does not enable the firewall.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Flush DNS Cache (`flush-dns`)

Clears the mDNSResponder and dscacheutil DNS cache. This is a one-shot action and cannot be reverted.

- Medium risk · Network · macOS 11+ · amd64, arm64
- Requires `/usr/bin/dscacheutil`, `/usr/bin/killall`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Signals mDNSResponder; one-shot action.
- Rollback — One-shot action. Cannot be undone.

## Keyboard: Static Focus Ring (`focus-no-animation`)

Disables focus ring animation in supported controls.

- Target `NSGlobalDomain NSUseAnimatedFocusRing (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Use Google DNS (8.8.8.8) (`google-dns`)

Sets your Wi-Fi DNS servers to Google's public resolvers (Requires Admin).

- Low risk · Network · macOS 11+ · amd64, arm64
- Requires `/usr/sbin/networksetup`
- Wi-Fi hardware/service and administrator permissions are required. DNS entries target the service named Wi-Fi; renamed services are not inferred.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Keyboard: Tab Through All Controls (`keyboard-all-controls`)

Enables keyboard navigation through controls in supported dialogs and apps. Reopen apps to pick up the preference.

- Target `NSGlobalDomain AppleKeyboardUIMode (int) = 3`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Launchpad: Seven Columns (`launchpad-reset-grid`)

Requests seven Launchpad columns on macOS versions that include Launchpad; leaves the row count unchanged.

- Target `com.apple.dock springboard-columns (int) = 7`
- Low risk · System · macOS 11+, before 26 · amd64, arm64
- Requires `/usr/bin/defaults`
- Tahoe uses Spotlight's app browser; Launchpad grid preferences have no supported target.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Power: Enable Low Power Mode (`low-power-mode`)

Asks macOS to reduce energy use across all power profiles, potentially reducing performance.

- Low risk · System · macOS 12+ · amd64, arm64
- Requires `/usr/bin/pmset`
- Requires lowpowermode in every reported power profile; availability depends on hardware.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Mail: Copy Addresses as Plain Text (`mail-copy-plain`)

Copies email addresses without names when copying from Mail.

- Target `com.apple.mail AddressesIncludeNameOnPasteboard (bool) = false`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Mail: Disable Inline Attachments (`mail-disable-inline`)

Always shows attachments at the end instead of inline.

- Target `com.apple.mail DisableInlineAttachmentViewing (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Menus: Action Icons (`menu-icons`)

Requests icons for supported menu actions.

- Target `NSGlobalDomain NSMenuEnableActionImages (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Menu Bar: Flash Time Separators (`menubar-flash-clock`)

Makes the clock in the menu bar flash the time separators.

- Target `com.apple.menuextra.clock FlashDateSeparators (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — SystemUIServer is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Messages: Disable Read Receipts (`messages-readreq`)

Globally disables sending read receipts in iMessage.

- Target `com.apple.iChat smcReadReceiptsEnabled (bool) = false`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Mute Startup Chime (`mute-chime`)

Disables the classic Mac startup sound (requires Admin).

- Medium risk · Low Level · macOS 11+ · amd64, arm64
- Requires `/usr/sbin/nvram`
- Firmware and hardware dependent. Sound > Play sound on startup is the supported interface; restores the recorded on, off or absent state.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Disable Extension Change Warning (`no-ext-warning`)

Disables the warning dialog when changing a file extension.

- Target `com.apple.finder FXEnableExtensionChangeWarning (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Show Finder Path Bar (`path-bar`)

Displays the path bar at the bottom of Finder windows.

- Target `com.apple.finder ShowPathbar (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Expand Print Panel by Default (`print-panel-expanded`)

Always show the expanded print dialog.

- Target `NSGlobalDomain PMPrintingExpandedStateForPrint (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Printer: Quit When Finished (`printer-auto-quit`)

Requests that the printer application quit after its jobs finish.

- Target `com.apple.print.PrintingPrefs Quit When Finished (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Quarantine Warning (`quarantine-no-warning`)

Skips the 'Downloaded from Internet' warning (use cautiously!).

- Target `com.apple.LaunchServices LSQuarantine (bool) = false`
- High risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Safari: Backspace Goes Back (`safari-backspace-back`)

Enables using Backspace key to navigate back in Safari.

- Target `com.apple.Safari com.apple.Safari.ContentPageGroupIdentifier.WebKit2BackspaceKeyNavigationEnabled (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Safari: Enable Develop Menu (`safari-dev`)

Shows the web inspector and developer tools in Safari.

- Target `com.apple.Safari IncludeDevelopMenu (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Safari: Disable Auto-Open (`safari-no-autoopen`)

Stops Safari from automatically opening downloaded 'safe' files.

- Target `com.apple.Safari AutoOpenSafeDownloads (bool) = false`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Safari: Prevent Auto-Play Videos (`safari-no-autoplay`)

Retired: the old inline-playback key does not control autoplay. Use Safari Settings > Websites > Auto-Play.

- Target `com.apple.Safari WebKitMediaPlaybackAllowsInline (bool) = false`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Retired: the old inline-playback key does not control autoplay. Use Safari Settings > Websites > Auto-Play.
- Activation — Safari is signaled; reopen ordinary applications.
- Rollback — Retired. No operations available.

## Safari: Show Full URL (`safari-show-full-url`)

Displays the complete website address in the address bar.

- Target `com.apple.Safari ShowFullURLInSmartSearchField (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Expand Save Panel by Default (`save-panel-expanded`)

Always show the expanded save dialog instead of the compact one.

- Target `NSGlobalDomain NSNavPanelExpandedStateForSaveMode (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Save to Disk (Not iCloud) Default (`save-to-disk`)

Defaults saving new documents to local disk instead of iCloud.

- Target `NSGlobalDomain NSDocumentSaveNewDocumentsToCloud (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Screenshots: Copy to Clipboard (`screenshot-clipboard`)

Sends supported captures to the clipboard instead of saving a file. Paste before copying something else.

- Target `com.apple.screencapture target (string) = clipboard`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — SystemUIServer is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Screenshots: Save as JPG (`screenshot-format-jpg`)

Changes screenshot format from PNG to JPG for smaller file sizes.

- Target `com.apple.screencapture type (string) = jpg`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — SystemUIServer is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Screenshots: Include Date in Filename (`screenshot-include-date`)

Adds date/time to screenshot filenames.

- Target `com.apple.screencapture include-date (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — SystemUIServer is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Screenshots: Save to ~/Pictures/Screenshots (`screenshot-location`)

Saves screenshots in Pictures/Screenshots. Creates the folder if needed; rollback restores the previous location and keeps captured files.

- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — SystemUIServer
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt. The folder and captured files remain.

## Screenshots: Skip Floating Thumbnail (`screenshot-no-thumbnail`)

Skips the editing thumbnail so file output is available without waiting for it to disappear.

- Target `com.apple.screencapture show-thumbnail (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — SystemUIServer is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Screenshots: Remember Selection (`screenshot-remember-selection`)

Keeps the previous capture selection for repeated screenshots.

- Target `com.apple.screencapture save-selections (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — SystemUIServer is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Screenshots: Disable Shadow (`screenshot-shadow`)

Disables the drop shadow effect on individual window screenshots.

- Target `com.apple.screencapture disable-shadow (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — SystemUIServer is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Scroll Bars: Jump to Click (`scroll-jump`)

Click the scroll bar track to jump directly to that position.

- Target `NSGlobalDomain AppleScrollerPagingBehavior (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Scrolling: Disable Animation (`scroll-no-animation`)

Requests immediate scrolling in supported views.

- Target `NSGlobalDomain NSScrollAnimationEnabled (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Short Key Repeat Delay (`short-key-delay`)

Sets a short delay until key repeat starts.

- Target `NSGlobalDomain InitialKeyRepeat (int) = 15`
- Low risk · Other · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Show All File Extensions (`show-extensions`)

Always display file extensions in the filesystem mapping.

- Target `NSGlobalDomain AppleShowAllExtensions (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Show Hidden Files (`show-hidden-files`)

Reveals hidden items (dotfiles) in the Finder.

- Target `com.apple.finder AppleShowAllFiles (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Show ~/Library Folder (`show-library`)

Reveals the user Library folder in Finder; rollback restores its original hidden flag.

- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/stat`, `/usr/bin/chflags`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — None
- Rollback — Restore only the recorded Library hidden flag.

## Sidebar: Small Icons (`sidebar-small`)

Requests compact sidebar rows in Finder and other supported apps.

- Target `NSGlobalDomain NSTableViewDefaultSizeMode (int) = 1`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Spaces: Stay on Current Desktop (`spaces-no-switch`)

Stops automatic Space switching when activating an app with windows elsewhere.

- Target `NSGlobalDomain AppleSpacesSwitchOnActivate (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Spaces: Keep Desktop Order (`spaces-stable-order`)

Stops Mission Control from reordering Spaces based on recent use.

- Target `com.apple.dock mru-spaces (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Dock is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Enable Spring-Loaded Folders (`spring-loading`)

Opens a folder while hovering over it during a drag.

- Target `NSGlobalDomain com.apple.springing.enabled (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Remove Spring-Loading Delay (`spring-loading-delay`)

Removes the drag-hover delay when spring-loaded folders are enabled; folders may open more easily during a drag.

- Target `NSGlobalDomain com.apple.springing.delay (float) = 0`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Stage Manager: Show All App Windows (`stage-manager-all-windows`)

Shows an application's windows together when selected in Stage Manager.

- Target `com.apple.WindowManager AppWindowGroupingBehavior (bool) = true`
- Low risk · System · macOS 13+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Requires Stage Manager and suitable hardware. Source-reviewed; visible effect unverified.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Enable Stage Manager (`stage-manager-enable`)

Organizes application windows into Stage Manager groups.

- Target `com.apple.WindowManager GloballyEnabled (bool) = true`
- Low risk · System · macOS 13+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Requires Stage Manager and suitable hardware. Source-reviewed; visible effect unverified.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Stage Manager: Hide Desktop Files (`stage-manager-hide-desktop`)

Hides desktop items while Stage Manager is active.

- Target `com.apple.WindowManager HideDesktop (bool) = true`
- Low risk · System · macOS 13+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Stage Manager: Hide Recent Apps (`stage-manager-hide-strip`)

Automatically hides the recent-app strip while Stage Manager is enabled.

- Target `com.apple.WindowManager AutoHide (bool) = true`
- Low risk · System · macOS 13+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Requires Stage Manager and suitable hardware. Source-reviewed; visible effect unverified.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Stage Manager: Hide Widgets (`stage-manager-hide-widgets`)

Hides widgets while Stage Manager is active.

- Target `com.apple.WindowManager StageManagerHideWidgets (bool) = true`
- Low risk · System · macOS 14+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Show Finder Status Bar (`status-bar`)

Displays the status bar containing disk space in the Finder.

- Target `com.apple.finder ShowStatusBar (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Text: Show Control Characters (`text-control-characters`)

Requests visible control characters in compatible text views.

- Target `NSGlobalDomain NSTextShowsControlCharacters (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## TextEdit: Default to Plain Text (`textedit-plain`)

Sets TextEdit to use plain text for new documents instead of Rich Text.

- Target `com.apple.TextEdit RichText (int) = 0`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Trackpad: Enable Three-Finger Drag (`three-finger-drag`)

Updates internal and Bluetooth trackpad preferences together. Sign out/in if needed; requires trackpad hardware.

- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Internal and Bluetooth trackpad preferences are checked together. Trackpad hardware required; sign out/in if settings are not picked up.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Tiling: Disable Edge Drag (`tiling-no-edge-drag`)

Prevents accidental tiling when dragging windows to screen edges.

- Target `com.apple.WindowManager EnableTilingByEdgeDrag (bool) = false`
- Low risk · System · macOS 15+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Sequoia window-tiling preference; source-reviewed, not VM-tested. Sign out/in if not picked up.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Tiling: Remove Window Margins (`tiling-no-margins`)

Uses the available area without gaps between tiled windows.

- Target `com.apple.WindowManager EnableTiledWindowMargins (bool) = false`
- Low risk · System · macOS 15+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Sequoia window-tiling preference; source-reviewed, not VM-tested. Sign out/in if not picked up.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Tiling: Disable Top-Edge Fill (`tiling-no-top-fill`)

Stops dragging a window to the menu bar from filling the screen.

- Target `com.apple.WindowManager EnableTopTilingByEdgeDrag (bool) = false`
- Low risk · System · macOS 15+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Sequoia window-tiling preference; source-reviewed, not VM-tested. Sign out/in if not picked up.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Tiling: Enable Option-Drag (`tiling-option-drag`)

Enables holding Option while dragging to tile windows.

- Target `com.apple.WindowManager EnableTilingOptionAccelerator (bool) = true`
- Low risk · System · macOS 15+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Sequoia window-tiling preference; source-reviewed, not VM-tested. Sign out/in if not picked up.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Time Machine: Don't Prompt for New Disks (`tm-no-prompt`)

Prevents Time Machine from asking to use newly connected drives for backups.

- Target `com.apple.TimeMachine DoNotOfferNewDisksForBackup (bool) = true`
- Low risk · Disk · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Background Disk I/O Throttling (`tm-no-throttle`)

Temporarily removes system-wide low-priority disk I/O throttling, including Time Machine. Can increase foreground contention and energy use; resets at reboot.

- Medium risk · Disk · macOS 11+ · amd64, arm64
- Requires `/usr/sbin/sysctl`
- System-wide background I/O throttle, not a battery-specific setting. Kernel key availability is probed.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Trackpad: Enable Tap to Click (`trackpad-tap-click`)

Updates internal and Bluetooth trackpad preferences together. Sign out/in if needed; requires trackpad hardware.

- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Internal and Bluetooth trackpad preferences are checked together. Trackpad hardware required; sign out/in if settings are not picked up.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Disable Empty Trash Warning (`trash-no-warning`)

Skips the 'Are you sure?' dialog when emptying the trash.

- Target `com.apple.finder WarnOnEmptyTrash (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — Finder is signaled; reopen ordinary applications.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Enable Verbose Boot (`verbose-boot`)

Shows verbose text on startup instead of the Apple logo (requires Admin).

- Medium risk · Low Level · macOS 11+ · amd64
- Requires `/usr/sbin/nvram`
- Intel startup diagnostic; Apple silicon does not provide the same verbose-boot workflow. Firmware protections may reject writes.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Keep Wi-Fi Enabled (`wifi-power`)

Turns on Wi-Fi. Restoring a previously powered-off interface disconnects Wi-Fi.

- Low risk · Network · macOS 11+ · amd64, arm64
- Requires `/usr/sbin/networksetup`
- Wi-Fi hardware/service and administrator permissions are required. DNS entries target the service named Wi-Fi; renamed services are not inferred.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore captured command state from the first receipt.

## Disable Window Animations (`win-anim-off`)

Disables standard macOS window opening and closing animations.

- Target `NSGlobalDomain NSAutomaticWindowAnimationsEnabled (bool) = false`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Windows: Drag from Anywhere (`window-drag-anywhere`)

Try Control-Command-drag inside a window to move it without grabbing its title bar.

- Target `NSGlobalDomain NSWindowShouldDragOnGesture (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Windows: Prefer Tabs (`window-prefer-tabs`)

Requests tabs for new documents in apps supporting window tabs.

- Target `NSGlobalDomain AppleWindowTabbingMode (string) = always`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Windows: Reduce Wallpaper Tint (`window-reduce-tint`)

Reduces wallpaper color tinting on window surfaces.

- Target `NSGlobalDomain AppleReduceDesktopTinting (bool) = true`
- Low risk · System · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Source reviewed. A matching preference does not verify visible behavior on this macOS release.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.

## Xcode: Use All CPU Cores for Building (`xcode-faster-build`)

Enables parallel builds using all available CPU cores in Xcode.

- Low risk · Apps · macOS 11+ · amd64, arm64
- Unverified Xcode scheduling override; old detection accepted any integer and rollback discarded the original value. Use Xcode's build settings and measure your project.
- Activation — May require reopening the affected app or signing out.
- Rollback — Retired. No operations available.

## Xcode: Show Build Time (`xcode-show-build-time`)

Displays build duration in the Xcode activity viewer.

- Target `com.apple.dt.Xcode ShowBuildOperationDuration (bool) = true`
- Low risk · Apps · macOS 11+ · amd64, arm64
- Requires `/usr/bin/defaults`
- Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.
- Activation — May require reopening the affected app or signing out.
- Rollback — Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt.
