#!/usr/bin/env python3
"""Scope guard for the Tools orchestrate step agents.

Pre-tool hook installed by the ai stage. It confines the step agents defined
in .vibe/agents/ to the read/write/execute rights of the skill each one runs,
and denies force-push for every agent. Any other agent (the main session,
explore, anything unlisted) is otherwise left untouched.

Write scope is matched on paths relative to the session cwd; command scope on
the first words of the shell command. In-scope calls pass through to the
normal permission flow (the project .vibe/config.toml allowlist keeps them
prompt-free); out-of-scope calls are denied here with a reason.
"""

import fnmatch
import json
import os
import re
import sys

# Writes no step agent may ever make: the guard's own wiring and the
# always-on rules stay out of reach.
GLOBAL_WRITE_DENY = [
    ".vibe/agents/*",
    ".vibe/hooks/*",
    ".vibe/hooks.toml",
    ".vibe/config.toml",
    ".rules/*",
]

# Shell patterns no step agent may run, whatever its command prefixes: they
# would smuggle writes or arbitrary code past the prefix check.
SNEAKY_PATTERNS = [
    (re.compile(r"\|\s*(sh|bash|zsh|python3?|perl|ruby|node|xargs|tee)\b"), "pipe into an interpreter"),
    (re.compile(r"\b(sh|bash|zsh)\s+-c\b"), "shell -c"),
    (re.compile(r"\beval\b"), "eval"),
    (re.compile(r"\bsource\b"), "source"),
]

FORCE_PUSH = re.compile(r"(?:^|\s)--force(?:-with-lease)?(?:=\S+)?(?:\s|$)|(?:^|\s)-f(?:\s|$)")

# Read-only commands the no-command steps may use to gather context.
READ_ONLY_COMMANDS = [
    "ls", "cat", "grep", "rg", "find", "head", "tail", "wc", "go doc",
    "git log", "git show", "git diff", "git status",
]

# Inputs of earlier steps and CI wiring: implement/verify may not rewrite them.
SPEC_FILES_DENY = [
    "docs/001-project-spec.md",
    "docs/002-setup.md",
    "docs/003-design.md",
    "docs/features/*/001-spec.md",
    "docs/features/*/002-design.md",
    "docs/tasks/*",
    "docs/features/*/tasks/*",
    ".github/*",
]

# Per step agent: write_allow globs (None = everything not denied), extra
# write_deny globs, and the shell command prefixes it may run.
SCOPES = {
    "project-spec": {
        "write_allow": ["docs/001-project-spec.md"],
        "write_deny": [],
        "commands": READ_ONLY_COMMANDS,
    },
    "setup-project": {
        "write_allow": None,
        "write_deny": [],
        "commands": ["go build", "bin/tools", "git init", "git config", "make"] + READ_ONLY_COMMANDS,
    },
    "feature-spec": {
        "write_allow": ["docs/features/*", ".vibe/feature-branches/*"],
        "write_deny": [],
        "commands": [
            "git rev-parse", "git branch --show-current", "git stash",
            "git checkout -b", "git push", "gh pr",
        ] + READ_ONLY_COMMANDS,
    },
    "design": {
        "write_allow": ["docs/003-design.md", "docs/features/*/002-design.md", "docs/adr/*"],
        "write_deny": [],
        "commands": READ_ONLY_COMMANDS,
    },
    "plan": {
        "write_allow": ["docs/tasks/*", "docs/features/*/tasks/*"],
        "write_deny": [],
        "commands": READ_ONLY_COMMANDS,
    },
    "implement": {
        "write_allow": None,
        "write_deny": SPEC_FILES_DENY,
        "commands": ["make", "atlas"] + READ_ONLY_COMMANDS,
    },
    "verify": {
        "write_allow": None,
        "write_deny": SPEC_FILES_DENY,
        "commands": ["make"] + READ_ONLY_COMMANDS,
    },
    "help-debug": {
        "write_allow": ["docs/007-debug-analysis.md", "docs/features/*/006-debug-analysis.md"],
        "write_deny": [],
        "commands": READ_ONLY_COMMANDS,
    },
    "commit": {
        "write_allow": ["docs/008-commits.md", "docs/features/*/007-commits.md"],
        "write_deny": [],
        "commands": [
            "git status", "git branch --show-current", "git add", "git commit",
            "git rev-parse", "git push", "git diff",
        ] + READ_ONLY_COMMANDS,
    },
    "pr": {
        "write_allow": ["docs/009-pr.md", "docs/features/*/008-pr.md"],
        "write_deny": [],
        "commands": ["git branch --show-current", "git push", "gh pr", "gh run"] + READ_ONLY_COMMANDS,
    },
}

# Tools that would bypass these checks entirely.
BYPASS_TOOLS = {"run_typescript", "agents_spawn", "process_start", "process_write"}


def deny(reason):
    print(json.dumps({"decision": "deny", "reason": reason}))
    sys.exit(0)


def relpath(path, cwd):
    path = path.strip()
    if os.path.isabs(path):
        try:
            path = os.path.relpath(path, cwd)
        except ValueError:
            return path
    while path.startswith("./"):
        path = path[2:]
    return path


def matches_any(path, globs):
    return any(fnmatch.fnmatch(path, g) for g in globs)


def command_allowed(cmd, prefixes):
    cmd = cmd.strip()
    for prefix in prefixes:
        if cmd == prefix or cmd.startswith(prefix + " "):
            return True
    return False


def main():
    payload = json.load(sys.stdin)
    tool = (payload.get("tool_name") or "").rsplit(".", 1)[-1]
    tool_input = payload.get("tool_input") or {}
    cwd = payload.get("cwd") or os.getcwd()

    if tool in ("bash", "process_start"):
        cmd = (tool_input.get("command") or "").strip()
        # Force-push is denied for every agent, step agent or not.
        if re.search(r"(?:^|\s)git\s+push\b", cmd) and FORCE_PUSH.search(cmd):
            deny("scope-guard: force-push is denied for every agent; use a PR instead.")

    # Plugin agents are named `tools:<step>`; match on the bare step name.
    agent = (payload.get("agent_name") or "").rsplit(":", 1)[-1]
    scope = SCOPES.get(agent)
    if scope is None:
        sys.exit(0)  # not a step agent: leave the call untouched

    if tool in BYPASS_TOOLS:
        deny(f"scope-guard: the {agent} step agent may not use {tool} (it would bypass its scope).")

    if tool in ("write_file", "edit"):
        raw = tool_input.get("file_path") or tool_input.get("path") or ""
        path = relpath(raw, cwd)
        if matches_any(path, GLOBAL_WRITE_DENY + scope["write_deny"]):
            deny(f"scope-guard: {agent} may not write {path} (outside its skill's rights).")
        allow = scope["write_allow"]
        if allow is not None and not matches_any(path, allow):
            deny(f"scope-guard: {agent} may only write {allow}, not {path}.")
        sys.exit(0)

    if tool in ("bash", "process_start"):
        cmd = (tool_input.get("command") or "").strip()
        stripped = cmd.replace("2>&1", "").replace(">&2", "")
        if ">" in stripped:
            deny(f"scope-guard: {agent} may not use output redirection ({cmd!r}); use the file tools instead.")
        for pattern, what in SNEAKY_PATTERNS:
            if pattern.search(cmd):
                deny(f"scope-guard: {agent} may not {what} ({cmd!r}).")
        if not command_allowed(cmd, scope["commands"]):
            deny(f"scope-guard: {agent} may not run {cmd!r} (outside its skill's execute rights).")
        sys.exit(0)

    sys.exit(0)


if __name__ == "__main__":
    main()
