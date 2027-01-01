# Current work

## The built-in views replace the older ones

The built-in views and editors are the only way to see and change a diff. Files
with a Git filter (LFS) still show Git's diff; that can wait. A performance
problem is fixed at its cause, not avoided with a limit or a fallback.

Agreed:

- No diff or file is drawn by another program: delta, the custom renderers and
  their settings and keys are gone. lazygitk is as self-contained as possible.
- Git's diff of a working file is read-only. Lines are staged, unstaged and
  discarded in the built-in comparison, and leave a commit through the custom patch.
- Folders get a page of all their files, like the commit view. Submodules,
  symlinks and changes of only the mode or name are described in words.
- The external tools (`e d …`, `e m`) stay, since they are opened explicitly.
- A conflict is resolved case by case in the merge editor, so nothing resolves
  all conflicts of a file from one side or both. `x` in Files takes a whole file
  from one side (Guide, "Resolving conflicted files"); it replaced `g h c`.

The folder page is built (Guide, "The folder page"), and so are the same pages for
a stash entry, for folders in a commit's files and for comparisons (Guide, "The
stash page" and "Folders of a commit's files"). The renderers are removed
(MergeGuide, "Removed, and to stay removed on merge"), and the scenarios read the
built-in views.

Task: remove Diffing mode (`t d c`), which the comparison keys replace (Guide,
"Comparing versions").

## Slow and frozen operations

Done (Guide, "Stopping a long operation"), except for two checks on Windows, where
it has only been compiled:

- Stop a slow fetch and a slow rebase with Esc, and see whether `index.lock` is
  offered for deletion. A Git process that always runs, such as the file system
  monitor, would keep it from being offered.
- An operation that never ends, which the user saw there, was not reproduced. The
  status line now names the command it hangs in.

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

5. History: `c p`, `g c`, `g i`, `<`, `>`, `b f`, `b t`
6. Finding and filtering: `/`, `#`, `w …`, `y …`
7. Creating and switching: `n …`, `s r`, `s n`, `s w`
8. Three-key operations: `g l`, stash, submodules, custom patches, bisect,
   `e d …`, `e p …`, `t …`
9. Commands without a key, configuration and start-up errors

The gaps in common operations are listed below ("Missing operations").

Agreed for Delete on tags (after the comparison keys):

- The menu names the tags: "Delete v1.0?", or "Delete 3 tags?" with their names below,
  also those that a filter hides. Its entries stay as they are.
- It says when deleting them here would leave commits unreachable from any branch or
  tag: "Deleting them here would make 2 commits unreachable from any branch or tag."
  The count walks the history (4 s for 500,000 commits without a commit-graph file,
  0.3 s with one), so it runs in the background before the menu opens, with "Checking
  3 tags" in the status line, as for branches, and Escape stops it.
- For remote tags, "Delete v1.0 on which remote?" or "Delete 3 tags on which remote?"
  is the last question. The one that followed it goes.
- Afterwards: "Deleted v1.0 on origin", "Deleted 3 tags on origin".

## Missing operations

Chosen by the user from a survey of common tasks that still need a Git command. Each
design is shown to the user before it is built. They follow the comparison keys.

1. F2 on a remote becomes a menu. Agreed: "Edit origin" with
   - `u` Change the URL (a prompt with the current one);
   - `s` "Use SSH: git@github.com:owner/repo.git", or "Use HTTPS: …", applied at once. It is
     unavailable, with the reason, when the URL can't be converted reliably (local paths,
     custom ports, Azure DevOps);
   - `p` Set a separate push URL, or change the one shown; `d` removes it;
   - `r` Rename.

   F2 on a submodule has `u` and `s`, and then asks "Change the URL of libs/foo for whom?":
   first "Only this clone" (this clone's configuration and the submodule's own remote; says
   that a later `git submodule sync` undoes it), then "Everyone, in `.gitmodules`" (what F2
   does now, to be committed).
2. Clone a repository; create one in any folder. Agreed, both in Status and with no
   repository open:
   - `n c` asks "URL to clone:" and "Clone into:" (a folder named after the repository, next
     to the current one; one that exists and isn't empty is refused and can be changed). The
     status line shows the progress and Escape stops it. Submodules are always cloned. If one
     fails, the repository still opens and the message names the submodule.
   - `n r` asks "Create a repository in:" (the folder is created if missing) and "Initial
     branch:" (with Git's configured default). A folder that is a repository is offered to be
     opened; one inside another repository is asked about, naming that one. It replaces `i`.
   - The new repository opens.
3. Prune remote-tracking branches that are gone on the server.
4. Search the history for commits that added or removed a text, or by message, also in
   commits that are not loaded.
5. Set the name and email, for this repository or for all.
6. Stop tracking a file without ignoring it.
7. Cherry-pick or revert without committing.
8. Remove a repository from the recent list.
9. Show every file of the working tree. Agreed: `v f` in Files opens a list in place of
   Files in pane 2, titled "All files", and Escape returns.
   - Git's own codes mark the files: `!!` ignored, `??` untracked, blank for unchanged.
     An ignored folder is one closed row, read only when it is expanded. `w s` shows
     only tracked, untracked or ignored files.
   - Pane 0's subtitle names the rule that ignores the file. `v i` explains it and opens
     the rule in the editor, also when a folder above is ignored, when the file is
     tracked so that the rule has no effect, and when no rule matches.
   - Delete removes ignored files only, after a confirmation with their number and size.
     `i` also offers to stop tracking a file (6). Space on an ignored file asks first.
10. Move, lock, unlock and repair a worktree.

Not chosen: deleting merged branches, stashing selected files, renaming files,
checking out a pull request, patch files, searching file contents, line history,
empty commits, changing a commit's date, shallow clones,
the executable bit.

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
