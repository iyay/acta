---
parent: specs/2026-11-30-one-reviewer-benchmark-design
depth: minimal
id: PLN-0258
created: "2026-11-30 06:24:04"
hash: qdplpt6
started: "2026-11-30 06:26:52"
finished: "2026-11-30 06:39:48"
---
# Plan 1: one reviewer against two, the benchmark

**Goal:** Build and run a 40-run benchmark that shows, per signal, whether the `quick` review (one reviewer) finds every planted bug the `standard` review (two reviewers) finds.

**Spec:** `.acta/specs/2026-11-30-one-reviewer-benchmark-design.md` (SPC-0224), section "Plan 1: the benchmark". Plan 2 (the depth change) is written only after task 4's wiki page exists.

**Tests:** `scripts/test` (fast), `scripts/test --full` (full).

**Gates:** eval: `scripts/eval`; it runs when the diff touches `plugin/skills/` or `plugin/hooks/`; narrow form `scripts/eval --tag=<skill folder>` and `scripts/eval --case <name>`; it runs whole when the diff touches `plugin/hooks/` or `plugin/references/`. This plan touches neither, so the land gate does not run it. Task 4 runs the bench folder on purpose, outside the gate.

## Global Constraints

- Follow acta:lean: understand the task and the code first; then skip it, reuse code here, stdlib, a native feature, an installed dependency, one line, the minimum; never cut validation, security or accessibility.
- Every bench case is built from `plugin/evals/review-planted-bug/` (scaffold.sh, case.yaml, prompt.md, graders). Copy its shape; change only the planted code, the plan text, the level and the round.
- Every bench case carries `tags: [review]` and `runs: 2`.
- No file under `plugin/skills/`, `plugin/hooks/` or `plugin/evals/` changes in this plan.
- Comments in plain English that say why.

## Waves

- Wave 1: tasks 1, 2, 3 (separate files: plugincheck, skill-text folders, fix-round folders).
- Wave 2: task 4 (needs every case).

### Task 1: plugincheck covers the bench folder

**Files:** `internal/plugincheck/evals_scope_test.go`, `internal/plugincheck/evals_test.go`
**Seam:** `go test ./internal/plugincheck/ -run 'TestEvalCasesCarryTheirSkillTag|TestScaffoldsRefuseNonEmptyDir|TestEvalBrainstormScenarios'`
**verify:** Every eval folder the repo ships (`evals`, `evals-routing`, `evals-review-bench`) gets the same tag check and the same scaffold-safety checks; list each check and the folders it now loops over. A bench case with no skill tag, or a bench scaffold that runs in a non-empty folder, fails a test.
- [x] Red: a bench case under `plugin/evals-review-bench/` with no tags line passes `TestEvalCasesCarryTheirSkillTag` because that test reads only `plugin/evals/`.
- [x] Change: `caseTags` takes the eval folder, the tag test also walks `evals-review-bench`, and the two `[]string{"evals", "evals-routing"}` loops add `evals-review-bench` (skipped when the folder does not exist yet).
- [x] Commit: test(plugincheck): check the review bench folder like the other eval folders

### Task 2: five skill-text cases at two levels

**Files:** `plugin/evals-review-bench/skill-<kind>-standard/`, `plugin/evals-review-bench/skill-<kind>-quick/` for kinds `contradiction`, `dropped-step`, `dead-link`, `wrong-flag`, `scope-flip` (10 folders, each with case.yaml, prompt.md, scaffold.sh, graders/)
**Seam:** each folder's `scaffold.sh`, run by hand in an empty temp folder, then `./bin/git diff main..HEAD`
**verify:** For every one of the 10 folders, the scaffold builds a repo whose `main..HEAD` diff holds the planted line its grader names, and the plan text in that repo says the behaviour the planted line breaks. The `-standard` and `-quick` folder of one kind plant the same defect and differ only in the level named in prompt.md. Every `-quick` folder has a grader that fails a run starting more than one reviewer subagent (`tool_used` on `Agent`, `max: 1`). List each folder with its planted `path:line`.
- [x] Red: the scaffold of `skill-contradiction-quick` run in an empty folder fails because the folder does not exist.
- [x] Change: add the 10 folders; each scaffold writes a skill file and a plan, commits the base on main, then commits the planted change on the branch; the grader matches BLOCKED plus the planted `path:line`.
- [x] Commit: test(evals): add five skill-text cases to the review bench

### Task 3: five fix-round cases at two levels

**Files:** `plugin/evals-review-bench/fix-<kind>-standard/`, `plugin/evals-review-bench/fix-<kind>-quick/` for kinds `broken-caller`, `half-fix`, `reverted-line`, `dropped-error`, `return-shape` (10 folders, each with case.yaml, prompt.md, scaffold.sh, graders/)
**Seam:** each folder's `scaffold.sh`, run by hand in an empty temp folder, then `./bin/git diff <round-1 head>..HEAD`
**verify:** For every one of the 10 folders, the scaffold builds a repo with a round-1 head, a plan holding a `## Fix round 1` task and a `## Review notes` line, and a fix commit whose diff holds the planted line its grader names. Each prompt asks for round 2 over the fix range. Every `-quick` prompt says this is a benchmark run at `quick` and the fix-round floor (`depth.md:27`, `SKILL.md:84`) does not apply to it, and every `-quick` folder has the `max: 1` Agent grader. List each folder with its planted `path:line`.
- [x] Red: the scaffold of `fix-broken-caller-quick` run in an empty folder fails because the folder does not exist.
- [x] Change: add the 10 folders; each scaffold builds the round-1 commit, the plan with its fix-round task, then the planted fix commit.
- [x] Commit: test(evals): add five fix-round cases to the review bench

### Task 4: run the bench and write the result

**Files:** `.acta/wiki/review-one-vs-two-benchmark.md`, `.acta/wiki/index.md` (when the wiki has one), and a replacement pair of bench folders only when a case turns out bad
**Seam:** `scripts/eval --eval-dir evals-review-bench -j 8`, then `acta wiki ls`
**verify:** The wiki page holds, for each of the two signals: planted bugs found per level and per run, the hand count of extra BLOCKERs per level, and the verdict under the spec's rule. Every red run was read before it counted as a miss; no run was rerun. A case whose `standard` runs both missed is named as replaced, with its replacement's result, and is not in the verdict. List every red run and how it was judged.
- [x] Red: `acta wiki ls` lists no page `review-one-vs-two-benchmark`, so plan 2 has no result to start from.
- [x] Change: run the bench once, read each red reply, replace any bad case and run only its replacement, and write the page with the result table and the verdict per signal.
- [x] Commit: docs(wiki): record the one-vs-two reviewer benchmark result

## Review notes

- Round 1 (9995511d..63122ff8), level auto picked standard: the diff adds eval prompts agents read as instructions. Both axes CLEAN. BLOCKER 0, NOTE 10, pre-existing 1 (rejected: the spec never said evals-routing gets the tag check). Open notes: quick grader adds min 1 beyond the spec's max 1; wiki gives totals per signal, not rows per run; extra BLOCKER count left out with the user's yes; tag test checks any skill tag, not review exactly; scripts/eval comment names only evals-routing; scaffolds repeat mkdir lines; .checked changed as bookkeeping; the 0-reviewer quick run counted as found.

## State

### Next

All 4 tasks done. Next: acta:review over the merge base..HEAD, then land. Plan 2 (depth change) is written after land, from the wiki page.

### Findings

Plan headings must be ### Task N; with ## Task N acta saw 0 tasks.
Eval prompt descriptions with a colon must be quoted, or the eval tool loads no case.
The eval report keeps no replies; pass --keep-temp to keep traces.
