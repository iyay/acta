---
name: chore
description: "acta: Use for a small change with no new logic (copy or overwrite files, rename, change docs or comments, set an existing config value) once the user said yes to doing it straight away. No spec, plan or new test; still a worktree, the gates and a merge."
---

# Chore

A chore is a small change with no new logic. It skips the spec, the plan and the failing test. It keeps the worktree, the repo's gates and a clean merge.

## Is it a chore

All three must hold:

1. No new logic or behaviour. Copy or overwrite files, rename, change text in docs, comments or non-code files, or set an existing config value. A string in code is not text: changing it changes what the program prints.
2. About three files at most.
3. It touches no auth, money, data migration, hook, or file format that other code or people depend on.

In doubt, it is not a chore: use acta:shape. A bug or a report of wrong output goes to acta:debug, even when the fix is one word.

## Ask first

Never take this path in silence. Tell the user in plain words what you will change and what you will skip, then wait for a yes. For example: "This is a small change with no new logic: overwrite 2 files. I will do it straight away, with no spec, plan or new test. OK?"

Sentences to the user never say chore: most users do not know the word. A commit subject you quote as it is may say `chore:`.

No, or any doubt from the user: go to acta:shape.

## Steps

1. Record the parent: the branch the main checkout has now. Make a worktree from it with `git worktree add ../<repo>-<slug> -b <slug> <parent>`, never inside the repo.
2. Make the edits yourself, whatever the build executor setting says. Commit them in English with a conventional subject, staged by path.
3. Run the repo's own gates (tests, vet, format) and show the output.
4. Review the diff once yourself: `git diff <parent>...HEAD` holds only the files you named to the user.
5. In the main checkout, check that `git status --porcelain` prints nothing and the branch is the recorded parent. Then `git merge --no-ff <slug>`.
6. Remove the worktree with `git worktree remove` and the branch with `git branch -d`. Never `git push` unless the user asks in their own words.
7. When the work came from a scratch item, set it to `done` with the merge commit hash, in the main checkout.

## Stop

A red gate, or new logic you find on the way, stops the chore:

1. Commit what is there on the chore branch.
2. Show the user the branch and its commits, and say why you stopped.
3. Remove the worktree; keep the branch until the user says what to do with it.
4. New logic goes to acta:shape, on the Bounded path or a heavier one. A later build starts from a fresh worktree off the parent. Nothing goes back to a chore once it has grown.
