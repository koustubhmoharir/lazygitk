# Upstream merge guide

How lazygitk diverges from upstream lazygit, and what to check when merging
upstream changes. Keep this guide current in the same commit as any change to
an integration point. It describes the code as it is, not its history; the
behaviour it protects is in the [user guide](Guide.md) and the reasons in the
[design principles](Design.md).

## Discovering commands and updating branches

- Keep `keymap/default_paths.go`, the generated cheatsheets and prefix
  menus together. External launches use `e`, undo and redo use `z`.
  `options_map.go` ranks eligible commands through `fork_command_hints.go`
  before fitting whole hints. Keep the ordinary, popup, diff, blame and
  merge providers on the shared `fork_hint_layout.go` renderer. It replaces
  upstream’s description-first footer and records button bounds in display
  columns as it draws them. Select the hint palette on each draw using
  `terminalHasLightBackground` so `gui.colorScheme` and terminal changes
  apply to buttons and the clickable overflow marker together.
- `keybindings.go` registers `fork_hint_mouse.go` on every reset, including
  search. The options view must pass the popup and merge mouse guards in
  `gui.go` and the outside-click check in `fork_context_menu.go` without
  taking focus. Preserve gocui mouse capture through release. Single keys
  use `gocui/fork_hint_key.go` for normal editor and review dispatch. Resolve
  complete paths against the current bindings and call the guarded handler
  once. Check `ui/fork_hint_buttons`, `diff/builtin_diff_review_modes`,
  `blame/message_and_selection` and `ui/fork_merge_review` after changes.
- `keybindings.go` routes F10 and secondary clicks to `fork_context_menu.go`.
  It uses the effective command tree and `fork_prefix_menu.go` to preserve
  ownership, disabled reasons and selection. Carry menu anchors through
  `confirmation_helper.go`, `menu_context.go` and `menu_panel.go`.
  Keep `ActivateOnClick` scoped to the context menu and its submenus.
  `controllers/menu_controller.go` receives the click after row selection
  and uses the normal menu acceptance checks. Other menus keep double-click.
  `gocui/tcell_driver.go` must deliver the initial secondary press before
  classifying motion. Keep right-click support in the integration drivers.
  In `gui.go`, install the outside-press handler before hit testing in
  `gocui/gui.go` so it consumes the entire gesture, including over links.
  Reset click history in `menu_panel.go` as each new menu reuses the view.
  Keep Escape reserved in the menu. The separate pane action uses
  `app.cancel` for its label and dispatches Escape after restoring focus,
  so search, selections and filters retain their normal precedence.
- `sync_controller.go` starts `fork_update.go` with the same source selection
  as pull. Preserve the separate quick and advanced paths in the branch
  sync flows, captured tips, risk reviews and stale-target checks.
  `app_status_helper.go` opts into discarding buffered keys in `gocui/gui.go`
  for Update decisions. Other blocking actions still replay input.
  Run `ui/fork_context_menu` and the `ui/fork_update` scenarios.

## Integrating fetched branches

- Keep the Branches and Commits `m` bindings together. `fork_tracking_commit.go`
  resolves local tips, `helpers/fork_tracking_merge.go` reuses the tracking
  candidates for rebase, and `selected_commit_rebase_actions.go` routes the
  current tip to captured rebase. Check the selected OID before acting.
- Preserve the captured merge risk reviews and the strict `--ff-only` check
  in `branch_action_merge_plan.go`. Keep `m` single-source even when the
  Branches pane supports range selection.
- Keep the Branch group in `fork_context_menu.go` and both upstream commands
  on `b t`. Route `b f` in Branches and Commits through
  `branch_sync_fast_forward_flow.go` without fetching. Preserve the explicit
  selection guard in `fork_commit_multi_select.go` and verify the selected
  commit against the chosen branch during worker inspection. Run the tracking
  merge and fast-forward tests, the branch merge and set-upstream scenarios,
  and the sync scenarios for single, mixed and shared-tip selections.
- A fast-forward-only integration or merge runs in the app. `branch_sync_integration_exec.go`
  (`runReviewedIntegrationReporting`) and `helpers/captured_merge_execution.go`
  (`execute`) run the validated command with `cmd.Run()` on the worker and do
  not call `RunSubprocess`. Their other methods still use the terminal. Keep
  that split when merging upstream, since a fast-forward needs no terminal.
- Terminal handoffs of the captured merge and rebase (`helpers/captured_merge_execution.go`,
  `helpers/captured_rebase_execution.go`): the worker builds the command from the
  reviewed plan, and the UI thread only confirms the handoff, without the review
  or the ignored-file listing. `ConfirmBranchActionRebaseHandoff`,
  `ConfirmBranchActionMergeHandoff` and `ConfirmBranchActionSquashCommitHandoff`
  (`git_commands/`) check that neither branch has moved
  (`CheckBranchActionTarget`), and the reservation. The squash commit also compares the index entries with the reviewed
  ones, which is the one Git query that keeps its commit to the reviewed index.
- `helpers/fork_tracking_merge.go` (`TrackingPrompt`, `TrackingStatus`) takes the
  translation set, because its text is in `fork_english.go`. The captured merge
  in `helpers/captured_merge.go` calls both, so keep those calls together.
- `helpers/captured_merge_text.go` holds the merge menu's question, the commit
  counts it states, the fast-forward refusal and the reasons that flow maps to
  words. The captured merge builds its prompts through it. The counts come from
  `countCommitsNotIn` (`branch_sync_push.go`), which the lease count also uses,
  and are captured with the review, so a changed count is a changed review.
- `git_commands/fork_rebased_commits.go` (`CountRebasedCommits`) counts the
  commits of HEAD that a rebase replays, and how many of them the checked-out
  branch's remote tracking branch already has. The captured rebase menu and the
  rebase onto a selected commit both read it. `PublishedTrackingBranch`
  (`fork_amend.go`) shares its tracking lookup, so keep the two in step.
- `git_commands/fork_rebased_commits.go` (`CountRewrittenCommits`, `CountMergedCommits`)
  count what dropping or amending a commit rewrites, and how many of those
  commits are pushed. `CountRewrittenCommits` takes one `rev-list` over HEAD and
  the parents of the changed commits, so it also counts a rebase-merges todo
  correctly. `CountMergedCommits` counts the commits a merge brings in and those
  of them that leave with it: a merged commit that a kept parent of a rewritten
  commit still reaches stays. It names the second parent as the tip only when
  there are exactly two parents. `CountRewrittenCommits` returns those kept parents.
  The Commits controller reads both in `local_commits_controller.go` (drop and
  amend-to) and `fork_history_target.go`. Keep the text in `helpers/fork_history_rewrite_text.go`
  (`RewrittenText`, `DropPrompt`) and in `fork_amend.go` in
  step. `amendHeadPress` there is `a` on HEAD in both Files and Commits.
- `git_commands/branch_action_delete_local.go` (`countUnreachableCommits`) takes
  variadic `keep` commits, which are excluded from the count. The checkout and
  placement plans use it through `NamedCheckoutPlan.Unreachable` and
  `BranchPlacementPlan.Unreachable`. Its walk is `countUnreachableCommitsInRefs`,
  which reads the refs of given namespaces; the tag count in
  `git_commands/fork_tag_delete.go` (`CountTagDeleteUnreachable`) uses it with the
  tags. The plans are compared without it when a
  fresh review is made, and a rise in the count is a changed review.
- `helpers/fork_branch_move_text.go` (`MoveUnreachableLine`) and
  `helpers/fork_branch_placement_text.go` (`BranchPlacementRefusal`) are shared
  by `s c` and `n b`.
- `helpers/captured_rebase_text.go` holds the rebase counts, the pushed line, the
  marked-base line and the merge-commit line. The rebase flow and the
  selected-commit controller build their text through it.
- The merge menu disables both squash choices while files are staged
  (`captured_merge.go`, `menu`). `git_commands` refuses a squash with staged
  files as well (`ErrSquashStagedChanges`), so keep both checks.
- A squash stopped at conflicts: `git_commands/fork_squash_merge.go` checks the
  state (`IsSquashMergeStoppedAtConflicts`) and returns the `git reset --merge`
  command (`SquashMergeAbortCommand`). `helpers/captured_merge_execution.go`
  (`abortItem`, shared by the merge and squash abort in `conflicts`) runs it.
  `helpers/fork_squash_merge.go` adds the abort to `g o`: the hook at the top of
  `CreateRebaseOptionsMenu` in `merge_and_rebase_helper.go` and the hook in
  `canShowRebaseOptions` in `global_controller.go` both call
  `SquashMergeStoppedInModel`. Keep those hooks when merging upstream.
- `fork_tracking_commit.go` (`fastForwardCommitTipBinding`): on a commit that is
  no local branch tip, the reason is copied without `Inapplicable`, so `b` stays
  open and shows why. Keep it that way: an Inapplicable reason hides the group,
  and the following `f` then runs the global Fetch. The `m` binding keeps
  `Inapplicable`.

## File list globs

- `gui/filetree/fork_glob.go` compiles `w g` patterns. Both file trees
  apply the predicate before building nodes and count files before folder
  compression. Keep `IsFiltering` specific to `/` and `IsPathFiltered` for
  actions that must enumerate leaves. Check staging, unstaging, working
  and historical diffs, and the full listing's changed-file subset.
- `controllers/fork_glob_filter.go` owns the prompt and filtered ignore
  rules. Preserve the preview callback through `types/common.go`,
  `popup/popup_handler.go`, `editors.go` and `helpers/confirmation_helper.go`.
  Preview on the UI thread and validate before closing. Keep Escape,
  its enabled state and its description in sync in `quit_actions.go`.
- The contexts render active glob titles and empty results. When restoring
  cached repo state in `gui.go`, clear both globs. A direct comparison
  temporarily suspends the historical glob in `fork_revision_comparison.go`.
- In `git_commands/working_tree.go` and `git_command_builder.go`, selected
  filenames must stay literal through staging, unstaging and discard.
  Empty filtered selections must never turn into unrestricted Git commands.
  Check `TestGlobSelectionUsesLiteralPaths` and both `diff/glob_filter_`
  integration scenarios after merging.

## Explicit revision comparisons

- In `pkg/commands/git_commands`, `fork_revision_comparison.go` reuses
  the commit file loader's NUL-delimited status parser and working diff
  builder. Detect renames before applying scope. Keep the index and Working
  distinct from commit IDs. `fork_comparison_preview.go` reads the subject,
  author and date from the resolved object.
- `fork_restore_files.go` uses the existing filtered blob and index readers.
  Preserve the destination and index checks at confirmation, regular-file
  restriction, and worktree-only writes. `FileRestore.UnstagedLost` is set
  in `PrepareFileRestore` from `git diff`, which knows line endings, filters and
  `core.fileMode`; the question warns from it. Git checkout with a tree-ish would
  also stage the restored content.

- `controllers/historical_diff_actions.go` and `working_file_diff_actions.go`
  pair built-in handlers with the old external routes under `e d`. Keep
  stable IDs, the prefix label, multi-selection rules and the shared
  two-commit preview in `historical_commit_comparison.go`. Files skips it.
- `controllers/fork_compare_keys.go` holds `d b` (changes since split from the
  current branch) and `d d` (two selected items) for commits and refs, and the
  ref keys `d w` and `d c`. `BasicCommitsController.commitCompareBindings` is
  appended in `historical_diff_actions.go`; `refCompareBindings` is appended by
  `refListBindings` in `fork_ref_multi_select.go`. Both sides of a comparison are
  ordered by ancestry in `orderComparison`; `openComparison` wraps
  `openRevisionComparison`, which takes a ready `RevisionComparison`.
  `commitSelectionScoped` and `refSelectionScoped` list the new commands so they
  are disabled under a selection. The d menu order is declared in
  `keymap/default_paths.go` (w, b, c, d, p on commits).
- `git_commands/fork_compare_revisions.go` resolves typed input (`ResolveComparisonInput`,
  which refuses an ambiguous abbreviation rather than guessing), refs by full
  name, the HEAD state, `CommitIsAncestor` and `MergeBase`. The typed commit
  goes through `validateHistoricalCommitID` and `errNoHistoricalObject` in
  `historical_commit_comparison.go`; `HistoricalDiffCommit.Ref` and
  `RevisionComparison.LeftRef/RightRef/Caption` carry the names for the labels.
- `context/commit_files_context.go` and `controllers/commits_files_controller.go`
  borrow Commit files for the comparison. Preserve its state on entry,
  use the pinned endpoints for refresh, rendering, copying and blame, and
  restore the previous list on Escape. Keep the comparison identity check
  in `helpers/refresh_helper.go` when installing background results.
- `types/fork_file_diff_task.go` and `fork_file_diff_task.go` deliver the
  working documents at the paint that installs the comparison's review.
  Keep those together when a diff is shown in place of the built-in view. Check that
  taking and saving a line works immediately after a direct file comparison.
- `main_view_controller.go`, `quit_actions.go` and the working file editor
  share the unsaved-edit guard. Direct comparisons skip the temporary list
  on return. Keep `commit_diff_actions.go` from applying comparison rows to
  a commit. The checkout binding calls `fork_restore_files.go` to restore
  only Working. Exercise the comparison, checkout_file and external tool
  integration tests after merges.

## Comparing two files

`n f` in Status opens a comparison of two files on disk, and `n s` one of two
typed texts. Both reuse the working file's editing session, diff, editor and
leave guard. A side of the session has a file or an empty path.

- `filediff/edit_session.go` (`NewFilePairSession`, `OfFiles`,
  `BothSidesEditable`), `filediff/fork_unified_diff.go` (rows copied as a
  patch), `git_commands/fork_working_file_save.go` (`SaveDiskFile`) and the
  `FileOnDisk` and `FileUntitled` sources in `types/fork_file_diff_task.go`, read
  in `controllers/fork_file_side_reader.go`. `fork_file_diff_load.go` shows rows
  for any size of typed text, which Git has no file to show. Nothing on this
  route may use `c.Git()`, which is nil in the empty workspace.
- `controllers/fork_file_comparison.go` asks for the paths (with
  `helpers/fork_file_path_prompt.go`), draws, enters and leaves, and asks for the
  file of a typed side (`saveSideAs`, which `saveSide` in
  `fork_working_file_edit.go` calls).
  `context/fork_file_comparison.go` makes the Status context own the
  workspace: the focus stack is Status with the diff or the editor over it.
  `Status.Comparing()` is what other code asks.
- `fork_file_comparison_gate.go` is the allow list of commands. It is applied in
  `keybindings.go` (`initialBindingsWithCustomCommands`), so custom commands and
  any command not listed are off. A new command that needs no repository and
  stays in the main area must be added there. Popup views keep all bindings.
  Mouse bindings are not filtered.

Integration points in upstream files, each commented or described here:

- `context.go`: `ContextMgr.Push` of a side context other than Status, as a
  late operation's conflict menu does, leaves the comparison first (question
  about unsaved sides; Cancel drops the push). Keep new ways of focusing a
  side panel going through `Push`.
- `context/context.go`, `setup.go`: `Status` is a `*StatusContext`.
  `services/custom_commands/command_identity_test.go` gives it a real one.
- `main_panels.go`: while comparing, only the comparison's own render reaches
  the main panes.
- `keybindings.go`: the `diff.compare-files` and `diff.scratch` bindings, the
  gate, and no raw Ctrl+C in the empty workspace while comparing.
  `keymap/default_paths.go`: `n f`, `n s`.
- `controllers.go`, `gui.go`: the hooks that attach the comparison and open it.
- `controllers/main_view_controller.go` (Escape leaves, no focus-lost question),
  `controllers/status_controller.go`, `controllers/global_controller.go` and
  `fork_full_refresh.go` (render and F5), `controllers/quit_actions.go` (Escape
  only returns from the command log).
- `controllers/helpers/window_arrangement_helper.go`: `HideSidePanels`.
- `controllers/helpers/diff_line_*.go`, `diff_stat_links.go`: `worktreePath`
  instead of `c.Git()`. Keep new upstream uses on this route the same way.
- `controllers/helpers/refresh_helper.go`: no continue-rebase prompt or GitHub
  remote menu over a comparison.
- `test_mode.go`: the test driver starts once, also from the empty workspace,
  whose first layout does not run the usual hook.

The scenarios are `tests/diff/compare_files*.go`.

## Comparing directories

`n d` uses the workspace above, with a side context of its own beside pane 0.
The selected file is a two-file session, so the diff, editor and guard are
shared.

- `commands/dirdiff` lists the paths that differ, with no GUI dependency. It
  asks Git for the candidates, with a temporary bare repository outside a work
  tree. `Lstat` and `EntryStatus` are what the view uses for an entry.
  `Prepare` and `Plan.Apply` (`apply.go`) copy and delete files.
- `commands/fileowner` keeps the group, owner and set-id bits of a written file,
  gives away what root creates, and writes a file in place where it can't be
  replaced. On Windows only the last does anything. `apply.go`,
  `git_commands/fork_working_file_save.go` and `fork_restore_files.go` use it;
  none touches upstream code.
- `context/fork_dir_diff.go` is the list (view `dirDiff`), over
  `CommitFileTreeViewModel`; `presentation/fork_dir_diff.go` draws it.
  `StartComparing` records which context owns the workspace.
- `controllers/fork_dir_comparison.go` has the prompts, the worker, the drawing
  and the list's keys. An entry's `FileRevision` has a `Root`, below which no
  link is followed, and is saved with `SaveDiskFileInPlace`.
- `controllers/fork_dir_file_actions.go` has the `x` menu, the confirmations
  and the workers. A comparison's list keeps all its bindings in the gate.

Integration points in upstream files:

- `context/context.go`, `setup.go`, `views.go`, `types/views.go`: the context
  and its view.
- `types/rendering.go` (`OfComparison`): the folder summary passes the main
  panes' filter while comparing.
- `controllers.go`, `gui.go`: the list's controllers and hooks. Quitting waits
  for a listing to remove its temporary repository.
- `keybindings.go`, `keymap/default_paths.go`: `n d`,
  `diff.directory.open`, and `x` for `diff.directory.file-menu`, which is bound
  to `Universal.Remove`. `cheatsheet/generate.go`: the list's title.
- `controllers/main_view_controller.go`: Escape and the focus moving to the list
  ask about unsaved sides. `controllers/quit_actions.go`: Escape in the list.
- `controllers/helpers/window_arrangement_helper.go`: `OnlySideWindow`.
- `filetree/build_tree.go`: a file and a directory with the same path, as when
  one side has a file where the other has a directory, stay two nodes.

## All files

- `context/fork_all_files.go` is the list (view `allFiles`, window `files`,
  transient). It embeds `filetree.FileTreeViewModel` and reads `Model.AllFiles`,
  never `Model.Files`, which it only reads for the codes of changed files.
- `filetree/fork_all_files.go` builds the entries from a listing (`BuildAllFiles`),
  reads one level of an ignored folder (`ReadIgnoredFolder`), and holds the
  `!!` and blank status values. `filetree/file_tree.go` gains `DisplayIgnored`,
  and `DisplayUntracked` leaves out ignored files.
- `commands/git_commands/fork_all_files.go` runs `ls-files -o -i --exclude-standard
  --directory` (`IgnoredRepoPaths`), `ls-files -o -i` per path (`IgnoredFilesUnder`),
  `ls-files -c` (`TrackedFilesUnder`), `add -f` (`StageIgnoredFiles`) and
  `check-ignore -v -z --stdin` (`IgnoreRulesFor`, `IgnoreRuleFor`).
- `commands/git_commands/fork_ignored_delete.go` removes ignored files one by one with
  `os.Remove` (never `git clean` or `RemoveAll`), only those listed again on the worker
  and inside the chosen path (`DeleteIgnoredFiles`, `RemoveEmptyFolders`, `IntersectPaths`).
  `commands/git_commands/fork_ignore_explain.go` says which rule ignores a file
  (`ExplainIgnore`).
- `controllers/fork_all_files_delete.go` (x), `fork_all_files_stage.go` (Space) and
  `fork_ignore_explain.go` (v i, also in Files through `fork_files_inspect_menu.go`).
  `context/fork_all_files.go` holds `Deleting`, which Escape reads through
  `QuitActions.Escape` to stop a deletion.
- `controllers/fork_files_list.go` is the interface that the ignore, exclude and stop
  tracking code takes, so that Files and All files share it. `FilesController` exposes
  `ignoreOrExcludeMenu` for the `i` menu of both lists.
- `controllers.go` attaches the All files controllers after Files, and passes the Files
  controller to `NewAllFilesController`.
- `controllers/helpers/fork_all_files_helper.go` reads the listing on a worker, drops
  results that are stale (refresh counter, repo generation, list left), and
  applies the rest on the UI thread. `refresh_helper.go` calls `reloadAllFilesIfShown`
  after Files is set.
- `controllers/fork_all_files_controller.go`, `fork_all_files_main.go` (pane 0) and
  `fork_all_files_copy.go` hold the keys and pane 0. `controllers/files_controller.go`
  has the `v f` binding, and `controllers/fork_blame_open.go` makes
  `workingFileBlameReason` a function so that both lists share it.
- `presentation/fork_all_files.go` draws the list; `presentation/files.go` styles `!!`.
- `types/fork_file_content_task.go` and `gui/fork_file_content.go` render a file
  from disk without a command (`NewDiskFileContentTask`); `tasks_adapter.go`
  splits `newRenderTaskKeyed` from the command path.
- A pane needs these to have the fork's keys: `forkCommandView` and
  `forkPreferredInspector` in `gui/fork_command_projection.go`, and the order and
  title in `controllers/fork_command_palette_order.go`.

## Baseline

- Upstream: `https://github.com/jesseduffield/lazygit.git`, the remote
  `upstream`. The fork's own remote is `origin`.
- Last integrated upstream commit: `4e1eebe278790f257a875da6633234391a5a85b3`.
- Against that base, at commit `09ef9d41d`, the fork modifies 133 upstream
  source files, 203 upstream test files (199 modified, 4 deleted) and 6 other
  upstream files. It adds 620 files: 241 source, 346 test, 30 other and 3
  generated. Recompute with the recipe below after a merge, or whenever files
  are added or removed.

Counting recipe, from the repository root. Status `M` is an upstream file that
the fork modified, `D` an upstream file it deleted and `A` a file it adds. The
generated files are counted apart. Test files are `*_test.go` and the scenarios
under `pkg/integration/tests/`; source files are the other `.go` files.

```sh
B=4e1eebe278790f257a875da6633234391a5a85b3
git diff --no-renames --name-status $B HEAD | awk -F'\t' '{
  p = $2
  if (p ~ /^(docs-master\/keybindings\/|docs-master\/Config\.md$|schema-master\/|pkg\/integration\/tests\/test_list\.go$|pkg\/gui\/keymap\/legacy_fields_generated\.go$|new-features\/(keymap\/bindings|inventory\/inventory)\.json$)/) k = "generated"
  else if (p ~ /_test\.go$|^pkg\/integration\/tests\//) k = "test"
  else if (p ~ /\.go$/) k = "source"
  else k = "other"
  print $1, k }' | sort | uniq -c
```

The output lists, for each status and category, the number of paths. The
`docs-master/Config.md` file is generated, so it is counted as generated, though
its hand-written paragraphs are the fork's too.

## Layout of fork code

Most fork behaviour lives in files upstream does not have, so upstream changes
rarely touch them:

- `pkg/gui/fork_*.go`: key projection, prefix menus, palette usage and
  ordering, hints and labels, focus frames, refresh, clipboard writer.
- `pkg/gui/keymap/`: the default key catalogue (`default_paths.go`), command
  trees and path resolution.
- `pkg/gui/controllers/fork_*.go`, `branch_sync_*.go`, `combine_*.go`,
  `working_file_diff_actions.go`, `tree_navigation.go` and similar:
  fork actions and bindings.
- `pkg/gui/controllers/helpers/captured_*.go`, `named_checkout.go`,
  `fork_open_repo_path.go`: flows that capture their target before prompting.
- `pkg/commands/git_commands/` additions (`branch_placement.go`,
  `branch_action_*.go`, `fork_ref_commit.go`, `pull_rebase_policy.go`, …):
  native Git plans for those flows.
- `pkg/commandusage/`: the palette usage store. Its counts file is updated
  under a lock from `pkg/utils/filelock/`.
- `pkg/commands/oscommands/` (`running_commands.go`, `command_output.go`,
  `process_tree*.go`, `read_only_commands.go`): the registry of running
  commands and their stop, the output copying that lets a run give up on
  output, and the classification of read-only git commands.
- `pkg/utils/filelock/` (new): the exclusive OS file lock that serializes
  updates to lazygitk's own files. It is a lock on a `<file>.lock` file, which is
  never deleted. The OS releases the lock when the holding process exits.
- `pkg/config/fork_*.go`: fork defaults, config directory, theme palette,
  ignored key settings.
- `pkg/integration/tests/**/fork_*.go`: fork scenarios.
- `new-features/inventory/` and `new-features/keymap/`: generators for the
  static binding inventory and the instantiated key snapshot.

Upstream code that writes its own texts is changed with "Fork:" comments in: `flow.go`
(the refusal names the branch, `NotGitFlowBranchNamed`; upstream's `NotAGitFlowBranch`
in `english.go` is no longer used), `git_flow_controller.go` (git-flow is not set up),
`branches_controller.go` (the toast of `y r`, `pullRequestCopiedToast`) and
`commits_files_controller.go` (the restore's descriptions). `CopyPullRequestURL` and
`PullRequestURLCopiedToClipboard` are set in `fork_english.go` as overrides.

Fork strings live only in `pkg/i18n/fork_english.go`: fields of
`ForkTranslationSet`, which `TranslationSet` embeds, with values set by
`forkEnglishTranslationSet`. That function also applies the fork's changed
English values (`MustExitFilterModePrompt` and others). `english.go`
differs from upstream only by the embed and that call, and the translation
files match upstream. Add new fork strings there, never to `english.go`.

Errors that only a bug can cause are made with `utils.BugError`
(`pkg/utils/fork_bug_error.go`), which adds the place in the code.

## Merging

1. Merge upstream into a branch and record the new base commit above.
2. Resolve conflicts with the integration points below. Also review upstream
   changes near those points that merged without conflicts: a new code path
   can bypass a fork hook silently.
3. Give every new upstream binding and menu item a `CommandID` and `Verb`.
   `TestBuiltinCommandIdentityMetadata` (`pkg/gui/command_identity_test.go`)
   fails until they have them. A command whose ID is not in
   `pkg/gui/keymap/default_paths.go` has no key and is reachable only from
   `?`; decide whether it deserves a key under the
   [key principles](Design.md#keys), and if so ask the user.
4. If upstream solves a problem the fork also solves, weigh consolidating
   against the agreed behaviour in the user guide rather than keeping
   redundant code.
5. Regenerate (`go generate ./...`), refresh the snapshots (below), then run
   formatting, build, `go test ./... -short`, lint and the integration suite
   (`go test -timeout 60m pkg/integration/clients/*.go`, about 7 minutes).
6. Update this guide's paths and notes in the merge commit.

Generated outputs: `go generate ./...` rewrites
`docs-master/keybindings/*`, the generated block of `docs-master/Config.md`,
`schema-master/*`, `pkg/gui/keymap/legacy_fields_generated.go` and
`pkg/integration/tests/test_list.go`. Snapshots, from the repository root:
`env GOMAXPROCS=2 go run new-features/keymap/generate.go >
new-features/keymap/bindings.json` and
`go run new-features/inventory/generate.go`.

## Integration points

Each entry names the upstream file, what the fork changed and what to keep
when merging. "Replacement" means upstream code was removed or rerouted;
re-apply it if upstream changes that code.

### Startup outside a repository

- `pkg/app/app.go` and `fork_empty_start.go` call `Gui.StartEmpty` when
  startup outside a repository, or in a bare one, finds no usable recent
  worktree. Nothing is asked in the terminal, and the recent repositories menu
  isn't shown: keep upstream's questions and exits out of `setupRepo`, which
  returns only an error. `SHOW_RECENT_REPOS` still shows the menu for tests.
  `create` must not run `git init` in a bare repository.
- `pkg/gui/layout.go` `onInitialViewsCreation` doesn't call upstream's
  `showIntroPopupMessage` and `showBreakingChangesMessage`. Both stay as upstream
  has them; `fork_startup_notices.go` names them for the `unused` check.
  `pkg/integration/tests/misc/initial_open.go` checks that no popup appears.
- `controllers/status_controller.go` `showDashboard` draws the fork's page
  (`controllers/fork_status_page.go`, links in `pkg/constants/fork_links.go`).
  Drop upstream's changes to its own page.
- `pkg/gui/gui.go` and `fork_empty_workspace.go` use the regular views,
  theme and event loop. The temporary state has no Git backend or cache
  entry. The first successful switch starts the usual initial layout,
  refresh and background routines once. Keep Status as the initial focus
  in `context_config.go`. In `layout.go`, resize empty panes without calling
  Git-backed renderers. Skip repository mode checks in `options_map.go` and
  `controllers/helpers/mode_helper.go`.
- Text and message filters (`modes/filtering/fork_search.go`,
  `fork_history_search.go`; `types.Modes.HistorySearch`): the search session is
  pure state on the UI thread. `helpers/fork_history_search.go` runs the search on a
  worker and adds its commits on the UI thread in batches; `refresh_helper.go`
  sends a text-only filter to `refreshHistorySearch`, and any other refresh while a
  search runs waits for it. `mode_helper.go` `changeFilteringWithLayout` ends the
  search before the filter changes. In Commits, `quit_actions.go` gives Escape to
  a running search first.
- Occurrences of the text filter: the stops of a file are its changed rows with the
  text (`gui/fork_commit_view_occurrences.go`), in the files that `git diff -S`
  names (`git_commands/fork_commit_occurrences.go`). `gocui/fork_occurrences.go`
  keeps them apart from the view's search, and `gocui/view.go` uses them in
  `updateSearchPositions`, `isPatternMatchedRune` and `refreshViewLinesIfNeeded`
  while no search is active. `context/fork_occurrence_landing.go` keeps whether a
  pane is still to be shown at its first occurrence, as a page is often rendered
  again while it is read. `EstablishSelection` starts at the occurrence on screen.
  `LocalCommitsController` asks for its page with `GetUpdateTaskForCommitsPanel`;
  `enterListing` calls `selectFirstOccurrenceFile`; `SearchHelper.ConfirmSearch`
  clears the occurrences. The keys have no config entry, as upstream's `n` and `N`
  mean other things in Commits.
- `controllers.go` attaches the popup controllers first. `keybindings.go`
  limits commands to startup actions and popup controls until a repository
  opens, except during a [comparison of two files](#comparing-two-files).
  The normal directory prompt in `controllers/helpers/fork_open_repo_path.go`
  starts at the launch directory. Keep the busy check in `repos_helper.go`
  for an existing repository. A pending directory lookup must allow the
  first open. In `fork_repo_switch.go` a failed first
  open restores the directory and environment without refreshing Git.
  Check invalid paths, cancellation, initialization and a successful first
  open followed by another repository switch.

### Configuration

- `pkg/config/user_config.go`: `GetDefaultConfigForPlatform` wraps its literal
  in `applyForkDefaults` (`fork_defaults.go`: explicit-action defaults, no jump
  to Files after a stash apply or pop,
  `showWholeGraph: true`, and the palette's theme fields cleared so the
  Catppuccin palette applies). Adds fork
  fields: `CommandBindings`, the historical
  diff and placement key fields, `CustomCommand.ID`, and the `yaml:"-"`
  provenance fields.
- `pkg/config/app_config.go` (replacement): `findConfigFile` and
  `stateFilePath` use only `AppDirName` (`lazygitk`); upstream's `lazygit/` and
  `jesseduffield/lazygit/` lookups are removed. `loadUserConfig` discards key
  settings per file (`fork_ignore_key_config.go`: one capture before the file
  loop, one discard before `Validate`). Keep new upstream path logic on
  `AppDirName`.
- `pkg/config/app_config.go` `AppConfigurer` (addition): `PrepareRepoUserConfig`
  and `CommitRepoUserConfig` (`fork_repo_user_config.go`). A repo switch loads
  the new repo's config, checks it, and only then makes it current. Keep both
  methods on the interface; `ReloadUserConfigForRepo` stays as upstream.
- `pkg/gui/gui.go` `getPerRepoConfigFiles`: `lazygitk.yml` names. It takes the
  repo's Git command as an argument, because `onNewRepo` calls it before
  `gui.git` is assigned. New upstream scenarios that write `lazygit.yml` must
  write `lazygitk.yml`.
- Messages of start-up, the configuration file and custom commands: upstream writes
  them where they are used; the fork takes them from `fork_english.go`, in English,
  since they can come before the language is known. The sites are `app/app.go`,
  `app/errors.go`, `app/entry_point.go` (with `app/fork_startup_messages.go`),
  `config/app_config.go` (also the migration, which prints one message after the
  file is written), `config/user_config_validation.go`, and
  `handler_creator.go`, `keybinding_creator.go` and `menu_generator.go` in
  `gui/services/custom_commands`. `CustomCommandName` names a command in them. Give a
  new upstream message its text there too. `app.Start` turns off the date and time of `log`.
- `commands/oscommands/cmd_obj_runner.go` and `gui_io.go`: the credential prompt
  function also gets what Git's prompt names (`credentialName`), for the input's
  title. Its patterns repeat those of `prompts`, so a changed or new upstream
  pattern that names something needs its counterpart in `names`.
  `sanitisedCommandOutput` also takes the command, for the error of one that failed
  and printed nothing (`fork_command_failure.go`).
- `pkg/config/user_config_validation.go`: validates `commandBindings` and
  custom command IDs.
- `pkg/config/theme_config.go`: `ThemeForBackground` merges
  `forkThemePalette` between `gui.theme` and upstream's `themeDefaults`.
- `pkg/gui/gui.go` `applyTheme`: calls `theme.UpdateBasicColors`
  (`pkg/theme/fork_basic_colors.go`), which replaces `style.FgRed`,
  `FgYellow`, `FgGreen`, `FgBlue`, `FgMagenta` and `FgCyan` with the palette's
  colours. Upstream code that hard-codes them gets these too; `style.ColorMap`
  keeps the terminal's colours for config values. A package-level value that
  copies one of these styles at start-up doesn't follow: `UpdateBasicColors`
  assigns `theme.DiffTerminalColor`, and `presentation/branches.go` has
  `dimYellow` as a function instead of upstream's variable. Check new upstream
  package-level variables for such copies. `gocui.ColorRed` and the other
  `gocui` basic colours are not replaced.
- Colours of paths (fork-owned): `pkg/theme/fork_path_style.go` styles the last
  part of a path and `fork_file_kinds.go` says the kind of an extension. Their
  colours are the `ForkPath` ones in `pkg/config/fork_theme_palette.go`, and
  `UpdateBasicColors` sets `theme.Paths` for the background. Code that draws
  away from the UI thread copies `theme.Paths` there first.
- Names in the file trees (replacement): `presentation/files.go` `getFileLine`
  and `getCommitFileLine` draw names with `styledTreeName`
  (`presentation/fork_path_names.go`) where upstream uses `nameColor`, which
  colours the status letters, marks and folder arrows only. `fileNameAtDepth`
  and `commitFileNameAtDepth` return a rename's previous name apart from the new
  one, where upstream joins them. `RenderCommitFileTree` takes the submodules, to
  draw them as folders. An upstream change to `nameColor` must keep the names
  out of it.
- Paths elsewhere (replacements): `presentation/submodules.go`,
  `presentation/worktrees.go`, the details in `submodules_controller.go` and
  `worktrees_controller.go`, and `helpers/repos_helper.go` `recentRepoMenuItem`
  use `theme.Paths` where upstream has a colour of its own.
  `helpers/suggestions_helper.go` keeps the repository's paths in `repoPaths`,
  which also says which are folders, in place of upstream's `filesTrie`; the
  trie is built by `newRepoPaths`. Prompt marks: `promptmark.Folder` marks a
  folder, `Path` a file and `QuotedPath` a quoted file.
- Suggestions render only their visible lines (`context/suggestions_context.go`).
  Their view gets its size after its content, so `resizePromptPanel` in
  `helpers/confirmation_helper.go` renders again when the height changes. Colours
  are applied as a line is drawn, through `types.Suggestion.StyleLabel`.
- Simplified commit graph (`w s`). The commit model and all cursor indexes stay as
  upstream has them; only view lines and cursor steps skip hidden commits. The rows
  are found by `gui/commitrows` and held by `context/fork_simplified_graph.go`.
  Integration points, all inactive for lists without rows:
  - `context/traits/list_cursor.go` reads and steps go through `rowSpans`
    (`traits/fork_row_spans.go`). A new cursor method must too: reads give a row's
    start, ranges cover whole rows.
  - `context/list_renderer.go` and `list_context_trait.go` do their arithmetic in row
    indices (`context/fork_list_rows.go`), and `getDisplayStrings` then takes row
    indices.
  - `presentation/commits.go` `displayCommit` and `presentation/graph` draw a commit
    with `CollapsedCount` as a collapsed row.
  - `helpers/refresh_helper.go` loads the whole log with `TopoOrder` and reads the ref
    tips.
  - `GetSelected` in Commits is only the newest commit of a collapsed row. A command for
    one commit must refuse a range (`singleItemSelected`) or use
    `GetSelectedUnlessCollapsed`, as the author filters, new worktree
    and the custom commands' `SelectedCommit` do. Check new upstream commands for this.
  - `SelectCommitByHash` expands the row that hides the commit; `RestoreCursorByHash`
    puts the cursor back on a row without that.
  - `refresh_helper.go` restores the selection through `fork_refresh_selection.go`: a
    cursor alone stays on its own commit, not its row's newest, and a Shift run whose
    ends now enclose other commits joins the explicit set. This holds without the
    simplified graph too. It also drops a load of Commits that `w s` has overtaken, and
    one of Sub-commits for something that the view no longer shows.
  - `mode_helper.go` `changeFilteringWithLayout` ends Shift runs before the filter
    changes; do the same wherever else a log filter is set.
  - `custom_commands/session_state_loader.go` gives the selected commits a value only when
    it says what is selected (`fork_selected_commits.go`).
  - Enter on a row lists its commits in Sub-commits, which then holds only the range
    from `OldestCommit` up to its ref: an option of `GetCommits` and `ViewSubCommits`,
    kept across refreshes. `forkRowEnterRouteSplit` in `gui/fork_command_projection.go`
    makes Commits' Enter a route of its own that steps aside there, and
    `switch_to_diff_files_controller.go` does the same for the double click.
  - `gocui/view.go` counts one search match per model result when
    `SearchCountsModelResults` is set, as it is for Commits (`gocui/fork_search.go`,
    `context/fork_simplified_search.go`).
- Suggestion matching (replacement): `utils.MatchSuggestions`
  (`utils/fork_suggestion_match.go`) replaces `utils.FilterStrings` and
  `gui.filterMode` in `helpers/suggestions_helper.go`, so `FilterFunc` has no
  `useFuzzySearch` parameter. It also replaces the substring filter in
  `custom_commands/handler_creator.go` `getCommandSuggestionsFn`. A suggestion
  list that upstream adds must use it too. `/` filtering is upstream's.
- Active tab title (replacement): `gocui/gui.go` `drawTitle` and
  `gocui/fork_diff_header.go` `drawDiffHeader` use `Gui.SelTabFgColor` where
  upstream uses `View.SelFgColor`, and use it also for the title of a view
  without tabs, unless `View.IsPopup` is set. They colour only the current
  view's title; upstream also colours the active tab of the others. `pkg/gui/views.go`
  `createAllViews` sets that flag on the views of popups and menus; set it on a
  new upstream popup view too. `pkg/gui/gui.go` `applyTheme` sets it from
  `theme.ActiveTabTitleColor` (`pkg/theme/fork_tab_color.go`). It is separate
  from `SelFgColor` so that searching doesn't change it.
- Removed, and to stay removed on merge: the custom diff renderers and delta.
  That is `git.diffRenderers` with its types, validation and the migration of
  the pagers into renderers in `app_config.go`; `pkg/config/diff_renderer_config_manager.go`,
  `fork_diff_renderers.go`, `pkg/gui/fork_delta_config.go`,
  `pkg/commands/git_commands/fork_delta_config.go` and
  `pkg/gui/fork_diff_renderer_notice.go`. Also removed are the custom file
  renderers (`git.fileRenderers`, `fork_file_renderers.go`,
  `fork_file_renderer_config_manager.go`, `pkg/gui/fork_file_render_cmd.go`,
  `pkg/gui/controllers/fork_file_renderers.go`), the keys `t d n` and `t d p`
  (`diff.renderer.next`, `diff.renderer.previous`), `DiffModeRendered`, the probe
  that asks a renderer whether it emits OSC 1717, and the pty and pipeline
  path that rendered through a command (`pkg/gui/pty.go`, `StartPipeline`).
  Git's diffs always pass `--no-ext-diff`, so `diff.external` is never read.
  `Universal.CycleDiffRenderers` and its reverse stay as unused key fields, as
  `Undo` and `Redo` do. A merge that brings back a renderer setting, these keys or a pager migration
  should take it out again. The conflict menu's removed items are listed under
  "Resolving conflicted files".
- Removed, and to stay removed on merge: the line actions of Git's diff of the
  working tree, which is read-only now. That is staging and unstaging selected
  lines (`diff.stage-selection`, `diff.unstage-selection`, `g h s`, `g h u`, and
  Space over that diff), discarding selected lines (`diff.discard-worktree-selection`,
  and the staged side's unstage on `x`, with `controllers/fork_diff_discard.go`
  and its `confirmDiffDiscard` and prompt), editing a hunk (`diff.edit-hunk`,
  `e h`, `WorkingTreeDiffActions.EditHunk`, `FilesHelper.EditFileAtLineAndWait`,
  `FileCommands.GetEditAtLineAndWaitCmdStr` and the `File.Cat` it read with,
  `Patch.HunkEndIdx` and `patch.ExpandRange`), and taking lines out of a commit
  with `x` (`commit.discard-selection` and the rebase in
  `CommitDiffActions.DiscardSelection`, with its disabled reasons). The
  helpers only those used are removed with them (`builtinReadOnlyReason`,
  `workingFileReadOnlyReason`, `diffLineSelection`, `applyDiffLineSelection`,
  `buildDiffLinesPatch`, the `PatchInclusion` of the working tree, the Space
  identity over it, `diffActionDescription`). The interface
  `types.FocusedMainViewActions` is removed with the custom patch, and
  `types.FocusedMainViewDiscardActions` holds x. The config field
  `Main.EditSelectHunk` stays unused, as the other removed keys do. Fork texts that lost their last use are gone from `fork_english.go`
  (`ForkUnstageSelection`, `WorkingBuiltinReadOnlyReason`, `ForkDiscardChangePrompt`);
  the upstream texts of `english.go` stay. A merge that brings back a line action
  on Git's diff, or a rebase of a commit from its diff, should take it out again.
- Removed, and to stay removed on merge: the custom patch. That is building a
  patch from a commit's, a stash entry's or a reflog entry's diff, and acting on
  it: the patch builder and its Git commands (`commands/patch/patch_builder.go`,
  `commands/patch/fork_toggle_files.go`, `git_commands/patch.go`), the menu and its
  helper (`controllers/custom_patch_options_menu_action.go`,
  `controllers/fork_patch_source.go`, `controllers/helpers/custom_patch_helper.go`,
  the `g h o` key), the keys `g h t` and `g h a`, Space over a commit's diff and
  over Commit files, the `ModeCustomPatch` mode, the patch pane and its marks and
  inclusion gutter (`helpers/diff_line_selection.go`), `diff.primary-selection`
  and the `patch.*` commands, `commit_diff_actions.go`'s patch actions and the
  `CanRebase` gating of the commit lists. The fork texts that only it used are
  gone from `fork_english.go`. `Universal.CreatePatchOptionsMenu` stays as an
  unused key field, as `Undo` does. The gocui inclusion gutter (`SetInclusionGutter`)
  stays, unused by the fork. Discarding a file's changes from a commit is
  unchanged: `?`, then Discard. A merge that brings back a patch builder, its keys
  or its menu should take it out again.
- Removed, and to stay removed on merge: Diffing mode, the sticky reference that
  every list was compared against, set by `t d c` (`diff.options-menu`). That is
  `controllers/diffing_menu_action.go`, its binding in `global_controller.go`, the
  `gui/modes/diffing` package, the `Diffing` field of `types.Modes` and its
  initialisation in `gui.go`, and `ModeDiffing` in `helpers/mode_helper.go` with
  its case in `fork_leave_confirm.go`. Also
  removed are `helpers/diff_helper.go` `DiffArgs`, `RenderDiff`, `ExitDiffMode`,
  `CurrentDiffTerminals` and `WithDiffModeCheck`, and with them the
  `GetDiffTerminals` of `types.DiffableContext` and of the contexts. Each caller of
  `WithDiffModeCheck` runs its body directly. `RefForAdjustingLineNumberInDiff`
  stays. The highlight of the compared ref (`diffName`, `diffed`) goes from the
  branch, remote, tag, stash, reflog and commit lists in `gui/presentation`, with
  its `diffRef` in the simplified graph and in `refresh_helper.go`, and
  `CommitLoader.ResolveCommit` (`fork_branch_tips.go`), which only that used.
  `theme.DiffTerminalColor` stays, as tags use it. `Modes().Diffing.GetFromAndReverseArgsForDiff`
  is gone from every caller: `from` is what it was, and `reverse` is false. The fork's
  `ShowLiteralFileDiffCmdObj` and `fileDiffRevisions` lose their `reverse`
  parameter. Upstream's functions keep theirs (`ShowFileDiffCmdObj`,
  `GetFilesInDiff`) and get false. The
  `t d c` key is gone; `Universal.DiffingMenu` and `DiffingMenuAlt` stay as
  unused key fields, as `Undo` does. The main view's pull request check no
  longer reads the mode. Fork texts that lost their last use: none. A merge that
  brings back a diffing reference, a reverse flag for these diffs, or `t d c`
  should take it out again.
- Key configuration is ignored for users, but the integration runner sets
  `LAZYGITK_HONOUR_KEY_CONFIG` (`pkg/integration/components/runner.go`) so
  upstream scenarios that drive legacy key fields run unchanged.
  `recordExplicitKeybindingFields` records nothing without it. New upstream
  config sections that carry keys need adding to the discard.

### Git commands

- `git_commands/commit_file_loader.go`: `GetFilesInTree` (`ls-tree -r -z
  --full-tree`, default format, since `--format` needs Git 2.36) for the full
  listing of a commit's files; the parsing and the merge with the diff are in
  `fork_commit_file_listing.go`. `models/commit_file.go` gains `Submodule`, set
  only by the full listing.

- `git_commands/captured_combine_plan.go`: a selection that is not in HEAD's
  history fails with `CommitsNotInHeadError`, which lists the commits.
  The combine flow (`controllers/fork_combine.go`, `planError`) turns it into
  the translated `CommitsNotInHead`. Keep that mapping if the error
  changes.
- `git_commands/rebase.go` (replacement): `PrepareInteractiveRebaseCommand`
  returns an error, checks for a clean start, passes `--no-autostash`, can set
  `rebase.updateRefs=false` and disables lock retries. It is the shared generic
  entry point: `runInteractiveRebase` calls it, as do `RewordCommitInEditor` and
  the captured branch rebase (`branch_action_rebase.go`). `AmendTo` has a
  clean-tree preflight before its fixup commit, and its rebase then goes through
  `runInteractiveRebase`. New generic upstream rebase starts must use
  `PrepareInteractiveRebaseCommand` or `runInteractiveRebase`. Some starts build
  their own command, each with its own checks: `SquashAllAboveFixupCommits`
  (clean check and ignored-file review in `rebase.go`), the selected-commit
  rebase (`selected_commit_rebase.go`, clean check), the combine rebase
  (`combine_command.go`, with the clean check in `captured_combine_plan.go`) and
  the reviewed pull rebase (`branch_sync_pull_review.go`, with its clean check in
  the plan). All of them pass `--no-autostash`. `GitRebaseEditTodo` edits an
  existing operation and needs no clean start.
  The same function calls `requireIgnoredRebaseStart` after the clean check
  (`git_commands/rebase_ignored_start.go`, new), which refuses with
  `IgnoredRebaseRiskError` when Git's rewind could overwrite ignored files.
  Approval reaches it through the scope `RebaseCommands.ApproveIgnoredRebaseRisks`,
  which the GUI uses. The captured branch rebase sets
  `PrepareInteractiveRebaseCommandOpts.startChecksDone` instead, because
  `PrepareBranchActionRebase` has just run the clean and ignored-file checks.
  `AmendTo` runs `CheckCompoundRebaseIgnoredRisks` before it creates the fixup,
  and `RebaseRiskAfterCommit` stops a retry after the fixup exists.
  `RebaseCommands` gained the field `ignoredRebaseApproval`. Upstream's clean
  check stays in front of it.
- `git_commands/rebase_ignored_files.go` (fork-owned): `rebaseIgnoredPaths`
  delegates to `rebaseCandidateRisks(rebaseReplay)`. Its candidates are the
  destination tree, the replayed paths, the extras and the paths predicted by
  `predictedRebaseCandidates`. The selected-commit and branch-action reviews use
  it unchanged. The ignored listing is `ls-files --directory --no-empty-directory`,
  so a wholly ignored folder is one entry ending in `/`. `collidingIgnoredPaths`
  lists inside a folder (`git --literal-pathspecs ls-files ... -- folder/`) only
  when the folder's own path collides, and applies the same test to each entry.
  The hard reset risks and the merge risks share it. Only a merge whose every
  ignored file is at risk (`allIgnoredAtRisk`) lists the full set.
- `git_commands/rebase_ignored_prediction.go` (new, fork-owned): the extra
  paths that Git's merge backend creates by directory-rename detection (07-F1).
  - Mirrored-path rule: a directory rename moves a replayed `old/<rest>` to
    `new/<rest>`. Renames come from the fork point (`merge-base(upstream, head)`)
    to the destination, from the replayed range and from the staged extras. Each
    rename `a/b/c/f -> x/y/c/f` implies `a/b/c -> x/y/c`, then `a/b -> x/y` while
    the trailing components keep matching. A replayed or staged path under an old
    directory gives a candidate FILE path in the new directory. No directory is
    ever a candidate. A new directory that is the root is allowed. The diffs pass
    `diff.renameLimit` set to `merge.renameLimit` (default 7000), so detection
    finds at least what the merge backend finds. It runs no merge drivers.
  - Gate: the mirrored candidates are checked against the ignored files first. If
    none collides, nothing is added and the merge-tree chain is skipped. Git's
    merge drivers, which the chain can run, then do not run at all.
  - Chain: when the gate passes, a linear replay onto a destination (Git 2.40 or
    later, within `rebaseMergeTreeChainLimit` = 200 commits, not reordered) runs
    `merge-tree --write-tree --merge-base=<commit>^` and `commit-tree` for each
    commit. Its intermediate trees' paths replace the mirrored candidates, since
    they are exact. A conflicted step continues from its conflicted tree, so a
    manual resolution is not predicted. The chain runs in private object storage
    and changes no repository objects, refs, index or worktree files. A failure
    is logged at debug level and falls back to the mirrored candidates.
  - Trade-off: the gate assumes the mirrored rule covers every path that Git's
    directory-rename detection can create. The raised rename limit is what makes
    that assumption reasonable. Any change to the detection needs a new look here.
  - Merge commits, root rebases, Git older than 2.40 and reordered replays use the
    mirrored candidates. A reordered replay never runs the chain, because its
    order is not known here.
  - Counter: `mergeTreeChainRuns` counts chain starts, for the gate test only.
- `git_commands/private_object_store.go` (new, fork-owned): `privateObjectStore`,
  the temporary `GIT_OBJECT_DIRECTORY` whose alternate is the repository's objects,
  with `writeMergeTreeInStore`, `commitTreeInStore` and `treePaths`. The isolated
  merge preview (`PreviewBranchActionOrtMerge` in `branch_action_merge_preview.go`)
  uses the same helpers. Keep them shared, and check the preview tests after a
  change to either side.
- Replay order by caller (`rebase_ignored_start.go`). `rebaseStartReplay` builds
  the replay for every guard. The selected-commit rebase, the branch-action rebase
  (plain or marked base) and generic starts without a moving instruction use the
  original order, which is the order Git replays. `instructionMovesCommits` marks
  `MoveFixupCommitDown` and `MoveTodosUp`/`MoveTodosDown` starts reordered. `AmendTo`
  and fixup placement (`CheckCompoundRebaseIgnoredRisks`) and squash-above
  (`--autosquash`) are reordered too. No caller passes a computed order. The
  mirrored candidates cover a reordered replay.
  `CheckCompoundRebaseIgnoredRisks` adds the staged paths and the renames of the
  staged changes (`parseNameStatus`).
- `controllers/fork_rebase_ignored_review.go` (new): `runWithIgnoredRebaseReview`
  wraps every generic start in the GUI. A refusal opens the selected-commit
  review menu, and approval retries the start under the reviewed fingerprint.
  Wrapped call sites: `local_commits_controller.go` (reword in the editor,
  drop merge commit, edit, drop, move, amend-to, the three author
  edits), `fork_reword_target.go` (both reword
  submit paths), and `commits_files_controller.go` (discard from a commit).
- `SquashAllAboveFixupCommits` builds its own `--autosquash` command, so it runs
  `requireIgnoredRebaseSquashAbove` itself before the command. It
  has no callers.
- The approval scope is protected by `RebaseCommands.ignoredRebaseApprovalMu`,
  which guards the field only. Overlapping scopes can see each other's approval,
  which is harmless because each start still compares fresh fingerprints.
- Sentinel refusals reach the user as fork strings: `runWithIgnoredRebaseReview`
  maps `ErrRebaseRiskAfterCommit` and `ErrRebaseIgnoredApprovalRequired` through
  `mapIgnoredRebaseError` (`controllers/fork_rebase_ignored_review.go`).
  `BeginInteractiveRebaseForCommit` and `BeginInteractiveRebaseForCommitRange`
  refuse an index outside the commits list, from either bound, through
  `requireCommitIndex` (`git_commands/fork_commit_index.go`).
- `git_commands/fork_bisect_log_ref.go` (new): `BisectCommands.LogRef` is the
  ref the unfiltered Commits log walks. `helpers/refresh_helper.go` `refForLog`
  and `IsCommitInCommitsLog` (`w v`) both use it.
- `git_commands/sync.go`: `Pull` resolves `effectivePullRebasePolicy`; a
  rebasing pull checks for a clean start and passes `--no-autostash`.
- `git_commands/sync.go` (replacement): `Fetch` and `FetchCmdObj` are removed,
  so the global f no longer reads `git.fetchAll` (U1). Its replacements are
  `FetchRemote` (kept here, used by Remotes) and `FetchAllRemotes` in
  `git_commands/fork_fetch.go`, which also holds the refspec risk check and the
  automatic fetch's remote choice. `FetchBackgroundCmdObj` still follows
  `git.fetchAll`. Re-apply the removal if upstream changes the fetch path.
- `git_cmd_obj_runner.go` and `oscommands/cmd_obj.go`: `DisableLockRetries`
  and subprocess success exit codes. `CmdObj` also has the `subprocessReturn`
  field, set by `ReturnWithoutPrompt` and read by `PromptsToReturn`
  (`oscommands/fork_subprocess_return.go`, new). `Clone` copies it with the
  rest of the struct.
- `pkg/gui/gui.go` `runSubprocess` (changed): the return prompt is shown
  when `cmdObj.PromptsToReturn(PromptToReturnFromSubprocess, err)` says so, not
  when `PromptToReturnFromSubprocess || err != nil`. The integration test check
  still comes first. Upstream changes to this condition must keep the marked
  behaviour. Custom commands and tools keep the configured rule.
- `git_commands/fork_integration_return.go` (new): `RebaseCommands.ReturnToAppOnConflict`
  marks a merge or rebase terminal command. It is applied in
  `branch_sync_integration_exec.go`, `helpers/captured_merge_execution.go`
  (`runMergeTerminal` and `runCommitTerminal`), `helpers/captured_rebase_execution.go`,
  `selected_commit_rebase_actions.go`, `fork_combine.go` (`runTerminal`) and the
  subprocess branch of `helpers/merge_and_rebase_helper.go` (`genericMergeCommandImpl`).
  In that branch, a failed continue or skip that left unmerged files opens the
  conflict menu (`PromptForConflictHandling`) instead of returning the error.
  Keep the marks when those call sites change.
- `ReturnWithoutPrompt(nil)` (changed calls): lazygitk's own terminal commands
  return on success in `helpers/gpg_helper.go`, `helpers/working_tree_helper.go`,
  `helpers/files_helper.go`, `helpers/captured_tag_create.go`,
  `git_flow_controller.go`, `fork_reword_target.go` and
  `local_commits_controller.go` (`doRewordEditor`). Mark new ones that upstream
  adds, but not difftools, merge tools or custom commands.
- `oscommands/os.go` (replacement): `CopyToClipboard` runs
  `os.copyToClipboardCmd` when set and otherwise the writer injected with
  `SetClipboardWriter` (OSC 52, `pkg/gui/fork_clipboard.go`, wired right after
  `gui.os = osCommand`). Paste still uses `atotto/clipboard`. Keep the writer
  injected so `oscommands` never imports gocui. The writer needs the running
  gocui screen and returns an error before it starts.
- `git_commands/fork_external_tool.go`: `ConfiguredExternalTool` (keys in Git's
  order, with the GUI keys first in GUI mode, as `get_configured_merge_tool` in
  `git-mergetool--lib`; GUI mode follows `GIT_MERGETOOL_GUI`, then the mode's
  `guiDefault`, where `auto` means `DISPLAY` is set), `AvailableExternalTools`
  (parsed from `--tool-help`), `ApplyExternalTool` (inserts `--tool=<name>`
  after the subcommand, so Git never guesses) and `SaveExternalToolGlobally`.
  Shared by the difftool and the merge tool through `ExternalToolMode`.
- `git_commands/fork_merge_tool.go`: `MergeToolCmdObj` builds
  `git --literal-pathspecs mergetool --no-prompt -- <paths>` and adds
  `-c mergetool.keepBackup=false` only while that key is unset. It reads the key
  fresh on each call and refuses an empty path list.
- `git_commands/fork_literal_pathspecs.go` (new): `OpenLiteralDiffToolCmdObj`,
  `GetLiteralPathsDiff` and `ShowLiteralFileDiffCmdObj` wrap upstream's
  `OpenDiffToolCmdObj`, `getDiffCmdObj` and `ShowFileDiffCmdObj` and set
  `GIT_LITERAL_PATHSPECS=1`, so upstream changes to those builders carry over.
  Only the fork's call sites below use them; other callers keep Git's pathspec
  interpretation.
- `git_commands/working_tree.go` (replacement): `OpenMergeToolCmdObj`, which ran
  `git mergetool` with no paths, is removed.
- `git_commands/commit_loader.go`: `GetCommitsOptions` carries the message and
  text filters (`FilterMessage`, `FilterText`); `getLogCmd` appends
  `historyFilterArgs` (`fork_history_search.go`) after `--author`, and `GetCommits`
  skips the rebase rows while either is set. `fork_history_search.go` holds the
  argv of the text and message searches (`HistorySearchArgs`, which Escape matches
  against the running commands, so change both together), the tips they search
  (`HistorySearchTips`, per ref, or all refs) and `StreamHistorySearch`, which
  feeds the tips and the covered ones on stdin with `--stdin --ignore-missing`.
  `CmdObj.ReportExitError` (`oscommands/cmd_obj.go`) makes `RunAndProcessLines`
  return the error of a failed command, which the search needs; other callers
  still get none.
  Regular expressions are escaped by `messageGrepPattern`; `--basic-regexp` also
  applies to `--author`, so under a non-basic `grep.patternType` an author filter
  next to a message filter matches differently from an author filter alone.
- `git_commands/commit_loader.go`: `GetCommitsOptions` carries the commit
  scope (`ScopeHashes`, `ScopeDescendants`, `ScopeRef`, `ScopeTips`). `GetCommits`
  loads a scoped list with `loadCommitScope` and skips rebase todos for it;
  `getLogCmd` takes its revisions, order, `--all` and limit from
  `commitScopeLog` (`fork_commit_scope.go`). New `git log` arguments that depend on the ref or
  limit must go through `commitScopeLog`. A scope walks the unfiltered
  revisions and order and drops commits while it reads, so an upstream change
  to the unfiltered log arguments changes the scoped walk with it. The
  descendant scope is the exception: it walks `--all` in the unfiltered order,
  reads only until its reachable selected commits have been read, and parses
  only the rows it keeps (`loadCommitDescendants`, `descendantWalk`). Its
  reachability check streams `rev-list --all` (`reachableFromAll`), and does not
  use `rev-list <hash> --not --all`, whose limit walk trusts commit dates. Its
  limit is not a git `-300`: a limited scope keeps the newest `commitScopeLimit`
  rows, which are the first kept rows of the walk. The scoped ancestors filter
  and the descendant rows both read `commitScopeLimit`, the one place that sets
  the scope limit. When the upstream `Limit` bool becomes an int, the `-300` in
  `getLogCmd` and that constant must follow it together.
- `git_commands/fork_unmerged_paths.go`: `UnmergedPaths` asks Git for the
  unmerged paths (`git diff --name-only --diff-filter=U -z`) for the `c c`
  refusal. Keep it fresh: the Files model may be stale.
- `git_commands/status.go`: `IsInCherryPick` and `IsInRevert` also report a
  paused sequence, one whose CHERRY_PICK_HEAD or REVERT_HEAD is absent but
  whose `sequencer/todo` starts with that command (`fork_paused_sequence.go`).
  `WorkingTreeState` sets `SequencePaused` for it. Keep the existing
  CHERRY_PICK_HEAD and stopped-sha logic as it is.
- `git_commands/commit_loader.go`: `getHydratedSequencerCommits` drops the first
  sequencer entry when `SequencePaused` and that entry is committed
  (`withoutCommittedSequencerPick`), and marks no commit conflicted then. It
  does not synthesize a conflicted commit from CHERRY_PICK_HEAD while paused.
- `models/working_tree_state.go`: the `SequencePaused` field. `CanSkip` is
  unchanged. Code that builds a `WorkingTreeState` by hand must set it.

- `git_commands/fork_remote_url.go`: `OtherProtocolURL`, the conversion behind
  "Use SSH" and "Use HTTPS" of the remote and submodule menus, and its typed
  refusals. It is pure; the texts of the refusals are in `fork_english.go`.
- `git_commands/fork_remote_edit.go`: the remote's fetch and push URLs and its
  rename, with `--` before the names and URLs. Upstream's `UpdateRemoteUrl` and
  `RenameRemote` stay unchanged and are no longer called from the remote menu.
- `git_commands/fork_submodule_url.go`: this clone's URL of a submodule
  (`submodule.<name>.url` of the parent module, read quietly), the remote that
  Git's submodule sync picks, and the submodule's own remote URL. Upstream's
  `UpdateUrl` ("Everyone, in .gitmodules") is unchanged.

- `git_commands/captured_cherry_pick.go`: `CherryPickPlan.WithoutCommit` and the
  `--no-commit` branch of `CherryPickCommand` (c n). Without committing, the
  command has neither `--allow-empty` nor `--empty=keep`.
- `git_commands/fork_no_commit.go` is new: `RunWithoutCommit` runs either command,
  reads the sequencer and the unmerged files, and removes the state with `--quit`
  before it returns, so nothing is left to continue. `RevertWithoutCommit`
  builds `git revert --no-commit`.
- `git_commands/fork_stop_tracking.go` is new: `StagedVersionsLost` asks Git
  twice (diff-index and diff-files), and `StopTracking` runs `git rm --cached
  --force` with the paths on stdin.

### Keys and dispatch

- Built-in review uses `fork_diff_review*.go` in gui, context and controllers.
  `fork_file_diff_task.go` installs the source map with the matching paint.
  `main_panels.go` releases it on clear or when another diff is shown. Preserve the
  file and comparison identity across layout changes and the handoff from
  `fork_diff_editor_controller.go` on exit. The header resolves revisions on
  workers and passes their labels back on the UI thread.
- In gocui keep `ReviewKey` after search and before ordinary bindings in
  `gui.go`. Keep the block and bar cursor styles and `view.go` review drawing
  before generic line highlighting. `fork_review.go` uses the real number
  columns, excluding the gocui inclusion gutter, which nothing in the fork sets.
- Keep the first click's column in `switch_to_focused_main_view_controller.go`,
  the built-in line default in `helpers/diff_line_selection.go`, and the
  review checks in `main_view_controller.go`. Check read-only Enter, Text
  copy and disabled take, and block selection after merging. `options_map.go`
  delegates the focused hints to `fork_diff_hints.go`.
- Tab and the tab keys: `fork_command_projection.go` `forkNavigationPaths` gives
  `navigation.panel.*` Tab and Shift+Tab and `navigation.panel.*-tab` h and l.
  `controllers/side_window_controller.go` binds the `-tab` pair with handlers
  passed in by `controllers.go`, so h and l do nothing in the main view. Ctrl+PageUp,
  Ctrl+PageDown, `t [` and `t ]` are `navigation.tab.*` in `keymap/default_paths.go`.
  Snake's h and l are set in `controllers/snake_controller.go`, since the snake view
  is not projected, and `forkNavigationPaths` has no game.snake entry.
- `fork_diff_review_move.go` `reviewKey` gives Ctrl+PageUp and Ctrl+PageDown no
  operation, for the review's Text mode and for blame, so they reach the global tab
  command. The diff editor still pages with them (`classifyEditKey`).
  `fork_merge_keys.go` does the same in `mergeTextKey` while not editing. Tab does
  nothing in review and moves between dividers in `resizeMerge`.
- `fork_command_projection.go` (the read-only diff and the Space route): Space
  is split by the variant of the selection in a built-in comparison, where it is
  `diff.toggle-text`. Git's diff of a commit and of the working tree has no route
  for Space or x: Space has no binding there, and `discardSelectionCommandID`
  names no command, so the palette and the hints do not offer them.
  `forkShowWhileActive` hides an inactive
  discard route's description, so the palette lists only the discard that x
  runs. `forkKeylessCommand` gives `commit.discard-file-changes` no key, and
  `projectForkBinding` drops any legacy key setting for it, so a key setting
  cannot bring it back.
- `pkg/gui/types/keybindings.go`: `Binding` gains `CommandID`,
  `CommandIDFunc`, `Verb`, `VerbFunc`, `CommandPaths`, `DefaultCommand` and
  `CommandActive`.
- `keymap/default_paths.go` and `fork_command_projection.go`: Enter is the
  inspection key of every side pane (`forkInspectionPaths`,
  `forkPreferredInspector`); in Files it runs `InspectSelected`.
  `commit.create` has no default route: Files' `c` is the fork's
  `file.commit-or-continue` (`controllers/fork_file_commit_or_continue.go`,
  registered in `files_controller.go` beside upstream's commit binding).
  Files' `v` menu (`v r`, `v s`, `v b`, `v d`) is
  `controllers/fork_files_inspect_menu.go`, also registered there; its routes
  include the diff for regular files and specialized actions for conflicts and submodules.
- `controllers/menu_controller.go`: the execute binding's Space comes from
  `forkMenuExecuteKeys` (`fork_menu_execute.go`): only filtering menus (where
  Space types) or an explicit `universal.select` keep it; upstream runs the
  item on Space in every menu.
- `keymap/command_tree.go`: in a view, a local complete path hides the default
  global routes that extend it (`shadowGlobalRoutes`), so Files' `c` hides the
  global `c c` and `c p`; `CommandTree.Shadowed` stops their labels from
  falling back to the global route (`fork_command_key_labels.go`). `v d`/`v f`
  route the changed-files and full listings in Commits, Sub-commits and
  Reflog and Stash, beside Enter for the changed files. The full listing
  lists a stash entry's own tree (`canEnterFullListing` in
  `switch_to_diff_files_controller.go`).
  These routes are always default routes (`forkListingDefaultRoutes`), so an
  explicit key of another command wins through the prefix menu's explicit-leaf
  rule. An explicit legacy `goInto` is added as a separate explicit binding
  (`forkListingLegacyRoutes`) only where upstream bound it to the changed
  files: Commits, Sub-commits and Stash, never Reflog.
- `pkg/gui/keybindings.go` (replacement): bindings pass once through
  `projectForkBindings` (`fork_command_projection.go`), which assigns the
  catalogue paths. `resetKeybindings` registers fork commands, key labels and
  panel jump labels; `callKeybindingHandler` records usage through
  `callHandlerWithForkUsage` (`fork_command_usage.go`). Adds the Status-only
  `s n` binding (`repo.open-path`). `resetKeybindings` stores the bindings it registers, and
  `GetInitialKeybindingsWithCustomCommands` (the options bar each frame and
  the palette) returns them for the view current at the reset instead of
  rebuilding (`fork_binding_cache.go`). Applicability is still evaluated per
  call. `controllers.go` `resetHelpersAndControllers` clears the cache; any new
  upstream path that replaces controllers or bindings without
  `resetKeybindings` must clear it too.
- `pkg/gocui/keybinding.go` and `gui.go`: command bindings match through
  `NormalizeCommandKey` (case-insensitive letters) and are skipped while an
  editable view has focus.
- `pkg/gocui/gui.go` (field and `onKey`): `IgnoreKey` is asked about each key
  after the paste conversion and before `execKeybindings`, so it precedes
  `ReviewKey` and search keys. It is not asked while pasting. `pkg/gui/gui.go`
  sets it, with the `keyIgnore` field.
- `pkg/gui/fork_key_ignore.go` (new): the window that ignores typed keys for
  half a second after a group key with nothing applicable in the focused
  pane. `fork_command_dispatch.go` starts it from the root key's keyboard
  binding only (`forkEmptyGroupInPane`). It needs the root to be a group in
  some pane, and the focused pane's tree to have nothing applicable. Menus and
  plain single keys do not start it. `startForkCommand` has no other caller.
- `pkg/gui/context/menu_context.go` (replacement): prefix menus, labels from
  `Binding.KeyLabels()`, physical navigation keys, and `CommandActive`. The
  setters `SetBeforeAccept` and `SetBlockUnmatchedKeys` are in
  `context/fork_prefix_menu.go`. The prefix key overrides and blocked-key
  bindings in `GetKeybindings` are in `context/fork_menu_context.go`.
- `pkg/gui/menu_panel.go` and `pkg/gui/context.go`: invalidate an open prefix
  on a new menu or a focus change; `Activate` updates focus frames. The physical
  essential keys of a prefix menu are in `pkg/gui/fork_menu_panel.go`.
  `createMenu` skips the `OpensMenu` "..." suffix when the label already ends
  in "…" or "..." (`forkLabelEndsWithEllipsis`), and gives keyless items the
  free digits 1-9 (`forkAssignDigitKeys`).
- `pkg/gui/information_panel.go` (removal): upstream's Donate and Ask Question
  links are gone. The Status page (`controllers/fork_status_page.go`) links to
  donating to upstream's author.
- `pkg/gui/controllers/list_controller.go` and `pkg/tasks/tasks.go` (addition): a
  move of a list's cursor shows its item through `MoveInList`, and `NewCmdTask`
  then waits before it reads anything (`pkg/tasks/fork_settle.go`). Scenarios
  don't wait, unless `LAZYGITK_TEST_SETTLE` is set.
- `pkg/app/app.go` (replacement): the crash message links to this repository.
- `pkg/gui/command_log_panel.go` (replacement): the tips are the fork's. Check a
  new upstream tip against the fork's behaviour before taking it.
- `pkg/gui/options_map.go` and `pkg/gui/command_log_panel.go` (replacement):
  hints and tips name effective key paths through `CommandKeyLabel`; tips for
  keys with no route are dropped. `keyTip`, `commandRoute` and the options-map
  hint filters (`localFirstForkHintBindings`, `forkHintBindingInContext`) are in
  `fork_command_hints.go`. The operation-in-progress block adds the
  `operation.continue-in-progress` hint after the `g o` hint, so it renders
  first (`fork_command_hints.go`). It is left out where Files' `c`
  (`file.commit-or-continue`) shows the action itself.
- `pkg/cheatsheet/generate.go`: labels from `binding.KeyLabels()`.
- `controllers/list_controller_trait.go`: selection disabled reasons are
  `Inapplicable`, so an unusable key does nothing quietly.
- `controllers/jump_to_side_window_controller.go`: numbered pane jumps keep
  distinct identities even without keys. `focusPanelTitle` is in
  `controllers/fork_jump_to_side_window.go`.
- Hints that used to read upstream key fields now ask `CommandKeyLabel`
  (`commit_diff_actions.go`, `helpers/gpg_helper.go`). Do the same for new
  upstream hints that name a key.

- `keymap/default_paths.go`: `c n` (`commit.cherry-pick-no-commit`) follows
  `c p`, and `g v n` (`commit.revert-no-commit`) follows `g v c`.
  `fork_commit_multi_select.go` lists `commit.revert-no-commit` with
  `commit.revert`, so it is disabled while a selection set exists; `c n` is not
  listed, as `c p` is not. The cheatsheets are generated (`go generate
  ./pkg/cheatsheet/...`).

### Palette

- `controllers/options_menu_action.go` (replacement): `Call` delegates to
  `openPalette` in `controllers/fork_palette_menu.go`, which lists every pane's
  commands, merged by command ID, in pane sections ordered by key group
  (`command_palette.go`, `fork_command_palette_order.go`). Other panes'
  commands are static copies whose callbacks are never run. Selections count
  as palette uses.
- `context/menu_context.go` `GetDisplayStrings`: an inapplicable disabled
  reason is dimmed instead of struck through (all menus). `OnMenuPress` shows
  the reason for items with `MenuItem.ExplainDisabled` (palette items) even
  when an inapplicable default command would otherwise be silent. A `→`
  column sits between the key and the check mark (`forkKeyArrow` in
  `context/fork_menu_context.go`); menu row assertions in integration tests
  include it.
- `pkg/gui/popup/popup_handler.go`: `Menu`, `Confirm`, `ConfirmIf` and `Prompt`
  pass through the usage hook (`popup/fork_usage_hook.go`), so a use counts
  only when its first popup is accepted. Popups opened later by background
  workers are not tracked.
- `pkg/gui/gui_common.go`, `types/common.go`: `CommandKeyLabel`, palette
  recording and usage count reset. `gui.go` installs the hook.
- `services/custom_commands/client.go`: custom commands carry a stable
  `CommandIdentity`.

### Controllers

- `controllers/bisect_controller.go` (replacement): the menu labels take the
  commit's subject from `BisectHelper.CommitLabel`; the terms are asked for by
  `promptOldTerm` and `promptNewTerm`, which check them with
  `BisectCommands.CheckOldTerm` and `CheckTerms` and ask again on a refusal, and
  a refused start is reset, since Git has written BISECT_START by then. The
  first-bad question is `BisectHelper.FirstBadPrompt`.
- `controllers/helpers/bisect_helper.go` and `mode_helper.go`: `Reset` asks
  with `BisectHelper.EndPrompt`; the bisect mode's reset label is
  `Bisect.ResetOption`, as the bisect menu's.
- `controllers/local_commits_controller.go` (replacement): the commit log's menu
  titles and item labels are the fork's (`LogMenuTitle`, `LogShowGraph…`,
  `LogOrder…` in `fork_english.go`), where upstream has literal labels.
- `controllers/branches_controller.go` and `remote_branches_controller.go`: the
  pull request commands and menu items are disabled with their reason
  (`branchTracksRemote`, `firstDisabledReason`); the sort menus pass their
  titles to `CreateSortOrderMenu`.
- `controllers/main_view_controller.go`: `commitsOutsidePullRequestDisabledReason`
  takes the pull request's branch, which its reason names.
- `controllers/context_lines_controller.go`: `applyChange` chooses the toast by
  the context size (`contextSizeToast`): none, one, or several lines. The toast of
  leaving the whole file (`fork_context_lines.go`) uses the same function.

- `controllers/global_controller.go`: appends the fork globals: cherry-pick
  (`fork_cherry_pick.go`), continue the operation in progress
  (`fork_continue_operation.go`), fetch (`fork_fetch.go`, with the palette's Fetch all remotes)
  and usage reset. `GetKeybindings` wraps its
  list in `addFlatFilterBindings` (`fork_flat_filter_keys.go`), which adds
  `w p`, `w u`, `w m`, `w t` and `w c`; their prompts copy those of upstream's filtering
  menu (`filtering_menu_action.go`), so check them against it when merging.
  `filter.options-menu` keeps its command but has no default key.
- `controllers/files_controller.go`: adds the flat copy menu, `d w`/`d s`/`d c`
  and tree navigation. The copy menu's items (`copyMenuItems`) are in
  `controllers/fork_files_copy.go`, beside the flat bindings; `openCopyMenu`
  stays here as the seam. `repo.fetch` and `fetch` are removed (now global);
  re-apply that removal or fetch is registered twice. Conflict hints use
  `resolveKeyLabel`. The copy-selected-diff item calls
  `GetLiteralPathsDiff` (literal pathspecs) rather than upstream's `GetDiff`.
- `controllers/branches_controller.go` (replacement): wrapped in
  `addSelectedResetBindings`; merge, rebase, fast-forward, reset, rename,
  delete and new branch go through captured flows; `branch.checkout-previous`
  and `checkoutPreviousBranch` are removed; re-apply the removal.
  `checkoutByName` (`branch.checkout-by-name`) keeps upstream's prompt and
  suggestions, but its confirm delegates to `CheckoutByNameFlow`
  (`helpers/fork_checkout_by_name.go`), so upstream's `CheckoutRef` and
  `CheckoutRemoteBranch` are not reached from it.
- `controllers/remote_branches_controller.go` (replacement): delete, merge,
  rebase and new local branch go through captured flows; adds placement.
  `setAsUpstream` calls `trackRemoteBranch` (`controllers/branch_upstream_flow.go`),
  so upstream's `SetUpstreamMessage` and `Branch.SetUpstream` are not reached
  from it.
- Branch deletion: `helpers/captured_branch_delete.go` (flow and menu),
  `helpers/captured_branch_delete_text.go` (menu, prompt and reason text),
  `helpers/captured_branch_delete_execution.go` (execution and stale-lease
  messages) and `helpers/fork_branch_reservation.go` (reservation reasons). They
  call `git_commands/branch_action_delete_*.go`, which holds the local
  unreachable-commit count and the remote lease. Strings are in
  `fork_english.go`. The upstream `DeleteBranchTitle`,
  `ForceDeleteBranchTitle` and remote prompt strings in `english.go` are no
  longer used by these flows and are left in place.
- `controllers/basic_commits_controller.go`: appends placement, rebase onto
  commit, combine, historical diffs, reset modes and flat copy bindings.
- `controllers/local_commits_controller.go` (replacement): paste is the
  reviewed cherry-pick of the selection (`fork_cherry_pick.go`);
  squash, fixup, set fixup message, create fixup commit and squash fixup commits are
  removed with their handlers (`g c` and `a` replace them), and stay removed;
  `GetKeybindings` appends the commit scope filters
  (`fork_commit_scope_filters.go`). Space's selection toggle and `t c`, which
  clears the selection (`fork_commit_multi_select.go`), are appended by
  `basic_commits_controller.go`, so Commits, Sub-commits and Reflog share them.
- `context/local_commits_context.go`, `sub_commits_context.go`,
  `reflog_commits_context.go`: each embeds the multi-select set
  (`forkCommitSet`, whose zero value is an empty set); `fork_commit_multi_select.go`
  in context overrides the cursor methods that end a range, `GetSelectedItems`,
  focus and render, passing the view model's own list. Sub-commits and Reflog
  also override focus and render to sync the set, and Reflog's `ClearFilter`
  ends a run first (`FilteredListViewModel` moves the cursor itself; its other
  internal `SetSelection` calls bypass the overrides).
- `helpers/refresh_helper.go` checks the set after the Commits, Sub-commits
  and Reflog refreshes (`fork_commit_set_refresh.go`);
  `helpers/sub_commits_helper.go` clears a Sub-commits set when another ref's
  commits open.
  `GetSelectedRefRangeForDiffFiles` and `RefForAdjustingLineNumberInDiff`
  use the cursor commit while a set exists. New upstream `ListCursor` entry
  points that cancel a range need an override there. The set is never pruned
  for absence (a filter or the commit limit hides members without removing
  them), and the sync sets the Commits subtitle. The commands' hashes come
  from `SelectedCommitHashes`, through `forkSelectionHashes` in
  `controllers/fork_commit_multi_select.go`; `GetSelectedItems` still lists only
  the loaded commits.
- Branches, Remote branches and Tags hold a set of full ref names
  (`context/fork_ref_multi_select.go`: `refSet`, embedded with the filtered list
  in `refListViewModel`, which `newRefListViewModel` builds). The three contexts
  embed it, and their cursor overrides, `GetSelectedItems`, focus, render and
  `afterViewportRefresh` (`syncRefSet`, which draws the line blocks and the
  subtitle, and keeps a Shift run on its own refs after a refresh) follow the commit sets. Their controllers' `GetKeybindings` wrap
  their list bindings with `refListBindings` (`controllers/fork_ref_multi_select.go`):
  the guard of the commands on the selected ref (`refSelectionScoped`), Space and
  `t c`, and `w a` and `w d` (`controllers/fork_ref_scope_commits.go`, which
  build the scope of full ref names). `quit_actions.go` calls the `forkRefSelection*`
  Escape steps beside the commit ones; `branch_sync_bindings.go` refuses the sync
  commands while the focused list holds a set (`refSetHeldByFocus`).
  `helpers/refresh_helper.go` calls `PruneRefSet` after each list's model write,
  and `remotes_controller.go` switches the remote through
  `RemoteBranchesContext.SetRemote`, which clears the set of another remote. The
  name columns of the blocks are `BranchNameColumn`, `RemoteBranchNameColumn` and
  `TagNameColumn` (`presentation`). Ref scopes: `filtering.CommitScope.Refs`,
  `GetCommitsOptions.ScopeRefs`, captured by `refresh_helper.go`, resolved on each
  load by `git_commands/fork_commit_scope.go` (`resolveCommitScopeRefs`, one
  `cat-file --batch-check` with `^{commit}` inputs, which peels annotated tags and
  leaves out missing refs). `fork_commit_status.go` lists all refs for such a
  scope. Keys: `keymap/default_paths.go` (`selection.ref.toggle`,
  `selection.ref.clear`). Texts: `i18n/fork_english.go` (`CommitScopeSelectRefs`,
  `ShowingRefAncestorsOne` and its siblings, `RefCount*`).
- History rewrites never read rows (replacement). Upstream indexes
  `Model().Commits`, takes the next row as the parent (`getBaseHashOrRoot`) and
  the first as HEAD (`models.IsHeadCommit`), which is wrong when the list shows
  every branch or a filter. `controllers/fork_history_target.go`
  (`captureHistoryTarget`) resolves the selected hashes with
  `git_commands/fork_history_targets.go` (`ResolveHistoryTargets`), which returns
  a short list, the targets and then their base, so the upstream functions that
  use `commits[idx+1]` are right without changes; `verify` runs just before each
  write. Callers: drop, amend, reword (`fork_reword_target.go`), author edits, the
  `g i` menu, `commits_files_controller.go` `discard`. In
  `rebase.go`, `GenericAmend` compares with HEAD's hash and
  `DiscardOldFileChanges` asks `IsFirstCommit`. Give a new upstream
  caller of these functions a captured target, never a row index.
- Other facts that upstream reads from the rows (replacements). Check new upstream
  code that scans `Model().Commits` or a status the same way:
  - `git_commands/commit_loader.go` `GetCommits`: when the list can hold other
    branches, `fork_commit_status.go` computes merged and unpushed over every ref.
    Upstream marks other branches' commits as merged.
  - `basic_commits_controller.go` `selectCommitsOfCurrentBranch`:
    `fork_select_branch_commits.go`, with `CurrentBranchCommits` and
    `CommitsOfBranchFrom`.
  - `files_controller.go` `isResolvingConflicts` (`fork_files_conflicts.go`) and
    `merge_and_rebase_helper.go` `hasExecTodos`: `helpers/fork_operation_todos.go`
    reads the operation's todo list from Git.
  - `context/local_commits_context.go` `pullRequestBranchAt` is replaced by
    `pullRequestLinks`, which follows parent links, not row order.
  - `helpers/branch_stack.go`: the stack comes from `InspectBranchStack`
    (`fork_branch_stack.go`). No default key reaches its callers.
  - `helpers/fixup_helper.go`: `FindBaseCommit` only finds, among
    `UnmergedHeadCommits` (`git_commands/fork_fixup_find.go`), and
    `controllers/fork_fixup_find.go` shows the commit. It stages nothing.
- `g c` in a paused rebase: `controllers/fork_combine_todos.go` (entered from
  `beginCombineSelected`), `git_commands/fork_combine_todos.go` and
  `utils/fork_combine_todos.go`. The message is kept in a commit made with
  `git commit-tree`, which replaces the oldest todo's commit, so no `exec` line is
  needed. The edit passes `rebase.missingCommitsCheck=ignore`, because the
  replaced hash looks like a dropped commit.
- `git_commands/rebase.go` `MoveTodos` (replacement): moves blocks, a commit with
  the `fixup` and `squash` todos after it, through `utils.MoveTodoBlocksInFile`,
  and its offset counts blocks. In `local_commits_controller.go`, `move`,
  `canMoveUp`, `canMoveDown`, `drop` and the drag use the same blocks
  (`fork_todo_blocks.go`), and `move` finds the moved rows by identity after the
  refresh.
- `pkg/gui/keybindings.go` `outsideFilterMode` (replacement): asks through
  `fork_filter_guard.go` to remove the filter, and then runs the command
  (`ModeHelper.ClearFilteringThen`). Upstream only leaves the filter. The guard is
  removed from edit, pick, cherry-pick, mark base, and the branches' rebase and
  merge, which act on captured hashes and refs; do not re-apply it there.
- Focus stays where an action starts. Upstream pushes another pane's context
  after a success; the fork removes that push in `remotes_controller.go`
  (`fetchAndCheckoutReviewed`). The captured checkout and branch
  creation flows do not push either. Do not re-apply these pushes.
- `helpers/refresh_helper.go` `refreshCommitsWithLimit`: reads HEAD's commit into
  `Model.HeadCommitHash`, and `SelectHeadCommit` selects that hash instead of the
  first row, which can be another branch's commit.
- `controllers/commits_files_controller.go` `GetOnRenderToMain`: an empty list
  renders "No changed files", where upstream leaves the previous diff on screen.
- `controllers/local_commits_controller.go` `selectRebaseResultCommit`, which
  drop calls before it rewrites, calls
  `SetSelectionAfterRewrite` instead of `SetSelection`. The override would add a
  Shift run to the set first, and the rewrite would then leave those commits
  unreachable. Upstream's use of `SetSelection` there is otherwise unchanged.
- `controllers/local_commits_controller.go` (replacement): `g i` opens the menu
  in `controllers/fork_interactive_rebase_menu.go` instead of starting a rebase.
  That file holds `quickStartInteractiveRebase`, and `startEditRebase`, which is
  the half of upstream's `edit` that starts a rebase; apply upstream changes to
  either there. `edit` keeps only the todo path. `commit.edit`,
  `commit.move-up` and `commit.move-down` check
  `startInteractiveRebaseFirstReason` first, and `handleCommitDragPress` falls
  through outside a rebase. `canFindCommitForQuickStart` is removed, because the
  menu item carries its reason. The overrides of `EditCommit`,
  `EditCommitTooltip`, `QuickStartInteractiveRebaseTooltip` and
  `CannotQuickStartInteractiveRebase` are in `i18n/fork_english.go`. The counts
  come from `CountCommitsAbove` (`git_commands/fork_rebase_replay_count.go`).
- `controllers/local_commits_controller.go` `move`, which the keys and the
  drag release both call, calls `ForgetRewrittenCommits` before it rewrites the
  block. A drag whose cursor moves mid-drag ends its run into the set first, so
  the moved commits leave the set there and are selected again as the run.
- `controllers/local_commits_controller.go`, `basic_commits_controller.go` and
  `bisect_controller.go`: `GetKeybindings` returns through
  `guardCommitSelectionBindings`, which disables the commands in
  `commitSelectionScoped` while Commits holds a set. Add new upstream Commits
  commands that use the selected commit to that list. `handleCommitDragPress`
  falls through while a set exists. `pkg/gui/global_handlers.go`
  `getCopySelectedSideContextItemToClipboardDisabledReason` disables `y i`
  then.
- Escape asks before it closes a comparison or a merge review
  (`controllers/fork_leave_confirm.go`). `quit_actions.go`
  `Escape` and `main_view_controller.go` `escape` call it, and
  A mode's `Reset` doesn't ask, as the reset button uses it.
- `controllers/quit_actions.go`: `Escape`, `EscapeEnabled` and
  `EscapeDescription` first try the Commits steps (filter, then selection;
  `forkCommitSelectionEscape`).
- `controllers/branches_controller.go`, `remote_branches_controller.go` and
  `tags_controller.go`: `GetKeybindings` adds `w b`
  (`fork_branch_scope_filter.go`, `fork_ref_scope_filter.go`).
- `controllers/tags_controller.go`: `GetKeybindings` adds the captured-ref
  placement binding `branch.place-at-selected-commit` (`branchPlacementBinding`
  in `branch_placement_refs.go`, the same hook Branches and Remote branches
  use). `ResolveBranchActionCommit` peels an annotated tag to its commit. If
  upstream adds its own binding with that command ID, keep one.
- `controllers/tags_controller.go`: the `tag.delete-menu` handler is the seam
  `forkDelete` (`fork_tag_delete.go`), which counts the unreachable commits in the
  background and then opens the menu. The upstream `delete`, `remoteDelete`,
  `localAndRemoteDelete`, `confirmRemoteDelete` and `deleteTagsTitle` are removed.
  `localDelete` and `refreshAfterLocalDelete` stay and are used by the fork flow.
  Texts are the `TagDelete…` strings in `fork_english.go`. The upstream
  `DeleteTagTitle`, `DeleteTagsTitle`, `SelectRemoteTag…`, `DeleteRemoteTag…Prompt`,
  `DeleteLocalAndRemoteTag…Prompt` and `RemoteTag…DeletedMessage` strings in
  `english.go` are no longer used and are left in place.
- `controllers/branches_controller.go`, `remote_branches_controller.go`,
  `tags_controller.go`, `reflog_commits_controller.go` and
  `sub_commits_controller.go`: `GetKeybindings` adds `w v` show in Commits
  (`fork_show_in_commits.go`, `helpers/fork_show_in_commits.go`); Reflog and
  Sub-commits gain a `GetKeybindings` for it. If upstream adds its own
  `GetKeybindings` there, keep the binding in it.
- `controllers/local_commits_controller.go`: `GetKeybindings` appends `#`
  go to a branch, tag or commit (`goToRefBinding` in `fork_go_to_ref.go`), which
  classifies the input with `ClassifyCheckoutByName` and shows the commit through
  `w v`'s path. Its suggestions are in `helpers/fork_go_to_ref_suggestions.go`.
- `controllers/commits_files_controller.go`: tree navigation, flat copy and
  historical diffs. The copy menu's items (`copyMenuItems`) are in
  `controllers/fork_commit_files_copy.go`, shared with the flat bindings;
  `openCopyMenu` stays here as the seam.
  `copyDiffToClipboard` calls `ShowLiteralFileDiffCmdObj` (literal pathspecs)
  rather than upstream's `ShowFileDiffCmdObj`.
- `controllers/fork_remote_picker.go` replaces remote name prompts in branch
  push and advanced pull, plus the pull request target in `branches_controller.go`,
  tag push in `tags_controller.go` and tag deletion in `fork_tag_delete.go`.
  Preserve the return to the push menu before execution. Tag deletion has no
  confirmation after the remote choice.
- `controllers/fork_submodule_push.go` and
  `git_commands/fork_submodule_push.go` guard every branch push against
  unpublished submodule commits. The branch push flow calls the inspection in
  `prepareOptions`, before it prepares any plan, so keep every route going
  through there. `BranchPushCommand` always passes
  `--recurse-submodules=check`. This relies on upstream's `SyncController`
  push (`HandlePush`) staying unbound: a merge that reaches it again bypasses
  the guard.
- `controllers/fork_submodule_update.go` holds `g u s` (Submodules and Files)
  and the `x` menu of a submodule in Files, over
  `git_commands/fork_submodule_sync.go`. It replaces upstream's `update` in
  `submodules_controller.go`, and in `files_controller.go` the forced
  "stash and update" menu and `ResetSubmodule`; `SubmoduleCommands.Reset` and
  `Update` are removed from `git_commands/submodule.go`. `canRemove` ends by calling
  `submoduleDiscardDisabledReason`, and `GetKeybindings` appends
  `submoduleUpdateBinding`. The bulk update and deinit items refresh Files.
  Upstream changes to the removed paths need to be carried over by hand.
- `controllers/fork_nuke_working_tree.go` is "Nuke working tree", over
  `git_commands/fork_submodule_discard.go`, which also serves the `x` menu of a
  submodule. `controllers/workspace_reset_controller.go` calls it in place of
  upstream's confirmation and `WorkingTree.ResetAndClean`. `ResetAndClean` is
  removed from `git_commands/working_tree.go`, and `ResetSubmodules` and
  `UpdateAll` from `git_commands/submodule.go`. `i18n/fork_english.go` changes
  the values of `AndResetSubmodules` and `NukeDescription`. Upstream changes to
  the removed code need to be carried over by hand.
- `controllers/helpers/fork_submodule_reset.go` asks what a hard reset does with
  submodules that have changes, and runs it; the nuke shares its stash, update
  and warnings. It reads them with `InspectSubmoduleReset`
  (`git_commands/fork_submodule_discard.go`). Its callers are
  `helpers/captured_reset.go` (`presentHard`, `execute`) and
  `controllers/fork_hard_reset_to_head.go`, which
  `workspace_reset_controller.go` calls in place of upstream's confirmation and
  `WorkingTree.ResetHard` (now unused). It only delegates to
  `helpers.ResetCurrentToHeadHard`. With submodules, a hard reset runs with
  `--no-recurse-submodules`, also in `BranchActionResetCommand`: a new hard
  reset that the user asks for must do the same and go through this.
  `HardResetIgnoredRisks` leaves out a repository's folder where the target has
  a submodule.
- `controllers/helpers/fork_submodule_follow.go` updates the submodules after
  an operation that moves the checkout, over `CaptureSubmodules` and
  `FollowSubmodules` in `git_commands/fork_submodule_sync.go`. Each site calls
  `CaptureSubmodules` on its worker just before the Git command, `Follow` after
  it and before the refresh, and `Report` after the refresh:
  - `helpers/named_checkout.go`: `apply`;
  - `helpers/fork_flat_checkout.go`: `applyRemoteBranchCheckout` and
    `checkoutCapturedDetached`;
  - `helpers/captured_branch_create.go`: `execute`;
  - `controllers/branches_controller.go`: `forceCheckout`, which the fork moves
    onto a worker;
  - `controllers/branch_sync_fast_forward_flow.go`: `executeCurrent`. The
    failures join the alert for skipped branches, because a second alert would
    be dropped;
  - `controllers/branch_sync_integration_exec.go`:
    `runReviewedIntegrationReporting`, which the stack update also uses;
  - `helpers/captured_merge_execution.go` and
    `helpers/captured_rebase_execution.go`, not after their aborts;
  - `controllers/selected_commit_rebase_actions.go`: `apply` and `runTerminal`;
  - `helpers/fork_submodule_reset.go`: `ResetWithSubmodules`, for hard resets;
  - `helpers/fork_move_commits.go`: once, when the whole move has finished, and
    not after a stop.

  Upstream's `RefsHelper.CheckoutRef` does not follow: the fork's `s c` handlers
  (`gui/fork_selected_checkout.go`) replace every route to it. A merge that adds
  or reconnects a way to check out, fast-forward, hard reset, merge or rebase
  must decide whether it follows. `RunWithWaitingStatus` (`types/common.go`,
  `gui_common.go`) shows the update's status on the worker that already runs.
- Credential prompts work while an operation blocks input:
  `helpers/credentials_helper.go` lets input through from the prompt's creation
  to its answer, with `LetBlockedInputThrough` and
  `EndLettingBlockedInputThrough` in `pkg/gocui/gui.go`, which also splits
  `queueReplay` from `EndBlockingEvents`. Keep both when upstream changes
  either file.
- `controllers/fork_auth_retry.go` wraps foreground single-remote fetches
  in `fork_fetch.go` and `remotes_controller.go`, plus the transport steps
  in the branch push, update and current pull flows. Keep the retry inside
  the worker and rebuild commands from the original plans. Keep integration,
  background fetch and batch execution outside it. The check in
  `git_commands/fork_auth_retry.go` relies on Git's English HTTP discovery
  diagnostic and on the command runner preserving stderr or PTY output. It
  matches the diagnostic at the end of the output once escape sequences, white
  space and control characters are removed (`terminalText`), since a terminal
  redraws and wraps it. Its skipped-retry reasons are `ForkAuthRetry*` in
  `fork_english.go`, and `retryOAuth` logs them.
- `controllers/sync_controller.go` (replacement): push and pull act on the
  captured focused branch through the branch-sync flows. In Commits that is
  the branch at the selected commit, with a menu when several are there
  (`branch_sync_commit_tip.go`).
- `controllers/main_view_controller.go`, `diff_command_identity.go`
  (replacement): the command identity of `x`, which is `diff.working-file.take`
  over a working file's built-in comparison. It is not offered over Git's diff of the working
  tree, which has no line actions (see "Removed, and to stay removed on merge").
- `controllers/stash_controller.go`: a new branch from a stash uses the
  entry's hash, not its shifting index. Apply and pop read the stash's staged
  changes on a worker before they ask (`confirmStashChange`, `controllers/fork_stash.go`),
  and drop words its question for one or several stashes (`stashDropQuestion`).
- `controllers/files_controller.go` (`createStashMenu`, the `g s s` binding): the
  items and `g s s` are disabled with their reason when there is nothing of their
  kind to stash (`stashUnavailableReason`, `controllers/fork_stash.go`), so their
  upstream checks before stashing are gone.
- `controllers/prompt_controller.go`, `helpers/confirmation_helper.go`,
  `context/confirmation_context.go`, `types/common.go`: the optional
  `HandleTab` prompt hook used by `s n`. Keep the pass-throughs when upstream
  changes prompt options. The `s n` hook returns handled at once and does its
  directory reads on a worker (`helpers/fork_open_repo_path.go`); when the
  result arrives, focus moves to the suggestions if nothing completed, as the
  prompt's own fallback does. Keep that in mind if the hook contract changes.
- `controllers.go`, `controllers/prompt_controller.go`,
  `controllers/suggestions_controller.go`: Down in the prompt
  (`prompt.down-to-suggestions`) focuses the suggestions without running
  `HandleTab`. Up on the first suggestion (`suggestion.up-to-prompt`) returns
  to the prompt; elsewhere it calls the list controller's `HandlePrevLine`.
  For that, Suggestions gets its list controller explicitly, as the menu
  does, attached *before* `SuggestionsController` so the latter's bindings
  win, and it is skipped in the final `AllList()` loop. When upstream changes
  how list controllers are attached, keep that order.
- Default checkout routes: `projectForkBinding`, for a binding the user has
  not set explicitly, replaces the handlers of `branch.checkout`,
  `remote-branch.checkout`, `tag.checkout` and `commit.checkout-menu` with
  `forkSelectedCheckoutHandler` (`pkg/gui/fork_selected_checkout.go`), which
  calls the flat checkouts in `helpers/fork_flat_checkout.go`. `s d`
  (`commit.checkout-detached`) attaches through `fork_checkout_detached.go` and
  `RefCommitCopyController`. `CheckoutPreviousFlat`, which "Checkout by name"
  runs for `-`, reads the
  previous checkout from HEAD's reflog (`git_commands/fork_previous_checkout.go`,
  `ClassifyPreviousCheckout`), not from `@{-1}`, which is ambiguous when a
  branch and a tag share a name. The palette's "Checkout by name"
  (`branch.checkout-by-name`) runs `CheckoutByNameFlow`, which dispatches to
  the same flat checkouts (`branches_controller.go`, `helpers/fork_checkout_by_name.go`,
  classifier `git_commands/fork_checkout_by_name.go`).
- Upstream checkout handlers, by status. Each one that uses `CheckoutRef`
  runs plain `git checkout` and offers an autostash, so fork defaults must not
  reach it:
  - Explicit legacy only. A key the user binds to the command keeps the
    upstream handler, since the replacement above skips explicit bindings:
    `BranchesController.checkoutBranch` (`branch.checkout`, `CheckoutRef`),
    `TagsController.checkout` (`tag.checkout`, `CheckoutRef`),
    `RemoteBranchesController.checkoutBranch` (`remote-branch.checkout`,
    `CheckoutRemoteBranch`, which shows upstream's new-or-detached menu and
    then calls `CheckoutRef`), and `BasicCommitsController.checkout`
    (`commit.checkout-menu`, `CreateCheckoutMenu`, which lists `CheckoutRef`
    actions).
  - Unused. `CheckoutPreviousRef` has no callers and is marked `// Fork:
    unreachable`; do not reconnect it. `CreateSelectedRefCheckoutMenu` and
    its tests (`helpers/selected_ref_checkout.go`, `selected_ref_checkout_test.go`)
    were removed: no production code called them, and their tests covered the
    unused menu rather than the default handlers.
- In Status, `s` is for repositories: the global `repo.switch-menu` binding in
  `keybindings.go` gets no path (Status's own binding keeps `s r`),
  `repo.open-path` is a Status binding.
- `controllers/switch_to_focused_main_view_controller.go`: `WithInspect` makes
  Files' `v` inspect, and adds the focus-only `navigation.focus-main` (`0`).
- `controllers/switch_to_sub_commits_controller.go`: `WithoutDoubleClick`, so
  Worktrees can show commits on Enter while its double-click still switches.
  A context accepts only one double-click handler; a second one panics.
- `controllers/switch_to_diff_files_controller.go`: adds
  `navigation.open-tree-files` (the full listing of a commit's files) beside
  `navigation.open-diff-files`; both enter through `enterListing`, which sets
  the listing mode after `ReInit` and, for the full listing, collapses its
  folders once the tree is built. `WithoutDoubleClick` makes it a key-only
  route that also gives up the focused main-view diff source, because Reflog's
  own controller owns both.
- `pkg/gui/controllers.go`: attaches the fork controllers: Files inspection,
  Worktrees commits, `RefCommitCopyController` for Branches, Remote
  branches and Tags, and a key-only `SwitchToDiffFilesController` for Reflog
  (upstream gives Reflog no changed-files route; its double-click keeps
  entering Sub-commits).

- `controllers/files_controller.go` `handleAmendCommitPress` is a call to
  `amendHead` (`fork_amend.go`), which is where the amend question, its refusals
  and the conflict menu are. Its binding has `GetDisabledReason`
  (`amendDisabledReason`). Upstream's question (`SureToAmend`) and its
  confirmation are not shown; the question is `AmendHeadPrompt`.
- `controllers/files_controller.go` `ignoreOrExcludeFile` and `ignore`/`exclude`
  take an `ignoreRule` (`fork_ignore_prompt.go`); the question for a tracked
  file comes from `trackedIgnorePrompt`, which asks Git through
  `AnyPathInHead` (`git_commands/fork_ignore.go`). `ignoreFilteredFolder`
  (`fork_glob_filter.go`) takes the rule too.
- `controllers/files_controller.go` `isResolvingConflicts` is replaced by
  `conflictedOperationRow` (`fork_files_conflicts.go`), which returns the row.
- `controllers/files_controller.go` `toggleStaged` says why a submodule can't
  be staged through `nothingToStageForSubmoduleError`; the unstaged discard
  item has two disabled reasons (`remove`).
- `controllers/local_commits_controller.go` `amendTo` passes a `CommitPurpose`
  naming the commit to `WithEnsureCommittableFiles`. Its own confirmation
  is upstream's, and still says "this commit".
- `helpers/working_tree_helper.go` `WithEnsureCommittableFiles` takes a
  `CommitPurpose` (`helpers/fork_commit_purpose.go`), which every caller
  passes, and `promptToStageAllAndRetry` asks with it. The commit failure
  is named by its action, which `WithGpgHandling` and
  `WithGpgHandlingAndSelectHeadCommit` take as `failedAction`; `amend_helper.go`
  and `fork_reword_target.go` pass theirs.
- `helpers/merge_and_rebase_helper.go` `PromptToContinueRebase` formats the
  unstaged-files question with the operation's name.

- `controllers/remotes_controller.go`: `edit` (F2) calls `editRemoteMenu`
  (`controllers/fork_edit_remote.go`), which replaces upstream's prompts for the
  name and then the URL. Upstream's `EditRemoteName` and `EditRemoteUrl` texts
  are no longer shown; carry upstream changes to that flow over by hand.
- `controllers/submodules_controller.go`: `editURL` (F2) calls
  `editSubmoduleURLMenu` (`controllers/fork_edit_submodule_url.go`), which
  replaces upstream's URL prompt. Its "Everyone, in .gitmodules" item is that
  prompt's change, `UpdateUrl`. `GetOnRenderToMain` adds the line "This clone
  uses" through `submoduleCloneURLLine`, which reads the configuration quietly.
  The bulk menu (`openBulkActionsMenu`) asks before "Deinitialize all", and its
  progress texts are the fork's; `remove` words its title and question from the
  fork's texts.

- `controllers/files_controller.go`: `ignoreOrExcludeMenu` appends
  `stopTrackingMenuItem` (`fork_stop_tracking.go`), after ignore and exclude.
  Upstream's title of that menu, "Ignore or exclude file", is kept.
- `controllers/global_controller.go`: adds `forkCherryPickNoCommitBinding`
  beside `forkCherryPickBinding`.
- `controllers/local_commits_controller.go`: adds `revertWithoutCommitBinding`
  after the revert binding (`fork_no_commit.go`).
- `controllers/fork_cherry_pick.go`: the c p flow takes a `noCommit` mode, which
  changes the title and review, the plan and the run (`runWithoutCommit`). The
  clearing of the picked selection is `clearCommitSelectionIfUnchanged`, which
  g v n also uses.

### Difftool launches

Every difftool launch goes through `helpers/fork_external_tool.go`
(`ExternalToolHelper.WithExternalTool`), which asks for a tool when none is
configured (`docs-master/fork/Design.md`, "Tools are never guessed"). A new
difftool launch must use it: build the command, then run it from the `launch`
callback after `apply` has set the tool on it (`--tool=<name>`, on every
launch). Pass a `cancel` that releases anything the caller holds, since it runs
whenever nothing launches. The integration points are:

- `controllers/basic_commits_controller.go` `openDiffTool`: a commit against
  its parent or a range.
- `controllers/commits_files_controller.go` `openDiffTool`: a commit's file or
  directory, launched with `OpenLiteralDiffToolCmdObj` (literal pathspecs).
- `controllers/files_controller.go` `openDiffTool`: a Files entry, launched with
  `OpenLiteralDiffToolCmdObj` (literal pathspecs).
- `controllers/working_file_diff_actions.go` `diffWorkingFileWithStaged`: the
  index against the working file, launched with `OpenLiteralDiffToolCmdObj`
  (literal pathspecs).
- `controllers/historical_diff_actions.go` `runHistoricalRevisionDiff`: the
  revision and directory diffs from commits and Files.
- `controllers/historical_diff_actions.go` `runPreparedHistoricalFileDiff`: the
  temporary historical copy of a file, closed exactly once after the tool exits
  or when nothing launches.
- `controllers/historical_commit_comparison.go` `prompt`: the typed-input
  comparison, keeping its generation-guarded refresh.
- `helpers/diff_helper.go` `OpenDiffToolForRef`: branches, remote branches and
  tags.

These run on the UI thread, where menus open. The merge tool has its own
launch, described under "Merge tool" below.

### Merge tool

- `helpers/working_tree_helper.go` `OpenMergeTool` (replacement): upstream ran
  `git mergetool` with no paths, which guesses a tool. It now takes the paths
  and launches through `WithExternalTool(ExternalToolMerge, ...)`, then
  `runMergeTool` (`helpers/fork_merge_tool.go`), which refreshes Files whether
  the tool succeeds or fails; upstream `RunSubprocessAndRefresh` skips the
  refresh on failure. The helper takes the `ExternalToolHelper` as a
  constructor argument, wired in `pkg/gui/controllers.go`; a test fixture that
  builds the helper passes nil, which is safe as long as it does not launch.
- `controllers/fork_merge_tool.go`: the `conflict.open-merge-tool-selected`
  binding for Files (flattened selection, conflicted files only, disabled as
  inapplicable with none). `controllers/files_controller.go` appends it to
  `GetKeybindings`.
- `keymap/default_paths.go`: `e m` routes to that command.

### Resolving conflicted files

- `controllers/fork_conflict_menu.go` is the menu that `x` (and Enter, Space and
  `v r` on a conflict without markers) opens on conflicted files. Its items take
  a side, delete the file where a side has none, or open the merge editor for
  one text conflict. `controllers/files_controller.go` routes `remove()` to it
  when only conflicted files are selected (`filesToResolve`), and its `x`
  binding carries `CommandIDFunc`, `VerbFunc` and `DescriptionFunc`. The Discard
  prompt for a mixed selection is in `controllers/fork_discard_prompt.go`, which
  counts conflicted files separately. `controllers/file_command_identity.go`
  gives the command ID and verb for the dialog that Space opens on a conflict.
- `mergegit/conflict_sides.go` names each side of a conflict in the operation
  in progress, and identifies a side in each file by comparing its blob with the
  stage blobs. `mergegit/mergegit.go` uses it for the four-version editor: its
  `liveVersions` replaces the old per-stage lookup, and `Version` carries the
  subject of a commit.
- `git_commands/fork_conflict_sides.go` takes a side with `git checkout --ours`
  or `--theirs`, stages with `git add` and removes with `git rm`, all on literal
  paths. `git_command_builder.go` adds `runGitCmdWithArgsOnPaths` beside
  `runGitCmdOnPaths`.
- `i18n/fork_english.go` holds the menu, prompt and Discard texts. The texts of
  the menu depend on the conflict state, so keep the labels in the function
  `conflictTakeLabel` and the prompts in `conflictEditedPrompt` in step with them.
- Removed, and to stay removed on merge: the `conflict.options-menu` command
  (`g h c`, `openMergeConflictMenu`; the key field `Files.OpenMergeOptions` stays
  unused, as `Undo` does), `CreateMergeConflictMenu`, the
  keep/delete menu, `conflict.file.take-both`, the merge-file helpers
  (`MergeFileForFiles`, `MergeFileForObjectIDs`, `ShowFileAtStage`,
  `ObjectIDAtStage`), and the command-log tip that named `g h c`. A merge that
  brings any of them back should take them out again.
- Removed, and to stay removed on merge: the merge marker picker, which upstream
  opened for live conflicts when `git.useLegacyConflictResolver` was true. That
  is `controllers/merge_conflicts_controller.go`, `controllers/helpers/merge_conflicts_helper.go`,
  `context/merge_conflicts_context.go` and the `mergeConflicts` view and main
  pair (`views.go`, `main_panels.go`, `gui_common.go`, `types/views.go`,
  `types/rendering.go`), the `MERGE_CONFLICTS` refresh scope and context key,
  the `pkg/gui/mergeconflicts` rendering, state and line-type code (its
  `FileHasConflictMarkers` stays, for auto-staging), the commands
  `conflict.pick-hunk`, `conflict.pick-both-hunks`, `conflict.undo`,
  `navigation.conflict.next` and `navigation.conflict.previous` with their keys
  (Space and `g h p` and `g h b` in the picker, `]` and `[`, `t n c` and `t p c`),
  the picker's `e m` binding, and the `UseLegacyConflictResolver` setting. The
  fields `Main.PickBothHunks` and `Universal.Undo` stay
  unused. An unknown key in the config file is ignored, so an old
  `useLegacyConflictResolver` line does not stop startup. A merge that brings
  any of them back should take them out again.

### Four-version merge workspace

- `controllers/fork_files_inspect.go` and `controllers/files_controller.go`
  route Enter and `v r` on inline conflicts through the same decision.
  Keep non-textual resolution dialogs intact.
- `controllers/fork_review_merge.go` supplies the workspace entry and
  two-parent checks. `basic_commits_controller.go`, `commits_files_controller.go`,
  `fork_commit_multi_select.go` and `keymap/default_paths.go` add `d m`
  beside the existing comparisons. Recheck selection guards in all commit lists.
- Keep `forkMerge` in `pkg/config/user_config_validation.go` in the same
  position as in the main context list.
- Register `MergeWorkspace` as a main context in `context/context.go`,
  `context/setup.go`, `types/views.go`, `views.go` and `main_panels.go`.
  Keep focused merge buffers safe from background renders and side clicks
  (`gui.go`). The preview uses the same view and cursor in `layout.go`.
  `switch_to_focused_main_view_controller.go` routes focus to the preview.
  Preserve the merge exception alongside blame in `screen_mode_actions.go`.
- `fork_merge_workspace.go`, `fork_merge_colors.go` and `fork_merge_keys.go`
  own selection, syntax colours, menus and input. Keep the mouse registration
  in `keybindings.go`, paste routing in `fork_diff_editor.go`, hints in
  `options_map.go` and early ReviewKey dispatch in gocui. Apply InitialIndex
  from `types/common.go` inside `menu_panel.go` when the menu opens.
  Keep `PromptForWidth` and `SideTooltipWidth` in sync with `context/menu_context.go`.
  In `helpers/confirmation_helper.go` refit the Final and category prompts
  on resize. Both use `presentation.MergePromptRow` to fit the parent subject.
  Place the tooltip beside the layout list for `fork_merge_diagram.go`.
  Other menus keep their tooltip below the list.
- Historical merge listings reuse Commit files. Keep the comparison state
  in `context/fork_revision_comparison.go`, and the refresh guard in
  `helpers/refresh_helper.go`. Recheck the status field in `models/commit_file.go`
  and `presentation/files.go`, the preview and action gates in
  `controllers/fork_revision_comparison.go`, Enter in `commits_files_controller.go`
  and the `w s` category filter alongside the `w g` glob.
  `NewCommitFilesContext` sets the list's non-model items to the rows above a
  merge review's files (`context/fork_merge_review_rows.go`), and the Files view
  re-renders on a width change for them. Both are left out of other listings.
  Keep category predicates and layout choices in `context/fork_merge_filter.go`.
  Check the category when reusing a cached preview of the same file.
  Preserve confirmed glob ordering in `controllers/fork_glob_filter.go`
  and all three Escape paths in `controllers/quit_actions.go`. Keep parent
  comparisons in `mergegit.ListFiles` consistent with the file status.
- `pkg/gui/mergegit` reads stages directly and verifies commit identities
  by blob. Historical review fixes both parents and the base, reads only
  the requested file on direct entry and uses Git's remerge diff for the
  reconstructed filter. Save checks Work and index contents before replacing
  the regular file. The editor makes no staging or continuation calls.
- In `mergeview/render.go` and `viewport.go`, panes in the same horizontal
  strip share a wrapped row origin. Keep rendering bounded to nearby rows
  and keep divider hits aligned with their line junctions. Of a wrapped line
  only the fragments on the screen are drawn (`wrapped`).
- A file is loaded and aligned on a worker, for the preview and for focusing it
  (`openMergeFile`). A keystroke in Final aligns again, but only matches the
  lines that changed (`mergeview/model_align.go`). The syntax colours of the four
  versions come from a `highlightPass`, which `Gui.setMerge` ends for the merge
  that is left. So `main_panels.go` calls `setMerge(nil)`, not `gui.merge = nil`.
- `pkg/gui/mergeview` aligns the four versions, retains raw marker text and
  conflict ranges separately, and renders the layouts. `filediff/transaction.go` keeps coalesced text undo in step with
  conflict metadata. Check rejected edits, undo across saves, custom markers,
  empty inputs and literal historical markers after changes to the editor.
- Run the mergegit, mergeview and GUI workspace unit tests. The headless
  cases `ui/fork_default_conflicts`, `ui/fork_short_keys_conflicts`,
  `ui/fork_default_files_inspect_menu`, `ui/fork_merge_review`, `ui/fork_merge_filters` and
  `conflicts/merge_tool_from_conflict_view` exercise the real defaults.
  Recheck conflict stops during cherry-pick and interactive rebase. Check focus explicitly
  because the merge preview remains visible on return to the list.

### Blame view

- `pkg/gocui/view.go` supports a fixed prefix in unwrapped views. Keep the
  drawing boundary and `contentX` in sync for mouse and search coordinates.
  Run `TestFixedColumnsDraw` and `TestFixedColumnsClipsWidePinnedBoundary`
  after merging changes to horizontal scrolling.

The blame is a main-window view of its own (`BLAME_CONTEXT_KEY`, window `main`,
like the merge conflicts view). It owns the full main area in all screen modes.

- `fork_blame_render.go` caches the number colors from `fork_blame_age.go`
  per commit during rendering. Leave the number ranges empty in the blame
  review decoration so the cursor does not overwrite the age gradient.
- `pkg/gui/blame/` holds the pure state: the stack of blames (Frame, Stack), and
  the previous-line choice. Nothing else imports gocui.
- `pkg/commands/git_commands/fork_blame.go`: `BlameCommands` reads `git blame`
  (`--line-porcelain`, which repeats each line's header) for a commit, the working file, or text; `CommitHasParent` tells a
  shallow boundary from a root.
- `pkg/gui/context/fork_blame_context.go` and `context.go`/`setup.go`: the context
  and its key, added to `Context` and `AllContexts`.
- `pkg/gui/types/rendering.go` (`MainViewPairs.Blame`),
  `types/views.go` (`Views.Blame`), `types/fork_blame_task.go` (BlameTask).
- `pkg/gui/views.go`: the view, its wrap setting (off), its title.
- `pkg/gui/main_panels.go`: `runTaskForView` dispatches a `BlameTask`; the blame
  pair in `allMainContextPairs` has no secondary context.
- `pkg/gui/fork_blame_task.go`, `fork_blame_pair.go`: the task that reads and
  draws the blame on a goroutine, and the pair. The text is written to a
  scratch view there (`View.NewScratch`), and only copied on the UI thread.
- `pkg/gui/controllers/helpers/fork_blame_*.go`: `BlameHelper` (Open, Show,
  Refresh, SaveTop, StepBack, Leave), the cached subtitle and navigation.
- `pkg/gui/controllers/fork_blame_controller.go` (keys in the blame, attached to
  the blame context), `fork_blame_open.go` (the `blame.open` entries in Files,
  commit files and the focused diff), `fork_blame_reasons.go` (crossed-out
  reasons), `fork_blame_toggle_moves.go` (`t d m`).
- `pkg/gui/controllers.go`: attaches the blame controller to the blame context,
  and a diff controller to each of the two panes that show diffs.
- `pkg/gui/controllers/fork_files_inspect_menu.go`: the Files `v` menu has `b`
  on every file, and `d` on every file that is not a directory.
- `pkg/gui/controllers/commits_files_controller.go`: the `v b` entry in commit files.
- `pkg/gui/controllers/global_controller.go`: `t d m` among the flat-filter bindings.
- `pkg/gui/types/context.go`: `FocusedMainViewBlameSource`, which a side panel
  implements to say the two versions a row of its diff compares (the working-tree
  and commit diff actions do, and the focused diff's handler asks the panel beneath
  it); `IContextMgr.Stack`, a copy of the context stack.
- `pkg/gui/context.go`: `ContextMgr.Stack`.
- `pkg/gui/context/fork_commit_files_entry.go`: `CommitFilesEntry` and
  `CommitFilesState`: the one way the commit files list is entered (from the
  Commits panel, or from the blame), and the state the blame saves and restores.
- `pkg/utils/fork_binary.go`: `LooksBinary`, the NUL-byte test the built-in view and
  the blame share.
- `pkg/gui/fork_blame_layout.go`, `fork_blame_task.go` and `gui.go` track the
  width of the painted blame. A width change redraws only the cached lines
  via `BlameHelper.ResizeTask`.
- `pkg/gui/fork_blame_review.go` installs the same gocui review callbacks as
  the built-in diff. Keep the source editor separate from the fixed attribution
  prefix. `fork_diff_review_move.go` shares read-only key handling with blame.
  `pkg/gocui/fork_review.go` exposes the match column to the search callback.
- `pkg/gui/options_map.go` routes blame to `fork_blame_hints.go`. It uses
  effective command labels and cached metadata to avoid Git calls on redraw.
- `controllers/screen_mode_actions.go` skips the underlying side panel's
  main render while blame is focused. `fork_file_diff_layout.go` checks
  which view owns the main window before requesting a diff. Exercise
  `blame/width_change_keeps_line` after merging either path.
- `pkg/commands/git_commands/fork_diff_sides.go`: `PreviousPathOfRange`, the old path
  of a file a commit's diff renamed.
- `pkg/gui/controllers/working_tree_diff_actions.go`, `commit_diff_actions.go`:
  `BlameSides`, the two versions of a row's file, in any diff.
- `pkg/gui/fork_full_refresh.go`: F5 redraws a focused blame of the working file.
- `pkg/gui/fork_command_projection.go`, `controllers/fork_command_palette_order.go`:
  the blame pane is a view that takes its own commands; Enter there opens the
  commit's files.
- `pkg/gui/keymap/default_paths.go`: `blame.show-message` (Shift+Enter),
  `blame.open` (`v b`) and `blame.toggle-moves`
  (`t d m`) are new command IDs. Enter, Escape, `e e`, `y h`, `y d`, `w v`, `t d w`
  and F5 reuse the existing IDs, so their verbs must stay the same as theirs
  (`copy`, `show`, `view-files`, `edit`, `return-to-files`).
- `pkg/i18n/fork_english.go`: the blame strings; `pkg/cheatsheet/generate.go`:
  the cheatsheet title of the blame; `pkg/config/user_config_validation.go`: the
  `blame` context for custom commands.
- `pkg/integration/components/views.go`: `Views().Blame()`; the scenarios live in
  `pkg/integration/tests/blame/`, the shared history in
  `pkg/integration/tests/shared/blame_history.go`.

### Diff editor

The diff editor types into a working file's comparison. It is a main-window view
of its own, beside the blame view (`DIFF_EDITOR_CONTEXT_KEY`, window `main`), and
draws itself from the file's editing session, which the Files context holds.
Its pieces:

- `pkg/gui/filediff/text_*.go` and `edit_session.go`: the text rules, the session's
  `ActiveEditor`, `Edit`, `SetTabWidth`, `SwitchActiveToMatch` (F6 at the matching
  line) and `ShowEdited` (the rows the editor draws are the current ones).
  `counterpart.go`: `NewLineFor`, the line of the new side that an old line corresponds to.
- `pkg/gui/fork_diff_editor.go`: the view's setup, the synchronous drawing (`drawDiffEditor`,
  the layout cache `layoutFor`, the header), the dispatch of keys (`runEditKey`, which
  routes undo and redo through `session.Edit` on `TextEditor`), the clipboard,
  `editorSwallows`, and `connectDiffEditor`.
- `pkg/gui/fork_diff_editor_highlight_pass.go`: the background highlight pass: one
  per open editor or merge, started 300 ms after the last change. Its tokens are
  adopted from the top as they come, as long as the text is still the one they are
  of. A newer text or closing the editor stops it.
- `pkg/gui/fork_file_edit_highlight.go`: the tokens of an edited side. Lines that an
  edit leaves alone keep theirs, and a changed line is tokenised alone until the pass
  reaches it.
- `filediff/differ.go` (`Differ`): matches again after an edit, comparing only the
  text of changed lines. `filediff/whole_rows.go` (`WholeRows`) gives the rows of the
  whole file by index, so that a keystroke lays out only the lines on the screen.
  `fork_file_edit_counts.go` keeps the number of screen lines of each line.
- The editor hands gocui only the visible lines (`View.OverwriteOnlyLines` in
  `pkg/gocui/fork_fresh_lines.go`).
- `pkg/gui/fork_diff_editor_mouse.go`: `types.DiffEditorPointer`: click, double click,
  Shift+click and drag, and the wheel, which scrolls without moving the caret.
- `pkg/gui/fork_diff_editor_keys.go`: `classifyEditKey`, the whole key table, and
  `editorSwallows`, the Ctrl/Alt and function keys that do nothing in the editor.
- `pkg/gui/fork_diff_editor_change.go` uses the layout's change blocks and
  source indices for Alt navigation and selection. A highlighted gap also
  keeps an insertion position in the text. `EditSession.TakeEditing` records
  the caret with the take for editor undo.
- `pkg/gui/fork_diff_editor_paste.go`: the paste buffer, so that a bracketed paste
  is one change.
- `pkg/gui/fork_diff_editor_pair.go`: the editor's main pair (the editor alone).
- `pkg/gui/types/fork_diff_editor.go`: `DiffEditorHeader` (title, subtitle, tabs) and
  `DiffEditorPointer`.
- `pkg/gui/context/fork_diff_editor_context.go`: the context, its redraw hook, the
  header, the pointer, and `SetOnLeave`.
- `pkg/gui/controllers/fork_diff_editor_controller.go`: Escape, Ctrl+S and F6 in the
  editor, with their command IDs `diff.editor.*`, the mouse bindings, and the return
  to the diff with the selected row. Ctrl+Z and Ctrl+Y are not controller bindings:
  the editor's key table takes them, so there is one route per key.
- `pkg/gui/controllers/fork_diff_editor_open.go`: Enter in the focused diff opens
  the editor (`diff.working-file.edit`), on the line of the selected row (`editorLineOfRow`,
  which maps each kind of row on each side).
- `pkg/gui/controllers/helpers/fork_diff_line_nearest.go`: the diff row nearest a line,
  used when the editor returns to the diff.
- `pkg/gui/filediff/text_moves.go` (`SelectWordAt`), `text_indent.go`, and
  `edit_session.go` (`Content`, the counter of the sides' text that the layout cache is
  keyed on).
- `pkg/gui/controllers/fork_working_file_edit.go`: `showsWorkingFileIn` accepts the
  editor's pane, and `redraw` draws the editor when it has the focus. The leave guard
  (`workingFileLeave.guard(focus, then)`) asks about unsaved edits by the view it leaves,
  and Cancel restores the focus and the place.
- `pkg/gui/controllers/fork_working_file_diff.go`: `drawWorkingFileThen`, which draws
  the working file into the editing pair while the editor has the focus, and runs the
  paint hook that a Files refresh uses to read the sides again.

Integration points in upstream files, each commented:

- `pkg/gocui/gui.go`: `OnPasteEnd`, called when a bracketed paste ends, and no
  redraw in `processEvent` until it does.
- `pkg/gui/context/context.go`, `setup.go`: the context key, the tree field and
  its place in `Flatten`.
- `pkg/gui/types/views.go`, `pkg/gui/views.go`: the view, its list entry, and
  `setupDiffEditorView` (editable, with the editor).
- `pkg/gui/gui.go`: the `diffEditor` state field.
- `pkg/gui/controllers.go`: the attach of the editor's controller and `connectDiffEditor`.
- `pkg/gui/types/rendering.go`, `pkg/gui/gui_common.go`: `MainViewPairs().Editing`, the
  editor's pair that the working-file drawing uses while the editor has the focus.
- `pkg/gui/context/working_tree_context.go`, `fork_working_file.go`: the leave guard is
  given the focus it leaves to (`GuardLeavingFrom`), so that the editor and the Normal
  diff ask (or not) by where they go; `ShowComparisonLeaving` is the tab-click path.
- `pkg/gui/controllers/main_view_controller.go`: the focus-lost guard skips the question
  when the focus goes to the editor.
- `pkg/gui/fork_working_file_tabs.go`: `setWorkingFileTabClickBinding` also registers the
  editor's tab row, which asks before it leaves.
- `pkg/gui/layout.go`: `rerenderDiffEditorOnResize` after the blame view's resize.
- `pkg/gui/main_panels.go`: the editor's pair in `allMainContextPairs`, and
  `refreshMainViews`, which waits while the editor has the focus, so that another
  main pane's render does not cover it.
- `pkg/gui/controllers/fork_working_file_keys.go`: the Enter binding in
  `workingFileEditBindings`.
- `pkg/gui/keymap/default_paths.go`: the paths of `diff.working-file.edit` and
  `diff.editor.back`, `diff.editor.save`, `diff.editor.switch-side`; `editorControls`
  allows the editor's Ctrl+S. There are no undo or redo paths: the editor's keys
  are typed, not bound.
- `pkg/config/user_config_validation.go`: `diffEditor` is a context for custom commands.
- `pkg/cheatsheet/generate.go`: the cheatsheet title of the view.
- `pkg/i18n/fork_english.go`: the editor's strings.
- `pkg/integration/components/views.go`: `Views().DiffEditor()`; the scenarios are
  `pkg/integration/tests/diff/builtin_diff_type_*.go`, and the helpers they share
  (`editorSetupRepo`, `openEditorOn`, `clickFiles`) are in `builtin_diff_working_file.go`.

Gocui's editable views take the keys that no binding matches, before the global
keys, so the editor declines only what is not its own (Escape, Ctrl+S, F6 and
the view's bindings come first, and a global binding such as Ctrl+C never sees
a key the editor takes). Merging a gocui change that reorders these steps breaks
the editor's Ctrl+C.

### Helpers (replacements)

- `helpers/refs_helper.go` `CreateSortOrderMenu` takes the menu title after
  `sortOptionsOrder`; upstream's title was `Tr.SortOrder`, for local and remote
  branches alike.
- `helpers/host_helper.go` `NoPullRequestDisabledReason` names the branch in its
  reason through `NoPullRequestText` (`helpers/fork_pull_request_texts.go`).

- `helpers/refresh_helper.go` `captureCommitFilesState` and
  `refreshCommitFilesContext`: in the full listing
  (`CommitFileTreeViewModel.IsFullListing`), the diff's files are merged with
  the commit's tree (`GetFilesInTree`, `MergeTreePathsIntoCommitFiles`), so
  `Model().CommitFiles` holds unchanged files with an empty `ChangeStatus`.
  Code that treats `Model().CommitFiles` as the diff's file list must skip
  them. Both refresh routes (the `COMMIT_FILES` scope and
  `refreshCommitsAndCommitFiles`) go through it, so the mode survives refreshes.

- `helpers/merge_and_rebase_helper.go`: upstream's merge and rebase menus are
  removed; `CreateRebaseOptionsMenu`, `RebaseOntoRef`,
  `MergeRefIntoCheckedOutBranch` and related functions delegate to
  `captured_merge*.go` and `captured_rebase*.go`. The three unused upstream
  merge methods are marked and listed under "Unreachable upstream code". While
  `SequencePaused`, its skip item stays in the menu, disabled with
  `SkipCommittedPickDisabled`.
  Fork: `SetOnOperationFinished` holds a callback, which `fork_cherry_pick.go`
  registers when a pick stops on conflicts. Both it and
  `settleOperationFinished` are in `helpers/fork_operation_settle.go`.
  `genericMergeCommandImpl` calls `settleOperationFinished` after each
  continue, skip or abort, in both its subprocess and worker paths, so the
  auto-skip is covered. A continue or skip
  that ends the operation runs the callback once; an abort drops it. Upstream
  changes to these functions must keep that call. When the operation ends
  outside lazygitk, the files refresh in `refresh_helper.go` drops a pending
  callback with its notice (`DropAbandonedOperationStep`), guarded by an epoch
  and an in-flight count so a refresh cannot drop a step that a lazygitk run is
  still settling.
  `conflictStrings` gains the generic `"CONFLICT ("` entry, so add/add,
  modify/delete and other non-content conflicts offer the conflict flow; keep
  it if upstream changes the list.
- Undo and redo of the reflog are removed (a deliberate reversal of the fork's
  own undo work, not an upstream change). Deleted: `controllers/undo_controller.go`,
  `controllers/fork_undo_reflog.go`, `helpers/fork_undo_reset.go`,
  `helpers/fork_undo_checkout.go` with its test, `git_commands/fork_undo_checkout.go`,
  and the integration scenarios under `tests/undo/`, `tests/demo/undo.go` and
  `tests/submodule/hard_reset_undo_asks.go`. The env vars that marked reflog
  entries as undo or redo are gone from `ApplyNamedCheckout`,
  `CheckoutCapturedCommit`, `BranchActionResetCommand` and the captured reset.
  `z u` and `z r` stay for merge conflicts and for unsaved edits in a working
  file's built-in view. If a merge brings changes to `undo_controller.go` or to
  the undo integration tests, delete them again; do not restore the feature.
- `helpers/captured_reset.go` (replacement of the reset flow): `s h`, `s m`,
  `s s`, the reset menu and Files' hard reset all go through
  `resetCurrentToCapturedSource`. The worker reads the source (HEAD's commit,
  or `@{upstream}`; `PrepareBranchActionHead` names the commit, not the branch)
  and the facts for the question with `ResetFactsFor`
  (`git_commands/branch_action_reset_facts.go`): unreachable commits, tracked and
  staged changes, the merge, cherry-pick or revert in progress, and whether a
  soft reset is refused. The question is built by the pure prompt builder in
  `helpers/fork_reset_prompt.go`; its texts are in `fork_english.go`.
  `ResetCurrentToHeadHard` is the Files hard reset. A hard reset computes the
  ignored or untracked risks on a worker (`HardResetIgnoredRisks`,
  `git_commands/branch_action_reset_risks.go`) before it asks; with risks it
  opens `ShowIgnoredRiskMenu`. `BranchActionResetCommand` takes the
  approval fingerprint, and the facts the user was asked about as `asked`
  (nil skips the check). It refuses with `ResetFactsChangedError` when the
  facts changed, and `ResetIgnoredRiskError` when the risk list changed; the
  flow then asks again. Its callers are only the captured flow and its tests.
- `helpers/fork_ignored_risk_review.go` (new): `ShowIgnoredRiskMenu`, the review
  menu shared by the hard reset and by the rebase starts. The rebase review
  (`controllers/fork_rebase_ignored_review.go`, `showIgnoredRebaseMenu`)
  delegates to it, keeping its command IDs and strings. Upstream merges that
  change either menu must keep the approve-first, Cancel-second layout.
- `helpers/refs_helper.go`: the reset menu and new branch use captured
  selections (`captured_reset.go`, `captured_branch_create.go`).
  `MoveCommitsToNewBranch` is a fork delegation to `helpers/fork_move_commits.go`
  (`git_commands/fork_move_commits.go`). It replaces upstream's reset-first
  variants, which were removed from `refs_helper.go` rather than kept as
  unreachable code. The flow captures the branch, upstream, base and unpushed
  commits at invocation, refuses tracked changes and never stashes, validates
  the name, and moves the current branch only after the new branch has the
  commits. For the base variant's conflicts, it registers its completion with
  `MergeAndRebaseHelper.SetOnOperationFinished` (see the cherry-pick entry).
  Its menu, labels and command IDs are upstream's. The flat checkouts (`fork_flat_checkout.go`,
  `fork_checkout_by_name.go`) use the captured named checkout
  (`named_checkout.go`). Its upstream checkout menus and `CheckoutRemoteBranch`
  are the legacy handlers listed under "Default checkout routes" above.
  Remote checkout with no local branch of that name is in
  `fork_remote_checkout.go`: `PrepareRemoteBranchCheckout` runs the named
  checkout's checks and requires the remote branch to still name the captured
  commit, then `ApplyRemoteBranchCheckout` runs one
  `git checkout --no-overwrite-ignore --no-guess -b <name> --track
  refs/remotes/<remote>/<branch>`. Git creates the branch only when the
  checkout succeeds. Detached checkout (`captured_detached_checkout.go`) runs
  `rejectWorktreeOperation` immediately before `git checkout --detach`.
- `helpers/tags_helper.go`: tag creation uses `captured_tag_create.go`.
- `helpers/refresh_helper.go` `performRefresh` and `types/refresh.go`:
  `RefreshOptions.ThenIfRepoUnchanged` runs on the UI thread after all of a
  refresh's updates (and a batch's single-frame apply), before input is
  unblocked, and only if no repo switch happened meanwhile. Unlike `Then`, it
  may be combined with `DontBlockRepoSwitch`.
- `helpers/refresh_helper.go` `refForLog` delegates to `BisectCommands.LogRef`;
  keep it and the `w v` check (`IsCommitInCommitsLog`) on that one decision.
- `helpers/refresh_helper.go` `refreshCommitsWithLimit` calls
  `checkSelectedCommitsAfterRefresh` (`helpers/fork_commit_set_refresh.go`) at
  the end of its UI-thread model update, after the selection is restored. It
  classifies the selected commits that the new list lacks, with
  `CommitCommands.ClassifySelectedCommits` (`git_commands/fork_commit_set_classify.go`),
  on a worker, and applies the result on the UI thread for the same repository.
  Keep the call inside that closure, so that a repository switch drops it.

Upstream changes to these menus should be ported into the captured flows, not
restored.

Commit scope filters (`w a`, `w d`, `w b`) are a third kind of filtering mode:

- `modes/filtering/filtering.go`: a `commitScope` field
  (`fork_commit_scope.go`); `Active()` counts it so that upstream's
  filter-mode restrictions apply, and `Reset()` clears it.
- `helpers/mode_helper.go`: the filtering status label is
  `filterDescription` with the reset button; it defers to
  `commitScopeDescription` for a scope, and the show-in-Commits filter question
  uses the same description with its values marked; `changeFiltering` takes its screen layout from
  `changeFilteringWithLayout`, and `ClearFiltering` keeps the screen mode for a
  scope (`fork_commit_scope_filter.go`). `pathFilteringLayout` (replacement)
  only focuses Commits: upstream's switch to a half screen on applying a path
  or author filter, and back to normal on clearing any filter, is removed.
  The startup half screen for `--filter` and git arguments is upstream's.
  `ClearFiltering` (all filter kinds) restores the selection through
  `selectCommitAfterClearingFilter` (`helpers/fork_show_in_commits.go`), which
  loads the unfiltered list further when the limit hides both the cursor
  commit and the pre-filter commit. `changeFilteringWithLayout`'s `selectCommit`
  callbacks receive `land`, which they call once the selection is in place.
- `helpers/refresh_helper.go`: the commits refresh passes the scope; the
  reflog filters only for a path or author (`HasPathOrAuthorFilter`).
- Upstream code that tests `Filtering.Active()` to mean a path or author
  filter should use `HasPathOrAuthorFilter` or `GetPath`.

### Integration test watchdog

`gui/test_mode.go` allows 120 seconds per scenario, not upstream's 40. Slow
scenarios take over 40 seconds when other work is using the machine, whatever
the test parallelism. Keep this value when upstream changes that line.

### Worktree edit menu

- `controllers/worktrees_controller.go` adds the F2 binding `worktree.edit-menu`
  (`Universal.Edit`, as for remotes). Its `Fork:` comment marks the seam. The
  menu is `controllers/fork_worktree_edit_menu.go`, and `keymap/default_paths.go`
  gives the command the key F2 with the remote and submodule menus.
- `helpers/fork_worktree_edit.go` holds the prompts and the flows: moving the
  current worktree leaves its folder and switches to the new one, and
  `replaceRecentRepo` swaps the path in the recent repositories. The folder
  prompts are `openFolderPrompt` and `reopenFolderPrompt` from
  `helpers/fork_open_repo_path.go`; check them when merging that file.
- `git_commands/fork_worktree_edit.go` has the Git commands and the checks that
  the menu uses: `Move`, `Lock`, `Unlock`, `Repair`, `LockOf`, `GitDirOfWorktree`,
  `FolderNamesGitDir`, `HasSubmoduleModules` and `SamePath`. Upstream's
  `worktree_loader.go` and `models.Worktree` are unchanged: the lock is read
  from `git worktree list --porcelain` when the menu opens.

### Remote prune and identity

- `g p` in Remotes and Remote branches runs `remote.prune` and
  `remote-branch.prune` (`controllers/remotes_controller.go`,
  `remote_branches_controller.go`), both through `fork_remote_prune.go`. The
  dry run needs credentials, so it goes through the credential path, which
  returns only the error. `oscommands/cmd_obj.go` keeps the stdout with
  `CaptureStdout` and `CapturedStdout`. The holder is a pointer, because the git
  runner runs a clone of the command. Upstream commands do not use it.
- `g n` is `repo.identity` in `global_controller.go`, and its menu is
  `helpers/fork_identity.go`. `helpers/gpg_helper.go` opens the same menu when a
  commit, amend or reword fails because Git has no identity. The editor path
  for a commit message is not covered.
- Identity reads and writes are in `git_commands/fork_identity.go`, wired in
  `git.go` with a `Fork:` comment. A name or email that is empty counts as none.

### Delete in menus

- A menu can pass `HandleDelete` in `types.CreateMenuOptions`. `menu_panel.go`
  adds `KeyDelete` as an essential key only then, and `menu_controller.go` binds
  it. `fork_menu_delete.go` in controllers does the removal: with a filter
  whose cursor is not at the end, Delete is left to the text editor.
- The recent repositories list sets the handler in `helpers/repos_helper.go`,
  which removes the entry from the saved recent list and keeps the menu open.
  The removal changes nothing in the repository.

### Commit message drafts

Up and Down in the commit message box step through the worktree's cancelled
drafts, instead of earlier commits' messages. The behaviour is in the
[user guide](Guide.md#commit-message-box).

- `controllers/commit_message_controller.go` and
  `commit_description_controller.go`: Escape calls
  `Commits.CancelCommitMessagePanel`, which saves the drafts and then closes the
  panel. `GetOnQuit` also calls `SaveCommitDraftIfChanged`. Up and Down are
  `handleRecallOlderDraft` and `handleRecallNewerDraft`, and carry the
  descriptions `RecallOlderCommitDraft` and `RecallNewerCommitDraft`
  (`i18n/fork_english.go`), so the palette lists them. Their CommandIDs and keys
  are upstream's. Upstream's `handleCommitIndexChange` and
  `setCommitMessageAtIndex` are removed; re-apply that removal if upstream
  changes them.
- `helpers/commits_helper.go`: `HandleCommitConfirm` takes the draft session's
  state before `OnConfirm`, because `OnConfirm` closes the panel, which ends the
  session. `CloseCommitMessagePanel` ends it too. `OpenCommitMessagePanel` records
  the text the box shows as the session's opened text, after setting it in the
  view. `SwitchToEditor` keeps the text that Up replaced. For a reported submit
  (`submitReportsResult`) it keeps the typed text as a draft and sets
  `pendingDraftUse` around `SwitchToEditor(filepath)`, as `HandleCommitConfirm`
  does, so `rewordTarget.switchToEditor` can take the reporter.
  `SaveCommitDraftIfChanged`, `CancelCommitMessagePanel`,
  `RecallOlderCommitDraft`, `RecallNewerCommitDraft` and
  `TakeCommitMessageSubmitReporter` are fork code in
  `helpers/fork_commit_drafts.go`.
  Draft saves return errors, and the callers decide. `CancelCommitMessagePanel`
  returns one before closing, so the box stays open. `HandleCommitConfirm` does
  not call `OnConfirm` when the pre-submit save fails. `SwitchToEditor` saves the
  drafts before it creates the message file, and does not switch on failure.
  `RecallOlderCommitDraft` and `RecallNewerCommitDraft` return the error and do
  not move. After a successful commit, the drafts' update is only logged,
  because the commit has already happened. `GetOnQuit` (in both controllers)
  logs a failed save: it runs after the main loop has ended, when nothing can
  be vetoed, and no quit key reaches the app while the box has focus.
- `controllers/local_commits_controller.go`: `reword` captures the target with
  `captureRewordTarget` (`controllers/fork_reword_target.go`), and the message
  panel's `OnConfirm` and `OnSwitchToEditor` are `rewordTarget.submit` and
  `rewordTarget.switchToEditor`. These replace upstream's `handleReword` and
  `switchFromCommitMessagePanelToEditor`, which are removed. Those read the live
  commits and selection when the message was submitted, so a commit that moved
  while the box was open was rewritten. Both submit paths verify the captured
  repository, HEAD's ref and ID, and (for HEAD) HEAD against the target, before
  any write, and refuse with `HistoryTargetChanged` or `HistoryRepositoryChanged`.
  The rebase path's failure goes to `rewordFailure`
  (`controllers/fork_reword_failure.go`), which explains the stopped rebase. It
  refreshes the repository state first, as the success path does, so the stopped
  rebase shows before input is released. Re-apply these if upstream changes
  either function.
- `git_commands/fork_reword_target.go` (new): `BranchCommands.CurrentHead`
  returns the checked-out ref and HEAD's ID for the capture and the checks.
- Submissions that finish on a worker: a panel opened with
  `OpenCommitMessagePanelOpts.ReportsSubmitResult` writes the text as a draft
  before `OnConfirm`, and its `OnConfirm` takes a reporter with
  `TakeCommitMessageSubmitReporter` and calls it on success. Those call sites are
  `helpers/working_tree_helper.go` (`HandleCommitPressWithMessage`,
  `handleCommit`), `controllers/fork_reword_target.go` (`rewordTarget.submit`),
  `controllers/local_commits_controller.go` (`createAmendCommit`). A new upstream panel whose work runs
  on a worker should do the same, or a failure there loses its text.
  `CommitsHelper.SwitchToEditor` does the same for such a panel, so its
  `OnSwitchToEditor` must take the reporter too: `rewordTarget.switchToEditor`
  calls it once the editor is about to get the text, and
  `WorkingTreeHelper.switchFromCommitMessagePanelToEditor` calls it at once.
- `context/fork_commit_draft.go` (new): the drafts file,
  `LAZYGITK_COMMIT_DRAFTS` (a JSON list, newest first), beside
  `LAZYGIT_PENDING_COMMIT`, and `commitDraftSession`. Every change goes through
  `updateCommitDrafts`, which takes the lock `<drafts>.lock`, reads the file,
  applies the change, and writes a unique temporary file before renaming it.
  A malformed file is moved aside to `<drafts>.corrupt-<timestamp>`, and a toast
  names the new path (`CommitDraftsMovedAside`). Up and Down use
  `StepToOlderCommitDraft` and `StepToNewerCommitDraft`, which now return an
  error too. In
  `context/commit_message_context.go`, the view model's `drafts` field holds the
  session, `SetPanelState` resets it, and `RenderSubtitle` shows the position.
- Retained on purpose: `OpenCommitMessagePanelOpts.CommitIndex`, the index
  parameter of `SetPanelState` and the `selectedindex` field. Upstream's call
  sites (local commits, working tree) still pass indexes,
  and they now drive nothing. The field's `// Fork:` comment says so, and the
  call sites pass it unchanged. Removing them
  would mean editing those call sites for no gain.
- `git_commands/commit.go`: `GetCommitMessageFromHistory` and
  `ErrInvalidCommitIndex` are removed, with `TestGetCommitMessageFromHistory`.
  `TryRemoveHardLineBreaks` stays; other callers use it.
- Generated: `docs-master/keybindings` lists the two descriptions. Run
  `go generate ./...` after merges.

### Syntax languages

- `gui/highlight/choices.go` (new): `Choices`, the languages chosen for files,
  immutable and used by pointer (nil has none). `KeyOf` is a file's extension, or
  its name for a file without one. `Languages` is the menu's list: chroma's
  lexers and `Go Module`, without chroma's `plaintext` and `fallback`, which
  "Plain text" stands for. `FileLanguage` and `Language` record what a renderer
  found: the language detected without a choice, and the one used.
- `gui/highlight/choices_file.go` (new): the file `LAZYGITK_SYNTAX_LANGUAGES` in
  the repository's Git directory. It follows the commit drafts: the change is
  made under `<file>.lock`, the file is read again under the lock, a malformed
  file is moved aside, and an empty set removes the file.
- `utils/fork_atomic_write.go` (new), used by the commit drafts too:
  `WriteFileAtomically`, `MoveAsideCorrupt` and `RemoveIfExists` are the parts
  of `context/fork_commit_draft.go` that both files need.
- `gui/fork_file_highlight.go`: `fileHighlightAppearance` gains `choices`, which
  keeps it comparable, since `highlightKey` compares it. Every appearance is made
  by `gui.fileHighlightAppearance()` (`fork_syntax_language.go`), including the
  merge workspace and the diff editor. `newFileContentRowsWithLanguage` also
  returns the language, which `newFileContentRows` drops.
- `gui/fork_syntax_language.go` (new): `loadSyntaxChoices`, called by `onNewRepo`
  after the Git command is set (synchronously: it reads one small file once per
  repository opened), and `ChooseSyntaxLanguage`, which keeps the choice for the
  session when saving fails.
- `gui/gui.go` (additions): the `syntaxChoices` field, the call in `onNewRepo`,
  and `StateAccessor.GetSyntaxChoices` and `ChooseSyntaxLanguage`, declared in
  `types/common.go` `IStateAccessor`.
- Where a renderer's language is recorded for the menu: `inlineDiff.language`
  (`fork_file_diff_render.go`), `diffReview.language` (`fork_diff_review.go`), the
  page's `pageReview.Language` (`fork_commit_view_review.go`, which skips a note's
  block with no language), `blameReview` (`fork_blame_render.go`,
  `fork_blame_review.go`, and `context/fork_blame_context.go` `BlameReview`), and
  `MainContext.FileContent` for a file's contents, which `main_panels.go` clears
  for every other render. `context/fork_diff_review.go` `DiffReview.Language` is
  the common lookup.
- `controllers/context_lines_controller.go` (addition): the `diff.syntax-language`
  binding, `t d l`, whose handler, target and menu are in `fork_context_lines.go`.
  `keymap/default_paths.go` has the key, and `fork_file_comparison_gate.go` lists
  the command so that it is on in a comparison of files.
- `i18n/fork_english.go`: the `SyntaxLanguage…` and `SyntaxPlainText…` strings.

### Dormant upstream cherry-pick marks

Upstream's copy and paste of commits (`commit.copy-for-cherry-pick`, `C`) kept
a set of marked commits in `Modes().CherryPicking`. The fork has no way to
mark commits any more: `c p` picks the selection (`fork_cherry_pick.go`), and
the mark bindings, the source menu and `CherryPickHelper.CopyRange` are
removed. Nothing sets the set, so upstream's marks stay disconnected and their
code below never runs. It is left in place because removing it means editing
many upstream files that upstream merges also touch. When merging, keep these
dormant rather than restoring the marks:

- `modes/cherrypicking/cherry_picking.go`: the `CherryPicking` state and its
  `Active`, `CanPaste`, `SelectedHashSet`, `Add`, `Remove`. `Active` and
  `CanPaste` are always false.
- `types/modes.go` and `gui.go`: the `Modes().CherryPicking` field and its
  construction.
- `helpers/mode_helper.go`: the cherry-pick mode banner, its reset, and
  `cherryPickHelper` in `NewModeHelper`.
- `context/local_commits_context.go`, `reflog_commits_context.go` and
  `sub_commits_context.go`: the presentation highlight of marked commits,
  which is always empty.
- `helpers/cherry_pick_helper.go`: `Paste`, `CanPaste` and `Reset`, with
  `rerender`. `Paste` was already replaced by `c p` and is marked
  unreachable (see "Unreachable upstream code"); `Reset` only serves the
  dormant banner. `CopyRange` and its `resetIfNecessary` are removed.
- `pkg/i18n/english.go`: `CherryPickCopy`, `CherryPickCopyTooltip`,
  `NoCopiedCommits`, `ResetCherryPick`, `ResetCherryPickShort`,
  `CommitsCopied` and `CommitCopied`, which are used only by the dormant
  banner or are unused. The fork-added ones were removed. `NoCommitsSelected`
  is `c p`'s reason for an empty selection.
- `options_map.go`: the options-bar hint for an active cherry-pick mode is
  removed, as the mode can no longer be active.
- `config/user_config.go`: `Commits.CherryPickCopy` (`cherryPickCopy`) and
  `Commits.ResetCherryPick` (`resetCherryPick`) are kept, so the schema, the
  docs and the test config still list them. Nothing binds them now, so a
  user's setting for either does nothing. Removing them is a separate change.

The generated legacy-field map and the keybinding cheatsheets no longer list
the removed commands.

### Unreachable upstream code

These upstream functions have no callers. They are kept rather than deleted,
because deleting them adds merge conflicts. Each carries a `// Fork:
unreachable` marker that names its replacement. Do not reconnect them.

- `helpers/merge_and_rebase_helper.go`: `RegularMerge`,
  `SquashMergeUncommitted` and `SquashMergeCommitted`. Replaced by the captured
  merge flow (`helpers/captured_merge.go`). They read live refs and config
  after the prompt.
- `git_commands/rebase.go`: `MoveFixupCommitDown` and `SquashAllAboveFixupCommits`;
  `git_commands/commit.go`: `CreateAmendCommit`. The `fixup!` commands are removed.
- `helpers/cherry_pick_helper.go`: `Paste`. Replaced by the captured
  cherry-pick flow (`controllers/fork_cherry_pick.go`). It stashes implicitly.
- `helpers/refs_helper.go`: `CheckoutPreviousRef`. Replaced by
  `CheckoutPreviousFlat` (`controllers/fork_checkout_previous.go`). It runs
  plain `git checkout` and offers an autostash.
- `controllers/commit_diff_actions.go`: `CommitDiffActions.DiscardSelection`
  takes lines only of a revision comparison's working file (`x` in its built-in
  view, `fork_working_file_edit.go`). Taking lines out of a commit by rebasing
  is removed (see "Removed, and to stay removed on merge"). Discarding a file's changes from a commit is the
  palette's `commit.discard-file-changes` (no key; `forkKeylessCommand`).

- `controllers/local_commits_controller.go`: the part of `move` that starts a
  rebase. Moves act only on the todos of a paused rebase.

### Appearance

- `pkg/gocui/tcell_driver.go` `tcellInit`: passes
  `trueColorScreenOptions` (`fork_true_color.go`), which asks the terminal
  whether it shows true colour before tcell starts, when `COLORTERM` doesn't
  say so. Keep it before `NewTerminfoScreenFromTty` if tcell's start-up
  changes. Keys typed during the probe are handed to `colorSchemeTty`
  (`replayInput`) before `s.Init()`, because tcell's start flushes the tty;
  tcell must keep reading through that wrapper.
- `pkg/gocui/view.go`: `View.HighlightCursorOnly` makes `setCharacter` ignore
  the range select's anchor, so that only the cursor's line is highlighted.
  `context/fork_commit_multi_select.go` `syncCommitSet` sets it in multi-select
  mode, when line blocks mark the selection, and `fork_context_menu.go` then
  asks `View.HasLineBlock` whether a right-clicked row is selected. `View.draw`
  calls `inLineBlock` (`fork_marked_lines.go`) for each content cell and passes
  the answer to `setCharacter`, where a block cell takes `lineBlockColors`
  instead of the highlight's colors, before the search match, hover and line
  flash apply. Upstream changes to that loop or to `setCharacter` must keep
  this order.
  `SelectSearchResult` skips the sideways scroll for views with
  `KeepOriginXOnSearch`, which `context/setup.go` `NewContextTree` sets on
  every list context's view (`fork_list_search_scroll.go`).
- `context/list_context_trait.go`: `refreshViewport` runs
  `afterViewportRefresh`, which the three commit list constructors set to sync
  the multi-select marks, since it renders without `HandleRender` and the hash's
  column comes from the last render. A new upstream path that renders a commit
  list must end in one of the two.
- `pkg/gui/presentation/commits.go` `loadPipesets`: the pipe set cache key's
  `commitHash` is a digest of every hash in the list (`commitListKey`,
  `fork_pipe_set_key.go`), because scoped and whole-graph lists can share
  their first commit and length. F5 drops the cache (`DropPipeSetCache`,
  called from `fork_full_refresh.go`).
- `pkg/gui/presentation/graph/graph.go` `getNextPipes` (upstream bug fix):
  a commit's own spot is marked taken even when no pipe from a descendant
  terminates there, so a merge at a branch tip of a whole-graph list does
  not put its second parent on its first parent's spot and drop that pipe.
  Covered by "with a merge at a branch tip that has no descendant" in
  `graph_test.go`. A merge's new pipe also avoids spots whose horizontal
  span overlaps a continuing pipe that moves left in the same row
  (`movingContinuingSpans`), so the two lines do not read as joined; covered
  by "new merge path does not overlap a continuing path that moves left".
  Drop either fix if upstream fixes the same bug.
- `pkg/gui/presentation/graph/graph.go` `renderPipeSet` (replacement): in box
  drawing, upstream reset every cell under the selected commit's lines, which
  cut other commits' lines. The fork only clears a lane that a selected
  horizontal line crosses straight through, so the highlight is drawn over it;
  every other line is kept. `Cell.reset` is removed with it.
- `pkg/gui/presentation/graph/cell.go` `boxDrawingChars`: a cell where a line
  from above and a line from below both bend left is drawn `┤` instead of
  upstream's `│` (`├` when both bend right), as `│` reads as a lane passing
  straight through. Upstream test expectations with `│` in such a cell are
  updated to `┤`.
- `pkg/gui/views.go` (replacement): upstream's border-style switch is removed;
  frame runes come from `updateFocusFrames` (`fork_focus_frame.go`), called
  from `configureViewProperties`, `ContextMgr.Activate` and initial layout.
  Port new upstream border styles into `focusFrameStyle`.
- Full panes use `View.FullHeader` in `gocui/gui.go` and `view.go`. Keep the
  expanded bounds in `layout.go` aligned with title and tab hit testing,
  and suppress extras for both Full areas in `window_arrangement_helper.go`.
- Screen mode area (`types/fork_screen_mode_area.go`): `GuiRepoState` has a
  `ScreenModeArea` field, and `SetScreenMode` resets it to the side area;
  `IRepoStateAccessor` gains `GetScreenModeArea` and `SetScreenModeInArea`.
  `window_arrangement_helper.go` `getMidSectionWeights` and
  `mainSectionChildren` decide the enlarged area from `args.ScreenModeArea`
  instead of `CurrentWindow`; upstream changes that test `CurrentWindow`
  for the screen mode should use the area. Keep the editor's temporary Full
  override in GetWindowDimensions, including beneath popups. Main Half keeps
  the side panels and hides extras, Full also hides the sides. Skip Half when
  extras are off, both while cycling and when revealing a side panel. `screen_mode_actions.go` records
  the focused area (`controllers/fork_screen_mode_area.go`), and
  `ContextMgr.Activate` (`context.go`) calls `applyScreenModeForFocus`
  (`gui/fork_screen_mode_area.go`). The integration `GuiDriver` gains
  `ScreenMode` and `ScreenModeArea` (`TestDriver.ExpectScreenMode`,
  `ViewDriver.HasScreenArea`, `components/fork_screen_mode.go`).
- `pkg/gui/layout.go`: focus frames. The startup notices are not here any
  more; they are queued by `onNewRepo` (below).

### Diff rendering

The commit view (the built-in view's page of a whole commit):

- `controllers/helpers/diff_helper.go` `GetUpdateTaskForRenderingCommitsDiff`
  returns the page before upstream's patch (`helpers/fork_commit_view.go`), and
  its range filter paths moved to `filterPathsForRange`, which both use.
  `controllers/reflog_commits_controller.go` calls it in place of its own
  `ShowCmdObj`. Local, sub- and reflog commits controllers title the main view
  through `DiffHelper.MainViewTitle`.
- `gui/main_panels.go`: the `runTaskForView` and `diffTaskCommandKey` cases,
  `SetShowsCommitView` in `RefreshMainView` and `clearMainView`, and no diffstat
  links of upstream's over the page. `gui/context/main_context.go` holds the flag;
  `types/rendering.go` `ContentIsDiff` counts the task.
- `gui/view_helpers.go` `linesToReadFromCmdTask`: the page reads one screen past
  the view. `controllers/main_view_controller.go` `navigate` and the link handler
  in `gui/gui.go` read on a step at a time instead of to the end
  (`helpers/fork_commit_view_jump.go`, `tasks.go` `ReadLinesThen`).
- `gui/fork_commit_view_task.go` and its `page` and `files` files produce the
  page lazily from a reader. A file's rows come from `drawFileRows`, which
  `renderReview` also uses.
- The git reads are in `git_commands/fork_commit_overview.go`.
- `context/fork_commit_view.go` `ShowsBuiltinDiff` on the three commit contexts
  turns the layout and whole-file commands on.
- `gui/fork_commit_view_review.go` is the page's review: a `diffReview` per
  block of rows, delegated to by the row under the cursor, with the state they
  share in the pane's `context.DiffReview`. `diffReview` knows of it only its
  first buffer line, plain (unnumbered) rows, and the `owner` and `scrollLimit`
  hooks. `gocui.ReviewLine.Plain` (`fork_review.go`, `view.go` `setCharacter`)
  keeps the view's own highlight on text rows. Where the view wraps a reviewed
  row, the caret goes by the view's own segments: `gocui.LineWrapping`
  (`fork_review.go`), read from `lineWrap`'s slices, cached in `lineType`'s
  `wrappedStarts` (cleared where `refreshViewLinesIfNeeded` wraps) and passed to
  `ReviewLine` by `draw`, which holds the lock. `main_panels.go` leaves the
  review in place for `CommitViewTask`, which replaces it at first paint and
  restores the place on a re-render (`fork_commit_view_task.go`).
- Focusing the page puts the cursor on the top line: a branch in
  `helpers/diff_line_selection.go` `EstablishSelection`. `}` uses
  `AdjacentFileInCommitView` (`main_view_controller.go` `nextFile`).
- A jump from the file list is remembered in `MainContext.JumpPlace`. Upstream
  files forget it in `main_panels.go` (`RefreshMainView`, `clearMainView`) and
  in the focus-lost hook, and return to it in `main_view_controller.go`
  `escape` and `escapeDescription`. The link handler in `gui/gui.go` calls
  `ClickCommitViewListLink`, which also focuses the pane.
- Text in a built-in diff reads the view on as it moves down
  (`fork_diff_review_move.go`), as upstream's cursor does in `moveCursor`.
- `t d a` opens a file from the page (`fork_context_lines.go`), so the upstream
  `context_lines_controller.go` takes its checkbox from there.
- Enter and the way back are in `controllers/fork_commit_view_open.go`.
  Upstream files carry: in `main_view_controller.go`, Escape's return, the
  focus-lost forgetting, `CopySelection` and copying by the review's spans; in
  `switch_to_diff_files_controller.go`, `canRebaseDiffFiles` and putting back a
  lifted glob (`commit_files_context.go` `asideGlob`); in
  `diff_line_plain_text.go`, `PlainDiffsOfRanges`; in `diff_line_restore.go`,
  `RevealDiffLineOnRerender`; `MainContext`'s `CommitViewReturn`,
  `RestorePlace` and `CopySelection`.
- The view's options moved from `controllers` to `controllers/helpers`. The page
  has its own file reader over batched git reads (`gui/fork_commit_view_files.go`).
- The folder page (a folder's files in the built-in view, `controllers/fork_working_folder_*.go`):
  - `types.CommitViewTask` has an optional `Folder`, whose `List` gives a
    `CommitViewFiles` (changed files, sides, notes, reader, tabs, the no-changes
    line). `fork_commit_view_task.go` `folderTop` draws it through the commit page's
    rows, review and scroll. `Identity` is the page's identity without its options
    (`helpers/fork_commit_view.go`, `CommitViewOptions`).
  - `commands/git_commands/fork_working_folder.go`: `ChangedFilesOfComparison` and
    `SubmoduleHead`. The listing asks git through `folderGit`, which its tests script.
  - `gui/main_panels.go` sets `MainContext.SetShowsWorkingFolder`.
    `WorkingTreeContext.ShowsBuiltinFolderPage` and `SetInspect` (wired in
    `controllers.go`) let the main view's Enter inspect the Files selection, as Files'
    own Enter does. Main has no reference to the Files controller.
  - `CommitViewReturn.Folder` is the way back to the page. `forgetCommitViewReturn`
    keeps it while the diff editor is open, and drops it when the editor is left for
    another panel.
  - `showsBuiltinPage` (`gui/fork_file_diff_layout.go`) is for the width re-render
    and Space. Callers of `ShowsBuiltinDiff` are unchanged.
- The stash page, the commit-files folder page and the comparison folder page
  reuse the folder page:
  - `helpers/fork_commit_view.go` `StashViewTask` makes a stash's `CommitViewTask`
    (`Stash`); `CommitViewSource.StashChangedFiles` (`commands/git_commands/
    fork_commit_overview.go`) lists its files and its untracked ones as `?`. The
    stash controller's `GetOnRenderToMain` uses it when `StashContext.ShowsBuiltinDiff`.
  - `controllers/fork_commit_files_folder.go` renders a folder of the Commit files
    panel (`renderCommitFilesFolderPage`, called from `commits_files_controller.go`
    and `fork_revision_comparison.go`). Its task has `InCommitFiles`, so Enter and
    Escape go to that panel. A comparison's folder lists its files with
    `ChangedFilesOfRevisions` (`fork_working_folder.go`, through `folderGit`).
    Between-tree paths carry git's `:(literal)` magic for `ChangedFilesBetween`; the
    comparison's `changedFiles` reads them with `GIT_LITERAL_PATHSPECS`, which
    would not parse the magic, so it gets plain paths.
  - `context/fork_commit_file_content.go` `ShowsBuiltinFolderPage` (not
    `ShowsBuiltinDiff`, whose meaning is unchanged). `MainContext` has
    `ShowsFolderPage` (Files or Commit files folder), `ShowsCommitFolder` and
    `ShowsStashEntry`, set in `main_panels.go`.
  - `controllers/fork_working_folder_open.go` is generalised to both panels
    (`folderPanel`, `enterFolderFile`, `returnToFolderPage`). The read-only reason
    for these pages is `CommitViewOpenFileToWork`.
- Both built-in diff views draw through an `escapeMemo`.
- There is no size limit. What makes that work for the diff, the commit page, the
  file contents and the blame:
  - `gui/fork_lazy_rows.go`: a row is drawn when the view reads it, so only as far
    as the view is scrolled.
  - `gui/fork_syntax.go`: a side is tokenised on a goroutine, only as far as a row
    shows it, until the render is superseded. The first row waits at most
    `syntaxGrace` for the first screen's colours.
  - `gocui.View.SetFreshLine` (`gocui/fork_fresh_lines.go`): `draw` asks for the
    visible lines again, which replaces a line whose colours have come. The text of a
    line never changes with it, so the scroll position and selection stay. In
    `gocui/view.go` this is the `freshLine` and `onlyLines` fields, the
    `freshenLines` call in `draw`, clearing `freshLine` in `clear` and `Reset` and
    `onlyLines` in `markViewLinesDirty`, and `segmentFill`, which has upstream's rule
    for the trailing fill of a wrapped line.
  - `gui/highlight`: runs chroma's lexers with its own loop, which tries only the
    rules that can start with the next character and can stop between batches. Its
    tokens must equal chroma's: run `TestTokensAreChromas` after an update of
    chroma.
    `asciidoc.go` registers our AsciiDoc lexer among chroma's, which has none.
    Drop ours if chroma gets one that passes `asciidoc_test.go`.
    `detect.go` (`ForFile`) finds a file's lexer: a choice of language for the
    file (`choices.go`) first, then our corrections, chroma's names, then the same
    without regard to case, then a script's interpreter. Callers use it and
    nothing else. `gomod.go` is our go.mod lexer, which is not registered, so
    chroma's `AMPL` for go.mod is never used.
  - `filediff/sequence_split.go`: a region that needs more than `maxEditCost` edits is
    cut at the lines that occur once on each side.
- `gui/fork_large_file_bench_test.go` has benchmarks for files of 1 and 10 MiB and for
  one line of 1 MiB. Run them after changing any of these.
- `tasks.go` `NewCmdTask` paints at the end of each part of a reader that has an
  `EndsPart` method (`partedReader`), when the content is new or already painted.
  The page's reader is one (`chunkReader`).

- Built-in file titles pass HeaderPath through FileDiffTask and DiffEditorHeader.
  Keep gocui drawTitle and GetClickedTabIndex on the shared fork_diff_header.go
  layout. The task prepares revision IDs on the worker before reading sides.
  Paint hooks install their labels and the session keeps the hash for Edit.

- `pkg/config/fork_builtin_diff_view_state.go` (addition): `BuiltinDiffViewState`,
  the built-in view's whole-file setting and layout. The state accessor
  `GetBuiltinDiffViewState` returns it.
- `gui/tasks_adapter.go` `newCmdTaskWithRender`: the render takes its key from
  `newCmdTaskWithRenderKeyed`, which the built-in view uses (the same key as
  before for every other render).
- `gui/main_panels.go` `runTaskForView` (addition) and `RefreshMainView`, which
  records `SetContentIsDiff` per pane beside the render, `clearMainView` (clears
  it). `types/rendering.go` `ContentIsDiff` (addition): the built-in view's
  render is a diff.
- `controllers/helpers/diff_line_raw_fallback.go`, `DiffRowsCanBePlaced`,
  `PaneRowsCanBePlaced` and the pane's rows flag in `gui/context/main_context.go`
  are removed: every diff's rows can be placed in its file, so the line actions
  no longer ask. Do not bring back `DiffRowsCanBePlaced`, `PaneRowsCanBePlaced`,
  `SetRowsCanBePlaced`, `ShowsPlaceableRows` or `DiffRendererNamesNoLines`.
- `gui/context/main_context.go`: the pane's `rowsCanBePlaced` flag.
- `controllers/commits_files_controller.go` `GetOnRenderToMain`: one call,
  `renderBuiltinFileDiff`, before the full listing's file content (both in
  `controllers/fork_commit_builtin_diff.go`). The decision of which files the
  built-in view shows is `CommitFilesContext.ShowsBuiltinDiff`, through
  `CommitFileShowBuiltinDiff` in `context/fork_commit_file_content.go`; the
  context reads whether the built-in view is shown through the state. `ShowsNoDiff` counts that kind as a diff.
- `controllers/context_lines_controller.go`: adds the `diff.toggle-whole-file`
  binding (`t d a`, in `fork_context_lines.go`), and `applyChange` is split so
  that the toggle re-renders the same way (`rerender`).
- `types/keybindings.go` `Binding.Checked` (addition): a toggle's state, which
  `fork_prefix_menu.go` shows as a checkbox.
- `i18n/fork_english.go`: the built-in view's strings (`DiffFoldedLines`,
  `DiffNoFinalNewlineNote`, `DiffCarriageReturnNote`,
  `ToggleWholeFileInDiffView` and its tooltip,
  `DiffWholeFileShown`, `DiffContextShown`, `WholeFileNeedsBuiltinDiffReason`).
  `english.go` has no change from this work.
- `controllers/files_controller.go` `renderWorkingTreeDiff`: one call,
  `renderBuiltinWorkingDiff` (`controllers/fork_working_file_diff.go`), before
  upstream's two panes. It shows one of three comparisons in the main pane only;
  the choice is in `WorkingTreeContext` (`context/fork_working_file.go`).
- The comparisons are the main view's tabs: `gui/main_panels.go` sets and clears
  them with each render (`setTabsOfTask`), `gui/view_helpers.go` `handleNextTab`
  and `handlePrevTab` step them for Ctrl+PageDown and Ctrl+PageUp, `gui/keybindings.go`
  binds the click and those keys (`t ]`, `t [` too, disabled where there is no
  tab, `forkTabStepDisabledReason`), and `main_view_controller.go` `togglePanel`
  steps them for `t n d` (`fork_working_file_tabs.go`, `fork_working_file_keys.go`).
- `controllers/working_tree_diff_actions.go`: upstream tells the staged side from
  the pane, which is wrong for a comparison. `PlainDiff` therefore asks for the
  comparison shown. Over it, `x` takes the other side's lines
  (`DiscardSelection` hands to `fork_working_file_edit.go`). The working tree's
  diff has no line actions of its own, so it implements only
  `types.FocusedMainViewDiscardActions`; a new upstream action on this diff
  needs the same care.
- The editing of a working file (fork code): `filediff/edit_session.go` is the
  session, with no GUI dependency, and `filediff/take.go` is the take.
  `filediff/buffer.go` holds the undo history of a side. The session lives in
  `WorkingTreeContext` (`context/fork_working_file.go`) and is changed on the UI
  thread only. The render takes an immutable snapshot of the edited documents
  (`FileDiffTask.Edits`) and reports the reading it made through
  `FileDiffTask.Loaded`. The session takes that reading when the rows appear
  (`showWorkingFile` in `controllers/fork_working_file_diff.go`), through a paint
  hook in `pkg/tasks/tasks.go` (`AddPaintHookForNextTask`, addition), so that a
  key never acts on rows that the session doesn't hold. `DropRestoreForNextTask`
  also drops the hooks, and `clearMainView` calls it: a key waiting for its rows
  blocks the input, so whatever replaces a render must release it. The keys, saving, the questions and
  the leave guard are in `controllers/fork_working_file_edit.go`, with the key
  bindings in `fork_working_file_keys.go`.
- Integration points in upstream files, each one line or a call: `main_view_controller.go`
  `GetKeybindings` (appends the editing keys), `GetOnFocusLost` (asks before the
  view is left), `files_controller.go` (the guard is set on the Files context), `quit_actions.go`
  (quit waits for the answers), `helpers/repos_helper.go` (switching repository
  waits for them), `fork_command_projection.go` (the `take` variant of
  `diff.discard-selection`) and `diff_command_identity.go`. The Space and `x`
  identities of Git's diff of the working tree were removed with the line actions.
- Keep the F6 binding ID `diff.working-file.switch-side` for existing overrides.
  In `controllers/fork_working_file_keys.go`, dispatch it to the built-in
  review even without an edit session. `fork_diff_review_move.go` pairs inline
  changes. Keep the separate `diff.editor.switch-side` guard for writable
  sides. Check F6 in commit diffs, commit vs Work and Stgd vs Work.
- Ctrl+S saves a working side and keeps the global filter menu elsewhere.
  Keep Ctrl+S and the Row undo and redo aliases Ctrl+Z and Ctrl+Y in
  `keymap.IsEditorControl`.
- `types/common.go` `DisabledReason.SilentAsSingleKey` (addition): a press of the
  command's single key does nothing, while menus still say why it is off
  (`fork_prefix_menu.go`). Text uses it for `x`.
- `pkg/gui/filediff/matcher.go`: `LineMatcher.IgnoreWhitespace`, which the
  built-in view sets from `git.ignoreWhitespaceInDiffView`.
- The side-by-side layout (fork code, with no upstream counterpart):
  `types/fork_file_diff_layout.go` holds its rules (`SplitDiff` (including wrap policy), `SideBySideFor` for the wrapping editor,
  `ColumnWidthOf`, `SideAtColumn`), which the controllers and the gui share.
  `filediff.DisplayTabWidth` chooses tab stops for the built-in view and the editor.
  `gui/fork_file_diff_wrap.go` cuts a line's runs into screen lines, and
  `gui/fork_file_diff_side_by_side.go` draws a row into its two columns, with the
  same colours, notes and records as the inline rows. `RowOptions.SideBySide`
  in `filediff/rows.go` does the pairing.
- `config/fork_builtin_diff_view_state.go` (addition): the `layout` field, which
  `Layout` and `CycleLayout` read and cycle.
- `types/fork_file_diff_task.go` `FileDiffOptions` (additions): `Layout`,
  `TabWidth`, `WrapLines` and `ActiveSide`, which the controllers set and
  `fork_file_diff_task.go` passes to the render.
- `gui/main_view_render.go` `renderWidth` (replacement): it now calls
  `DiffLineHelper.RenderWidth` (`controllers/helpers/fork_diff_render_width.go`),
  so that the clicks in a column use the width the render lays out to. When
  merging, keep the one definition.
- `gui/layout.go` (addition): `rerenderDiffLayoutOnWidthChange` runs after the
  main view's size is checked. It draws the built-in diff again when the width
  changes what the side-by-side layout draws (`fork_file_diff_layout.go`); the
  field it compares is `PrevLayout.DiffWidth` in `gui.go`.
- `controllers/main_view_controller.go` `onClickInAlreadyFocusedView` and
  `onClickInOtherViewOfMainViewPair` (one call each):
  `activateClickedSide` (`controllers/fork_working_file_click.go`) makes the
  clicked column's side active in a side-by-side Staged ↔ Working comparison.
- `controllers/context_lines_controller.go` (addition): the `diff.cycle-layout`
  binding (`t d s`), whose handler is in `fork_context_lines.go`.
- `controllers/fork_commit_builtin_diff.go` `builtinDiffOptions` and
  `controllers/fork_working_file_diff.go` `drawWorkingFile` (additions): the
  layout, tab width and wrapping, and the active side of a Staged ↔ Working
  comparison.
- `i18n/fork_english.go`: `CycleDiffLayoutInDiffView` and its tooltip,
  `DiffLayoutMenuLabel`, `DiffLayoutChanged`,
  `DiffLayoutNeedsBuiltinDiffReason`, and the three layout names.
- `gui/fork_file_diff_render.go` (fork code, changed in this work):
  `renderFileDiff` picks the layout by the render's width, `renderInlineFileDiff`
  is the inline layout as it was, and `rowRecords` states a row's records for
  both layouts. The inline output is unchanged byte for byte.

- `controllers/switch_to_focused_main_view_controller.go` `focusMainViewPane`:
  focusing a diff only establishes the selection. Upstream's `DiffModeRaw` branch
  is removed with the renderers; do not reconnect it when merging.
- `gui/main_panels.go` `diffPaneHasSomethingToSelect`: the fork's check that a
  pane whose rows can't be placed has nothing to select is removed.
- `controllers/main_view_controller.go` `diffSelectionDisabledReason`: the fork's
  reason for a diff whose rows can't be placed is removed. Upstream's line
  actions use this function, so when merging, check that any new line action that
  is disabled for an empty selection goes through it too.

### Prompt role markers

- `fork_upstream_prompt_marks.go` has no entries for `Bisect.Mark`,
  `SkipCurrent`, `SkipSelected` and `MarkStart`: their texts are replaced, and
  the commit in their labels is marked where it is named (`bisectCommitLabel`
  in `helpers/fork_bisect_texts.go`).

- `pkg/utils/promptmark` (fork) marks spans of prompt text with a role
  (branch, hash, path, key, label, warning...); `pkg/theme/fork_prompt_marks.go`
  resolves them to the panes' styles. Markers must never reach the screen raw.
- `context/menu_context.go`: `GetDisplayStrings` resolves markers in menu item
  labels (stripped from the first column of a disabled item), and the filter
  getter matches marker-free text (`forkMenuDisplayColumns`,
  `forkPlainColumns` in `context/fork_menu_context.go`). `MenuItem.ID()` is
  the label and may hold markers; it is never drawn.
- `pkg/i18n/fork_upstream_prompt_marks.go` also marks upstream menu labels.
  An entry with `unquote` drops the quotes around its value; one with a nil
  mark only drops them, and the call site marks the value.
- Upstream call sites that mark a menu label's value (each with a `Fork:`
  comment): `controllers/git_flow_controller.go` (finish branch),
  `controllers/filtering_menu_action.go` (filter by path),
  `controllers/branches_controller.go` (three `fromToLabelColumns` calls),
  `controllers/branch_upstream_menu.go` (divergence, upstream reset and
  rebase labels).
- `controllers/helpers/confirmation_helper.go` `CreatePopupPanel`: resolves
  the markers of a non-editable prompt and strips them from an editable one.
  `prepareConfirmationPanel` no longer bolds the whole prompt, so the marked
  values stand out; error alerts colour themselves in `popup_handler.go`.
- `gui/menu_panel.go` `createMenu`: resolves the markers of a menu prompt
  before it is wrapped and measured.
- `controllers/helpers/confirmation_helper.go` `TooltipForMenuItem`: resolves
  the markers of a menu item's tooltip, which may reuse a marked prompt; both
  the tooltip's measurement and its content come from this function.
- `pkg/i18n/fork_upstream_prompt_marks.go` marks upstream English prompts in
  place by substring; its test fails when an upstream rewording removes a
  marked substring. Update or drop the entry then.
- When merging, check that any new upstream path that displays a popup or
  menu prompt goes through one of these points.

### Running commands

- `oscommands/cmd_obj_runner.go` (replacement): the four run paths
  (`RunWithOutputAux`, `RunWithOutputsAux`, `RunAndProcessLines`,
  `runAndStreamAux`, with and without a pty) no longer use `cmd.CombinedOutput`,
  `cmd.Run`, `cmd.StdoutPipe` or exec's own output copying. Each starts its
  command through `startOutputRun`, `startStreamRun` or `startPtyRun`, which
  register it in `RunningCommands` once it has started, and each defers
  `run.end()`. The output is copied on goroutines of the run, which stops
  waiting for it after a grace period (see `running_commands.go`). A run's
  `cmdHandler` no longer has `wait`; `runAndStreamAux` calls `run.finish`.
  Keep: the credential prompt (`processOutput`), `SuppressOutputUnlessError`,
  `IgnoreEmptyError`, and the `Buffer` stdin of a non-pty stream. Any upstream
  change to these paths must be re-applied in the new shape.
- `oscommands/os.go`: `NewOSCommand` creates the `RunningCommands` and gives it
  to the runner. `OSCommand.RunningCommands()` is how the UI reaches it. Out of
  scope and not registered: `PipeCommands`, the terminal handoff
  (`gui.runSubprocess`) and the main view's tasks (`pkg/tasks`).
- `oscommands/running_commands.go` (new): `RunningCommands` (`List`, `Stop`) and
  the stop itself: SIGTERM to the command and its descendants, SIGKILL after
  five seconds, and `ErrCommandStopped` with the text "Stopped `…`.". The
  periods are fields so that tests can shorten them.
- `oscommands/process_tree_unix.go` finds the descendants with one
  `ps -Ao pid=,ppid=,lstart=,comm=`; `GitProcessRunning` (`process_tree.go`)
  looks for a process named git or git.exe in the same listing. A process that is no longer a child of the
  command (its parent has exited) is signalled only if the same pid with the
  same `lstart` was found at the stop. `process_tree_windows.go` terminates
  the tree at once, from a Toolhelp snapshot, and compares creation times.
  Windows has no SIGTERM. What the snapshot misses of a pty's processes ends with
  the pty's job object, when the pty is closed.
- `oscommands/cmd_obj.go`: `RunForStdout` returns only what a query wrote to
  stdout. Upstream's `RunWithOutput` mixes in stderr, where git writes warnings
  even when it succeeds (an ambiguous ref name, a line ending conversion).
  Fork code that parses a command's output or hands it on as data uses
  `RunForStdout`. In upstream's files these calls were changed: `WorktreeFileDiff`
  in `working_tree.go`, the file lists in `commit_file_loader.go`, and the copies in
  `commits_files_controller.go` and `diff_helper.go`.
- `git_cmd_obj_runner.go`: `retryOnLockError` does not retry a stopped
  command, even when its output mentions `index.lock`.
- `controllers/fork_auth_retry.go` needs no guard for a stopped fetch: the
  check requires Git's `Authentication failed` line at the end of the error,
  which the stop text never has.
- `oscommands/read_only_commands.go` (new): `ReadsOnly`, `StopsWithoutAsking`
  and `Subcommand` classify git commands by subcommand. Add a subcommand
  there only after checking that it never writes. Global options are skipped
  by `gitSubcommand`; an unknown one makes the command not read-only. `clone`
  is in `StopsWithoutAsking` although it writes: it writes only the new folder,
  which Git removes when it stops.

### Stopping a running command

A running history search (`w m`, `w t`) is stopped by Escape too: its process is the
one in `RunningCommands` whose arguments equal `HistorySearchArgs`
(`helpers/fork_history_search.go`, `stopHistorySearchCommand`). Its stop is not an
error; the toast says that older commits may be missing.

Escape stops the Git command that the status line names (see the user guide,
"Stopping a long operation"). The status line shows the time and command after
three seconds, and this is the fork's code for it.

- `gocui/gui.go`: `OnBlockedEscape` is offered each Escape that would be
  buffered while input is blocked; a handled Escape is not buffered. The
  check is in `handleEvent`, after the let-through test, so a popup that is let
  through still gets its Escape. Upstream's `handleEvent` is otherwise
  unchanged.
- `status/status_manager.go`: `NewStatusManager` takes the translations; a
  waiting status keeps the time its operation began, across pauses (the
  handle's `since`); `GetStatusString` shows the statuses through
  `displayedStatus` and `statusText` (`status/fork_running_time.go`), which
  holds the time, the command, the stopping mark, the half-screen limit and the
  choice of command. `addStatusSince` is `addStatus` with that start time.
  The spinner is appended as before.
- `status/fork_running_time.go` (new): `SetRunningCommands`, `SetScreenWidth`,
  `AddInlineStatus`, `OperationCount`, `StoppableCommand`, `MarkStopping`,
  `RemoveStatus`. The command delay is a field, `now` the clock, for tests.
- `gui.go`: `NewStatusManager(cmn.Tr)`; `SetRunningCommands` gets
  `OSCommand.RunningCommands().List`; `OnBlockedEscape` is set beside
  `OnSearchEscape`.
- `layout.go`: `SetScreenWidth` after `g.Size()`, so that the status takes at
  most half of the screen.
- `controllers/helpers/inline_status_helper.go`: an inline status is also added
  to the status line (`showInStatusLine`), with the operation's start time, and
  removed when the operation stops or pauses. The constructor takes the
  `AppStatusHelper`, which adds it through `AddInlineStatus` so that the render
  loop runs.
- `controllers/helpers/app_status_helper.go`: `AddInlineStatus`, `RemoveStatus`.
- `controllers/helpers/fork_blocked_input.go` (new): `blockedInputLet`, the
  let-through of a popup that a blocked operation waits on. It was
  `CredentialsHelper.letInputThrough`; `credentials_helper.go` now holds one.
  Keep the rule that a popup that was not shown does not let input through.
- `controllers/helpers/fork_stop_operation_helper.go` (new): `Escape`,
  `EscapeEnabled`, `EscapeDescription`. Stopping is off the UI thread (`Stop`
  runs `ps`); the question is a popup queued like the credential prompt, and
  it closes itself when its command ends. A command that wrote is checked for
  `index.lock` (`fork_stop_index_lock.go`) after it has ended.
- `controllers/helpers/helpers.go`, `controllers.go`: the `StopOperation`
  helper; `InlineStatus` takes `AppStatus`.
- `controllers/helpers/fork_stop_operation_helper.go` `commandLockPath`: a clone
  never asks about the open repository's `index.lock`. Keep that when merging.
- `controllers/quit_actions.go`: `Escape` stops a command where it would do
  nothing else, before `QuitOnTopLevelReturn` and at its end; `EscapeEnabled`
  and `EscapeDescription` say so.
- `controllers/sync_controller.go` (`pushAux`): a stopped push refreshes, since it
  may have moved the remote branch.
- `controllers/helpers/gpg_helper.go`: a stopped commit returns the stop's error,
  not the one that says the commit failed.
- `oscommands/process_tree.go`, `process_tree_windows.go`: `processEntry.name`
  and `GitProcessRunning`, used for the `index.lock` question.
- `oscommands/read_only_commands.go`: `Subcommand`.
- `i18n/fork_english.go`: the texts of the stop, the status line and the lock
  file question.
- `pkg/integration/tests/sync/stop_fetch_with_escape.go` and
  `pkg/integration/tests/commit/stop_commit_with_escape.go` run the stop of a
  fetch and of a commit, and `interactive_rebase/stop_drop_with_escape.go` and
  `stop_question_closes.go` that of a rebase that blocks input. They wait the
  three seconds, and act in `TestDriver.WhileBusy`
  (`integration/components/test_driver.go`, `assertion_helper.go`,
  `gui/gui_driver.go`), where steps don't wait for lazygit to be idle and
  assertions retry.

### Other

- Full listing of a commit's files: `filetree/commit_file_tree.go` adds two
  unexported methods to `ICommitFileTree`, and
  `filetree/commit_file_tree_view_model.go` holds the listing mode and one
  `CollapsedPaths` per listing (`filetree/commit_file_listing.go` swaps them).
  `context/commit_files_context.go` keeps both title formats
  (`context/commit_files_listing.go`). `presentation/files.go`
  `getCommitFileLine` renders a blank status for an unchanged file so names
  stay aligned.
- File content in the full listing: `commits_files_controller.go`
  `GetOnRenderToMain` first offers the node to `renderFullListingFileContent`
  (`fork_commit_file_content.go`), and `CommitFilesContext.GetDiffMainViewType`
  returns `DiffMainViewTypeNone` while content is shown, so main-view diff
  actions stay off. The decision is `context.CommitFileShowFor`. The content
  renders through `types.FileContentTask`: `main_panels.go` `runTaskForView`
  has a case for it, and `tasks_adapter.go` `newCmdTask` delegates to
  `newCmdTaskWithRender` so the render (`fork_file_content.go`) can read the
  first 8000 bytes to detect a binary file before streaming the rest.
- Folder listing and submodule view in the full listing: `GetOnRenderToMain`
  offers the node to `renderFullListingFolderOrSubmodule`
  (`controllers/fork_commit_folder.go`, `fork_commit_folder_listing.go`),
  after file content. They render through `types.LoadedStringTask`, which
  `main_panels.go` `runTaskForView` runs (`gui/fork_loaded_string.go`).
  `git_commands/fork_commit_file_listing.go` `GetTreeEntries` reads a
  folder's entries with sizes (`ls-tree -l`), and the merge marks changed
  submodules from the commit's tree.
- The built-in highlighter is `gui/fork_file_highlight.go` (chroma, vendored),
  and it draws every file's contents. A file's lexer comes from
  `highlight.ForFile`, which takes the file's name and first line. `main_view_render.go` `renderSpec` gains
  `isSuperseded`, set in `tasks_adapter.go` `newCmdTaskWithRender`, so a file
  render can set the main view's subtitle only while it is still current.
- Commands in the full listing (`fork_commit_file_listing_commands.go`):
  `commits_files_controller.go` adds changed-file disabled reasons to `x`,
  `e d d`; `discard` acts on
  `changedFilesUnder` instead of every file under the nodes; `pathsForDiff`
  uses `fullListingDiffPaths`, and `GetOnRenderToMain` and
  `copyDiffToClipboard` treat an empty path list as nothing changed (an empty
  pathspec would mean the whole commit). `historical_diff_actions.go`
  `canHistoricalFileDiff` gates `d p`. `CommitFileTreeViewModel.ChangedFilesUnder`
  counts only changed files. An upstream change that iterates the commit files
  for a diff operation must use the changed files too.

- `controllers/remotes_controller.go` `fetchAndCheckout` (replacement): the
  upstream body is now `fetchAndCheckoutReviewed`, and `fetchAndCheckout` runs
  the refspec review from `controllers/fork_fetch.go` before it, so every
  Remotes fetch, including the ones that check out a branch afterwards, is
  reviewed. Keep that wrapper when merging.
- `pkg/gui/background.go` `backgroundFetch`: skips the fetch when
  `fork_background_fetch.go` finds a remote it would fetch whose refspecs write
  into local branches, with a once-per-session notice. The
  `forkFetchGuard` field on `BackgroundRoutineMgr` holds that notice's state.
- `helpers/repos_helper.go` `switchToLocation`: shows "Loading…" in every
  side and main pane and draws it with `ForceFlushViewsContentOnly` before
  the synchronous switch. If the switch fails before the new repo is in place
  (including a failure of `onNewRepo`), the deferred restore puts back the
  working directory and process environment it snapshotted, and renders the
  current repo again (`restoreCurrentRepo`, `helpers/fork_repo_switch.go`).
  Keep the named error result the deferred restore relies on. The
  `RecordCurrentDirectory` call (the shell hand-off file,
  `LAZYGIT_NEW_DIR_FILE`) runs after `onNewRepo` succeeds; upstream ran it
  before. The not-a-repo VerifyInGitRepo failure returns `notAGitRepoError`,
  which the `s n` prompt checks with `errors.As` (`fork_open_repo_path.go`).
  The `ReposHelper.repoPathSeq` field belongs to `s n`.
- `helpers/repos_helper.go` `switchRefusedBecauseBusy`: also refuses while
  `ReposHelper.cloneRunning` is set (`n c`), because before the first open the
  busy check does not look. `n c` and `n r` (`fork_clone.go`,
  `fork_create_repo.go`, `fork_create_repo_checks.go`, `fork_repo_folders.go`,
  all new) open their folders with `openFolderPrompt` in `fork_open_repo_path.go`,
  which shares the suggestions and Tab completion of `s n`. Their Git work runs
  on a worker, and the switch after it goes through `afterOperation`
  (`fork_clone.go`): a switch is refused while a task runs, so the worker's own
  task ends first.
- `gocui/gui.go` `Busy` also ignores `drainedTask`, the task of an event that
  `processRemainingEvents` runs (`hasBusyForegroundTaskExcept` takes several
  tasks). Upstream calls `Busy` only from key handlers; the fork also switches
  repositories from callbacks, which would count themselves as busy.
- `keybindings.go` (Status with a repository open) and `fork_empty_workspace.go`
  (no repository): `repo.clone` and `repo.create`. `repo.initialize` and
  `confirmEmptyInit` were removed with `i`. Keys are in `keymap/default_paths.go`.
- `pkg/gui/gui.go` `loadNewRepo`: a switch's refresh sets
  `ThenIfRepoUnchanged` to the "Opened <repo>" toast (`fork_repo_switch.go`).
  Integration tests that switch repos must expect that toast.
- `pkg/gui/gui.go` `onNewRepo`: nothing is published until the new repo's Git
  command and config are loaded (`PrepareRepoUserConfig`) and the language is
  checked (`checkRepoSwitchLanguage`, `pkg/gui/fork_repo_switch_check.go`, which
  uses `onUserConfigLoaded`'s own condition and call). Then the config
  (`CommitRepoUserConfig`) and `gui.git` are published together. Keep that
  order when merging. The function also queues the startup notices in a fixed order
  (`queueForkUsageResetNotice`, `showForkIgnoredKeyConfigNotices`). They are shown one after another, each
  for its full time, by the queue in `fork_startup_notices.go`, which does not
  change the status manager. Its `forkNoticeDuration` repeats the status
  manager's inline two seconds for info toasts and must match it. The
  runtime usage reset in `fork_command_usage.go` also goes through the queue.
  It calls `updateForkTerminalTitle`
  (`fork_terminal_title.go`) after the key-config notices, so startup and
  every repository switch set the terminal title. tcell saves and restores the
  terminal's title itself; keep that behaviour in mind when upstream changes
  screen setup. The harness reads the title through
  `gocui.MockTerminalTitle` (`pkg/gocui/fork_mock_title.go`),
  `GuiDriver.TerminalTitle` and `TestDriver.ExpectTerminalTitle`.

- `pkg/app/daemon/daemon.go`: registers `DaemonKindCombineRebase`.
- `AGENTS.md`: replaced by the fork's short version; expect a conflict on
  every merge and keep the fork's file, folding in relevant upstream technical
  constraints deliberately.
- `justfile` `dist` recipe and `/dist/` in `.gitignore`; the build scripts set
  `buildSource=forkDist`. Only `buildBinary` builds may self-update, so
  `pkg/updates/updates.go` `CanSelfUpdate` gates both the background update
  check and `Update`. Keep these gates when merging the updater.
- `test/default_test_config/config.yml`: commented legacy key overrides for
  scenarios.

### Binding metadata only

These files only gained `CommandID`/`Verb` metadata on bindings or menu items.
Conflicts there are mechanical; keep upstream's change and re-add the
metadata:

In `pkg/gui/controllers/`: `confirmation_controller.go`,
`context_lines_controller.go`,
`edit_config_action.go`, `filter_controller.go`, `filtering_menu_action.go`,
`git_flow_controller.go`, `list_controller.go`, `menu_controller.go`,
`rename_similarity_threshold_controller.go`, `search_controller.go`,
`search_prompt_controller.go`, `side_window_controller.go`,
`snake_controller.go`, `status_controller.go`, `submodules_controller.go`,
`workspace_reset_controller.go`, `worktrees_controller.go`. In `helpers/`:
`branches_helper.go`, `diff_line_file_menu.go`, `worktree_helper.go`. Also
`pkg/gui/extras_panel.go`.

These files also changed behaviour and are not metadata-only. Keep them with
their integration entries: `bisect_controller.go` (the commit-selection guard in
`GetKeybindings`), `tags_controller.go` (the `w b`, `w v` and placement
bindings), `helpers/refresh_helper.go` and
`helpers/repos_helper.go` (Helpers), and
`pkg/gui/services/custom_commands/keybinding_creator.go`, which computes each
custom command's identity (Palette).

`go run new-features/inventory/check_annotations.go -base <commit> <files…>`
confirms that a file differs from a baseline only in this metadata. On the 29
files above it passes 24; the five named here fail.

### Upstream tests

Modified upstream tests fall into a few groups; update new upstream tests in
the same way:

- Scenarios that rely on automation now off by default set it explicitly (for
  example `AutoStageResolvedConflicts = true`).
- Scenarios through reviewed flows confirm the review
  (`ReviewBranchRebase` and similar helpers in
  `pkg/integration/components/common.go`).
- Per-repo config scenarios write `lazygitk.yml`.
- `sync/push_stacked_branches` now proves single-branch push, and the stack-push success upstream's version covered was removed by design.
- Scenarios that start a rebase from Commits with `e` or the quick-start key use
  `StartInteractiveRebaseFromSelection` or `StartInteractiveRebaseForBranch`, and
  scenarios that move or drag commits start a rebase first.
- Scenarios that press Space in Commits to open a commit's files press `v`
  instead; Space toggles the selection there.
- `controllers/fork_daemon_main_test.go` adds a `TestMain` to the controllers
  package. It handles the daemon invocation, because a test that starts a real
  interactive rebase runs the test binary as the sequence editor. Keep one
  `TestMain` per package when upstream adds its own.
- `TestBackgroundDefaultsAreDerivedFromTheBackgroundColor` calls
  `themeDefaults` directly.
- The shared fixture disables fetch/file/ref polling. Its `commandBindings` give
  one key each to the next and previous change, which the built-in view has only
  on key paths; see `PressNextChange` and `PressPreviousChange` of the view driver.
- Scenarios read the built-in views, as users do: `+ text` and `- text` after the
  line numbers, no `@@` lines, and a commit's page that is read-only. An upstream scenario
  that reads Git's diff is rewritten on merge. Git's diff is still shown for a path
  with a control character, which a few scenarios use on purpose.
- The view driver's selected line is the line of the buffer, also below wrapped
  lines (`getSelectedLineIdx`).
- `graph_test.go` `TestRenderPipeSet`: three box-drawing cases with a
  selected commit expect the other commits' lines to be kept
  ("terminating hook and starting hook, selected", "starting and terminating
  pipe sharing some space, with selection", "when previous commit is
  selected, not a merge commit, and spawns a continuing pipe"). Update new
  upstream selection cases the same way.
- Six upstream scenarios were deleted: `interactive_rebase/move` and
  `interactive_rebase/swap_with_conflict` (their in-rebase versions remain),
  `cherry_pick/cherry_pick_across_worktrees`,
  `cherry_pick/cherry_pick_range_after_paste`, `commit/history` and
  `commit/history_complex`. Do not restore them without checking the fork's
  replacement behaviour for each.

Integration components gained `ExpectClipboard`, `ExplicitSelection`, `Views().Extras()`, a
menu `Content` matcher, `ReviewBranch*` helpers and `Git().SameCommitAs`. Drivers need `Title()` and
`Content()` on a confirmation and `Title()` on a menu before confirming.
