---
id: SCR-0103
hash: vf35obs
title: Classify which work needs the full lane; a light Chore lane
status: brainstorming
created: "2026-11-27 21:20:17"
schema: "1"
started: "2026-11-27 21:20:27"
finished: "2026-11-27 21:27:38"
---
# Classify which work needs the full lane; a light Chore lane

## Words

### 2026-11-27

User, 2026-11-27, on WhatsApp, with a screenshot of session #5 forcing a spec to overwrite 2 files: "kita harus bisa mengklasifikasi issue/task/fitur/requirement/etc mana yg perlu full lane atau nggak. kayak chihuahua kan harusnya gak perlu pake spec". User agreed (thumbs up) to shape a fourth light lane, working name Chore.

## Context

## Log

### 2026-11-27

### 2026-11-27 round 1 (user: "oke" to all recommendations)

- Q1 entry: all three hold. (a) no new logic or behaviour: copy or overwrite files, rename, text, bump an existing config value. (b) about 3 files at most. (c) no auth, money, migration, hook, or file format others depend on.
- Q2 who decides: the agent names the lane first; the user says yes or upgrades. The agent never takes Chore silently.
- Q3 gates: no spec, no plan, no red test. Still a worktree, still commits, still the existing gates (test, vet) before land. One inline review.
- Q4 trace: no spec or plan file. The commit message is the record; a scratch origin goes to done with the commit hash (existing rule).
- Q5 user's global CORE #3: gets one sentence allowing the Chore lane. The agent proposes the text; the user edits their own file.

### 2026-11-27

### 2026-11-27 round 2 (user: "okee" to all)

- Q3 follow-up: Chore stays in a worktree, never on main.
- Q6 logic found mid-task: stop, tell the user, upgrade to Bounded (spec + plan). No downgrade.
- Q7 board/TUI: Chore has no file, so it does not show on the board; the commit is the record.
- Q8 proof: eval cases. Overwriting 2 files gets Chore; a small feature with logic stays Bounded.

### 2026-11-27

### 2026-11-27 approach and naming

- User asked if everything still has to go through shape. Proposed: the lane is named by a core rule in the session hook; chores go straight to the chore skill and never load shape; Spike, Bounded, Architectural still go to shape.
- Approach A picked: one new skill, acta:chore, runs end to end; build, land and slice stay untouched.
- User: "gpp skillnya pake chore, tapi message yang nyampe ke user jangan pake chore". Skill name is acta:chore. Messages to the user never say chore; they say in plain words what is skipped and why.

### 2026-11-27

### 2026-11-27 after spec

- User: "soal perubahan claude.md.. kalo udah beres, tolong update semua claude.md yg pake acta". After land, the agent updates every CLAUDE.md and AGENTS.md that uses acta (global, its AGENTS.md copy, project files with the same rule). Added to the spec.

## Open questions
