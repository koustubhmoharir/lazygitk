# Current work: fuzzy suggestions

The suggestions under a prompt match the typed text fuzzily, whatever
`gui.filterMode` says. That setting is only for filtering with `/`. Menus, the
command palette and `/` stay as they are.

- The typed text is split at spaces, and every word must match. A word matches
  without regard to case, unless it has an uppercase letter; then its case counts.
- Entries that contain every word come first, in the list's own order. Entries
  that match only fuzzily follow, best match first.
- Prompts that complete paths on disk (`s n`, `n f`, `n d`, "Save as", a
  historical file against a working file) match the last segment of the path as
  one word, spaces included. Names that start with it come first, then names that
  contain it, then fuzzy matches. Hidden names still need a leading dot.
- Tab in a path prompt completes the names that start with the segment as typed;
  if there are none, those that start with it under the case rule above; if there
  are none, a single fuzzy match. Otherwise it moves to the suggestions and
  leaves the text alone.

Tasks:

- Paths on disk, and Tab.
- Integration scenarios for both.

## Next: a simplified commit graph

Requested, to be designed and reviewed with the user once the work above is
done. An option shows the commit graph with each sequence of uninteresting
commits collapsed to one entry. A commit is uninteresting when it is not the tip
of a local or tracking branch, has no tag, and has exactly one parent and exactly
one child.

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
