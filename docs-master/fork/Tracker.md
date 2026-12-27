# Current work: submodules that stay consistent

A parent repository records only a commit for each submodule. Two things make
that easy to break: the checkout of the parent leaves the submodule behind, and
the parent can be pushed before the submodule commits it needs. TortoiseGit
offers "Update submodules" after a checkout, pull, merge or hard reset, and a
submodule choice in its push dialog. The user chose to go further on both.

## Agreed behaviour

- **Push guard.** Every branch push checks that the submodule commits it needs
  are on a remote of the submodule; no option turns the check off. When some are
  missing, a menu offers to push the submodules and then the branch (default),
  to enter the submodule, and to fetch the submodule and check again. There is
  no way to push only the parent. A submodule push never forces, and when it
  fails the parent is not pushed. Pushing the submodules is crossed out, with
  the reason, when the commits are on no branch, or the branch has no push
  destination or has diverged from it.
- **Submodules follow the checkout.** A submodule that was at its recorded
  commit before an operation, together with its own submodules, and is not
  afterwards is updated without force. One that was already at another commit is
  left alone, with a notice. One that is not initialized is left alone without
  one. Nothing is stashed: when Git refuses, its error is shown. A commit is
  fetched only when the submodule lacks it.
- A submodule with a merge, rebase, cherry-pick, revert or bisect in progress,
  in itself or below, is not touched, and moving it is an error.
- Following a checkout never leaves commits on no branch: such a submodule stays,
  with an error asking for a branch first. `g u s` warns instead.
- This covers every kind of checkout, fast-forwards, hard resets, and merges and
  rebases that finish in one go. After one that stopped, `g u s` updates.
- **Staying on a branch.** After moving a submodule, put it on the first of
  these branches that fits: the one it was on, the one named in `.gitmodules`,
  the default branch of its remote. A branch fits when it is at the recorded
  commit, or can fast-forward to it and its upstream already contains it.
  Otherwise HEAD is detached. No branch is created, rewound or merged.
- **Files.** `g u s` updates the selected submodule, by the same rules. `x`
  offers only what applies: check out the recorded commit, or stash uncommitted
  changes and check it out. It warns when the move leaves commits that are on no
  branch.

## Tasks

- [ ] `g u s` and the `x` menu in Files; refresh Files after an update in
  Submodules, and update a nested submodule in its own parent.
- [ ] Update after checkouts, fast-forwards, hard resets, merges and rebases.

## Open follow-ups

- `e p v` on a diff finds the pull request through the loaded commits' parents,
  so under a log filter that hides the commits between the branch's head and the
  commit it says there is none.
- A syntax-aware matcher for some languages in the built-in diff view, as
  separate work. difftastic is the first candidate to look at; `Matcher` in
  `pkg/gui/filediff` is replaceable for it.
- The full listing's file contents reach the view with their control characters,
  so an escape sequence in a file can change how it is drawn. The new diff view
  shows them in caret notation; the file contents should do the same.
- Untracked files saved with `git stash -u` (the stash's third parent) appear
  in neither Stash listing (`Enter`/`v d`, `v f`). This predates the work
  above. Showing them would change Stash's changed-files listing; present
  the choice to the user before implementing.

## How this tracker works

- This file holds the current piece of work: its agreed behaviour, acceptance
  criteria and remaining tasks. New work starts by writing that section here
  and reviewing it with the user. If many items are planned at once, create a
  separate roadmap for them at that point.
- Plan tasks for the current work only. Work through them in reviewable
  increments; a task may span commits. Remove each task in the commit that
  completes it, and do not keep a completed-task log: Git history records it.
- When the work is finished, move its lasting decisions into the
  [user guide](Guide.md) (keys and behaviour) and the
  [design principles](Design.md) (rules), then replace its section here with
  the next work, or say explicitly that there is none. Do not leave a stale
  section.
- Keep the tracker accurate when tasks change, record concrete blockers against
  the affected task, and present unresolved user choices in a modal flow with
  sensible defaults. Do not mark unfinished work complete.

## Verification notes

`just` is unavailable; use the equivalent commands in `justfile`. Test times
depend heavily on what else the machine is running: `branch/delete` took 7.5s
to 30s alone. Use the `-timeout` values in `justfile`, because the unit tests can
exceed Go's default of 10 minutes per package. Clear
`NO_COLOR` for color-sensitive tests. Headless invocations share
`/tmp/lazygit/test_lazygit` and fixture directories: serialize their builds and
runs. Use bounded eventual checks for background events, not immediate UI
assertions or synthetic refreshes. Use verbose named terminal runs and verify
the expected scenario names actually ran; a successful exit with "no tests to
run" is not coverage. Test names are `TestIntegration/<group>/<scenario>`.
Finish generation successfully before starting headless checks, and keep
integration-test sources frozen during the run. Each scenario variable must be
its filename converted from snake_case to PascalCase, using unqualified
`NewIntegrationTest`; compile-only checks do not validate those generator rules.
The shared integration config explicitly disables fetch/file/ref polling;
default-policy tests must restore values from the real default constructor.
