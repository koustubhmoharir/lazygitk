# Current work: comparing directories, files and typed text

From Status, `n` offers a directory diff, a file diff and a scratch diff. They compare things on disk,
or typed text, and need no repository: they also work in the empty workspace.

## Agreed behaviour

- **Entry.** With Status focused: `n d` directory diff, `n f` file diff, `n s` scratch diff. The first two
  ask for the left and then the right path, with the completion of `s n` (files too, for the file diff).
  A wrong path keeps the prompt open.
- **A workspace of its own.** While one is open, only its panes are shown: Files and pane 0 for a
  directory diff, pane 0 alone for the others. The repository underneath stays as it was; its refreshes
  draw nothing here, and commands that act on it are unavailable. Escape from the outermost pane goes
  back to Status. Unsaved repository edits are asked about before entering.
- **The editor.** A file or scratch diff opens in the diff editor, side by side. Both sides can be edited
  in all three, F6 switches, Ctrl+S saves the active side. Escape goes to the reviewed diff, as for a
  working file. A save checks that the file did not change on disk, and keeps its mode.
- **Files the built-in view can't show** (binary, too large) show Git's `--no-index` diff.
- **Directory diff.** The Files pane lists the paths that differ, as a tree, with the states added, deleted
  and modified. Renames are not detected, and modes are not compared. The selected file is in pane 0.
  `.git` is never listed.
- **Ignored files.** Each directory's `.gitignore` files apply to it; inside a repository Git's other
  exclude rules apply too, and tracked files are never ignored. A path in both directories is left out only
  when both ignore it. A path in one directory is left out when that one ignores it.
- **Whole files.** The selected files or folders can be copied to the other side, or deleted from one, each
  after a confirmation that names the direction, the count and what is overwritten.
- **Scratch.** Both sides start empty. Ctrl+S asks for a file name; the side then belongs to that file.
  Leaving with unsaved text asks for each side: save, discard or stay.

## Tasks

- [ ] The directory diff: listing, tree and the selected file.
- [ ] Copying and deleting whole files.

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
