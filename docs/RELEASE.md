# Building and installing the app

Use a Mac with Xcode command line tools and the Go version specified in
`go.mod`. Run `go test ./...` and `go vet ./...` before packaging.

## Local development

Run `./scripts/release.sh --local`. The script builds the cgo native GUI
for Intel and Apple silicon, creates a universal binary, checks both slices
and verifies an ad hoc signature. Open the printed app path in Finder.
Use the executable under `Contents/MacOS/ads-systweak` for CLI commands.
This local build has no Developer ID or Apple notarization.

## Distribution

Review the changelog and set the version in `cmd/root.go`. Provision a
Developer ID Application certificate and a notarytool keychain profile
outside the repository. Run the following only when ready to submit the
bundle to Apple.

```sh
SIGN_IDENTITY="Developer ID Application: Publisher (TEAMID)" \
NOTARY_PROFILE="release-profile" ./scripts/release.sh
```

The script signs with the hardened runtime, submits a ZIP, waits for approval,
staples the ticket and runs Gatekeeper assessment before creating the final
archive and SHA-256 file. Distribute only that final archive and checksum.
Entitlement-dependent diagnostics require separate provisioning and testing.
No GitHub release or Homebrew cask is published by this script.

Download both files to the same directory. Run
`shasum -a 256 -c ads-systweak-VERSION-universal.zip.sha256` with the actual
version in the filename. After verification, extract the ZIP and drag
After Dark System Tools.app to Applications. Launch it from Finder or run
`"/Applications/After Dark System Tools.app/Contents/MacOS/ads-systweak" doctor`.
