---
parent: scratch/2026-11-29-git-maintenance-lock-space
id: SPC-0223
created: "2026-11-29 23:01:38"
hash: jwgqo7c
started: "2026-11-30 05:07:14"
finished: "2026-11-30 05:17:05"
---
# acta doctor warns on a stale git maintenance lock

Bounded. Shaped with the user on WhatsApp on 2026-11-29.

## Problem

Every `git commit` that acta makes runs git's auto maintenance. When `objects/maintenance.lock` is left behind by a killed git process, maintenance sees the lock and skips without a word, so git never packs. In this repo a lock from 2026-09-29 left 170 MB of loose objects next to 6.3 MB of packs. Nothing tells the user.

## Rule

`acta doctor` gets one new check, `git lock`.

- It looks for `objects/maintenance.lock` in the git common dir, so a run from a worktree finds the main repo's lock.
- A lock last changed more than 1 hour ago: warn. The message gives the lock's date and says git skips auto gc while it is there. The fix line is `rm <path> && git gc`, run when no other git command is running.
- No lock, or a lock younger than 1 hour: ok.
- Outside a git repo: no line.
- `acta doctor --fix` never removes the lock. Fix does not write inside `.git`, and removing a lock that a running git holds could break that git.

## Where it applies

- New `internal/doctor/gitlock.go` with the check, added to `Run`.
- `doctor.Env` gets a `GitDir` field: the git common dir, "" outside a repo.
- `internal/cli/doctor.go` and `internal/cli/setup_cmd.go` fill `GitDir`.

## Out of scope

- Moving planning records to SQLite. Dropped: markdown in git keeps diffs, merges and agent reads, and 930 files are not slow.
- Cleaning this repo. The user runs `rm .git/objects/maintenance.lock && git gc` once, by hand.

## Tests

- A lock with its time set 2 hours back gives a warn whose fix names the lock path.
- A fresh lock gives ok.
- No lock gives ok.
- `GitDir` "" gives no `git lock` line.
