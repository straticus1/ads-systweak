package tweaks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ScreenshotLocationTweak resolves the current user's home at operation time.
// Its preference uses the same typed rollback receipts as scalar defaults tweaks.
type ScreenshotLocationTweak struct{ *DefaultsTweak }

func newScreenshotLocationTweak() *ScreenshotLocationTweak {
	return &ScreenshotLocationTweak{NewDefaultsTweak("screenshot-location", "Screenshots: Save to ~/Pictures/Screenshots", "Saves screenshots in Pictures/Screenshots. Creates the folder if needed; rollback restores the previous location and keeps captured files.", CategorySystem, RiskLow, "com.apple.screencapture", "location", "string", "", "SystemUIServer")}
}

func (s *ScreenshotLocationTweak) resolved() (*DefaultsTweak, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	copy := *s.DefaultsTweak
	copy.targetVal = filepath.Join(home, "Pictures", "Screenshots")
	return &copy, nil
}

func (s *ScreenshotLocationTweak) Probe() ProbeResult { return s.ProbeContext(context.Background()) }
func (s *ScreenshotLocationTweak) ProbeContext(ctx context.Context) ProbeResult {
	d, err := s.resolved()
	if err != nil {
		return ProbeResult{State: ProbeError, Err: err}
	}
	return d.ProbeContext(ctx)
}

func (s *ScreenshotLocationTweak) IsApplied() (bool, error) {
	p := s.Probe()
	return p.Applied, p.Err
}

func (s *ScreenshotLocationTweak) Apply() error {
	d, err := s.resolved()
	if err != nil {
		return err
	}
	if !DryRun {
		if err := os.MkdirAll(d.targetVal.(string), 0o755); err != nil {
			return fmt.Errorf("create screenshot directory: %w", err)
		}
	}
	return d.Apply()
}

// RetiredTweak keeps old IDs visible so saved plans report a reason instead of
// silently losing settings. It never executes the obsolete mutation.
type RetiredTweak struct {
	Tweak
	reason string
}

func Retire(t Tweak, reason string) Tweak   { return &RetiredTweak{t, reason} }
func (r *RetiredTweak) Description() string { return r.reason }
func (r *RetiredTweak) Probe() ProbeResult {
	return ProbeResult{State: ProbeUnsupported, Err: fmt.Errorf("%s: %s", r.ID(), r.reason)}
}
func (r *RetiredTweak) IsApplied() (bool, error) { return false, r.Probe().Err }
func (r *RetiredTweak) Apply() error             { return r.Probe().Err }
func (r *RetiredTweak) Revert() error            { return r.Probe().Err }

func init() {
	Register(NewDefaultsTweak("finder-search-current", "Finder: Search Current Folder", "Starts Finder searches in the current folder. Choose This Mac when a wider search is needed.", CategorySystem, RiskLow, "com.apple.finder", "FXDefaultSearchScope", "string", "SCcf", "Finder"))
	Register(NewDefaultsTweak("finder-folders-first", "Finder: Keep Folders First", "Places folders before files when sorting by name.", CategorySystem, RiskLow, "com.apple.finder", "_FXSortFoldersFirst", "bool", true, "Finder"))
	Register(NewDefaultsTweak("finder-posix-title", "Finder: Full Path in Window Title", "Shows the POSIX folder path in Finder window titles.", CategorySystem, RiskLow, "com.apple.finder", "_FXShowPosixPathInTitle", "bool", true, "Finder"))
	Register(NewDefaultsTweak("finder-no-animations", "Finder: Disable Window Animations", "Requests reduced Finder window and Get Info animations. Effect varies by macOS release.", CategorySystem, RiskLow, "com.apple.finder", "DisableAllAnimations", "bool", true, "Finder"))
	Register(NewDefaultsTweak("spring-loading", "Enable Spring-Loaded Folders", "Opens a folder while hovering over it during a drag.", CategorySystem, RiskLow, "NSGlobalDomain", "com.apple.springing.enabled", "bool", true, "Finder"))
	Register(NewDefaultsTweak("spring-loading-delay", "Remove Spring-Loading Delay", "Removes the drag-hover delay when spring-loaded folders are enabled; folders may open more easily during a drag.", CategorySystem, RiskLow, "NSGlobalDomain", "com.apple.springing.delay", "float", float64(0), "Finder"))
	Register(NewDefaultsTweak("dock-no-launch-animation", "Dock: Disable Launch Animation", "Disables the icon launch animation. Does not change application startup time.", CategorySystem, RiskLow, "com.apple.dock", "launchanim", "bool", false, "Dock"))
	Register(NewDefaultsTweak("spaces-stable-order", "Spaces: Keep Desktop Order", "Stops Mission Control from reordering Spaces based on recent use.", CategorySystem, RiskLow, "com.apple.dock", "mru-spaces", "bool", false, "Dock"))
	Register(NewDefaultsTweak("keyboard-all-controls", "Keyboard: Tab Through All Controls", "Enables keyboard navigation through controls in supported dialogs and apps. Reopen apps to pick up the preference.", CategoryOther, RiskLow, "NSGlobalDomain", "AppleKeyboardUIMode", "int", 3, ""))
	Register(NewDefaultsTweak("printer-auto-quit", "Printer: Quit When Finished", "Requests that the printer application quit after its jobs finish.", CategoryApps, RiskLow, "com.apple.print.PrintingPrefs", "Quit When Finished", "bool", true, ""))
}

// LibraryVisibilityTweak captures only the hidden flag and leaves other flags intact.
type LibraryVisibilityTweak struct{ *CommandTweak }

func newLibraryVisibilityTweak() *LibraryVisibilityTweak {
	return &LibraryVisibilityTweak{NewCommandTweak("show-library", "Show ~/Library Folder", "Reveals the user Library folder in Finder; rollback restores its original hidden flag.", CategorySystem, RiskLow, "", "", "", false)}
}

func libraryPath() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, "Library"), err
}

func (l *LibraryVisibilityTweak) Probe() ProbeResult {
	path, err := libraryPath()
	if err != nil {
		return ProbeResult{State: ProbeError, Err: err}
	}
	out, err := RunCommand("/usr/bin/stat", "-f", "%f", path)
	if err != nil {
		return classifyProbeError(err, false)
	}
	flags, err := strconv.ParseUint(strings.TrimSpace(out), 10, 32)
	if err != nil {
		return ProbeResult{State: ProbeError, Err: fmt.Errorf("read Library flags: %w", err)}
	}
	return appliedProbe(flags&0x8000 == 0) // Darwin UF_HIDDEN
}

func (l *LibraryVisibilityTweak) IsApplied() (bool, error) {
	p := l.Probe()
	return p.Applied, p.Err
}

func (l *LibraryVisibilityTweak) Apply() error {
	if DryRun {
		fmt.Println("[DRY RUN] Capture Library hidden flag and reveal folder")
		return nil
	}
	p := l.Probe()
	if p.Err != nil {
		return p.Err
	}
	state := "hidden"
	if p.Applied {
		state = "nohidden"
	}
	if err := saveCommandState(l.id, state); err != nil {
		return err
	}
	return l.setFlag("nohidden")
}

func (l *LibraryVisibilityTweak) setFlag(flag string) error {
	path, err := libraryPath()
	if err != nil {
		return err
	}
	_, err = RunCommand("/usr/bin/chflags", flag, path)
	return err
}

func (l *LibraryVisibilityTweak) Revert() error {
	if DryRun {
		fmt.Println("[DRY RUN] Restore Library hidden flag")
		return nil
	}
	flag, err := loadCommandState(l.id)
	if err != nil {
		return err
	}
	if flag != "hidden" && flag != "nohidden" {
		return fmt.Errorf("invalid Library hidden flag receipt %q", flag)
	}
	if err := l.setFlag(flag); err != nil {
		return err
	}
	return consumeCommandState(l.id)
}
