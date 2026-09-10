#!/usr/bin/env python3
"""Read-only native smoke checks; print scope/status, never diagnostic contents."""
import argparse
import json
import platform
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("binary")
parser.add_argument("sections", nargs="*")
args = parser.parse_args()
sections = args.sections or ["power", "disks", "backups", "services", "network", "logs", "permissions", "endpoint"]
print(f"Host: macOS {platform.mac_ver()[0]} / {platform.machine()}", flush=True)
for section in sections:
    process = subprocess.run([args.binary, "native", section, "--json"], capture_output=True, text=True, timeout=25)
    if process.returncode:
        raise SystemExit(f"{section}: failed (exit {process.returncode}); run the diagnostic directly for details")
    result = json.loads(process.stdout)
    assert result["id"] == section
    assert result["status"] in ("ok", "partial", "unavailable")
    assert isinstance(result["summary"], str) and result["summary"]
    if result["status"] != "ok":
        assert result.get("warnings") or result.get("summary")
    print(f"{section}: {result['status']} ({len(result.get('warnings', []))} warnings)", flush=True)
