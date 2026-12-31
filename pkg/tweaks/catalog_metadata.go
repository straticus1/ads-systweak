package tweaks

import (
	"fmt"
	"strconv"
	"strings"
)

const nixDefaults = "https://github.com/nix-darwin/nix-darwin/blob/master/modules/system/defaults/"
const legacyDefaults = "https://github.com/mathiasbynens/dotfiles/blob/main/.macos"

func catalogMetadata(t Tweak) Metadata {
	m := Metadata{
		MinVersion: "11", Architectures: []string{"amd64", "arm64"},
		Sources: []string{legacyDefaults}, ReviewedOn: "2026-09-10",
		Restart: "May require reopening the affected app or signing out.",
		Notes:   "Legacy preference reviewed for execution and rollback. UI effect remains unverified on each macOS release. Minimum 11 is the catalog baseline, not a claim about when the key was introduced.",
	}
	base := t
	if r, ok := base.(*RequiredTweak); ok {
		m.Requirements = append(m.Requirements, r.requirements...)
		base = r.Tweak
	}
	if r, ok := base.(*RetiredTweak); ok {
		m.Retired = true
		m.Notes = r.reason
		base = r.Tweak
	}
	switch base.(type) {
	case *DefaultsTweak, *DefaultsGroup, *ScreenshotLocationTweak:
		m.Rollback = "Restore each recorded scalar with its original type or delete the key if originally absent. Requires a first-write receipt."
	case *switchTweak, *managedCommand, *ValueCommandTweak:
		m.Rollback = "Restore captured command state from the first receipt."
	case *LibraryVisibilityTweak:
		m.Rollback = "Restore only the recorded Library hidden flag."
	case *ActionTweak:
		m.OneShot = true
		m.Rollback = "One-shot action. Cannot be undone."
	default:
		m.Rollback = "No original state captured."
	}
	if d, ok := base.(*DefaultsTweak); ok {
		m.Preference = fmt.Sprintf("%s %s (%s) = %v", d.domain, d.key, d.valType, d.targetVal)
		if d.currentHost {
			m.Preference = "Current host: " + m.Preference
		}
		m.Requirements = append(m.Requirements, "/usr/bin/defaults")
		if d.restartApp != "" {
			m.Restart = d.restartApp + " is signaled; reopen ordinary applications."
		}
		modules := map[string]string{"com.apple.finder": "finder", "com.apple.dock": "dock", "NSGlobalDomain": "NSGlobalDomain", "com.apple.screencapture": "screencapture", "com.apple.WindowManager": "WindowManager", "com.apple.controlcenter": "controlcenter", "com.apple.AppleMultitouchTrackpad": "trackpad"}
		if module := modules[d.domain]; module != "" {
			m.Sources = append(m.Sources, nixDefaults+module+".nix")
		}
	}
	switch t.ID() {
	case "disable-inline-prediction", "desktop-hide-icons":
		m.MinVersion = "14"
	case "screenshot-location":
		m.Rollback += " The folder and captured files remain."
		m.Requirements = []string{"/usr/bin/defaults"}
		m.Sources = []string{nixDefaults + "screencapture.nix"}
		m.Restart = "SystemUIServer"
	case "show-library":
		m.Requirements = []string{"/usr/bin/stat", "/usr/bin/chflags"}
		m.Sources = []string{"https://github.com/apple-oss-distributions/xnu/blob/main/bsd/sys/stat.h"}
		m.Restart = "None"
		m.Tested = []TestEvidence{{Version: "15.7.4", Build: "24G508", Architecture: "amd64", Scope: "apply/probe/revert hidden flag on disposable directories; not Finder UI"}}
	case "launchpad-reset-grid":
		m.BeforeVersion = "26"
		m.Notes = "Tahoe uses Spotlight's app browser; Launchpad grid preferences have no supported target."
		m.Sources = []string{"https://support.apple.com/guide/mac-help/mh35840/mac"}
	case "disable-gatekeeper":
		m.Rollback = "Enables assessment. No original state captured."
		m.BeforeVersion = "15"
		m.Notes = "Global spctl assessment changes are unavailable from Sequoia onward. Use Privacy & Security for individual applications."
		m.Sources = []string{"https://developer.apple.com/documentation/macos-release-notes/macos-15-release-notes"}
	case "verbose-boot":
		m.Architectures = []string{"amd64"}
		m.Requirements = []string{"/usr/sbin/nvram"}
		m.Notes = "Intel startup diagnostic; Apple silicon does not provide the same verbose-boot workflow. Firmware protections may reject writes."
	case "mute-chime":
		m.Requirements = []string{"/usr/sbin/nvram"}
		m.Notes = "Firmware and hardware dependent. Sound > Play sound on startup is the supported interface; restores the recorded on, off or absent state."
	case "low-power-mode":
		m.MinVersion = "12"
		m.Requirements = []string{"/usr/bin/pmset"}
		m.Notes = "Requires lowpowermode in every reported power profile; availability depends on hardware."
	case "tm-no-throttle":
		m.Requirements = []string{"/usr/sbin/sysctl"}
		m.Sources = []string{"https://github.com/apple-oss-distributions/xnu/blob/main/bsd/miscfs/specfs/spec_vnops.c"}
		m.Notes = "System-wide background I/O throttle, not a battery-specific setting. Kernel key availability is probed."
	case "firewall-stealth":
		m.Requirements = []string{"/usr/libexec/ApplicationFirewall/socketfilterfw"}
		m.Notes = "Stealth mode requires an enabled application firewall to provide protection; this tweak does not enable the firewall."
	case "disable-spotlight":
		m.Rollback = "Enables indexing on all volumes. No original state captured."
		m.Requirements = []string{"/usr/bin/mdutil"}
		m.Notes = "Legacy all-volume operation lacks exact per-volume rollback. Particularly disruptive to Tahoe's Spotlight app browser."
	case "wifi-power", "cloudflare-dns", "google-dns":
		m.Requirements = []string{"/usr/sbin/networksetup"}
		m.Notes = "Wi-Fi hardware/service and administrator permissions are required. DNS entries target the service named Wi-Fi; renamed services are not inferred."
	case "flush-dns":
		m.Requirements = []string{"/usr/bin/dscacheutil", "/usr/bin/killall"}
		m.Restart = "Signals mDNSResponder; one-shot action."
	case "clear-quarantine":
		m.Requirements = []string{"/usr/bin/xattr"}
		m.Notes = "One-shot security-attribute removal; not a performance optimization."
	case "trackpad-tap-click", "three-finger-drag":
		m.Requirements = []string{"/usr/bin/defaults"}
		m.Sources = []string{nixDefaults + "trackpad.nix"}
		m.Notes = "Internal and Bluetooth trackpad preferences are checked together. Trackpad hardware required; sign out/in if settings are not picked up."
	case "battery-percent":
		m.Sources = []string{nixDefaults + "controlcenter.nix"}
		m.Notes = "Uses the Control Center boolean preference rather than the obsolete menuextra string. Battery hardware required. Tahoe UI effect needs testing."
	case "disable-captive":
		m.Retired = true
		m.Notes = "System preference requires privileged writes but the old implementation used user defaults and had no privileged receipt restoration. Use network settings; automatic mutation is disabled."
	case "xcode-faster-build":
		m.Retired = true
		m.Notes = "Unverified Xcode scheduling override; old detection accepted any integer and rollback discarded the original value. Use Xcode's build settings and measure your project."
	}
	if m.Retired {
		m.Rollback = "Retired. No operations available."
	}
	if strings.HasPrefix(t.ID(), "tiling-") {
		m.MinVersion = "15"
		m.Notes = "Sequoia window-tiling preference; source-reviewed, not VM-tested. Sign out/in if not picked up."
	}
	if strings.HasPrefix(t.ID(), "stage-manager-") {
		m.MinVersion = "13"
		m.Notes = "Requires Stage Manager and suitable hardware. Source-reviewed; visible effect unverified."
	}
	if t.ID() == "desktop-no-click-reveal" || t.ID() == "desktop-hide-widgets" || t.ID() == "stage-manager-hide-widgets" {
		m.MinVersion = "14"
		m.Notes = "Sonoma desktop behavior preference; source-reviewed, visible effect unverified."
	}
	for _, major := range []int{11, 12, 13, 14, 15, 26} {
		p := Platform{OS: "darwin", Architecture: "amd64", Version: strconv.Itoa(major)}
		status, note := "unverified", "No full apply/probe/revert UI validation on this macOS release."
		if err := m.Check(p); err != nil {
			status, note = "unsupported", err.Error()
		}
		m.Versions = append(m.Versions, VersionEvidence{Major: major, Status: status, Note: note})
	}
	return m
}
