#!/usr/bin/env python3
"""Render the registry's metadata JSON as a deterministic Markdown matrix."""
import json
import sys

catalog = json.load(sys.stdin)
versions = [11, 12, 13, 14, 15, 26]

def cell(value):
    return str(value).replace("|", "\\|").replace("\n", " ")

print("# macOS compatibility matrix\n")
print("Generated from `catalog --os 26.6.2 --arch arm64 --json`; do not edit rows manually.\n")
print("U = UI behavior unverified; X = unavailable by version or retired. Version columns")
print("describe Intel bounds; the architecture column separately limits Apple silicon.")
print("These are catalog policy/evidence tags, not a claim that every preference works.")
print("Command/hardware checks still run on the actual host before mutation.\n")
print(f"Catalog entries: {len(catalog['tweaks'])}. See [validation policy](COMPATIBILITY.md).\n")
print("| ID | " + " | ".join(map(str, versions)) + " | Architectures | Notes |")
print("| --- | " + " | ".join(["---"] * len(versions)) + " | --- | --- |")
for tweak in sorted(catalog["tweaks"], key=lambda t: t["id"]):
    metadata = tweak["metadata"]
    evidence = {e["major"]: e["status"] for e in metadata["versions"]}
    marks = [{"unverified": "U", "unsupported": "X", "tested": "T"}[evidence[v]] for v in versions]
    print("| `" + cell(tweak["id"]) + "` | " + " | ".join(marks)
          + " | " + cell(", ".join(metadata["architectures"]))
          + " | " + cell(metadata["notes"]) + " |")
