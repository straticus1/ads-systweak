# Changelog

## Unreleased

- Added 36 preferences for Dock and hot corners, Finder, window management, scrolling, text input, screenshots and Stage Manager.
- Added native, web and CLI filters, keyboard focus for web switches, inline troubleshooting and a generated [tweak reference](docs/TWEAKS.md).
- Added CLI staging by ID, completion, observed-state JSON and signed, permission-limited community preset imports.
- Fixed boolean restoration from numeric receipts. Wi-Fi power, startup mute and firewall stealth mode now require an original-state receipt for rollback. Earlier versions did not record these states.
- Replaced built-in privileged command templates with validated operations. Plans block conflicting DNS providers and repeated one-shot actions. Ordinary app preferences now wait for manual relaunch.
- Added disposable macOS preference tests and local universal app packaging with a separate release signing and notarization path.
