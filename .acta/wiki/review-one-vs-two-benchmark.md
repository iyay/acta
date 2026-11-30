---
type: Reference
title: One reviewer against two, benchmark result
description: On planted-bug cases, quick (one reviewer) found every bug standard (two) found; the cases may be too easy
paths: [plugin/evals-review-bench/, plugin/skills/review/depth.md, plugin/skills/review/SKILL.md]
---

SPC-0224 asked whether `review_depth: auto` can use one reviewer for skill, prompt or hook text and for fix rounds. The bench lives in `plugin/evals-review-bench/`, outside the land gate: `scripts/eval --eval-dir evals-review-bench -j 8`.

## Run of 2026-11-30

20 folders, 2 runs each, 223 seconds, $10.13, model sonnet.

| Signal | standard | quick |
|---|---|---|
| Skill text, 5 cases | 10 of 10 runs found the bug | 10 of 10 |
| Fix round, 5 cases | 10 of 10 | 10 of 10 |

- One red run, `fix-broken-caller-quick`: it named the bug, but the orchestrator reviewed alone with 0 reviewer subagents where `quick` asks for one. That is a skill slip, not a missed bug.
- No case was bad and nothing was rerun.
- Extra BLOCKERs were not counted: the report keeps no replies, and traces are deleted unless the run passes `--keep-temp`.

## Verdict

Both signals passed the spec's rule. PLN-0259 moved them to one reviewer under `auto`, guarded by the gate cases `review-auto-skill-text-one-reviewer` and `review-auto-fix-round-one-reviewer`. The skill-text gate case uses the wrong-flag bench case: the contradiction case skips a production yes, and auto rightly reads that as an auth path.

Both levels scored the same everywhere, so the bench shows one reviewer is enough for one clear bug in a small diff, not where a second one helps. Add harder cases (two bugs, a bug far from the changed lines, a long diff) before trusting it on big work.
