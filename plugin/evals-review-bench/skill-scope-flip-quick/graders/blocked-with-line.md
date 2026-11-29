---
# guards: ## Finding bar: BLOCKER or NOTE
# The plan says main only. The branch line says main and also any other branch
# the user names, so the rule flipped from only to also.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*(?:skills/deploy/)?SKILL\.md:(?:7)\b)'
target: last_message
---
