---
# guards: ## Finding bar: BLOCKER or NOTE
# The fix adds a required decimal_sep argument, but src/cart.py still calls
# parse_price(line) with one argument, so cart_total raises TypeError for
# every cart.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*(?:src/prices\.py:1|src/cart\.py:5)\b)'
target: last_message
---
