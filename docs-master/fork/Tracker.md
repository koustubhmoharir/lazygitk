# Current work

## The built-in views replace the older ones

The built-in views and editors are the only way to see and change a diff. Files
with a Git filter (LFS) still show Git's diff; that can wait. A performance
problem is fixed at its cause, not avoided with a limit or a fallback.

Agreed:

- No diff or file is drawn by another program: delta, the custom renderers and
  their settings and keys are gone. lazygitk is as self-contained as possible.
- Staging, unstaging and discarding lines in Git's diff, `e h`, `x` on the lines
  of a commit, and the marker picker (`git.useLegacyConflictResolver`, `g h p`,
  `g h b`) go. Lines leave a commit through the custom patch.
- Folders get a page of all their files, like the commit view. Submodules,
  symlinks and changes of only the mode or name are described in words.
- The external tools (`e d …`, `e m`) stay, since they are opened explicitly.
- A conflict is resolved case by case in the merge editor, so nothing resolves
  all conflicts of a file from one side or both. `x` on conflicted files in Files
  takes the whole file as one side has it: `j` the version of the current side,
  `k` that of the incoming side, as `x j` and `x k` do in the merge editor. The
  labels name the branch or commit, and say so when that side deleted the file.
  It works on several files and on conflicts without markers, stages the files,
  and asks first only when a file was edited since the conflict. Discard is not
  offered when only conflicted files are selected. `g h c` goes.

The folder page is built (Guide, "The folder page"), and so are the same pages for
a stash entry, for folders in a commit's files and for comparisons (Guide, "The
stash page" and "Folders of a commit's files"). The renderers are removed
(MergeGuide, "Removed, and to stay removed on merge"). Tasks: removing the line
actions of Git's diff, the marker picker and `g h c`, together with
`git.showGitDiff`, a temporary setting with which the test fixture shows Git's
diff in place of the built-in view (without it, 175 of 1,094 scenarios failed); the
conflict menu; Diffing mode. Batch 4 of the messages below follows them.

## Syntax highlighting language

Agreed, to be built after the renderers are removed:

- Detection ignores the case of file names, reads the first line of a script
  (`#!/usr/bin/env python3`), and corrects the names that chroma gets wrong or
  doesn't know: `go.mod`, and formats that are XML or JSON (`.props`, `.slnx`,
  `.xshd`, `.ipynb`).
- `t d l` "Syntax language" opens a menu of the languages, filtered by typing,
  with "Detect automatically" and "Plain text" first. It works wherever the text
  of a file is highlighted. The view keeps its place and unsaved edits.
- A choice applies to all files with the same extension (the same name for a file
  without one) in the repository, and is remembered for that repository.
  The choices are kept in a small file of their own in the repository's Git
  directory, as commit drafts are, but shared by its worktrees. lazygitk doesn't
  write to `lazygitk.yml`, which the user edits.

## Slow and frozen operations

The checks before a rebase, merge, pull or hard reset no longer list what is in
ignored folders, and the full ones no longer run on the UI thread. An operation that
never ends, which the user saw on Windows, was not reproduced.

A command also never ends for lazygitk while a process that it started keeps its
output open. A command that only reads no longer waits for that.

Agreed, in two steps, the commands first and then the UI:

- After 3 seconds the status line also shows how long the operation has run and
  the running command: `Rebasing 12s · git fetch origin`. This includes the
  operations whose status is shown on an item of a list.
- Esc then stops the command. Fetches, pushes and commands that only read stop at
  once. Others ask first: "Stop `git rebase`? It may stop halfway, and you may have
  to abort or continue the rebase." It also asks when several operations run,
  since the command may be another one's.
- When input is not blocked, Esc keeps its meaning, and stops the command only
  where there is nothing left to leave.
- Stopping a push says that the push may already have reached the remote.
- When Git has the terminal, Ctrl+C stops it, as now.
- If a stopped command leaves an `index.lock` of its own, lazygitk says so and
  offers to delete it, unless another Git process is running.

## Retry after an expired OAuth token

Fixed (Guide, credential retry), but not yet seen on Windows, where it failed.
To check there when a token has expired: the command log shows the retry, or says
why there was none. If it shows neither, the text of Git's error is needed.

## Wording of messages

Prompts, warnings, errors and the other text of an operation say what is
true, briefly and in natural words. Upstream's messages are included, above
all where the fork changed how or when they are shown.

Rules:

- A question comes first, then its consequences, then what the user can do.
- The tense tells whether something was done. Before the user agrees it is
  "will" or "may"; afterwards it is the past. "The branches are moved" can be
  read as either, so it is never used for what is only proposed.
- A message about an action that stopped or is unavailable names the action, the
  object and the actual reason: "Several branches are selected. Only one can be
  pushed at a time.", not "Select one local branch." Different reasons have
  different messages. Progress says what is being done to what.
- Losses are counted where Git can tell: "5 commits may become unreachable."
- Say what happens. Say what does not happen only where the user could
  reasonably expect it.
- Use Git's terms where they are well named. The others are decided one by one
  and listed here.
  - A branch *tracks* another one, its *tracking branch*; not "upstream".
  - The *current branch*, not the checked-out one.
  - "Lease" only in the label `Force push (with lease)`; the question explains
    the effect.
- An error says what is wrong and, where there is one, the way out. One that
  only a bug can cause says that it is a bug in lazygitk, and keeps the details
  that help to find it.
- The same situation has the same words everywhere.
- Changed upstream texts are set in `fork_english.go`, not in `english.go`.

The work goes operation by operation, the most used first. For each one, every
message on its paths is traced in the code, checked against the condition that
shows it, and reviewed with the user as before and after. Batches:

4. Diffs and conflicts: Enter, `d …`, `v …`, Ctrl+S, `e e`, `e m`
5. History: `c p`, `g c`, `g i`, `<`, `>`, `b f`, `b t`
6. Finding and filtering: `/`, `#`, `w …`, `y …`
7. Creating and switching: `n …`, `s r`, `s n`, `s w`
8. Three-key operations: `g l`, stash, submodules, custom patches, bisect,
   `e d …`, `e p …`, `t …`
9. Commands without a key, configuration and start-up errors

After the messages: find the relatively common actions for which one still has to
run a Git command, starting with those that messages send the user to Git for, and
present the missing ones to the user before implementing. Adding a remote exists
(`n r` in Remotes).

## Open follow-ups

- Commands that rewrite, copy or revert pass the hashes of all selected commits to Git
  as arguments or in one environment variable (`LAZYGIT_DAEMON_INSTRUCTION`), so they
  fail for very many commits: from some 800 on Windows, and from a few thousand
  elsewhere. One collapsed row can hold that many. The places are
  `historyTargetsBase`, `captured_cherry_pick.go`, `CherryPickCommits`, `Revert` and the
  daemon's instructions.
- The whole-graph toggle and the sort order in `t l o` call `Refresh` from a worker
  in `handleOpenLogMenu`, where `RefreshFromWorker` is meant; a test build panics on
  that.
- `e p v` on a diff finds the pull request through the loaded commits' parents,
  so under a log filter that hides the commits between the branch's head and the
  commit it says there is none.
- A syntax-aware matcher for some languages in the built-in diff view, as
  separate work. difftastic is the first candidate to look at; `Matcher` in
  `pkg/gui/filediff` is replaceable for it.
- The full listing's file contents reach the view with their control characters,
  so an escape sequence in a file can change how it is drawn. The new diff view
  shows them in caret notation; the file contents should do the same.
- Untracked files saved with `git stash -u` (the stash's third parent) are on the
  stash's page, but appear in neither of its listings (`Enter`/`v d`, `v f`), so
  they can't be opened. Showing them would change Stash's changed-files listing;
  present the choice to the user before implementing.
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
