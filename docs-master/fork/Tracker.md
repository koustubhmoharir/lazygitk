# Current work

## Colours of paths and file names

Paths are coloured as termex, in the cmdr repository, colours them. Agreed
behaviour:

- Only the last part of a path is coloured: pale yellow for a file and pale
  green for a folder. The folders before it keep the colour of the text around
  them. Both names of a rename are coloured.
- The extension of a file, its last dot and what follows, has the colour of its
  kind: scripts, code, project files, text, documents, data, media, archives and
  generated files. An extension of no kind, and a name that is only an
  extension (`.gitignore`), have the file colour. The colours and the lists are
  cmdr's (`FileCategories`, `FileCategoryColors`, `PickerColors`), with a
  variant for light backgrounds.
- In the file trees, a name no longer shows what is staged or in the custom
  patch. The status letters, the patch marks and the folder arrows do.
- A missing worktree stays red. Pane titles, toasts, the command log, text
  fields and the output of Git and delta are unchanged, and so is the highlight
  of the current row.

Remaining tasks:

- [ ] The file trees (Files, commit files, directory comparison) and the commit
  view's file list and headings.
- [ ] Submodules, Worktrees, recent repositories and their details; paths in
  prompts and menus, with a prompt mark for folders; path suggestions.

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
