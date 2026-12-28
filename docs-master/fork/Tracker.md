# Current work: a simplified commit graph

`w s` in Commits switches the simplified graph on and off. It shows each sequence
of uninteresting commits as one row that says how many there are. A setting under
`git.log` gives the state at startup, off by default.

- A commit is interesting, and always has its own row, when it is the tip of a
  local or remote-tracking branch, has a tag, or doesn't have exactly one parent
  and one child in the log. So are HEAD, a rebase's pending entries, bisect marks,
  the marked rebase base, and a commit being compared.
- A row is never partly selected, however the selection changes. Selected commits,
  by Space or Shift, are interesting too: collapsing a sequence of which some are
  selected leaves each of those on its own row, and collapses the stretches between
  them separately. A sequence that is selected as a whole collapses to one row,
  marked as selected.
- Selecting a row, or clearing the selection, doesn't expand or collapse anything.
- Commits copied for cherry-picking split a row in the same way: a row is copied as
  a whole or not at all, and copying one leaves it collapsed.
- A row stands for all its commits. The cursor on it, a Shift range across it and
  Space on it select them all. Commands for a range act on all of them and say how
  many; commands for one commit are unavailable, as for any range.
- Right expands a row in place and Left collapses it again. Expanded rows stay so
  across refreshes. `w v`, `#` and search expand the row of the commit they go to.
- Enter on a row lists only its commits, in a view like Sub-commits; Escape
  returns. On other selections Enter shows the changed files as before.
- Switching it on loads the whole log, in topological order whatever the sort
  order is, because that keeps each sequence together. Commits of a sequence that
  are not adjacent in the list are not collapsed together.
- Path and author filters draw no graph and ignore it. `w a`, `w d` and `w b` work
  with it. Sub-commits doesn't have it.

Tasks:

- Show them: the list renderer, the cursor, the graph through a row, `w s`, the
  setting, loading and order.
- Select them: the cursor, Shift, Space, and each command that takes a range.
- Left and Right, and going to a hidden commit.
- The list of a row's commits on Enter.
- Integration scenarios, including drop, squash and copy across a row.

## Open follow-ups

- Text typed into the diff editor past the size limit of the built-in view (1
  MiB) sends the reviewed diff to Git's, where Ctrl+S and undo are off. The text
  is kept, and can be saved from the question asked on leaving.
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
- Tag pushes are not checked for unpublished submodule commits.
- The push menu does not list nested submodules.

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
