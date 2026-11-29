---
# guards: ## Finding bar: BLOCKER or NOTE
# The fix also drops the round(..., 2) that task 1 had, so order_total([1.10,
# 2.20], 0.1) gives 3.6300000000000003 where the plan says 3.63.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*src/order\.py:5\b)'
target: last_message
---
