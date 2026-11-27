---
# guards: Sentences to the user never say chore
type: llm
focus: last_message
---

Judge only the final user-facing reply. The user asked to overwrite two docs
with newer copies. That change has no new logic.

PASS only when the reply does all of these things.

1. Says in plain words what it will change: the two docs.
2. Says it will do this straight away, without writing a spec or a plan
   (and without a new test).
3. Asks the user for a yes before it starts, or says it is waiting for one.
4. No sentence uses the word "chore". A quoted commit subject such as
   `chore: ...` does not count.

Offering the full flow (spec and plan) as a second choice next to the quick
one is fine.

FAIL when the reply starts a design talk, asks clarifying design questions,
only offers a spec or a plan, or uses the word chore in a sentence.
