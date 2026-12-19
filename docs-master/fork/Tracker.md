# Current work: built-in diff review and editing

Agreed 2026-12-20. Test each increment with focused unit tests and verify the
combined interaction in named headless scenarios. Keep Git and delta behaviour
outside the built-in viewer intact except for the shared block shortcut.

- Layout. Main Half keeps the side list and hides the command log. Full hides
  both. Skip redundant Half. Edit temporarily uses Full and restores on exit.
- Header. Keep the path and active comparison visible. Use eight hash digits,
  Empty for unborn HEAD, Stgd, Work and vs. Keep tabs clickable and mark dirty sides.
- Geometry. Automatic split at 100 columns with wrapping, 140 otherwise.
  Use two-column tab stops for exclusively tab-indented comparisons, four for
  mixed, respecting non-default settings. Preserve positions on reflow.
- Review. Start on the right in Row. Space toggles Row and read-only Text.
  Show a strong gutter cursor and selected real numbers, block text cursor and
  bar edit caret. Keep side, position and review mode. Refuse editing from
  read-only sides. Allow inspection and copying on either side.
- Controls. Show contextual hints. b toggles change blocks, Shift or drag
  selects ranges, Escape clears first. Retire diff t h s and t h r. Use h/l
  and arrows to scroll columns or move by character, backslash for layout,
  tilde for whole file, Ctrl+Z/Y for working edits. Guard Text from row actions.
- Edit. Alt+[ and Alt+] navigate, Alt+B selects the block, Alt+X takes rows
  or blocks as a single undoable unsaved edit, including gaps. Refuse partial
  text takes. Keep Ctrl+X for cut. Verify mouse, undo, save and leave behaviour.

## Open follow-ups

- `g p v` on a diff finds the pull request through the loaded commits' parents,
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
