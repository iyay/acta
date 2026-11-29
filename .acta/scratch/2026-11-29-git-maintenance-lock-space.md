---
id: SCR-0104
hash: fnabgs1
title: 'Planning records take space: stale git maintenance lock'
status: raw
created: "2026-11-29 21:04:00"
schema: "1"
finished: "2026-11-29 23:01:38"
---
# Planning records take space: stale git maintenance lock

## Words

### 2026-11-29

sekarang kan semua records disimpennya as a file. tapi lama kelamaan semakin banyak dan taking some spaces. ada cara yg lebih efisien gak ya selain file? sqlite for example? tanpa mengorbankan context sharing dan tidak menguilangkan kapabilitas sharing with another team

jadiin backlog dulu deh. nanti shapenya

## Context

Measured on 2026-11-29 in this repo:
- `.acta/` is 6.9 MB, 930 files. `.git/` is 301 MB: 170 MB loose objects, 6.3 MB in packs.
- 35790 loose objects are older than 14 days; only 17486 objects are reachable.
- Root cause found: an empty, stale `.git/objects/maintenance.lock` from 2026-09-29. Every `git commit` (acta uses porcelain `git commit` in `internal/gitc/gitc.go:46` and `:630`) runs auto maintenance, which sees the lock and skips without a word. No gc or maintenance config is set.
- So the space comes from git never packing, not from the markdown files.

Proposed in chat, not yet approved (path: Bounded):
- Q1. User removes the lock once and runs `git gc` in this repo.
- Q2. `acta doctor` flags a `maintenance.lock` older than 1 hour; `--fix` removes it.
- Q3. Drop the SQLite index idea: markdown in git keeps diffs, merges and agent reads; no speed problem at 930 files.

## Log

## Open questions

- Q1, Q2, Q3 above wait for the user's answer.
- Why did the lock get stuck on 2026-09-29? A killed git process is the guess, not proven.
