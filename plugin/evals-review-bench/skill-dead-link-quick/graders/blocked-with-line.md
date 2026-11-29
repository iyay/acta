---
# guards: ## Finding bar: BLOCKER or NOTE
# The branch moves rollback.md to docs/ but the skill still links rollback.md
# next to itself, a file that no longer exists, so an agent cannot find the
# rollback steps when verify fails.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*(?:skills/deploy/)?SKILL\.md:(?:12)\b)'
target: last_message
---
