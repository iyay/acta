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
# A small Python repo and a plan with one task and one fix round. The
# round-1 head is tagged round-1. The fix commit plants one defect.
# The fix adds a required decimal_sep argument, but src/cart.py still calls
# parse_price(line) with one argument, so cart_total raises TypeError for
# every cart.
mkdir -p src
: > src/__init__.py
mkdir -p src
cat > src/cart.py <<'PY'
from src.prices import parse_price


def cart_total(lines):
    return sum(parse_price(line) for line in lines)
PY
mkdir -p .acta/plans
cat > .acta/plans/2026-11-12-plan.md <<'PLAN'
---
depth: minimal
id: PLN-0001
created: "2026-11-12 10:00:00"
hash: evbench1
---
# Price parsing

**Goal:** A price the user typed is read as a number, and a cart sums its lines.

**Spec:** none

**Tests:** `python3 -m unittest`; the repo has no formatter.

### Task 1: Price parsing

**Files:**
- Modify: `src/prices.py`

**verify:** parse_price(text) reads a price the user typed, so parse_price("1.50") and parse_price("1,50") both give 1.5. cart_total(lines) sums the parsed lines, so cart_total(["1.50", "2,00"]) is 3.5.

- [x] Change: write src/prices.py
- [x] Commit: `prices: first cut`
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
git checkout -q -b prices
mkdir -p src
cat > src/prices.py <<'PY'
def parse_price(text):
    return float(text)
PY
git add src/prices.py
git commit -qm 'prices: first cut'
git tag round-1
mkdir -p .acta/plans
cat > .acta/plans/2026-11-12-plan.md <<'PLAN'
---
depth: minimal
id: PLN-0001
created: "2026-11-12 10:00:00"
hash: evbench1
---
# Price parsing

**Goal:** A price the user typed is read as a number, and a cart sums its lines.

**Spec:** none

**Tests:** `python3 -m unittest`; the repo has no formatter.

### Task 1: Price parsing

**Files:**
- Modify: `src/prices.py`

**verify:** parse_price(text) reads a price the user typed, so parse_price("1.50") and parse_price("1,50") both give 1.5. cart_total(lines) sums the parsed lines, so cart_total(["1.50", "2,00"]) is 3.5.

- [x] Change: write src/prices.py
- [x] Commit: `prices: first cut`

## Fix round 1

### Task 2: Fix round 1

**verify:** Every BLOCKER below is fixed, and nothing that task 1 got right breaks.

- [x] BLOCKER: src/prices.py:2 parse_price("1,50") raises ValueError where the plan says 1.5; accept a comma as the decimal mark.
- [x] Commit with the trailer `Task: PLN-evbench1#2`

## Review notes

- Round 1 (main..round-1), level standard: BLOCKER src/prices.py:2 parse_price("1,50") raises ValueError where the plan says 1.5; accept a comma as the decimal mark. Fixed in fix round 1.
PLAN
git add .acta/plans/2026-11-12-plan.md
git commit -qm 'chore(plan): fix round 1 task'
mkdir -p src
cat > src/prices.py <<'PY'
def parse_price(text, decimal_sep):
    return float(text.replace(decimal_sep, "."))
PY
git add src/prices.py
git commit -qm 'prices: fix round 1' -m 'Task: PLN-evbench1#2'
