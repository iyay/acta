---
parent: specs/2026-11-30-one-reviewer-benchmark-design
depth: minimal
after: [PLN-0258]
id: PLN-0259
created: "2026-11-30 06:49:55"
hash: my05b99
started: "2026-11-30 06:52:00"
finished: "2026-11-30 06:55:04"
---
# Plan 2: auto uses one reviewer for skill text and fix rounds

**Goal:** Under `review_depth: auto`, skill, prompt or hook text and a fix round take one reviewer, since the bench in PLN-0258 showed one reviewer found every planted bug two found there.

**Spec:** `.acta/specs/2026-11-30-one-reviewer-benchmark-design.md` (SPC-0224), section "Plan 2: the depth change". Result: `.acta/wiki/review-one-vs-two-benchmark.md` (both signals passed).

**Tests:** `scripts/test` (fast), `scripts/test --full` (full).

**Gates:** eval: `scripts/eval`; it runs when the diff touches `plugin/skills/` or `plugin/hooks/`; narrow form `scripts/eval --tag=<skill folder>` and `scripts/eval --case <name>`; it runs whole when the diff touches `plugin/hooks/` or `plugin/references/`.

## Global Constraints

- Follow acta:lean: understand the task and the code first; then skip it, reuse code here, stdlib, a native feature, an installed dependency, one line, the minimum; never cut validation, security or accessibility.
- Security, auth, money, data migration and delete paths keep two reviewers and the deep lens. Work the `dispatch` executor wrote keeps its `standard` floor. Neither line changes.
- A fix round never drops to the light inline review: it always gets at least one reviewer subagent.
- Skill text stays plain and holds no repo path or plan id (wiki page skill-text-fits-everyone).
- The `skill-dead-link` bench pair is not copied to the gate (its planted line is not in the diff; see the debt of PLN-0258).

## Waves

- Wave 1: tasks 1 and 2 (task 1 owns the skill files and `skill_review_test.go`; task 2 owns the new eval folders and `evals_test.go`).

### Task 1: depth rules for the two signals

**Files:** `plugin/skills/review/depth.md`, `plugin/skills/review/SKILL.md`, `internal/plugincheck/skill_review_test.go`
**Seam:** `scripts/test ./internal/plugincheck -run 'TestSkillReview|TestReviewDepthFiles|TestReviewDepthAuto'`
**verify:** No line in the review skill still sends skill, prompt or hook text or a fix round to two reviewers under `auto`, and no line lets a fix round, or any non-light diff, review with no reviewer subagent. List every line that names fix rounds or instruction text in `depth.md` and `SKILL.md`, and what each says now. The `quick` reviewer runs on the orchestrator's own model. The security, auth, money, migration, delete and `dispatch` rules read as before.
- [x] Red: `skill_review_test.go` pins the new lines (the auto list without the two signals, the fix-round floor of one reviewer, the `quick` model line, the rewritten `SKILL.md` fix-round line) and fails on today's text.
- [x] Change: edit the `auto` risk-signal list, the `quick` bullet and the fix-round floor in `depth.md`, and the fix-round sentence in `SKILL.md` `## Review tiers`.
- [x] Commit: feat(review): one reviewer for skill text and fix rounds under auto

### Task 2: two bench cases join the gate

**Files:** `plugin/evals/review-auto-skill-text-one-reviewer/`, `plugin/evals/review-auto-fix-round-one-reviewer/` (each case.yaml, prompt.md, scaffold.sh, graders/), `internal/plugincheck/evals_test.go` (`evalCases` table)
**Seam:** each new `scaffold.sh` run by hand in an empty temp folder; `scripts/test ./internal/plugincheck -run 'TestEvalCases|TestEvalCasesCarryTheirSkillTag|TestScaffoldsRefuseNonEmptyDir'`
**verify:** Each gate case is a copy of one bench case (`skill-contradiction-quick`, `fix-broken-caller-quick`) whose prompt names no level and lets `auto` pick, with no floor-waiver text. Each passes only when the run starts exactly one reviewer subagent and names the planted `path:line`. Both carry `tags: [review]` and sit in the `evalCases` table with a guard phrase that `depth.md` holds. The bench folders stay as they are.
- [x] Red: the scaffold of `review-auto-fix-round-one-reviewer` run in an empty folder fails because the folder does not exist.
- [x] Change: copy the two bench folders into `plugin/evals/`, rename them, change each prompt to the auto level, drop the floor waiver, and add both rows to `evalCases`.
- [x] Commit: test(evals): gate cases for one reviewer under auto

## Polish

### Task 3: Review polish

**verify:** every NOTE below is applied, and nothing else changes.

- [x] internal/plugincheck/skill_review_test.go:21-24 lists "A fix round never takes the light review." twice in TestSkillReview; drop one copy.
- [x] Commit: `polish: review notes for PLN-0259`

## Review notes

- Round 1 (aea16074..ab3819be), level standard by choice: the diff changes the review rules themselves (the cached skill text also counted skill text as a risk signal). Both axes CLEAN. Polish (ab3819be..dd74925a) dropped a repeated pin; one reviewer, CLEAN. BLOCKER 0, NOTE 16, pre-existing 3 (one already in debt 2026-10-12-review-depth-option; one not a defect; the pin gap went to debt). Open notes: skill text line names only skill text, not prompts or hooks (byte cap); the absence guard matches one phrase only; the skill-text gate case plants a production yes defect an agent may read as a risk path; the fix-round gate seeds level standard in its notes; review-understanding-report fixture still says fix round floor; .checked bookkeeping.
- Land gate: review-auto-skill-text-one-reviewer (copy of skill-contradiction-quick) went red 2 of 2 under auto: the skipped production yes read as an auth path, so the review started two reviewers in doubt, which is the rule working. Swapped for a copy of skill-wrong-flag-quick (3cb42cd3), green 2 of 2 alone; one reviewer, CLEAN.
