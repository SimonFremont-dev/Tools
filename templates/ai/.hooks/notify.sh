#!/bin/sh
# AI hook: play a "ding" when the agent is waiting for an instruction or an
# answer to continue (Notification / Stop events in hooks.json).
# Sounds are stored in .hooks/sounds/.
set -eu

if [ -n "${CLAUDE_PROJECT_DIR:-}" ]; then
  SOUND="$CLAUDE_PROJECT_DIR/.hooks/sounds/ding.wav"
else
  SOUND="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/sounds/ding.wav"
fi

if command -v afplay >/dev/null 2>&1; then
  afplay "$SOUND"
elif command -v paplay >/dev/null 2>&1; then
  paplay "$SOUND"
elif command -v aplay >/dev/null 2>&1; then
  aplay -q "$SOUND"
elif command -v ffplay >/dev/null 2>&1; then
  ffplay -nodisp -autoexit -loglevel quiet "$SOUND"
else
  printf '\a'
fi
