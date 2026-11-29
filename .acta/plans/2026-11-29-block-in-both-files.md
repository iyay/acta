---
parent: specs/2026-11-29-block-in-both-files-design
depth: minimal
id: PLN-0256
created: "2026-11-29 09:50:19"
hash: jaky0kp
started: "2026-11-29 09:51:01"
finished: "2026-11-29 09:55:46"
---
# acta block goes to both CLAUDE.md and AGENTS.md

**Goal:** Inside a repo, `acta setup`, `acta init` and the setup skill always write the acta block to both `CLAUDE.md` and `AGENTS.md`, creating whichever is missing.

**Spec:** `.acta/specs/2026-11-29-block-in-both-files-design.md` (SPC-0222)
**Tests:** fast `scripts/test ./internal/setup ./internal/cli ./internal/plugincheck`; full `scripts/test --full`.
**Gates:** eval: `scripts/eval`; runs when the diff touches `plugin/skills/` or `plugin/hooks/`; narrow form `scripts/eval --tag=<skill folder>` for each skill folder touched and `scripts/eval --case <name>` for one case; whole when the diff touches `plugin/hooks/` or `plugin/references/`. This plan touches `plugin/skills/setup/` only, so the narrow form is `scripts/eval --tag=setup`.

## Global Constraints

- Follow acta:lean: understand the task and the code first; then skip it, reuse code here, stdlib, a native feature, an installed dependency, one line, the minimum; never cut validation, security or accessibility.
- `BlockTargets` no longer needs to know which files exist. Drop its two bool parameters, and drop `Env.HasClaudeMD` / `Env.HasAgentsMD` and the stats that fill them only if nothing else reads them.
- Skill text stays plain and short, with no repo paths or user names (`.acta/wiki/skill-text-fits-everyone.md`).

## Waves

- Wave 1: Task 1, Task 2

### Task 1: BlockTargets always picks both files

**Files:** `internal/setup/plan.go`, `internal/setup/plan_test.go`, `internal/cli/init.go`, `internal/cli/init_test.go`, `internal/cli/setup_cmd.go` (only if the Env fields go)
**Seam:** `setup.BlockTargets`, `setup.Plan`, `acta init` through `cli.Run`
**verify:** No repo state leaves either root file without the block after setup or init, and no state gives a file two blocks. List each state checked: both exist, only CLAUDE.md, only AGENTS.md, neither, CLAUDE.md a symlink to AGENTS.md (one block, link kept), no repo (nothing picked). A new AGENTS.md from `acta init` is in init's commit.
- [x] Red: `TestBlockTargets` rows for one file or none, the matching `Plan` cases, and a new `acta init` assert in the only-CLAUDE.md test fail because AGENTS.md is never picked or created.
- [x] Change: make `BlockTargets(repoRoot)` return both paths for any repo, update its callers and the doc comments on `Plan` and `BlockTargets`, and add an init test row for the symlinked CLAUDE.md.
- [x] Commit: feat(setup): write the acta block to both CLAUDE.md and AGENTS.md

### Task 2: Setup skill states the same rule

**Files:** `plugin/skills/setup/SKILL.md`
**Seam:** `internal/plugincheck` tests over `plugin/skills/setup/`; `scripts/eval --tag=setup`
**verify:** The skill text never tells an agent to skip creating AGENTS.md or CLAUDE.md in a repo, in any wording. List each sentence about the block files checked.
- [x] Red: none, text-only task; `scripts/test ./internal/plugincheck` must stay green after the edit.
- [x] Change: replace the "Both ... Never create an AGENTS.md." sentences under "Every path" with: write the block to both CLAUDE.md and AGENTS.md, creating whichever is missing with only the block.
- [x] Commit: docs(setup): setup skill writes the block to both files

## Polish

### Task 3: Review polish

**verify:** every NOTE below is applied, and nothing else changes.

- [x] Add an acta init test for a repo with only CLAUDE.md: AGENTS.md is created with the block and lands in the init commit (spec Tests list).
- [x] TestInitFreshRepo comment says a new CLAUDE.md; say both files.
- [x] TestInitOutsideGit also checks AGENTS.md is not written outside git.
- [x] Setup skill description calls the block optional while the body says mandatory; drop the word.
- [x] Commit: `polish: review notes for PLN-0256`

## Review notes

- Level auto, picked standard (two reviewers) because skill text changed; no floor. Round 1 CLEAN on both axes, polish CLEAN. BLOCKER 0, NOTE 11, pre-existing 2 (dangling symlink is known PLN-0109 debt; 'optional' in the setup description fixed in polish). Open notes are taste only: help.go outside the task file list, Task 2 red came from plugincheck, linked-CLAUDE test does not check the commit, init lists an unchanged linked CLAUDE.md, a short comment wrap.
