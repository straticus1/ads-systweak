# Scans and recommendation wizard

The web interface has these read-only inventories:

| View | Checks | Limits |
| --- | --- | --- |
| Tweaks | Current preference or command state, compatibility and probe errors | A stored preference does not prove a visible effect on an unverified OS |
| Defaults | Preference domains and typed keys | Some domains require additional access |
| Autoruns | Launch agents/daemons, legacy login items, cron, kernel/system extensions | Legacy login-item inventory is incomplete; system daemon load state is not inferred from the user launchctl list |
| TCPView | TCP/UDP sockets, process, endpoints, state | Other users' sockets may be inaccessible; live polling does not overlap |
| Process Explorer | CPU/memory, command lines, files, dylibs, sockets, pipes, environment | Access depends on process ownership and macOS permissions; values may be sensitive |
| Reliability | Crash, hang, panic, spin and wakeup report files, newest 200 results | File inventory, not Unified Logging; modern report content is only summarized |
| Mac Diagnostics | Public macOS frameworks and read-only snapshot/backup tools | See [native diagnostics](NATIVE-DIAGNOSTICS.md) for per-API scopes and entitlement requirements |
| Tweak Wizard | Relevant Low-risk preference states selected from profile answers | Curated preference suggestions, not a benchmark or exhaustive performance diagnosis |

The wizard is available in both native and web interfaces. Choose general,
developer, creative or office use; navigation, responsiveness or focus; and whether
this Mac uses a trackpad or network shares. Scan progress counts actual completed
probes. Cancel stops scanning and prevents staging an incomplete result.

Each recommendation explains the profile match, observed state, compatibility and
activation requirements. Already applied, unsupported, denied and failed checks
are not recommended. Select results and stage them; staging rechecks the settings
and saves the desired configuration without applying preferences. The web wizard
then offers a separate review/apply step. In the native interface, use Apply Staged
Changes. An existing native staged plan may also contain other selections, which
remain subject to the normal risk checks and confirmation.

Apply progress counts attempted operations. Stop takes effect after the current
change finishes, preserving its rollback receipt. Rescan to confirm the remaining
work. Preference animations can change perceived responsiveness; no CPU, memory or
disk throughput improvement is claimed.

Diagnostic commands and preference probes have a 15-second limit. Other commands
through the shared runner default to 30 seconds; administrator prompts have a
two-minute allowance. Wizard scans and native plan checks have a three-minute
limit, and staging rechecks have a one-minute limit. Cancellation cannot undo an
operation already committed by an external program.

If a scan reports denied access, inspect the named error and the app's macOS
Privacy & Security permissions. Grant only the access needed for that view, then
retry. The app does not bypass privacy controls. Partial inventories show warnings
rather than presenting a command failure as an empty result.
