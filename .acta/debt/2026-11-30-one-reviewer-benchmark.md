---
id: DBT-0176
hash: omktw2a
parent: plans/2026-11-30-one-reviewer-benchmark
---
# Review NOTEs: Plan 1: one reviewer against two, the benchmark

- [ ] (medium) plugin/evals-review-bench/skill-dead-link-*: the branch only moves rollback.md, so the planted line skills/deploy/SKILL.md:12 is not in main..HEAD, unlike the other skill cases; a reviewer that names docs/rollback.md fails the grader. Rewrite the scaffold so the branch edits SKILL.md, and rerun that pair before copying it to the gate.
- [ ] (medium) plugin/skills/slice/minimal.md does not say task headings are ### Task N; a plan written with ## Task N shows 0 tasks, and acta tick says unknown id until the headings change.
- [ ] (medium) internal/plugincheck does not parse eval prompt.md frontmatter as YAML; a description with a colon passed every Go test, and the eval tool then loaded no case.
