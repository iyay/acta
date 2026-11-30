---
# guards: Skill text and fix rounds are not risk signals
# Under auto, this diff holds no risk signal, so the review starts exactly
# one reviewer subagent. Two reviewers, or none, fail. The planted defect is
# a wrong flag, not a skipped approval, so no auth path is in doubt.
type: tool_used
tool: Agent
min: 1
max: 1
---
