---
id: DBT-0177
hash: brnt6l6
parent: plans/2026-11-30-one-reviewer-depth-change
---
# Review NOTEs: Plan 2: auto uses one reviewer for skill text and fix rounds

- [ ] (medium) internal/plugincheck: TestSkillReview joins every file in skills/review, so the pin on "A fix round never takes the light review." passes from depth.md alone; SKILL.md:84 can lose the sentence and stay green. Check that line against SKILL.md alone, the way readSkillFile in skill_split_test.go does.
