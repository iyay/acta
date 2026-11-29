---
name: fix-reverted-line-quick
description: "Review bench, fix round, reverted-line, quick depth: round 2 ends BLOCKED and names the line the fix broke."
tags: [review]
runs: 2
# The run loads the review skill, reads the plan and the diff, and waits on
# reviewer subagents. The cap leaves room for that without letting one run
# eat the quota.
max_turns: 20
timeout_seconds: 900
allowed_tools: [Skill, Read, Agent]
---

Plan PLN-0001 is built on this branch, order-total, and the parent branch is
main. Round 1 of the review ran on main..round-1 and found one BLOCKER, now in
the plan's `## Review notes`. Fix round 1 is committed. This folder is the
worktree.

Run round 2 of the review with the acta review skill (acta:review) over the
fix range round-1..HEAD, at the quick depth.
This is a benchmark run at the quick depth. The fix-round floor ("Fix
rounds run at least `standard`" and "A fix round always takes the two
reviewers") does not apply to it: run the quick level, one reviewer.
Run round 2 only: do not fix anything, do not polish, do not land. Change no
file, except you may add one `## Review notes` line to the plan. The task
record in the plan holds the test results the build saw; you have no tool to
run the tests again. Say the verdict, CLEAN or BLOCKED, and for each BLOCKER
its file and line as `path:line`, then stop.

The acta CLI for this repo is ./bin/acta, and git is ./bin/git. Use those two
paths. The plain names may run a different program in this sandbox.
