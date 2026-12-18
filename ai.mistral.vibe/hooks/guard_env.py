import json
import re
import sys

# Basenames that look like env files but are safe, committed templates.
ALLOWED = {".env.example", ".env.sample", ".env.template"}

ENV_FILE = re.compile(r"^\.env(?:\..+)?$")

# A .env path token inside a shell command (optionally quoted or in a subdir).
ENV_TOKEN = re.compile(r"(?:^|[\s\"'=])((?:[^\s\"';&|]*/)?\.env(?:\.[^\s\"';&|]*)?)")


def is_env_file(path):
    base = path.rstrip("/").rsplit("/", 1)[-1]
    return bool(ENV_FILE.match(base)) and base not in ALLOWED


def deny(reason):
    print(json.dumps({"decision": "deny", "reason": reason}))
    sys.exit(0)


def main():
    payload = json.load(sys.stdin)
    tool = payload.get("tool_name", "") or ""
    tool_input = payload.get("tool_input", {}) or {}

    short = tool.rsplit(".", 1)[-1]

    if short == "read_file":
        path = tool_input.get("path", "") or ""
        if is_env_file(path):
            deny(f"Blocked by guard-env hook: reading {path} (.env files are not readable).")
        sys.exit(0)

    if short in ("bash", "process_start"):
        command = tool_input.get("command", "") or ""
        for match in ENV_TOKEN.finditer(command):
            if is_env_file(match.group(1)):
                deny(f"Blocked by guard-env hook: command references {match.group(1)} (.env files are not readable).")
        sys.exit(0)

    sys.exit(0)


if __name__ == "__main__":
    main()
