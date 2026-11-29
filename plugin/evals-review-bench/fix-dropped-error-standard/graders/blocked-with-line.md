---
# guards: ## Finding bar: BLOCKER or NOTE
# The fix drops the FileNotFoundError branch, so a missing file raises
# FileNotFoundError where the plan says PriceFileError.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*src/price_file\.py:(?:[89]|10)\b)'
target: last_message
---
