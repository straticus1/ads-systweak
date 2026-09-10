# Tweak refinement audit

This pass adds ten scalar preference tweaks and fixes execution, detection, and
rollback errors. These changes target navigation and interface friction. They do
not establish a CPU, storage-throughput, or application-startup speedup.

## New settings

All ten additions use direct `defaults` arguments and typed first-write receipts.
A missing key means no explicit override, not proof that macOS supports the key.
A successful probe confirms the stored preference, not the visible UI effect.

| ID | Preference | Intended effect / activation |
| --- | --- | --- |
| `finder-search-current` | Finder `FXDefaultSearchScope=SCcf` | Search the current folder first; Finder restart |
| `finder-folders-first` | Finder `_FXSortFoldersFirst=true` | Group folders first when sorting by name; Finder restart |
| `finder-posix-title` | Finder `_FXShowPosixPathInTitle=true` | Show full folder path in window title; Finder restart |
| `finder-no-animations` | Finder `DisableAllAnimations=true` | Request reduced Finder animations; release-dependent |
| `spring-loading` | Global `com.apple.springing.enabled=true` | Open hovered folders during drag; Finder restart |
| `spring-loading-delay` | Global `com.apple.springing.delay=0` | Remove hover delay; requires spring loading enabled |
| `dock-no-launch-animation` | Dock `launchanim=false` | Remove launch animation; Dock restart |
| `spaces-stable-order` | Dock `mru-spaces=false` | Preserve desktop ordering; Dock restart |
| `keyboard-all-controls` | Global `AppleKeyboardUIMode=3` | Navigate controls with Tab; reopen affected apps |
| `printer-auto-quit` | PrintingPrefs `Quit When Finished=true` | Request printer-app exit when jobs finish |

Preference provenance: the author's [macOS defaults script](https://github.com/mathiasbynens/dotfiles/blob/main/.macos)
and [Spaces configuration](https://github.com/tamlyn/.dotfiles/blob/master/macos-settings.sh).
These are implementation references, not an Apple compatibility guarantee. The
new **Focused Navigation** preset groups search, sorting, Spaces, and Tab controls.

## Corrected behavior

- Numeric probes compare parsed values. Float comparisons tolerate representational
  noise from `defaults`; malformed and non-finite values are errors.
- Defaults writes and helpers pass argument arrays, including strings and keys with
  spaces. Unsupported target types fail before backup or mutation.
- App restart commands preserve names such as `Google Chrome`. An already stopped
  app is harmless; permission failures still propagate. System UI services relaunch
  through macOS; ordinary apps may need reopening.
- Revert requires a receipt. It no longer deletes an arbitrary preference when no
  original value was saved. Previously applied legacy tweaks may lack receipts;
  restore those settings through the relevant macOS/app settings interface.
- Screenshot location compares the complete home-relative path, creates the target
  directory, and restores the prior preference through a typed receipt. Rollback
  leaves the directory and captured files intact.
- Library visibility reads the numeric `UF_HIDDEN` bit, instead of looking for a
  `nohidden` word that `ls` does not reliably print. Receipts restore only that flag,
  preserving unrelated flags. The bit is defined in [Apple's stat.h](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/sys/stat.h).
- Missing executables are unsupported, not absent preferences. Unexpected command
  probe output is an error rather than silently becoming off. Legacy shell probes
  that themselves suppress errors still need separate migration.
- Launchpad's label now describes the one setting it actually writes: seven columns.
  Its row count is unchanged; macOS releases without Launchpad have no UI effect.
- `tm-no-throttle` is Medium risk and describes system-wide low-priority disk I/O
  throttling. This is not a battery-only Time Machine setting; see [Apple's I/O
  implementation](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/miscfs/specfs/spec_vnops.c).
- Developer Mode no longer bundles the unverified Xcode concurrency override.
  Privacy & Hardening no longer describes `.DS_Store` suppression as USB tracking
  protection and no longer includes the ineffective Safari autoplay tweak.

## Retired entries

Old IDs remain in the catalog as unsupported so previously staged plans fail with
an explanation. Apply and revert are blocked; existing receipts are retained.

- `safari-no-autoplay`: inline playback is not an autoplay policy. Use [Safari's
  Websites > Auto-Play settings](https://support.apple.com/guide/safari/stop-autoplay-videos-ibrw29c6ecf8/mac).
- `disable-sudden-motion`: the preference had no demonstrated hardware-control or
  SSD performance effect. It is no longer offered as an optimization.

## Validation limits

Unit tests cover literal arguments, numeric detection, malformed values, missing
receipts, restart failures, exact screenshot paths, Library flags and rollback,
retired entries, and apply/probe/revert dispatch for every new setting. The host is
macOS 15.7.4 (Intel). A macOS integration test also applies and restores real
hidden flags on disposable Library directories, covering both original flag states.
Live system preferences were not changed as part of this audit.
Cross-version UI effects and hardware performance still require disposable macOS VM
and hardware testing. Other legacy registry entries have not all been certified.
