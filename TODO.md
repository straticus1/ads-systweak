# Roadmap

The initial safety overhaul is complete: direct argument execution, structured probe
states, typed first-write rollback receipts, atomic private state, exact restoration
for supported command tweaks, guarded localhost mutations, plan confirmation, risk
metadata, capability checks, and a modern extension inventory are implemented and
covered by tests.

The visual interfaces also hide all High-risk tweaks behind a session-only Danger
Zone. Unlocking requires an acknowledgement and exact typed phrase; the web API
enforces a memory-only capability, and execution retains a separate confirmation.

The refinement pass adds ten preference tweaks, fixes numeric detection and direct
preference execution, adds exact screenshot/Library rollback, and retires two
misleading entries. See [docs/TWEAK-AUDIT.md](docs/TWEAK-AUDIT.md) for sources and limits.

The scan/wizard review is documented in [docs/REVIEW-2026-09.md](docs/REVIEW-2026-09.md).
Current scan coverage and limitations are in [docs/SCANS-AND-WIZARD.md](docs/SCANS-AND-WIZARD.md).
Unchecked items below remain work; hardware, signing and entitlement tasks require
external validation or credentials.

Recovery, activity logging and config transfer are documented in
[docs/RECOVERY.md](docs/RECOVERY.md), including the remaining validation limits.

See [the changelog](CHANGELOG.md), [tweak reference](docs/TWEAKS.md) and
[release guide](docs/RELEASE.md). Disposable tests cover scalar preferences
and Library flags. Hardware and application behavior remain separate checks.
Keyboard access and labels were improved. VoiceOver validation is pending.

## Release blockers

- [ ] Exercise every mutating tweak in disposable macOS VMs, recording expected
  apply/probe/revert behavior for each supported OS release.
- [ ] Run hardware-specific checks on Intel and Apple silicon Macs, especially NVRAM,
  power, networking, firewall, and security-related operations.
- [ ] Decide and document the supported macOS version range from that test matrix.
- [x] Add CI for unit tests, race tests, vet, builds, and registry validation
  on macOS 15/26 Intel and Apple silicon (remote runs pending).
- [ ] Produce a signed, hardened-runtime, notarized universal application bundle.
- [x] Add release automation, checksums, a changelog, and installation instructions.
- [ ] Capture current screenshots only after the release UI is frozen.

## Safety and correctness

- [x] Add VM integration tests that verify actual state before and after rollback.
- [x] Add an in-app receipt inspector/export flow without exposing unrelated values.
- [x] Add a “restore all” preview showing exactly which receipts are actionable.
- [x] Replace remaining legacy privileged command strings with narrowly typed helpers.
- [x] Attach provenance, version/architecture boundaries, and scoped test evidence
  to every registry entry; expose metadata in CLI and visual interfaces.
- [ ] Complete visible-effect and hardware validation for all unverified entries
  in docs/COMPATIBILITY-MATRIX.md.
- [x] Bound shared command execution, diagnostics, wizard scans and staging; add
  cancellation for scans and native plan checks. See docs/SCANS-AND-WIZARD.md.
- [x] Extend cancellation to remaining legacy standalone command flows.
- [x] Add structured, redacted audit logs for plans and command outcomes.

## macOS-native capabilities

- [x] Add `SMAppService` status for this app and bundled helpers. Keep the legacy
  inventory explicitly scoped; Apple does not expose all apps through this API.
- [x] Add Endpoint Security entitlement/client readiness diagnostics with no events.
- [ ] Validate Endpoint Security on a provisioned build; event subscriptions remain
  separate work requiring a clear diagnostic use case.
- [x] Add app-owned Personal VPN/packet-tunnel status through NetworkExtension.
- [ ] Validate successful VPN queries with signed entitlements and app-owned fixtures.
- [x] Add bounded `OSLogStore` error/fault metadata queries for system-tool failures.
- [x] Add Disk Arbitration descriptions and mounted-volume policy flags.
- [x] Add read-only startup APFS snapshots and Time Machine activity views.
- [x] Add IOKit power sources, reported battery health, thermal/low-power state and
  power assertion diagnostics.
- [x] Add non-prompting privacy preflight checks and TCC-facing guidance.
- [ ] Validate native diagnostics on Tahoe and Apple silicon, plus packaged-app
  service status and VoiceOver behavior. See docs/NATIVE-DIAGNOSTICS.md.
- [x] Support signed community presets with schema validation, explicit per-ID
  capabilities and no shell execution. See the README for the trust model.
- [ ] Extend the format to define new sandboxed preference targets beyond
  built-in Low-risk scalar settings.

## Product and UX

- [x] Search and filter by category, risk, support state, restart requirement, and
  last-tested macOS version.
- [x] Show probe errors and remediation inline rather than only in dialogs or CLI text.
- [x] Add config import/export with validation, diff preview, and secret-safe output.
- [x] Add shell completion and machine-readable JSON output for automation.
- [x] Add progress and cancellation for native plan checks, progress and stop after
  the current change for execution, and scan/cancel/review flows in both wizards.
- [x] Add profile-based, explainable Low-risk preference recommendations.
- [x] Improve accessibility, keyboard navigation, and VoiceOver labeling.
- [x] Write per-tweak documentation explaining effect, risk, requirements, and exact
  rollback behavior.

## Distribution and community

- [x] Add issue templates that request `doctor` output and a tweak ID.
- [x] Add contributor guidance and a checklist for safe tweak submissions.
- [ ] Publish a Homebrew cask only after signing/notarization and release automation.
- [x] Consider fleet/MDM workflows as a separate authenticated product architecture;
  do not extend the loopback web server into a remote management service.

## Explicit non-goals

- Bypassing Gatekeeper, SIP, TCC, or other macOS security controls.
- Claiming unsupported settings are reversible.
- Restoring guessed “factory defaults” when the original value was not recorded.
- Accepting arbitrary shell fragments from the GUI, API, config, or community catalog.
- Enabling analytics without explicit operator opt-in.
