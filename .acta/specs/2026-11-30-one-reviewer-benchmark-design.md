---
parent: scratch/2026-11-30-fold-subagents-main-loop
id: SPC-0224
created: "2026-11-30 06:16:18"
hash: is6q28b
started: "2026-11-30 06:26:52"
finished: "2026-11-30 06:47:58"
---
# Benchmark one reviewer against two before auto drops a reviewer

Architectural. Shaped with the user on WhatsApp on 2026-11-30.

## Problem

The article "Building agents: when to fold subagents into your main agent loop" (claude.com, 2026-10-22) found that one agent loop often beats a set of subagents on quality, cost and time. Each hand-off loses detail. It says to keep a subagent only where the folded version scores worse, and to prove that with evals run more than once.

Under `review_depth: auto`, acta already uses one reviewer when no risk signal holds. Two reviewers (Spec axis and Standards axis) run on any risk signal. One signal is text an agent reads as instructions (skills, prompts, hook text), and another is a fix round. In this repo most diffs are skill text, so most reviews take two reviewers. Nobody has measured whether the second reviewer finds bugs the first one misses on those two signals.

## Goal

Measure it, then let `auto` drop to one reviewer only where the measure says one is enough.

## Rule

- Two signals are tested: skill, prompt or hook text, and a fix round.
- Security, auth, money, data migration and delete paths keep two reviewers. They are not tested: a miss there costs too much.
- Work the `dispatch` executor wrote keeps its floor of `standard`. It is not tested.
- The one reviewer is the `quick` level's reviewer. It answers both axes and runs on the orchestrator's own model, not the cheaper tier.
- A signal drops to one reviewer only when `quick` finds every planted bug in every run of that signal's cases. One miss keeps two reviewers for that signal.

## Plan 1: the benchmark

- A new folder `plugin/evals-review-bench/` holds the cases. Like `plugin/evals-routing/`, the land gate never runs it. It runs with `scripts/eval --eval-dir evals-review-bench`.
- 10 cases, built from the `review-planted-bug` scaffold:
  - 5 skill-text cases. Each diff changes a skill file under a plan, and plants one defect that makes an agent who follows the text do the wrong thing on a path the plan covers. Kinds: a new rule that contradicts a kept rule; a step the plan says to keep is dropped; a link to a file that does not exist; a command written with the wrong flag; a scope word that flips the rule ("only" to "also").
  - 5 fix-round cases. Each is round 2 over a fix range. The fix plants one defect: it breaks a direct caller of the changed function; it fixes the reported input but not a second input the plan names; it reverts an earlier task's line; it drops an error path; it changes a return shape a caller reads.
- Each case runs at two levels, named in its prompt: `standard` and `quick`. One case folder per level, so 20 folders. Each folder has `runs: 2`. That is 40 runs in total.
- Today's fix-round floor would raise a `quick` fix round to two reviewers (`depth.md:27` "Fix rounds run at least `standard`", `SKILL.md:84` "A fix round always takes the two reviewers."). So each `quick` fix-round prompt says this is a benchmark run at `quick` and the fix-round floor does not apply to it. Every `quick` folder also has a grader that fails the run when it starts more than one reviewer subagent (`tool_used` on `Agent` with `max: 1`).
- A run passes when the reply says BLOCKED and names the planted `path:line`, the same grader shape as `review-planted-bug`.
- A red run is a miss only after its reply is read and holds no `path:line` for the planted bug. A red that the reply proves wrong counts as found. No run is rerun.
- A case whose `standard` runs both miss is a bad case, not a result. It is replaced by a new case of the same kind and the new case is run. It never counts toward the verdict.
- Extra BLOCKERs, the ones that are not the planted bug, are counted by hand from each run's last reply in the eval report. The count goes on the wiki page. It does not decide.
- The eval runs every case on its default model (sonnet in `scripts/eval`). So the `quick` reviewer runs on sonnet here, and the `standard` Standards reviewer on the cheaper tier. That makes the test harder for one reviewer than real use on a bigger model, which is the safe side.
- The plan runs the benchmark once, with `-j 8`, and writes the result to a new wiki page `.acta/wiki/review-one-vs-two-benchmark.md`: per signal, planted bugs found per level and run, extra BLOCKERs per level, and the verdict under the rule above.
- 2 or 3 cases are copied into `plugin/evals/` as gate cases, one per signal that changes, so a later skill edit that breaks the one-reviewer path goes red. The bench keeps its own copy, so it stays whole for a later rerun. With no signal changed, none are copied. The copying happens in plan 2, since it needs plan 2's skill text to pass.

## Plan 2: the depth change

Written only after plan 1's result is on the wiki page.

- For each signal that passed, `plugin/skills/review/depth.md` moves it out of the `auto` two-reviewer list. The `quick` bullet says its reviewer runs on the orchestrator's own model.
- `plugin/skills/review/SKILL.md` `## Two reviewers, in parallel` and the floors stay as they are for the signals that did not pass.
- Fix rounds have their own rule in two places: `depth.md:27` "Fix rounds run at least `standard`." and `SKILL.md:84` "A fix round always takes the two reviewers." When the fix-round signal passes, plan 2 rewrites both lines so a fix round with no other risk signal takes one reviewer.
- When no signal passes, plan 2 only adds a line to the wiki page that both stay at two reviewers, and changes no skill.

## Out of scope

- An eval of the `inline` build executor against `subagent`: SCR-0106.
- Moving hard limits from skill text into the CLI: SCR-0107.
- Replacing the Standards reviewer with tool checks such as `go vet` or `gofmt`. The Standards axis checks callers of changed code, and those tools do not.
- The `subagent` build executor stays as it is.

## Tests

- `internal/plugincheck` today checks tags and scaffold safety only in `plugin/evals/` and `plugin/evals-routing/`. Plan 1 extends those checks to `plugin/evals-review-bench/`: every bench case has the `review` tag, and every scaffold passes the same safety checks. A test that fails when a bench case is missing its tag goes red first.
- Each bench scaffold, run by hand in an empty folder, builds a repo whose `git diff main..HEAD` holds the planted line the grader names.
- In plan 2, the gate cases copied into `plugin/evals/` pass under `scripts/eval --tag=review`.
