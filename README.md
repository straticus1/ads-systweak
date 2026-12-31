# After Dark System Tools

An open-source macOS tweaker with 100+ catalog entries for Finder, Dock, input, apps,
networking, power, privacy, and developer workflows. It includes a native GUI,
a scriptable CLI, staged plans, risk labels, and rollback receipts.

> This project changes system and application preferences. Review every plan,
> especially Medium- and High-risk changes, and keep a current backup of your Mac.

## What it does

- Probes each tweak as applied, off, unsupported, permission denied, or errored.
- Fails closed when current state cannot be determined.
- Stages desired changes and shows a Terraform-style plan before applying them.
- Hides High-risk tweaks behind a session-only Danger Zone warning, acknowledgement,
  and exact typed phrase in both visual interfaces.
- Requires a separate confirmation before every High-risk apply or revert; revealing
  the controls never preapproves execution.
- Saves typed preference values and supported command state before first mutation.
- Restores from receipts only after a successful rollback.
- Offers a local web UI protected by same-origin and CSRF checks.
- Provides read-only [Mac Diagnostics](docs/NATIVE-DIAGNOSTICS.md) for power, disks,
  snapshots, app services/VPNs, log errors and privacy/entitlement readiness.
- Adds [receipt inspection, restore previews, redacted activity and config transfer](docs/RECOVERY.md).
- Keeps analytics disabled unless `ADS_ANALYTICS_ENABLED=true` is explicitly set.

Examples include showing hidden files, Finder path/status bars, Safari's developer
menu, faster Dock and Mission Control animations, screenshot preferences, keyboard
and trackpad settings, firewall stealth mode, Time Machine controls, and diagnostic
views for modern system and kernel extensions.

## Build and run

Go 1.25.7 or later is required (as declared in `go.mod`), with cgo and a recent
Xcode macOS SDK for the native frameworks.

```bash
git clone https://github.com/straticus1/ads-systweak.git
cd ads-systweak
go build -o ads-systweak .

# Native GUI
./ads-systweak gui

# Local web UI
./ads-systweak web
```

The application is not yet distributed as a signed and notarized release. Building
from source avoids implying that an unsigned development binary is production-ready.

## CLI workflow

```bash
# Check this Mac and the system tools the application can use
./ads-systweak doctor

# Read-only native diagnostics (or use the Mac Diagnostics tab)
./ads-systweak native
./ads-systweak native power --json

# Inspect available tweaks and one tweak's status
./ads-systweak list
./ads-systweak status show-hidden-files

# Stage, review, and apply a preset
./ads-systweak preset stage developer-mode
./ads-systweak plan
./ads-systweak apply
```

`force-apply` bypasses desired-state staging, but it does not bypass compatibility,
state-probe, backup, or execution errors.

The CLI intentionally remains explicit rather than hiding IDs: selecting a High-risk
tweak by ID or applying a reviewed CLI plan is treated as an administrative workflow.
The native and web interfaces keep those tweaks out of ordinary lists and search until
the operator unlocks Danger Zone for that session.

## Presets

- **Developer Mode** enables developer-oriented Finder, Safari, Terminal, and text
  editing preferences.
- **Privacy & Hardening** groups privacy-related settings and firewall hardening;
  review the plan because availability varies by macOS release and permissions.
- **Maximum Performance** changes interface animation delays only. It does not
  disable security controls, search, backups, or filesystem integrity checks.

The **Focused Navigation** preset adds stable Spaces ordering, current-folder
Finder search, folders-first sorting, and Tab navigation through controls. Ten new
preferences and the corrected/retired entries are documented in the
[tweak refinement audit](docs/TWEAK-AUDIT.md), including provenance and testing limits.

## State and rollback

Desired state and pre-approvals live in `~/.ads-systweak.json`. Preference and
command-state receipts live in `~/.ads-systweak-backups/`. These files are written
atomically with owner-only permissions.

Rollback is exact for supported scalar `defaults` values and command tweaks that
capture their original state. A receipt is retained if restoration fails. Revert refuses to change a preference
when its original-state receipt is missing. One-shot
actions and settings for which macOS exposes no reliable prior state are not claimed
to be reversible. See [docs/SAFETY.md](docs/SAFETY.md) for the detailed model.

## Compatibility

Every tweak now includes macOS version boundaries, architecture restrictions,
review notes, sources, activation guidance and per-version evidence tags. The
catalog targets Tahoe 26.6.2; unverified settings are labeled honestly, and known
incompatibilities are blocked even through direct CLI commands.

```bash
./ads-systweak catalog --os 26.6.2 --arch arm64
./ads-systweak catalog --os 26.6.2 --arch arm64 --json
```

Fourteen further settings cover window tiling, Stage Manager, desktop behavior,
screenshots and Finder. See the [compatibility policy](docs/COMPATIBILITY.md) and
[complete 107-entry matrix](docs/COMPATIBILITY-MATRIX.md). Source review and unit
checks do not certify all visible effects on Tahoe.

- Runtime mutations are supported on macOS only; other operating systems receive a
  warning and report mutation requirements as unsupported.
- The current compatibility pass was exercised on macOS 15.7.4 (Intel) and checks
  for required tools at runtime instead of assuming that every macOS release has
  identical commands.
- Some preferences are application- or release-specific. Missing commands, paths,
  permissions, and unreadable state are surfaced rather than interpreted as “off.”
- Administrator authentication is required for privileged operations.

Run `./ads-systweak doctor` when reporting a compatibility issue and include its
output, the failing tweak ID, and the error message. Do not include secrets or other
unrelated system information.

## Development

```bash
go test ./...
go test -race ./pkg/...
go vet ./...
go build ./...
```

New tweaks should use direct argument execution, define explicit compatibility
requirements, return structured probe states, declare an honest risk level, and add
tests for apply, probe, and rollback behavior. Avoid shell-string interpolation and
avoid promising reversibility without an exact restoration receipt.

## Status and roadmap

This remains a development project. Signing/notarization, packaged releases,
cross-version VM testing, and broader hardware testing are still outstanding. See
[TODO.md](TODO.md) for the current roadmap.

Licensed under the [MIT License](LICENSE).

## Find and manage individual settings

Open **Built-in Tweaks** in the native GUI or **System Tweaks** in the web
interface. Search by ID, preference key or name. Combine category, risk,
platform eligibility, restart text and the latest tested macOS version
(`none` for missing evidence). Test evidence may cover only a file operation.
See [all settings and rollback behavior](docs/TWEAKS.md) and the
[compatibility matrix](docs/COMPATIBILITY-MATRIX.md).

```sh
./ads-systweak catalog --search dock --risk low --availability available
./ads-systweak catalog --category System --restart Finder --tested none --json
./ads-systweak stage dock-dim-hidden dock-scroll-open
./ads-systweak plan --json
./ads-systweak apply
./ads-systweak status dock-dim-hidden --json
./ads-systweak stage --revert dock-scroll-open
./ads-systweak stage --remove dock-dim-hidden
./ads-systweak completion zsh > _ads-systweak
```

Place the completion file on your zsh `fpath`. Cobra also generates bash,
fish and PowerShell completions. `list --json` probes all entries. For
automation, inspect each returned state for unsupported or failed checks.
`stage --remove` stops managing an ID without changing the Mac.
`stage --revert` requests rollback on the next apply if the target is active.
Restore from Recovery for a saved value that has since drifted.
An existing preference that already matches the target has no receipt until
the tool actually writes it. One-shot actions run individually.

## Signed community presets

Community files use the strict version 1 config schema. An example is
`{"version":1,"desired_state":{"dock-dim-hidden":true}}`. Sign the exact
file bytes using Ed25519 and encode the signature and raw public key as
standard base64. Verify the public key independently of the download.

```sh
./ads-systweak config import community.json --preview \
  --trusted-key "$PUBLIC_KEY" --signature "$SIGNATURE" --allow dock-dim-hidden
```

Repeat without `--preview` to confirm staging. The signed mode allows
only merge operations enabling named, explicitly granted Low-risk scalar
preferences from the built-in registry. It accepts no commands, new keys,
preapprovals or rollback requests. Review with `plan` before applying.
Plain config import is for your own trusted files and skips signature checks.

See the [changelog](CHANGELOG.md) and [universal build and installation guide](docs/RELEASE.md).
