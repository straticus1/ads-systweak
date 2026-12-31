# macOS compatibility and validation

The target for this catalog pass is **macOS Tahoe 26.6.2**, the latest release
listed in [Apple's Tahoe update notes](https://support.apple.com/en-us/122868)
on September 10, 2026. The development host runs macOS 15.7.4, build 24G508,
Intel. No full Tahoe UI validation has been performed here.

Every one of the 107 entries has metadata, including the retired entries. See the
[generated matrix](COMPATIBILITY-MATRIX.md) for an exhaustive per-ID inventory.

## Metadata contract

`catalog --json` and the web tweak API expose:

- `minVersion` and exclusive `beforeVersion`: enforced numeric version boundaries.
  The default minimum of 11 is a project baseline, not an introduction date.
- `architectures`: permitted Go architecture names, `amd64` and/or `arm64`.
- `requirements`: required local tools/paths checked at runtime.
- `versions`: evidence for majors 11, 12, 13, 14, 15 and 26. `unverified` permits
  use with an honest label; `unsupported` reflects a version bound or retirement.
- `tested`: explicit version, build, architecture and scope of tests actually run.
  Library file-flag tests on temporary directories do not certify Finder's UI.
- `sources`, `reviewedOn`, `restart`, `notes` and `retired`: provenance, activation
  guidance and limitations. A source reference is not a supported-version claim.

Future releases are labeled unverified unless an upper bound excludes them.
Unknown OS versions, failed host detection, non-macOS hosts, unsupported
architectures, missing tools, and retired settings block catalog mutations.
Version detection is cached once per process and has a five-second timeout.

CLI previews do not spoof the runtime used by Apply/Revert. The wrapper around
all registered tweaks enforces compatibility even for `force-apply` and
`force-revert`. Apply also rejects failed probes. Revert may restore a receipt
when a current preference cannot be read, but never bypasses version constraints.

```bash
# No preference reads or mutations; inspect the catalog for another Mac.
ads-systweak catalog --os 26.6.2 --arch arm64
ads-systweak catalog --os 15.7.4 --arch amd64 --availability unsupported
ads-systweak catalog --os 26.6.2 --arch arm64 --json
```

`--availability available` means the version/architecture rules permit the tweak.
It does not mean hardware, permissions, applications, or visible effects have
been verified. The normal `list` and `status` commands still probe actual state.

## Catalog repairs

- Battery percentage now uses `-currentHost com.apple.controlcenter
  BatteryShowPercentage -bool true`. The old menu-extra string stopped working
  with macOS 11. [Home Manager's migration guidance](https://github.com/nix-community/home-manager/blob/master/modules/targets/darwin/user-defaults/default.nix)
  explicitly identifies the replacement and host scope.
- Host-scoped receipts use a distinct identity and restore with `-currentHost`.
  User-wide and host-scoped values cannot overwrite each other's receipts. These
  remain local-machine receipts, not a format for moving restores between Macs.
- Tap-to-click checks and snapshots all four preferences. Three-finger drag checks
  both trackpad domains and removes the unrelated three-finger swipe override.
  All group receipts are captured before the first write; interrupted restoration
  can retry remaining receipts. [Trackpad preference definitions](https://github.com/nix-darwin/nix-darwin/blob/master/modules/system/defaults/trackpad.nix).
- DNS probes require the exact ordered resolver pair and reject unexpected command
  output. The Wi-Fi service name remains explicit; renamed services are not guessed.
- Low Power Mode inspects every reported power profile. Missing capability is
  unsupported, mixed enabled/disabled profiles are off, and malformed state is an
  error. The I/O-throttle probe reads and validates the scalar directly.
- Power Chime now uses typed preference receipts and a direct restart command.
- Launchpad columns are blocked from 26 onward; Tahoe's [app browser lives in
  Spotlight](https://support.apple.com/guide/mac-help/mh35840/mac).
- The old Gatekeeper `--master-disable` command is blocked from 15 onward. The
  locally installed `spctl(8)` manual documents changed global-control semantics;
  we do not substitute a command that merely reveals a settings option and call
  it successful disabling.
- Verbose boot is restricted to Intel. Firmware protections and hardware can still
  reject NVRAM operations.
- The Xcode concurrency override and incorrectly unprivileged captive-portal write
  are retired. Saved IDs remain visible with reasons. They join the previously
  retired Safari autoplay and sudden-motion entries.

Other legacy settings retain unverified labels. In particular, Safari and other
app-specific keys can change independently of macOS; firmware and low-level
commands still need hardware testing. Several legacy command tweaks still lack
exact prior-state capture. This pass does not certify them merely by attaching a
version tag.

## Fourteen additions

| IDs | Purpose | Minimum |
| --- | --- | --- |
| `tiling-no-margins`, `tiling-no-edge-drag`, `tiling-no-top-fill`, `tiling-option-drag` | Adjust Sequoia window tiling | 15 |
| `stage-manager-enable`, `stage-manager-hide-strip`, `stage-manager-all-windows` | Control Stage Manager layout | 13 |
| `desktop-no-click-reveal`, `desktop-hide-widgets` | Adjust Sonoma desktop behavior | 14 |
| `screenshot-no-thumbnail`, `screenshot-remember-selection` | Reduce capture friction | Catalog baseline 11 |
| `finder-auto-size-columns`, `desktop-folders-first` | Improve filename and folder navigation | Catalog baseline 11 |
| `always-show-scrollbars` | Keep navigation controls visible | Catalog baseline 11 |

Key/type references come from the maintained nix-darwin
[WindowManager](https://github.com/nix-darwin/nix-darwin/blob/master/modules/system/defaults/WindowManager.nix),
[screencapture](https://github.com/nix-darwin/nix-darwin/blob/master/modules/system/defaults/screencapture.nix),
[Finder](https://github.com/nix-darwin/nix-darwin/blob/master/modules/system/defaults/finder.nix),
and [global defaults](https://github.com/nix-darwin/nix-darwin/blob/master/modules/system/defaults/NSGlobalDomain.nix)
modules. Apple documents window tiling's [Sequoia introduction](https://support.apple.com/en-ie/120283).
The **Modern Window Workflow** preset combines tiling margins, Option-drag,
stable Spaces and wallpaper-click behavior. These target workflow friction, not
measured CPU or storage improvements.

## Repeatable verification

The GitHub Actions workflow covers macOS 15 and 26 on Intel and Apple silicon,
using [GitHub's explicit runner labels](https://docs.github.com/en/actions/reference/runners/github-hosted-runners).
It runs unit tests, race checks, vet, builds, JavaScript syntax validation and
catalog-documentation consistency. These jobs have been added locally; they have
not been run remotely as part of this change.

Tests execute real `chflags` apply/probe/revert only in disposable directories.
Other preference mutations are mocked. No personal preferences are changed.

For a tweak to gain full tested evidence, use a disposable macOS user/VM and record:

1. Exact macOS version/build, architecture, hardware requirements and app version.
2. Initial stored value and visible behavior.
3. Apply result, subsequent probe and actual visible effect after activation.
4. Restore result, exact original state, and behavior after restarting/signing in.
5. Missing-key, custom-value and permission-denial cases.

Never infer UI compatibility solely from `defaults write` succeeding: macOS accepts
unknown keys. Preserve the distinction between source review, scalar round-trip
checks, and actual UI/hardware validation.

Regenerate the exhaustive matrix from the registry:

```bash
go run . catalog --os 26.6.2 --arch arm64 --json > /tmp/ads-catalog.json
python3 scripts/catalog-matrix.py < /tmp/ads-catalog.json > docs/COMPATIBILITY-MATRIX.md
```

## Disposable rollback checks

On a disposable macOS runner, use
`go test -count=1 -v ./pkg/tweaks -run 'TestDisposableDefaultsRoundTrip|TestLibraryVisibilityOnDarwin'`.
The suite uses absolute temporary plist paths for all four scalar types,
checks both missing and pre-existing keys, and tests the Library hidden flag
on disposable folders. It never redirects real application preferences.
The Intel macOS 15.7.4 run covered these storage operations only.
Record per-application visible effects and hardware checks separately.

## Managed deployments

Fleet management belongs in a separate authenticated product using managed
profiles, device identity, authorization and a distinct audit trail. Keep
this app's web interface on loopback. Config files do not grant remote access.
