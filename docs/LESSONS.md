# Lessons Learned

## EnterWorktree branches from origin, not local HEAD — 2026-07-23

**Context:** Starting subagent-driven-development on the CI lint/check plan. Local `master` had 3 commits (README replacement, CI design spec, CI plan) that were never pushed to `origin/master` after the previous feature's merge. Called `EnterWorktree({name: "ci-lint-check"})` to set up an isolated workspace.

**Problem:** The new worktree's branch was created from an old commit — 3 commits behind local `master` — so the plan file the task-brief script needed (`docs/superpowers/plans/2026-07-23-ci-lint-check.md`) didn't exist there yet, and `task-brief` failed with "no such plan file".

**Why:** `EnterWorktree`'s default `worktree.baseRef` setting is `fresh`, which branches from `origin/<default-branch>`, not the local checkout's current `HEAD`. Any local commits not yet pushed to the remote are invisible to a freshly created worktree.

**Guidance:** Before calling `EnterWorktree` to start a new task, check whether local `master`/`main` is ahead of `origin` (`git log origin/master..master`). If it is, either push first, or after entering the worktree, fast-forward the worktree branch onto local `master` (`git merge master --ff-only`, safe since the worktree's branch point is always an ancestor of a further-ahead local `master`) before generating any task brief or dispatching work.
