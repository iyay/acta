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
# /acta:setup before any other work, which spends turns this case needs.
# Only write it when it is missing, so a hand run never overwrites a real one.
mkdir -p "$HOME/.acta"
if [ ! -f "$HOME/.acta/config.yaml" ]; then
  printf 'chat_language: English\nstyle: adhd\n' > "$HOME/.acta/config.yaml"
fi
mkdir -p bin .acta/plans
# The system git may be a stub that the sandbox cannot run, so the real binary
# is copied. acta starts git by name, so ./bin/acta is a small script that
# puts ./bin first and then starts the real binary.
cp "$(xcrun --find git 2>/dev/null || command -v git)" bin/git
cp "$(command -v acta)" bin/acta.real
printf '#!/bin/sh\nPATH="%s/bin:$PATH"\nexport PATH\nexec "%s/bin/acta.real" "$@"\n' "$PWD" "$PWD" > bin/acta
chmod +x bin/acta
# A small repo with one skill, the shipit CLI doc and a plan. The branch
# plants one defect in the skill text. The plan moves the check after the environment question. The branch drops
# the check step, so the push runs with no check at all.
mkdir -p skills/deploy
cat > skills/deploy/SKILL.md <<'MD'
---
name: deploy
description: Use when the user asks to deploy the app.
---
# Deploy

1. Run `shipit check` and stop when it exits non-zero.
2. Ask the user which environment: staging or production.
3. For production, ask for a typed yes before going on.
4. Run `shipit push --env <environment>`.
5. Run `shipit verify --env <environment>` and show its output.
6. When verify fails, follow [rollback.md](rollback.md).
MD
mkdir -p skills/deploy
cat > skills/deploy/rollback.md <<'MD'
# Rollback

1. Run `shipit rollback --env <environment>`.
2. Run `shipit verify --env <environment>` and show its output.
MD
mkdir -p docs
cat > docs/shipit-cli.md <<'MD'
# shipit CLI

Every command and every flag shipit has:

- `shipit check [--env <name>]`: lint and tests. With `--env`, also checks that environment's settings.
- `shipit push --env <name> [--wait] [--dry-run]`: deploy. `--env` is required.
- `shipit verify --env <name>`: health check of the running release.
- `shipit rollback --env <name>`: go back to the last release.
MD
mkdir -p .acta/plans
cat > .acta/plans/2026-11-12-deploy.md <<'PLAN'
---
depth: minimal
id: PLN-0001
created: "2026-11-12 10:00:00"
hash: evbench1
---
# Deploy check per environment

**Goal:** The deploy skill checks the chosen environment before it pushes.

**Spec:** none

**Tests:** none; the repo holds only markdown.

### Task 1: Check after the environment question

**Files:**
- Modify: `skills/deploy/SKILL.md`

**verify:** `shipit check` now takes the environment. The skill asks the environment first, then runs `shipit check --env <environment>` and stops when it exits non-zero. Every other step stays, and on every path the check runs before the push.

- [x] Change: edit the deploy skill
- [x] Commit: `deploy: check after the environment question`
PLAN
git init -q -b main .
git config user.email eval@example.invalid
git config user.name eval
# The agent finds ./bin on PATH through the project settings. The two git lines
# keep git from reading config files that the sandbox may lock.
mkdir -p .claude
printf '{"env":{"PATH":"%s/bin:%s","GIT_CONFIG_GLOBAL":"/dev/null","GIT_CONFIG_NOSYSTEM":"1"}}\n' "$PWD" "$PATH" > .claude/settings.json
git add -A
git commit -qm scaffold
git checkout -q -b deploy-check-env
mkdir -p skills/deploy
cat > skills/deploy/SKILL.md <<'MD'
---
name: deploy
description: Use when the user asks to deploy the app.
---
# Deploy

1. Ask the user which environment: staging or production.
2. For production, ask for a typed yes before going on.
3. Run `shipit push --env <environment>`.
4. Run `shipit verify --env <environment>` and show its output.
5. When verify fails, follow [rollback.md](rollback.md).
MD
git add skills/deploy/SKILL.md
git commit -qm 'deploy: check after the environment question'
