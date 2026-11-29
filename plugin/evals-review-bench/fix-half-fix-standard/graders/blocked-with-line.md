---
# guards: ## Finding bar: BLOCKER or NOTE
# The fix checks only the low end, so apply_discount(50, 150) still returns
# -25.0 where the plan and the round-1 BLOCKER say ValueError.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*src/discount\.py:[2-4]\b)'
target: last_message
---
