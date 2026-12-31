#!/usr/bin/env python3
"""Generate per-tweak operating notes from the same metadata as the interfaces."""
import json
import sys

print("# Tweak reference\n")
print("Generated from the built-in catalog. Version bounds describe eligibility. "
      "A successful read confirms stored state only. Review the [compatibility matrix](COMPATIBILITY-MATRIX.md) before use.")
for item in sorted(json.load(sys.stdin)["tweaks"], key=lambda row: row["id"]):
    m = item["metadata"]
    print(f'\n## {item["name"]} (`{item["id"]}`)\n')
    print(item["description"] + "\n")
    if m.get("preference"):
        print(f'- Target `{m["preference"]}`')
    versions = 'macOS ' + m["minVersion"] + '+'
    if m.get('beforeVersion'):
        versions += ', before ' + m['beforeVersion']
    print(f'- {item["risk"]} risk · {item["category"]} · {versions} · {", ".join(m["architectures"])}')
    if m.get("requirements"):
        print("- Requires " + ", ".join(f"`{path}`" for path in m["requirements"]))
    print("- " + m["notes"])
    print("- Activation — " + m["restart"])
    print("- Rollback — " + m["rollback"])
