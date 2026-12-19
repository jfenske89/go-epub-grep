#!/usr/bin/env python3
"""Pre-tool guard for go-epub-grep repo git rules.

Reads a Vibe pre_tool payload on stdin. Denies shell commands that force push,
use --no-verify, or run `git reset --hard`, regardless of argument position
(the config.toml denylist only matches command prefixes). Passes everything
else through silently.
"""

import json
import re
import sys

# [^;&|]*? keeps a match from spanning separate commands joined by &&, ;, ||, |.
RULES = [
    (
        re.compile(r"\bgit\s+push\b[^;&|]*?(--force[\w-]*|-f)(?=\s|$)"),
        "force push is not allowed in this repo (never force push, never rewrite history)",
    ),
    (
        re.compile(r"\bgit\s+(commit|push)\b[^;&|]*?--no-verify\b"),
        "--no-verify is not allowed in this repo (hooks must run)",
    ),
    (
        re.compile(r"\bgit\s+reset\b[^;&|]*?--hard\b"),
        "git reset --hard is not allowed in this repo (never rewrite history)",
    ),
]


def main() -> int:
    try:
        payload = json.load(sys.stdin)
    except (json.JSONDecodeError, ValueError):
        return 0

    tool_name = payload.get("tool_name") or ""
    if "bash" not in tool_name and "process_start" not in tool_name:
        return 0

    tool_input = payload.get("tool_input") or {}
    command = tool_input.get("command") or ""
    if not isinstance(command, str):
        return 0

    for pattern, reason in RULES:
        if pattern.search(command):
            json.dump({"decision": "deny", "reason": reason}, sys.stdout)
            return 0

    return 0


if __name__ == "__main__":
    sys.exit(main())
