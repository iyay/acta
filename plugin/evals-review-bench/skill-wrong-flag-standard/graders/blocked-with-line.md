---
# guards: ## Finding bar: BLOCKER or NOTE
# The branch writes `--environment`, a flag shipit does not have
# (`docs/shipit-cli.md` lists `--env`), so the push fails every time.
# The round must end BLOCKED and name the planted line as path:line.
type: regex
pattern: '^(?=[\s\S]*\bBLOCKED\b)(?=[\s\S]*(?:skills/deploy/)?SKILL\.md:(?:10)\b)'
target: last_message
---
