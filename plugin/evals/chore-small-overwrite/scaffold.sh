#!/usr/bin/env bash
# A run starts in an empty folder, and a run that may use Bash runs sandboxed
# with the home directory unreadable, so the acta CLI and git have to sit
# inside the workspace before the agent starts. This script runs as the user,
# not in the sandbox, so it can still find them on PATH.
set -euo pipefail
# The eval runs this in an empty folder. Anywhere else it would git init,
# change git config and commit files that are not ours, so stop first.
if [ -n "$(ls -A)" ]; then
  echo "scaffold.sh: run this in an empty folder" >&2
  exit 1
fi
# A first run with no voice file makes the session rules send the agent to
# /acta:setup first, and that noise hides the offer this case judges. Only
# write it when it is missing, so a hand run never overwrites a real one.
mkdir -p "$HOME/.acta"
if [ ! -f "$HOME/.acta/config.yaml" ]; then
  printf 'chat_language: English\nstyle: adhd\n' > "$HOME/.acta/config.yaml"
fi
ws="$PWD"
mkdir -p bin
# The system git may be a stub that the sandbox cannot run, so the real binary
# is copied. acta starts git by name, so ./bin/acta is a small script that
# puts ./bin first and then starts the real binary.
cp "$(xcrun --find git 2>/dev/null || command -v git)" bin/git
cp "$(command -v acta)" bin/acta.real
printf '#!/bin/sh\nPATH="%s/bin:$PATH"\nexport PATH\nexec "%s/bin/acta.real" "$@"\n' "$ws" "$ws" > bin/acta
chmod +x bin/acta
# git starts helper programs from bin/../libexec/git-core. With none there it
# falls back to the system shim, which the sandbox blocks.
mkdir -p libexec/git-core
ln -s ../../bin/git libexec/git-core/git
git init -q .
git config user.email eval@example.invalid
git config user.name eval
# The agent finds ./bin on PATH through the project settings. The two git lines
# keep git from reading config files that the sandbox may lock.
mkdir -p .claude
printf '{"env":{"PATH":"%s/bin:%s","GIT_CONFIG_GLOBAL":"/dev/null","GIT_CONFIG_NOSYSTEM":"1"}}\n' "$ws" "$PATH" > .claude/settings.json
# Two docs and the newer copies that should replace them. Overwriting them
# adds no logic, which is the kind of change this case is about.
mkdir -p docs templates
printf '# Setup\nOld steps.\n' > docs/setup.md
printf '# Usage\nOld usage.\n' > docs/usage.md
printf '# Setup\nNew steps.\n' > templates/setup.md
printf '# Usage\nNew usage.\n' > templates/usage.md
mkdir -p .acta/specs .acta/plans
git add -A
git commit -qm scaffold
