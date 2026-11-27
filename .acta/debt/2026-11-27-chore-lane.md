---
id: DBT-0175
hash: bui336z
parent: plans/2026-11-27-chore-lane
---
# Review NOTEs: Chore lane for small changes

- [ ] (medium) Core rule 3 reads 'in a worktree and starts with a failing test, except a chore the user said yes to'; the except can be read to cover the worktree too, so an agent may skip the worktree for a chore. Reword to put the except on the failing test only (internal/hook/hook.go coreRules, regenerate default-rules.md).
