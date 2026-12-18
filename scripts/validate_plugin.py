#!/usr/bin/env python3
"""Validate the tools Vibe plugin (Agent Plugins 1.0) before publish/merge.

Checks, in order:
  1. plugin.json parses and validates against the official 1.0.0 schema
     (fetched from agent-plugins.org; needs `pip install jsonschema`).
  2. Every skills/<name>/ has a SKILL.md whose frontmatter name matches.
  3. ai.mistral.vibe/hooks.toml parses, <=128 hooks, <=64 KiB.
  4. ai.mistral.vibe/agents/*.toml all parse.
  5. ai.mistral.vibe/knowledge/*/ each have KNOWLEDGE.md, <=100 entries.
  6. No unresolved {{PLACEHOLDER}}s in any plugin text file.

Exit 0 when valid, 1 with a list of problems otherwise.
"""

import json
import re
import sys
import tomllib
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCHEMA_URL = "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json"
MAX_HOOKS = 128
MAX_HOOKS_BYTES = 64 * 1024
MAX_KNOWLEDGE = 100
PLACEHOLDER = re.compile(r"\{\{[^}]*\}\}")


def fail(problems: list[str], msg: str) -> None:
    problems.append(msg)


def check_manifest(problems: list[str]) -> None:
    path = ROOT / "plugin.json"
    try:
        manifest = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as e:
        fail(problems, f"plugin.json: cannot read/parse: {e}")
        return
    for key in ("name", "version"):
        if not manifest.get(key):
            fail(problems, f"plugin.json: missing required field {key!r}")
    try:
        import jsonschema
    except ImportError:
        print("warning: jsonschema not installed, skipping remote schema validation")
        return
    try:
        with urllib.request.urlopen(SCHEMA_URL, timeout=30) as resp:
            schema = json.loads(resp.read().decode("utf-8"))
        jsonschema.validate(manifest, schema)
    except Exception as e:
        fail(problems, f"plugin.json: schema validation failed: {e}")


def check_skills(problems: list[str]) -> None:
    skills = ROOT / "skills"
    if not skills.is_dir():
        fail(problems, "skills/ directory missing")
        return
    for skill_dir in sorted(p for p in skills.iterdir() if p.is_dir()):
        skill_md = skill_dir / "SKILL.md"
        if not skill_md.is_file():
            fail(problems, f"skills/{skill_dir.name}: SKILL.md missing")
            continue
        text = skill_md.read_text(encoding="utf-8")
        if not text.startswith("---"):
            fail(problems, f"skills/{skill_dir.name}/SKILL.md: missing YAML frontmatter")
            continue
        fm = text.split("---", 2)
        if len(fm) < 3:
            fail(problems, f"skills/{skill_dir.name}/SKILL.md: unterminated frontmatter")
            continue
        try:
            meta = _parse_frontmatter(fm[1])
        except ValueError as e:
            fail(problems, f"skills/{skill_dir.name}/SKILL.md: bad frontmatter: {e}")
            continue
        if meta.get("name") != skill_dir.name:
            fail(problems, f"skills/{skill_dir.name}/SKILL.md: frontmatter name {meta.get('name')!r} != directory name")
        if not meta.get("description"):
            fail(problems, f"skills/{skill_dir.name}/SKILL.md: missing description")


def _parse_frontmatter(raw: str) -> dict:
    # Minimal YAML-frontmatter parse for the flat keys we need (name, description).
    meta = {}
    for line in raw.splitlines():
        m = re.match(r"^(\w[\w-]*)\s*:\s*(.+)$", line)
        if m:
            meta[m.group(1)] = m.group(2).strip().strip('"').strip("'")
    return meta


def check_hooks(problems: list[str]) -> None:
    hooks = ROOT / "ai.mistral.vibe" / "hooks.toml"
    if not hooks.is_file():
        fail(problems, "ai.mistral.vibe/hooks.toml missing")
        return
    if hooks.stat().st_size > MAX_HOOKS_BYTES:
        fail(problems, f"hooks.toml: {hooks.stat().st_size} bytes > {MAX_HOOKS_BYTES} limit")
    try:
        data = tomllib.loads(hooks.read_text(encoding="utf-8"))
    except (OSError, tomllib.TOMLDecodeError) as e:
        fail(problems, f"hooks.toml: cannot parse: {e}")
        return
    entries = data.get("hooks", [])
    if len(entries) > MAX_HOOKS:
        fail(problems, f"hooks.toml: {len(entries)} hooks > {MAX_HOOKS} limit")
    for h in entries:
        for key in ("name", "type", "command"):
            if not h.get(key):
                fail(problems, f"hooks.toml: hook missing {key!r}: {h}")


def check_agents(problems: list[str]) -> None:
    agents = ROOT / "ai.mistral.vibe" / "agents"
    if not agents.is_dir():
        return
    for f in sorted(agents.glob("*.toml")):
        try:
            tomllib.loads(f.read_text(encoding="utf-8"))
        except (OSError, tomllib.TOMLDecodeError) as e:
            fail(problems, f"agents/{f.name}: cannot parse: {e}")


def check_knowledge(problems: list[str]) -> None:
    knowledge = ROOT / "ai.mistral.vibe" / "knowledge"
    if not knowledge.is_dir():
        return
    entries = sorted(p for p in knowledge.iterdir() if p.is_dir())
    if len(entries) > MAX_KNOWLEDGE:
        fail(problems, f"knowledge/: {len(entries)} entries > {MAX_KNOWLEDGE} limit")
    for entry in entries:
        if not (entry / "KNOWLEDGE.md").is_file():
            fail(problems, f"knowledge/{entry.name}: KNOWLEDGE.md missing")


def check_placeholders(problems: list[str]) -> None:
    for base in ("plugin.json", "skills", "ai.mistral.vibe"):
        base_path = ROOT / base
        files = [base_path] if base_path.is_file() else sorted(base_path.rglob("*"))
        for f in files:
            if f.is_file() and f.suffix in (".md", ".toml", ".json"):
                text = f.read_text(encoding="utf-8", errors="replace")
                for m in PLACEHOLDER.finditer(text):
                    fail(problems, f"{f.relative_to(ROOT)}: unresolved placeholder {m.group(0)!r}")


def main() -> int:
    problems: list[str] = []
    check_manifest(problems)
    check_skills(problems)
    check_hooks(problems)
    check_agents(problems)
    check_knowledge(problems)
    check_placeholders(problems)
    if problems:
        print("plugin validation FAILED:")
        for p in problems:
            print(f"  - {p}")
        return 1
    print("plugin validation OK")
    return 0


if __name__ == "__main__":
    sys.exit(main())
