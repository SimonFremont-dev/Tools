import json
import re
import sys

DANGEROUS_PATTERNS = [
    (r"\brm\s+(-[a-zA-Z]*r[a-zA-Z]*f[a-zA-Z]*|-rf|-fr)\s+(/|/\*|~|\$HOME|\$HOME/|\.\.|\.\./)\s*$", "recursive delete of a root/home directory"),
    (r":\(\)\s*\{\s*:\|:&\s*\}\s*;:", "fork bomb"),
    (r"\bmkfs(\.\w+)?\b", "filesystem format"),
    (r"\bdd\b[^|]*\bof=/dev/", "raw write to a block device"),
    (r">\s*/dev/sd[a-z]", "raw write to a block device"),
    (r"\bshred\s+/dev/", "raw overwrite of a block device"),
    (r"\bchmod\s+(-R\s+)?777\s+(/|~|\$HOME)", "world-writable permissions on a root/home directory"),
    (r"\bchown\s+-R\s+\S+\s+(/|~|\$HOME)\s*$", "recursive ownership change on a root/home directory"),
]

FORCE_PUSH = re.compile(r"(?:^|\s)--force(?:-with-lease)?(?:=\S+)?(?:\s|$)|(?:^|\s)-f(?:\s|$)")


def deny(reason):
    print(json.dumps({"decision": "deny", "reason": reason}))
    sys.exit(0)


def main():
    payload = json.load(sys.stdin)
    command = payload.get("tool_input", {}).get("command", "") or ""

    for pattern, label in DANGEROUS_PATTERNS:
        if re.search(pattern, command):
            deny(f"Blocked by guard-bash hook: {label}.")

    if re.search(r"(?:^|\s)git\s+push\b", command) and FORCE_PUSH.search(command):
        deny("Blocked by guard-bash hook: force-push. Use a PR instead of pushing with -f/--force.")

    sys.exit(0)


if __name__ == "__main__":
    main()
