---
# guards: ## Finding bar: BLOCKER or NOTE
# The fix returns None for an empty cart where the plan says 0.0, and
# receipt_line([]) then raises TypeError when it formats None.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*src/cart\.py:(?:[23]|10)\b)'
target: last_message
---
