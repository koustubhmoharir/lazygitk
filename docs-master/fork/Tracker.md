# Current work: diff editor and blame view

A built-in view of one file's two versions in the main view, which can be edited
in place, and a blame view. TortoiseGitMerge and TortoiseGitBlame are the models.

## Agreed behaviour

### Diff view

- The default renderer for a single file's diff. Folders, whole commits,
  binaries, submodules, conflicted files and files over 1 MiB keep the existing
  renderers, and delta and Git's diff stay available with `t d n`. A
  `git.diffRenderers` list that the user configured is not changed.
- Syntax highlighted, with both sides' line numbers and changed words marked.
  Side by side when the pane is wide, inline when narrow, with a manual switch
  under `t d`.
- `t d a` switches between the context size (`t d +`, `t d -`) and the whole
  file. The choice stays until it is changed.
- A working file shows one comparison at a time, as tabs in the title: Committed
  and Working (the default), Committed and Staged, Staged and Working. Tab and
  Shift+Tab switch in the focused diff, `t n d` also from Files. The choice stays
  across files. A comparison without changes says so; it never switches by itself.
- When a file has staged changes that Committed and Working cannot show (undone
  in the working file), the title says so and names Committed and Staged.
- Space does nothing in this view; Space in Files still stages whole files.
- `x` gives the side it acts on the other side's content for the selection, and
  changes only that side: Working in Committed and Working, Staged in Committed
  and Staged, and the focused side in Staged and Working (so on Staged it
  stages, on Working it discards). It is an unsaved edit like typing: it never
  asks, writes nothing until Ctrl+S, and can be undone. It works without
  entering the editor, where `u u` and `u r` undo and redo unsaved edits and
  Ctrl+S saves.
- A commit's or stash entry's diff is read-only, in every renderer: `x` no
  longer removes lines from the commit. `g h t` still toggles lines in the
  custom patch, which changes nothing by itself.
- `x` does nothing in the Commit files list either. Discarding a file's changes
  from a commit has no key; it stays in the `?` palette, with its confirmation.
  The rule, for the design principles: unusual and destructive operations do not
  get easy keys.

### Editing

- Enter in the focused diff edits at the selected line, always showing the whole
  file, unfolded; any line can be edited. Escape returns to the view as it was.
  `e` still opens the external editor. Commits' diffs are read-only.
- Committed and Working edits the working file; Committed and Staged edits the
  index only; Staged and Working edits both, always side by side, with F6 or a
  click to switch sides. Each side has its own undo history and unsaved marker.
- Undo, redo, selection and clipboard. Ctrl+S saves the side being edited. The
  diff updates while typing.
- Leaving a file with unsaved changes (Escape from the diff, another file,
  another comparison, quitting) asks, per unsaved side: save, discard, or keep
  editing. Escape from the editor to the focused diff keeps them, unsaved.
- A refresh never replaces unsaved text. If the side changed elsewhere since it
  was loaded, saving asks before overwriting. Line endings, encoding and file
  mode are kept.

### Blame

- `v b` on a file in Files and Commit files, and on a line in a diff.
- Enter opens the files of the line's commit, and Escape returns to the line;
  `w v` shows the commit in Commits.
- Blame again from before the line's commit; Escape steps back.
- The second main pane shows the line's commit message and its diff of the file.
- Options: ignore whitespace; detect moved and copied lines.

## Remaining tasks

The built-in view shows one changed file of a commit, inline, reached with
`t d n`; the matching and rows are in `pkg/gui/filediff`, whose `Matcher` is
replaceable for a syntax-aware one later. See the user guide and merge guide.

1. Working files in the built-in view, with the three comparisons as tabs. Space
   does nothing there. Until task 2, the other staging and discarding commands
   are crossed out with the reason. A file with a `filter` attribute (such as
   Git LFS) shows Git's diff, since its filters may be slow or use the network.
   Where the two versions have equal contents but another mode or name, in a
   commit too, Git's diff is shown, which says what changed.
2. Side text with undo, saving to the working file and the index with the
   conflict checks, and `x` on top of it; then make the view the default. Record
   in the design principles why `x` does not confirm here. Remove `x` from
   commits' and stash entries' diffs, in every renderer, and from the Commit
   files list.
3. Side-by-side layout and its switch.
4. Blame view; then its navigation, commit details and options.
5. Typing in the editor, with the live diff.
6. List the other unusual and destructive operations that have easy keys, in
   every pane, and ask the user which to move before changing any.

Afterwards, as separate work: a syntax-aware matcher for some languages
(difftastic is the first candidate to look at).

## Open follow-ups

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
