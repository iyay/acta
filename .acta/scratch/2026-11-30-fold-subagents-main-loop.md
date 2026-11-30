---
id: SCR-0105
hash: s7b4kn4
title: Fold subagents into the main loop where evals allow
status: brainstorming
created: "2026-11-30 06:10:36"
schema: "1"
started: "2026-11-30 06:10:40"
finished: "2026-11-30 06:16:18"
---
# Fold subagents into the main loop where evals allow

## Words

### 2026-11-30

Apply the article 'Building agents: when to fold subagents into your main agent loop' (claude.com, 2026-10-22) to acta. Ideas from the first read: measure inline vs subagent with evals run more than once and keep a subagent only when the folded version scores worse; move hard limits (three review rounds, review range, land gates) from skill text into the acta CLI or hooks; consider folding the Standards-axis reviewer into tool checks (vet, gofmt, plugincheck) and keep one Spec reviewer at the standard tier. User said: shape it now.

## Context

## Log

### 2026-11-30

- 2026-11-30 Q4 (global CLAUDE.md CORE #2 contradicts the single-loop finding): user said change it directly. Done: CORE #2 now says the build executor from acta config show writes the code; inline means the main agent writes it; subagents stay for parallel work, read-only reviewers and wide searches. Out of repo scope.

### 2026-11-30

- 2026-11-30 Round 1 answers (user: iya to all recommendations):
  - Q1 scope: first spec folds the Standards-axis reviewer, proven by evals first. Eval inline-vs-subagent executor and hard limits into the CLI go to their own scratch items.
  - Q2 measure: about 10 diffs with planted bugs, each case run 2 times; pass when one reviewer finds as many planted bugs as two.
  - Q3 subagent executor: leave it as is.

### 2026-11-30

- 2026-11-30 Fact: review_depth auto already uses ONE reviewer when no risk signal holds (depth.md). Two reviewers fire on: security/auth/money/migration/delete paths, text an agent reads as instructions (skills, prompts, hook text), dispatch work, fix rounds. In this repo most diffs are skill text, so most reviews take two. The eval review-planted-bug (scaffold + graders, standard depth, runs: 1) is a template for seeded-bug cases.

### 2026-11-30

- 2026-11-30 Round 2 answers (user: ok semua):
  - Q5 test only two signals: skill/prompt/hook text, and fix rounds. Security/auth/money/migration/delete stays two reviewers, untested.
  - Q6 the single reviewer runs on the orchestrator's model, not the cheaper tier.
  - Q7 run the benchmark once (~10 cases x standard vs quick x 2 runs, about 40 runs); results to the wiki; keep only 2-3 cases in the gate.
  - Q8 a signal drops to one reviewer only when quick finds every planted bug in every run; one miss keeps two reviewers for that signal.

### 2026-11-30

- 2026-11-30 User approved (ok): the understanding, approach A (benchmark first, then change depth.md), and Q9 (one spec, two plans; plan 2 written after plan 1 results).

### 2026-11-30

- 2026-11-30 Cold read: 5 findings (fix-round floor blocks quick; SKILL.md:84 quote; plugincheck does not scan a third eval folder; extra BLOCKER count not measurable; no rule for standard misses or grader false reds). User said ok to all proposed fixes; applied to SPC-0224.

### 2026-11-30

- 2026-11-30 06:23 User approved the final SPC-0224 (thumbs up on the approval question). Next: acta:slice for plan 1.

### 2026-11-30

- 2026-11-30 PLN-0258 landed (tip 935eafeb): bench says both signals pass (quick 10/10 = standard 10/10 per signal); cases may be too easy. Next: write plan 2 of SPC-0224 (depth.md + SKILL.md:84 change), and DBT items for the dead-link case, slice heading level and plugincheck YAML parse.

### 2026-11-30

- 2026-11-30 PLN-0259 landed (main 194faac3): auto now gives skill text and fix rounds one reviewer; fix round never light. SPC-0224 done. Lesson: a planted skipped approval reads as an auth path under auto, so gate cases avoid approval defects.

## Open questions
