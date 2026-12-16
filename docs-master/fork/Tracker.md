# Current work: go to a ref in Commits

Readable menus and summaries were finished on 2026-11-29 (see the user guide
and the design principles).

## Agreed behaviour

- **`#` in Commits** opens the prompt "Go to" with a suggestion list of local
  branches, then remote branches, then tags, each styled as in its pane and
  filtered as the user types. `#` is a new single key, bound in Commits only;
  `:` stays the shell command.
- **Any revision is accepted**, though only refs are suggested. The input is
  classified as checkout by name classifies it (`ClassifyCheckoutByName`): a
  local branch wins, a remote branch and a tag with the same name are refused
  as ambiguous ("enter the full ref"), full `refs/...` names are exact, and
  anything else must resolve to a commit (hash, `HEAD~3`, ...). `-`, and a
  name that is not found, are refused with the reason. The commit is captured
  when Enter is pressed, with the repository; a repository change before it
  lands asks again (refuses), as other captured flows do.
- **Landing** is `w v`'s: the cursor moves to the commit, an explicit
  selection is kept, a limited list is loaded further without asking, the side
  area becomes half from normal or enlarged main views, and Commits is focused.
  A commit already in the loaded list is shown at once.
- **When the log hides the commit, the user is asked**, for both `#` and
  `w v` (this changes `w v`, which removed a hiding filter silently):
  - A log filter hides it: a menu "Remove the filter and show it" (selected)
    or Cancel. Cancel (Escape) changes nothing.
  - Commits shows only the current branch (whole graph off, `t l o`) and only
    the all-branch log reaches it: a menu "Show all branches and show it"
    (selected) or Cancel. Choosing it turns the whole graph on as `t l o`
    does. If a filter then still hides it, the filter question follows.
  - No branch, tag or HEAD reaches it (a dangling commit, or one only the
    reflog names): a menu "Create a branch here and show it" (selected) or
    Cancel. Choosing it opens `n b`'s name prompt for that commit
    (`branchPlacementFlow`): a new name creates a local branch there without
    checking out; an existing name is moved there after `n b`'s warning, and
    branches checked out in a worktree are refused as `n b` refuses them.
    Once the branch is written the commit is shown; if Commits shows only the
    current branch, the all-branches question follows. Cancelling the menu,
    the prompt or the warning changes nothing.
- Prompts mark their values (`promptmark`): the commit or ref, and the filter.

## Tasks

1. Ask before changing the log in the shared show-in-Commits path (filter
   question, all-branches question) for `#` and `w v`; update the `w v` tests
   and add tests for both questions, their Cancel, and the follow-on filter
   question.
2. Offer a branch when nothing reaches the commit, for `#` and `w v`, through
   `n b`'s placement flow, then show the commit. Update the `w v`
   unreachable test; add tests for creating a branch, moving an existing one,
   Cancel at each step, and the follow-on all-branches question.
3. Design principles: showing a commit never changes the log without asking.
   Each task updates the user guide, merge guide and generated keybinding docs
   in its own commits.

## Open follow-ups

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
