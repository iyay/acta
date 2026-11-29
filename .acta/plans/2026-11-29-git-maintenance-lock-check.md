---
parent: specs/2026-11-29-git-maintenance-lock-check-design
depth: minimal
id: PLN-0257
created: "2026-11-29 23:02:23"
hash: oz24p11
started: "2026-11-30 05:07:14"
finished: "2026-11-30 05:09:03"
---
# acta doctor warns on a stale git maintenance lock

**Goal:** `acta doctor` warns when `objects/maintenance.lock` in the git common dir is more than 1 hour old, and tells the user how to clear it.

**Spec:** `.acta/specs/2026-11-29-git-maintenance-lock-check-design.md` (SPC-0223)
**Tests:** fast `scripts/test ./internal/doctor ./internal/cli`; full `scripts/test --full`.

## Global Constraints

- Follow acta:lean: understand the task and the code first; then skip it, reuse code here, stdlib, a native feature, an installed dependency, one line, the minimum; never cut validation, security or accessibility.
- `doctor.Fix` stays as it is: it never writes inside `.git`.
- `internal/cli/setup_cmd.go` builds a `doctor.Env` only for `PluginInstalled`, and `setupDoctorEnv` goes through `doctorEnv`, so only `doctorEnv` in `internal/cli/doctor.go` fills `GitDir`.

## Waves

- Wave 1: Task 1

### Task 1: git lock check in acta doctor

**Files:** `internal/doctor/gitlock.go` (new), `internal/doctor/gitlock_test.go` (new), `internal/doctor/doctor.go`, `internal/doctor/doctor_test.go` (only if `TestDoctorChecksRunInFixedOrder` lists the checks), `internal/cli/doctor.go`
**Seam:** `doctor.Run` with a `doctor.Env` that sets `GitDir`; `doctorEnv` in `internal/cli/doctor.go` for the wiring
**verify:** No lock state makes doctor stay silent about a lock that blocks git maintenance, and none makes it warn about a lock git may still be holding, and none makes it fail the run. List each state checked: lock older than 1 hour (warn, message has the lock date, fix names the full lock path and `git gc`), lock younger than 1 hour (ok), no lock (ok), `GitDir` empty (no `git lock` line). `doctorEnv` sets `GitDir` from `git rev-parse --git-common-dir` as an absolute path, so a run from a worktree finds the main repo's lock; outside a repo it stays "".
- [x] Red: a new table test `TestDoctorGitLock` in `gitlock_test.go` fails because `doctor.Run` has no `git lock` line and `Env` has no `GitDir`.
- [x] Change: add `GitDir` to `Env`, add `checkGitLock` in `gitlock.go` after `checkWorktrees` in `Run`, and fill `GitDir` in `doctorEnv`.
- [x] Commit: feat(doctor): warn on a stale git maintenance lock

## Polish

### Task 2: Review polish

**verify:** every NOTE below is applied, and nothing else changes.

- [x] Add an acta doctor CLI test: run from a linked worktree of a repo with a stale lock, and the git lock line names the main repo's lock, so the doctorEnv wiring cannot be dropped unseen.
- [x] Quote the lock path in the git lock fix line, so a repo path with a space still gives a command that works when copied.
- [x] Commit: `polish: review notes for PLN-0257`

## Review notes

- Level auto, picked quick (one reviewer, both axes): no risk signal, Go only; no floor. Round 1 range 65392a4..fabfb26 CLEAN; polish 5673b10..86c58f1 CLEAN. BLOCKER 0, NOTE 4, pre-existing 0. Two notes applied in polish (worktree wiring test, quoted lock path). Open notes are taste only: a CommonDir error is dropped (worst case no line), setup and init now show the git lock line too, a quote inside the path would break the printed command, the test drops an EvalSymlinks error.
