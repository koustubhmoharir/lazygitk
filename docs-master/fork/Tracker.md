# Current work

## Starting without questions, and a Status page of its own

Agreed behaviour:

- Starting lazygitk never asks anything, in the terminal or in a popup. Outside
  a repository it opens the most recent repository that can be opened, without
  the menu of recent repositories. `s r` and `s n` switch from there. Without
  such a repository it shows the "No repository open" screen, where `i`
  initializes the launch directory.
- Starting in a bare repository does the same as starting outside a repository.
- `notARepository: create` and `quit` still take effect. The default is `skip`,
  and `prompt` in an existing config means the same.
- The first-run message and the release notes are gone. Upstream's setting that
  hides them, `disableStartupPopups`, is still accepted and does nothing.
- Status in pane 0 describes this fork instead of upstream: its name and version,
  that it is a fork of Jesse Duffield's lazygit, with a link, the keys to start
  with, and where the guide is. The keys are read from the key bindings, so they
  can't go stale, and those of switching repository come first. They include `h`
  and `l` for the tabs of a pane, and a line says that the mouse works too.

Remaining tasks:

- [ ] Start without questions, with tests; guide, merge guide and config docs.
- [ ] Remove the first-run message and the release notes.
- [ ] The Status page, with tests.

## Open follow-ups

- Path suggestions are drawn whole on each key: about 0.75s for 50,000 paths, of
  which 0.3s are the colours. `renderOnlyVisibleLines` would fix it, but popups
  are resized after their content is set, without a rerender.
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
