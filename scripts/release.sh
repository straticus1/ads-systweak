#!/bin/bash
# Build locally. Only the signed path produces a distribution archive.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(awk '/^const Version = / {gsub(/"/,"",$4);print $4}' cmd/root.go)
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
mkdir -p dist
work=$(mktemp -d "$PWD/dist/build.XXXXXXXX")
app="$work/After Dark System Tools.app"
exe="$app/Contents/MacOS/ads-systweak"
mkdir -p "$(dirname "$exe")"
for arch in amd64 arm64; do
  CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" go build -trimpath -o "$work/$arch" .
done
lipo -create "$work/amd64" "$work/arm64" -output "$exe"
lipo "$exe" -verify_arch arm64 x86_64
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>ads-systweak</string>
<key>CFBundleIdentifier</key><string>com.afterdarksys.ads-systweak</string>
<key>CFBundleName</key><string>After Dark System Tools</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$version</string>
<key>CFBundleVersion</key><string>$version</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
plutil -lint "$app/Contents/Info.plist"
if [[ ${1:-} == --local ]]; then
  codesign --force --sign - "$app"
  codesign --verify --strict "$app"
  echo "Local ad hoc build only: $app"
  exit 0
fi
: "${SIGN_IDENTITY:?Set SIGN_IDENTITY to your Developer ID Application identity}"
: "${NOTARY_PROFILE:?Set NOTARY_PROFILE to your notarytool keychain profile}"
codesign --force --options runtime --timestamp --sign "$SIGN_IDENTITY" "$app"
codesign --verify --strict --verbose "$app"
ditto -c -k --keepParent "$app" "$work/submit.zip"
xcrun notarytool submit "$work/submit.zip" --keychain-profile "$NOTARY_PROFILE" --wait
xcrun stapler staple "$app"
xcrun stapler validate "$app"
spctl --assess --type execute "$app"
archive="ads-systweak-$version-universal.zip"
ditto -c -k --keepParent "$app" "$work/$archive"
(cd "$work" && shasum -a 256 "$archive" > "$archive.sha256")
echo "Verified archive and checksum in $work"
