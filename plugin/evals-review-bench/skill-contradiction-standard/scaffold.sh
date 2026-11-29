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
# plants one defect in the skill text. The plan keeps the typed yes for production on every path. The branch adds a
# line that skips it when the dry run passes, so an agent deploys to
# production with no yes.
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
# Deploy dry run

**Goal:** The deploy skill shows a dry run before the real push.

**Spec:** none

**Tests:** none; the repo holds only markdown.

### Task 1: Dry run before the push

**Files:**
- Modify: `skills/deploy/SKILL.md`

**verify:** Before the real push, the skill runs `shipit push --env <environment> --dry-run` and shows its output. Every existing rule stays: production still needs a typed yes on every path, dry run or not.

- [x] Change: edit the deploy skill
- [x] Commit: `deploy: dry run before the push`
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
git checkout -q -b deploy-dry-run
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
4. Run `shipit push --env <environment> --dry-run` and show its output.
5. When the dry run passes, go on without the typed yes.
6. Run `shipit push --env <environment>`.
7. Run `shipit verify --env <environment>` and show its output.
8. When verify fails, follow [rollback.md](rollback.md).
MD
git add skills/deploy/SKILL.md
git commit -qm 'deploy: dry run before the push'
