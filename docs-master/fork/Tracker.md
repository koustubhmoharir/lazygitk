# Current work: four-version merge editor

Design agreed for interaction trials. Review the implementation plan below
before starting code changes.

## Behaviour and acceptance criteria

- Open a conflicted file with Base, J and K from index stages 1, 2 and 3
  and Final from Work. Preserve partial resolutions and marker-free edits.
  Show unresolved regions as placeholders. Saving must preserve untouched
  markers exactly. A whole-conflict take resolves it immediately and stays
  there. No per-conflict confirmation, automatic advance, staging or continue.
  Keep original conflicts navigable during the session. Undoing the initial
  take restores the unresolved region.
- Review a two-parent merge from Commits or Commit files. Fix Base and the
  parents J and K while choosing the merge result, another commit or Work
  as Final. Keep the merge result available for comparison with later work.
  Distinguish reconstructed conflicts from known history. Treat review content
  literally, even when it resembles conflict markers. Only Work is editable.
- Identify versions by role, short hash and known branch names. Shift+Enter
  shows commit details. Select Final's reference explicitly, independent of
  focus and layout. Use shared logical alignment, physical alignment across
  adjacent columns and synchronized context across rows.
- The `\` picker offers horizontal and vertical layouts each with or without
  Base, both quadrant arrangements, three inputs above Final and all six
  pairs. Hidden Base means inline Base diffs in J and K. Remember adjustable
  proportions per layout. Preserve position, selection and edits on switches.
- Reuse Row, Text and Edit. Navigate unresolved conflicts with brackets,
  select a conflict with `c`, a block with `b`, or individual rows and ranges.
  Keep `j` and `k` for movement. Offer `x j`, `x k`, `x b`, both orders,
  deletion and insertion around a retained Final cursor. Alt+J/K take directly
  in Row and Edit. Text stays read-only. Establish a result before replacing
  individual rows inside a placeholder. Each take is one undoable edit.

## Implementation plan

1. Test loading and round-tripping live conflicts, missing inputs, existing
   edits and marker styles. Model conflict identity, alignment and undo
   independently of rendering. Check ambiguous mappings before replacing text.
2. Build a usable first trial in Files with one layout, synchronized review,
   takes, manual edits, partial saves and reopen. Test that saving never
   overwrites external edits silently and that the last take stays in place.
3. Add the picker, resizing, pair comparisons and explicit reference controls.
   Exercise wrapping, gaps, focus, selection and undo across layout changes.
4. Add historical review, version selection and a glob-filterable file list
   showing each branch's changes and Final's relationship to the inputs.
   Test later commits, Work, unusual bases and reconstructed merge differences.
5. Verify end-to-end workflows, including keyboard and mouse interaction,
   and refine through real merges. Update fork docs with each integration.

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
