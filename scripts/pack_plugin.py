#!/usr/bin/env python3
"""Pack the tools Vibe plugin into a distributable zip.

Usage: pack_plugin.py [VERSION]

VERSION defaults to the version in plugin.json. Output:
  dist/tools-plugin-<VERSION>.zip containing plugin.json, skills/ and
  ai.mistral.vibe/ at the archive root.
"""

import json
import sys
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
INCLUDES = ["plugin.json", "skills", "ai.mistral.vibe"]


def main() -> int:
    version = sys.argv[1] if len(sys.argv) > 1 else None
    if version is None:
        manifest = json.loads((ROOT / "plugin.json").read_text(encoding="utf-8"))
        version = manifest["version"]
    version = version.lstrip("v")

    dist = ROOT / "dist"
    dist.mkdir(exist_ok=True)
    out = dist / f"tools-plugin-{version}.zip"

    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as zf:
        for entry in INCLUDES:
            path = ROOT / entry
            if path.is_file():
                zf.write(path, entry)
            elif path.is_dir():
                for f in sorted(path.rglob("*")):
                    if f.is_file():
                        zf.write(f, str(f.relative_to(ROOT)))
            else:
                print(f"error: {entry} not found in plugin tree")
                return 1
    print(f"packed {out} ({out.stat().st_size} bytes)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
