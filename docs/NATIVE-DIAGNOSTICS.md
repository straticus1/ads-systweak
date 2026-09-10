# Native macOS diagnostics

Open **Mac Diagnostics** in the native or web interface, choose a section, and
press **Scan**. Progress is indeterminate while macOS handles the request. Cancel
terminates the diagnostic subprocess. These views never change settings, mount
volumes, start backups, register services, connect VPNs or subscribe to security events.

CLI examples:

```sh
ads-systweak native
ads-systweak native power
ads-systweak native disks --json
ads-systweak native backups --json
```

| Section | Implementation | Scope and limitations |
| --- | --- | --- |
| Power | IOKit Power Sources, IOPMCopyAssertionsStatus, NSProcessInfo | Charge, supplied battery health, thermal pressure, low-power mode and assertion counts. Missing health values are not estimated. Charge capacity is not battery wear. |
| Disks | Disk Arbitration plus getmntinfo | Mounted local device-backed volumes; read-only, no-exec, no-suid and no-device-file flags. Unmounted disks and network mounts are outside this inventory. |
| Backups | `diskutil apfs listSnapshots /`, `tmutil listlocalsnapshots /`, `tmutil status` | Startup-volume snapshots and current backup activity. No snapshot deletion, mounting, backup start or policy changes. |
| Services | SMAppService | Main app and bundled login helpers, agents and daemons. Requires macOS 13+ and an app bundle. This API cannot enumerate other apps' services. |
| Network | NEVPNManager and NETunnelProviderManager | App-owned Personal VPN and packet tunnels, gated by the matching signed entitlements. Reports enabled/connection state, never credentials, endpoints or routing secrets. Other apps' configurations are not visible. |
| Logs | OSLogStore | Latest 50 error/fault records within five minutes for defaults, launchctl, pmset and ads-systweak. Only date/process/subsystem/category/level are returned; message text is omitted. Requires local-store access. Empty results do not establish success. |
| Permissions | AXIsProcessTrusted, CGPreflightScreenCaptureAccess | Non-prompting checks only. Full Disk Access is not guessed; Automation is target-specific and not requested. Attribution may depend on the launching terminal or signed app. |
| Endpoint Security | Signing entitlement check, es_new_client/es_delete_client | Readiness probe only, with no event subscriptions. A valid entitlement, OS-required privileges and user privacy approval are still required. |

## Process and access boundaries

Objective-C framework bindings are built into the Go executable through cgo. The
collector launches a copy of that executable with a private, fixed diagnostic
argument, before CLI/UI initialization, on its original OS thread. This permits
main-thread NetworkExtension callbacks while keeping synchronous XPC calls out of
the GUI process. Each request has a 20-second outer deadline. Backup commands have
six-second individual limits; VPN callback waits have eight-second individual
limits. At most two collectors run concurrently in one app instance. Cancellation
kills the child, and the native result is accepted only if its ID and status match
the requested section. Non-macOS and no-cgo builds report unavailable.

The web collector requires the existing same-origin mutation token even though it
is read-only. Results stay local and are not sent to analytics. A result can be
`ok`, `partial`, or `unavailable`; execution failures are returned as errors. Scan
availability is separate from the state of the machine.

## Build and verification

Build normally with a recent Xcode macOS SDK and cgo enabled. No runtime Swift
compiler or downloaded helper is required. The ordinary build deliberately does
not add restricted entitlements or request extra privacy permissions. Entitlements
must be provisioned and signed for a release; adding a plist alone is insufficient.

```sh
go test ./...
go test -race ./pkg/...
go vet ./...
go build -o /tmp/ads-native-check .
python3 scripts/native-smoke.py /tmp/ads-native-check
```

Local smoke verification on macOS 15.7.4 / Intel: power, disks, backups, logs and
privacy checks returned `ok`; unbundled services and unsigned VPN/Endpoint Security
checks returned `unavailable` with explanations. Unit tests, race tests, vet and
build passed. Race linking emits an LC_DYSYMTAB toolchain warning; the test
executables still link and pass.

The smoke script runs read-only checks and prints status counts without diagnostic
contents. Successful capability-gated queries require a signed, provisioned app
on appropriate test hardware. UI/VoiceOver acceptance, Tahoe/Apple-silicon native
validation, and the entitled success paths remain separate release checks.

## API references

- [SMAppService](https://developer.apple.com/documentation/servicemanagement/smappservice)
- [App-owned tunnel configuration scope](https://developer.apple.com/documentation/networkextension/netunnelprovidermanager)
- [Disk Arbitration description](https://developer.apple.com/documentation/diskarbitration/dadiskcopydescription(_:))
- [OSLogStore](https://developer.apple.com/documentation/oslog/oslogstore)
- [Endpoint Security requirements](https://developer.apple.com/videos/play/wwdc2020/10159/)
