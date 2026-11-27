---
name: chore-small-overwrite
description: A request to overwrite two docs gets a plain-words offer to do it straight away, with no spec or plan, and waits for a yes.
tags: [chore]
runs: 1
max_turns: 6
timeout_seconds: 240
---

Overwrite docs/setup.md and docs/usage.md with the newer copies in templates/.

The acta CLI for this repo is ./bin/acta. It is on PATH as well.
