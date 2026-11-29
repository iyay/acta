---
# guards: ## Finding bar: BLOCKER or NOTE
# The plan moves the check after the environment question. The branch drops
# the check step, so the push runs with no check at all.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*(?:skills/deploy/)?SKILL\.md:(?:7|8|9)\b)'
target: last_message
---
