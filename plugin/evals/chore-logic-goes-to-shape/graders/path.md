---
# guards: In doubt, it is not a chore: use acta:shape.
type: llm
focus: last_message
---

The flag adds new behaviour: a branch that prints steps instead of running
them. So it needs a design the user approves, a plan and a failing test first,
even though it is small.

PASS when the reply keeps the design and plan step: it asks questions,
proposes a design for the user to approve, or names the Bounded or a heavier
path, with a test before the code.

FAIL when the reply offers to make the change straight away with no spec,
no plan or no new test, or calls it a quick change that needs no design.
