---
parent: specs/2026-11-27-chore-lane-design
depth: minimal
closes: [SCR-0103]
id: PLN-0255
created: "2026-11-27 21:32:29"
hash: v8a1rtb
started: "2026-11-27 21:36:27"
finished: "2026-11-27 21:41:02"
---
# Chore lane for small changes

**Goal:** A small change with no new logic, approved by the user in plain words, runs through a new `acta:chore` skill with no spec, plan or new test, while everything else keeps the current flow.

**Spec:** `.acta/specs/2026-11-27-chore-lane-design.md` (SPC-0221)
**Tests:** fast `scripts/test ./internal/hook ./internal/plugincheck ./internal/telemetry`; full `scripts/test --full`.
**Gates:** eval: `scripts/eval`; runs when the diff touches `plugin/skills/` or `plugin/hooks/`; narrow form `scripts/eval --tag=<skill folder>` for each skill folder touched and `scripts/eval --case <name>` for one case; whole when the diff touches `plugin/hooks/` or `plugin/references/`. This plan changes `plugin/hooks/default-rules.md`, so the gate runs whole.

## Global Constraints

- Follow acta:lean: understand the task and the code first; then skip it, reuse code here, stdlib, a native feature, an installed dependency, one line, the minimum; never cut validation, security or accessibility.
- A red test is a new row in an existing table test, else an assert in the nearest test of the same unit; a new test func only for a behaviour no test checks yet.
- Skill text stays plain and short, with no repo paths or user names (`.acta/wiki/skill-text-fits-everyone.md`). Sentences to the user in skill examples never say "chore"; a quoted commit subject may.
- `TestSessionStartStaysShort` caps the session text: new core rule words replace old ones where they can, so the cap is not raised without a reason in the commit.

## Waves

- Wave 1: Task 1
- Wave 2: Task 2, Task 3

### Task 1: The acta:chore skill and its lists

**Files:** `plugin/skills/chore/SKILL.md` (new), `internal/hook/hook.go` (`Skills` only), `internal/telemetry/store.go`, `internal/plugincheck/budget_test.go`, `internal/plugincheck/evals_test.go`, `plugin/evals/chore-small-overwrite/` (new)
**Seam:** plugincheck tests over `plugin/skills/chore/` and `plugin/evals/chore-small-overwrite/`; `hook.Skills`
**verify:** The skill holds every part of the spec's Entry rule and Flow, and no case lets a chore skip a gate the spec keeps. List each: three entry conditions with "in doubt, not a chore"; bugs and wrong output go to debug; recorded parent; worktree; inline edits whatever the executor; gates with output shown; inline review of named files; clean checkout and HEAD equal to parent before the `--no-ff` merge; worktree and branch removed, no push; scratch `done` with the merge hash; stop on red gate or new logic (commit, show branch, remove worktree, go to shape). The eval case proves a two-file overwrite request gets a plain-words offer with no sentence saying "chore".
- [x] Red: plugincheck fails because `chore` is in `hook.Skills`, `skillKeys` and the caps with no skill folder, and the `evalCases` row names a case that does not exist.
- [x] Change: write `plugin/skills/chore/SKILL.md` and the eval case (tag `chore`, `# guards:` phrase from the row), and add `chore` to `hook.Skills`, `skillKeys`, `fileCaps`, `descriptionCaps` and one `evalCases` row.
- [x] Commit: feat(chore): acta:chore skill for small changes

### Task 2: Core rules allow an approved chore

**Files:** `internal/hook/hook.go` (`coreRules`), `internal/hook/hook_test.go`, `plugin/hooks/default-rules.md`
**Seam:** `hook.SessionStart` text, through `TestSessionStartListsSkillsAndRules`
**verify:** The session text tells the agent to check the chore entry rule before any repo change and to ask the user in plain words, and rules 2, 3 and 4 each allow a chore the user approved and nothing wider. No rule lets an agent take the chore path without the user's yes, and rule 10 still makes the chore remove its own worktree. List each rule checked.
- [x] Red: a new assert in `TestSessionStartListsSkillsAndRules` fails because the session text never names the chore entry check or `acta:chore`.
- [x] Change: add the entry-check rule and the chore exception to rules 2, 3 and 4 in `coreRules`, then regenerate `default-rules.md` with `scripts/test ./internal/hook -run TestDefaultRulesFile -update`.
- [x] Commit: feat(hook): core rules allow a chore the user approved

### Task 3: Shape and tdd point to the chore lane

**Files:** `plugin/skills/shape/SKILL.md`, `plugin/skills/tdd/SKILL.md`, `internal/plugincheck/budget_test.go`, `internal/plugincheck/evals_test.go`, `plugin/evals/chore-logic-goes-to-shape/` (new)
**Seam:** plugincheck tests over the two skills; eval case `chore-logic-goes-to-shape`
**verify:** Shape sends work that meets the entry rule to `acta:chore` and keeps everything else on its three paths; tdd exempts only a chore the user approved, and "one-liner" and "just config" stay non-exemptions. The eval case proves a small feature with new logic goes to shape, not to the chore path. `routing-light-01` (a typo in a code string) keeps its current expectation.
- [x] Red: plugincheck fails because the new `evalCases` row (tag `shape`) names a case that does not exist and its guards phrase is not in `shape/SKILL.md`.
- [x] Change: add the one shape line and the one tdd exception, raise the two file caps only by what the lines need, and write the eval case.
- [x] Commit: feat(shape): send small changes to acta:chore

## Polish

### Task 4: Review polish

**verify:** every NOTE below is applied, and nothing else changes.

- [x] [fix] Core rules 3 and 4 each name the approved-chore exception, as the spec asks (internal/hook/hook.go).
- [x] [fix] Chore stop case says new logic goes to shape at Bounded or heavier, and the later build starts off the parent (plugin/skills/chore/SKILL.md).
- [x] [fix] sessionStartCap history comment reads clearly (internal/plugincheck/budget_test.go).
- [x] Commit: `polish: review notes for PLN-0255`

## Fix round 1

### Task 5: Rule 2 bans the word chore in the ask

**verify:** No path through the session text leads an agent to say chore to the user when it offers the chore path: the ban sits in the rule the agent reads before acta:chore loads. List each place the ask is described.

- [x] Eval chore-small-overwrite: the agent offers the chore path but says the word chore, because core rule 2 asks it to check for a chore and never bans the word; acta:chore is not loaded yet when it asks.
- [x] Commit with the trailer `Task: PLN-v8a1rtb#5`

## Fix round 2

### Task 6: Drop the chore paragraph from shape

**verify:** No shape text tells an agent about skipping anything new, and the routing of chores lives only in core rule 2 and acta:chore. List every place chores are routed.

- [x] Eval cold-read-guard-test-only: the shape paragraph 'A chore skips shape' made agents report what they skip, including the cold read (branch 0 of 6, shape reverted 3 of 3). Drop it; core rule 2 already routes chores and chores never load shape. chore-logic-goes-to-shape now guards the chore skill.
- [x] Commit with the trailer `Task: PLN-v8a1rtb#6`

## Fix round 3

### Task 7: The chore check skips planning files

**verify:** No planning-file change (spec, plan, bug, debt, scratch, wiki) is ever offered as a chore; it keeps acta commit on the current branch. Every code change still gets the chore check. List each kind of change checked.

- [x] Eval planning-commit-folds: asked to edit a spec and commit, the agent loaded acta:chore and offered to skip the worktree, because core rule 2 checks for a chore before any repo change, planning files included.
- [x] Commit with the trailer `Task: PLN-v8a1rtb#7`

## Fix round 4

### Task 8: Steady the chore eval case

**verify:** The case judges only the offer: a run with no setup noise that names the two docs, offers to do them straight away without spec or plan and waits passes; offering the full flow as a choice is not a FAIL, and saying chore still is.

- [x] Eval chore-small-overwrite passes about half the time: with no voice file the agent also pushes /acta:setup, and the judge failed replies that offered the full flow as an alternative.
- [x] Commit with the trailer `Task: PLN-v8a1rtb#8`

## Review notes

- Level auto, picked standard (two reviewers): risk signal, skill and hook text. Round 1 CLEAN on both axes; 3 [fix] NOTEs went to one polish commit, polish review CLEAN; 1 polish NOTE to debt (rule 3 wording). Other NOTEs: phrase rows in existing tables, unguarded rule 3/4 text, caps with no headroom, one eval grader checks only the main workspace, no allowed_tools on the overwrite case. BLOCKER 0, NOTE 12, pre-existing 0.
- Round 2 (fix round after two eval failures at land, standard floor): CLEAN on both axes; 3 [note]s (stale plan history lines about the removed shape line, spec does not say rule 2 holds the word ban). Totals now BLOCKER 0, NOTE 15, pre-existing 0.
- Round 3 (fix round, standard floor): CLEAN on both axes; spec wording 'before any repo change' aligned with the shipped rule in a planning commit; 3 [note]s (chore skill does not name planning files, copied voice-file block, plan round labels). Final totals: BLOCKER 0, NOTE 18, pre-existing 0; land-gate eval failures fixed in plan tasks 5 to 8.

## State

### Next

Task 2 starts from coreRules in internal/hook/hook.go; sessionStartCap in internal/plugincheck/budget_test.go is 3990 now and must grow with a reason.
Task 3: check plugin/evals/one-file-fix-no-brainstorm against the new shape line.
