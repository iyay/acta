---
id: SPC-0222
created: "2026-11-29 09:49:29"
hash: dhg05rl
started: "2026-11-29 09:51:01"
finished: "2026-11-29 10:15:41"
---
# acta block goes to both CLAUDE.md and AGENTS.md

Bounded. Shaped with the user on WhatsApp on 2026-11-29.

## Problem

`setup.BlockTargets` (`internal/setup/plan.go`) writes the acta block only to the files that already exist, and makes a new CLAUDE.md only when neither exists. An AGENTS.md is never created. A repo set up with acta then has no block for harnesses that read only AGENTS.md (Codex, omp), and a repo with only AGENTS.md gives Claude Code nothing.

## Rule

Inside a repo, the block always goes to both `CLAUDE.md` and `AGENTS.md` at the repo root. A file that does not exist is created holding only the block, the same way a missing CLAUDE.md is created today. With no repo, no file is picked, as today.

## Where it applies

- `acta setup` run inside a git repo and `acta init`. Both call `BlockTargets`, so the one change covers both.
- `plugin/skills/setup/SKILL.md` ("Every path"): the agent writes the block by hand when the wizard cannot run. Its sentence "Never create an AGENTS.md" is replaced by the same rule.
- Doc comments that state the old rule (`Plan`, `BlockTargets`) change with it.

## Unchanged

- `WriteBlock` and `CheckBlock`. A CLAUDE.md that is a symlink to AGENTS.md (or the other way) already works: the write follows the link and replaces the block, so the shared file holds one block.
- `acta init` commits every file it wrote, so a new AGENTS.md lands in the same commit.

## Tests

- `TestBlockTargets`: every case with a repo returns both paths.
- `Plan` cases in `plan_test.go` that expect one block action now expect two.
- `acta init` in a repo with only CLAUDE.md creates AGENTS.md with the block and commits it.
- `acta init` where CLAUDE.md links to AGENTS.md leaves one block in AGENTS.md and keeps the link.
- `internal/plugincheck` still passes on the edited setup skill.
