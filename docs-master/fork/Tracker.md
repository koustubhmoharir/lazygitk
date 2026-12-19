# Current work: facts come from Git, and simpler history commands

Commits shows every branch by default, but several commands read facts from its
rows: the row below a commit as its parent, the first row as HEAD, the rows down
to the first merged commit as the branch. With another branch in the list, Delete
on a branch's oldest commit moved the branch onto the other one, and `a` on the
other branch's newest commit amended HEAD (both reproduced on 2026-12-19).

## Agreed behaviour

- A row only says which commit the user picked. Parents, HEAD, what belongs to
  the checked-out branch and the state of an operation are read from Git when the
  command runs.
- A command that rewrites history refuses a commit that is not in the history of
  the checked-out branch, with the reason.
- `s p` (previous branch) is removed, key and palette entry. `-` in Checkout by
  name stays.
- Squash, fixup, set fixup message, create fixup commit and squash fixup commits
  are removed, in a paused rebase too. The finder stays in the palette, renamed
  "Find the commit these changes belong to"; it only finds, and stages nothing.
- `g c` works in a paused rebase on the commits still to be replayed. It asks for
  the message at once; the combined commit takes the place of the oldest selected
  one, and the conflicts are solved once, when the rebase gets there.
- A log filter does not block a command that works from commit hashes: `c p`,
  `r`, `m`, `g r b`, and the history commands once they read Git. `c p` marks the
  selected commits that the view does not show, and says how many there are. A
  command that does need the whole list offers "Remove the filter and continue",
  which keeps the cursor's commit and then runs; with a range it only removes the
  filter and says to select again.

## Remaining tasks

1. The commands that rewrite history take their targets, base and HEAD from Git:
   drop, amend, reword, author edits, `g i`, custom patch moves and removals,
   discarding a file from a commit.
2. The other uses of the view as a source: `t l s`, `a` in Files during a conflict
   under a path filter, undo and redo reading a stale reflog, the status colours of
   other branches' commits, the branch that `g p v` opens, and the finder.
3. Remove `s p`.
4. Remove squash, fixup and the two `fixup!` commands.
5. `g c` in a paused rebase.
6. The filter changes.

## Open follow-ups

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
