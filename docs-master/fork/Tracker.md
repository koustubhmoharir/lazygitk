# Current work: a readable commit view

Pane 0 shows a commit as Git's or delta's patch text. It becomes a page of its
own, for Commits, Sub-commits, Reflog and commit ranges. TortoiseGit's log is
similar: hash, bold subject and message, then the files with their counts.

## Agreed behaviour

- **Header.** Bold subject; author and date; short hash and refs; the rest of
  the message; notes when there are any. Palette colours, no patch headers.
- **File list.** Totals, then one line per file: status, path (old and new for a
  rename), counts, and the bar of `+` and `-` that shows the size of its change,
  scaled as in Git's diffstat.
- **Diffs.** Below it, every file under a heading, drawn as the built-in view
  draws a single file. They are read as the user scrolls near them, not up
  front, and reading stops when another commit is selected. The scrollbar is
  approximate until all is read. Search and jumps read what they need.
- A merge is compared with its first parent.
- A file with more than 1000 changed lines, a lock file and a generated file are
  folded to their heading and a note. A binary file has a note.
- **Read-only.** Nothing edits, stages, or adds to a custom patch from here.
  Selecting and copying work, and Space toggles Row and Text as in a single file.
- **Keys.** Enter or a click on a line of the file list goes to that file's diff.
  Enter in a file's diff, or on a folded file, opens the single-file view on the
  same line; Escape returns to the same place. `}` and `{` move between files.
- `t d n` still switches to delta and Git's diff.

## Tasks

- [ ] Read the data and draw the page, with the diffs on demand.
- [ ] Row and Text, copying, the file list's jumps, and the single-file view.
- [ ] "Nuke working tree" stashes submodule changes without saying so, and can
  leave submodule commits on no branch or a submodule out of step. Separate fix.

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
