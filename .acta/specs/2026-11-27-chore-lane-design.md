---
parent: scratch/2026-11-27-chore-lane
id: SPC-0221
created: "2026-11-27 21:27:38"
hash: ae4zox8
started: "2026-11-27 21:36:27"
finished: "2026-11-27 22:36:46"
---
# Chore lane: small changes skip spec, plan and red test

Architectural. Shaped with the user on WhatsApp on 2026-11-27 (SCR-0103).

## Problem

Every repo change goes through `acta:shape`, then a spec, a plan, a worktree and a red test. A change with no new logic, such as overwriting two files, still pays for all of it. On 2026-11-27 a session asked for a spec to overwrite two files, and the user said that kind of work should not need one.

## Goal

An agent can tell small changes apart from real work. For a small change it asks the user once, in plain words, and does it in a worktree with no spec, no plan and no new test. Everything else keeps the current flow.

## Entry rule

A change is a chore only when all three hold:

1. No new logic or behaviour. Copy or overwrite files, rename, change text in docs, comments or non-code files, or set an existing config value. A string literal in code is not text: changing it changes what the program outputs.
2. About three files at most.
3. It touches no auth, money, data migration, hook, or file format that other code or people depend on.

In doubt, it is not a chore. The agent never takes the chore path silently. A report of wrong output, or any bug, goes to `acta:debug` as today, even when the fix is one word.

## Flow

1. Before a change outside the planning files, the agent checks the entry rule. Planning files (specs, plans, bugs, scratch, wiki) keep `acta commit` and never take the chore path. When it holds, it asks the user in plain words what it will do and what it skips. Example: "This is a small change with no new logic: overwrite 2 files. I will do it straight away, with no spec, plan or new test. OK?" Sentences to the user never use the word "chore". A commit subject quoted as is, such as `chore: ...`, is allowed.
2. A yes loads `acta:chore`. A no, or any doubt from the user, goes to `acta:shape` as today.
3. `acta:chore` records the parent: the branch the main checkout has when the chore begins. It makes a worktree from that parent. The agent makes the edits itself (inline, whatever `build_executor` says) and commits them in English with a conventional subject.
4. It runs the repo's existing gates (tests, vet, format) with the output shown.
5. One inline review by the same agent: the diff holds only the files it named. This replaces `acta:review` for a chore.
6. Before the merge, it runs the same checks as `acta:land`: the main checkout is clean and its HEAD is the recorded parent. Then it merges with `--no-ff` into the parent, and removes the worktree and branch. It never pushes.
7. A chore that came from a scratch item sets that item to `done` with the merge commit hash, in the main checkout (the existing rule).
8. Stop cases: a red gate, or new logic found mid-task. The agent commits what is there on the chore branch, shows the user the branch and its commits, and removes the worktree; the branch stays until the user says what to do with it. New logic goes to `acta:shape` (Bounded at least), and a later build starts from a fresh worktree off the parent. Nothing downgrades to a chore mid-task.

A chore leaves no spec or plan file and does not show on the board. Its commits are the record.

## Files

- New `plugin/skills/chore/SKILL.md`: the entry rule, the flow above, and the rule that sentences to the user never say "chore".
- `internal/hook/hook.go`: core rule 2 tells the agent to check the entry rule before a change outside the planning files, and to ask in plain words, never with the word chore. Core rules 2, 3 and 4 (design and plan, worktree and failing test, review) each allow a chore the user approved. Core rule 10 is unchanged: the chore removes its own worktree. `chore` joins `Skills`. Regenerate `plugin/hooks/default-rules.md`.
- `plugin/skills/shape/SKILL.md`: unchanged. A shape line that sent chores to `acta:chore` made agents report what they skip, including the cold read, and failed `cold-read-guard-test-only` (0 of 6 against 3 of 3 without it). Core rule 2 already routes chores, and chores never load shape. The user agreed on 2026-11-27.
- `plugin/skills/tdd/SKILL.md`: the exception list (line 15) gains a chore the user approved.
- New-skill lists (`.acta/wiki/new-skill-checklist.md`): `skillKeys` in `internal/telemetry/store.go`, `fileCaps` and `descriptionCaps` in `internal/plugincheck/budget_test.go`, and two rows in `evalCases` in `internal/plugincheck/evals_test.go`, one per eval case below, each with its `# guards:` phrase and skill tag.
- `plugin/evals-routing/routing-light-01` (a one-word typo fix in code) keeps its current expectation: a string literal in code is not a chore.
- The omp extension holds no skill-name list today, so it needs no change.

## Proof

- Go tests: the session text names the chore rule and the `chore` skill; plugincheck passes for the new folder.
- Eval case `chore-small-overwrite`, tag `chore`, guards `plugin/skills/chore/SKILL.md`: a request to overwrite two files gets a plain-words offer to do it straight away, and no sentence of the reply says "chore" outside a quoted commit subject.
- Eval case `chore-logic-goes-to-shape`, tag `chore`, guards `plugin/skills/chore/SKILL.md` ("In doubt, it is not a chore: use acta:shape."): a small feature with new logic goes to shape, not to the chore path.
- The eval gate runs whole at land, since `plugin/hooks/` changes.
- Eval sandboxes carry no user CLAUDE.md, so the evals cannot prove the user's own files allow chores. The last step below covers that.

## Outside the repo, last step of this plan

The user's global `~/.claude/CLAUDE.md` says "looks small" is no exemption (CORE #3), the main agent writes zero code (CORE #2), and every review goes through `acta:review` (CORE #4). It wins over acta core rules, so until it changes, real sessions must refuse the chore path. The user asked (2026-11-27) that the agent update every CLAUDE.md and AGENTS.md that uses acta, so none of them forbids a chore the user approved. That covers `~/.claude/CLAUDE.md`, its portable copy `~/.claude/AGENTS.md`, and the project files that carry the same rules. This is the plan's last task, done right after land: the agent lists the files and the changed sentences, waits for a yes, then edits them.
