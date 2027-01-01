package keymap

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
)

// defaultPaths contains fork-owned normal-command routes. Paths are compiled
// once from config labels and normalized for command-key matching.
// defaultPathRanks orders every path prefix by its first declaration in
// defaultPaths, keyed by commandPathID.
var defaultPaths, defaultPathRanks = buildDefaultPaths()

func buildDefaultPaths() (map[string][][]gocui.Key, map[string]int) {
	paths := map[string][][]gocui.Key{}
	ranks := map[string]int{}
	add := func(ids, labels string) {
		path := make([]gocui.Key, 0, strings.Count(labels, " ")+1)
		for _, label := range strings.Fields(labels) {
			key, ok := config.KeyFromLabel(label)
			if !ok || !key.IsSet() {
				panic("invalid internal default key label: " + label)
			}
			path = append(path, gocui.NormalizeCommandKey(key))
		}
		for i := range path {
			id := commandPathID(path[:i+1])
			if _, known := ranks[id]; !known {
				ranks[id] = len(ranks)
			}
		}
		for _, id := range strings.Fields(ids) {
			paths[id] = append(paths[id], append([]gocui.Key(nil), path...))
		}
	}

	// Core actions and context-specific aliases.
	// Fork: the order of these lines is that of the d menu: w, b, c, d, p on commits and
	// w, s, c in Files.
	add("diff.commit.worktree diff.history-file.worktree diff.working-file.head diff.ref.worktree", "d w")
	add("diff.working-file.staged", "d s")
	add("diff.commit.since-split diff.ref.since-split", "d b")
	add("diff.commit.selected-commit diff.history-file.selected-commit diff.working-file.selected-commit diff.ref.other", "d c")
	add("diff.commit.pair diff.ref.pair", "d d")
	add("diff.commit.previous diff.history-file.previous", "d p")
	add("diff.commit.worktree.external-tool diff.history-file.worktree.external-tool diff.working-file.head.external-tool", "e d w")
	add("diff.commit.previous.external-tool diff.history-file.previous.external-tool", "e d p")
	add("diff.working-file.staged.external-tool", "e d s")
	add("diff.commit.selected-commit.external-tool diff.history-file.selected-commit.external-tool diff.working-file.selected-commit.external-tool", "e d c")
	add("diff.comparison.reverse", "d r")
	add("merge.review.filter", "w s")
	add("diff.commit.review-merge diff.history-file.review-merge", "d m")
	add("diff.comparison.take-files", "x")
	add("conflict.open-merge-tool-selected", "e m")
	add("tag.push branch.push-current branch.push-selected", "p")
	add("remote.fetch repo.fetch", "f")
	add("branch.rename stash.rename commit.reword", "f2")
	add("file.edit file.edit-line", "e e")
	add("remote.edit-url submodule.edit-url worktree.edit-menu", "f2")
	add("commit.edit", "g e p")
	add("file.open", "e o")
	add("worktree.open-editor", "e w")
	add("commit.open-browser", "e b")
	add("app.context-menu", "<f10>")
	add("app.refresh", "f5")
	add("branch.delete-menu remote-branch.delete remote.delete tag.delete-menu stash.drop commit.drop submodule.delete worktree.remove-menu", "delete")
	// Fork: x takes the other side's lines in a working file's built-in comparison (controllers/fork_working_file_edit.go).
	// A commit's diff is read-only, and discarding a file from a commit has no key (Design.md), so the
	// palette runs it.
	// Fork: x in the list of n d copies or deletes files (controllers/fork_dir_file_actions.go).
	add("file.discard-menu diff.working-file.take diff.directory.file-menu", "x")
	// Fork: x in All files deletes ignored files from disk, as Discard is x in Files (fork_all_files_delete.go).
	add("file.delete-ignored", "x")
	add("commit.amend-head commit.amend-selected", "a")
	add("branch.rebase-current-onto-selected branch.rebase-current-onto-selected-commit", "r")
	add("branch.merge-selected-into-current", "m")
	add("branch.fast-forward-selected", "b f")
	add("branch.reset.hard", "s h")
	add("branch.reset.mixed", "s m")
	add("branch.reset.soft", "s s")
	add("branch.checkout remote-branch.checkout tag.checkout commit.checkout-menu", "s c")
	add("commit.checkout-detached", "s d")
	add("branch.place-at-selected-commit", "n b")
	add("file.ignore-menu", "i")
	// Fork: z u and z r undo and redo the unsaved edits of a working file's built-in comparison
	// (controllers/fork_working_file_keys.go).
	add("diff.working-file.undo", "z u")
	add("diff.working-file.redo", "z r")
	add("diff.working-file.undo", "<c-z>")
	add("diff.working-file.redo", "<c-y>")
	// Fork: Ctrl+S saves the side that is edited, and F6 switches the side in Staged and Working.
	add("diff.working-file.save", "<c-s>")
	add("diff.working-file.switch-side", "<f6>")
	// Fork: Enter opens the built-in view's editor of a working file, and the editor's own commands
	// have their keys there: Escape goes back to the diff, and Ctrl+S and F6 act on the side being
	// edited. Ctrl+Z and Ctrl+Y are the editor's own undo and redo, typed in the editor (controllers/fork_diff_editor_controller.go).
	add("diff.working-file.edit", "<enter>")
	add("diff.editor.back", "<esc>")
	add("diff.editor.save", "<c-s>")
	add("diff.editor.switch-side", "<f6>")
	add("app.quit", "q")
	add("app.command-palette", "?")
	add("search.open commit.search", "/")
	// Fork: F3 and Shift+F3 go to the occurrences of the text filter, where no search is running (see
	// controllers/fork_commit_view_occurrence_keys.go).
	add("search.next-occurrence", "<f3>")
	add("search.previous-occurrence", "<shift+f3>")
	add("app.shell-command", ":")
	add("ui.screen.next-mode", "=")
	add("ui.screen.next-mode", "+")
	add("ui.screen.previous-mode", "-")
	add("file.toggle-stage diff.toggle-text", "space")
	// Fork: Space also toggles the selected lines in the custom patch.
	add("patch.toggle-selection patch.remove-selection", "space")
	add("navigation.diff.next-hunk", "]")
	add("navigation.diff.previous-hunk", "[")
	add("navigation.diff.next-file", "}")
	add("navigation.diff.previous-file", "{")
	// Fork: Ctrl+PageDown and Ctrl+PageUp, or t ] and t [ for terminals that keep those keys, move between tabs
	// (keybindings.go). They do nothing where there is no tab to go to.
	add("navigation.tab.next", "<c-pgdown>")
	add("navigation.tab.previous", "<c-pgup>")
	add("navigation.tab.next", "t ]")
	add("navigation.tab.previous", "t [")
	// Only the shifted characters move commits; , and . stay unbound.
	add("commit.move-up", "<")
	add("commit.move-down", ">")
	// / filters in panes without search; no pane offers both. It replaces t f t.
	add("filter.open", "/")
	add("commit.cherry-pick", "c p")
	// Fork: c n picks without committing, so that the changes are staged (fork_no_commit.go).
	add("commit.cherry-pick-no-commit", "c n")
	// Fork: c c continues from any pane, but c is Files' commit-or-continue key
	// (file.commit-or-continue), so the command tree hides c c in Files.
	add("operation.continue-in-progress", "c c")
	// Fork: in Files, c commits or continues (fork_file_commit_or_continue.go).
	add("file.commit-or-continue", "c")
	add("commit.combine-selected", "g c")
	// Fork: one flat copy menu. Each second key has the same meaning in every
	// panel that offers it. Nested copy menus keep no default route.
	add("clipboard.copy-branch-name clipboard.copy-tag-name clipboard.copy-submodule-name clipboard.copy-file-name", "y n")
	add("clipboard.copy-file-path", "y p")
	add("clipboard.copy-absolute-file-path", "y f")
	add("clipboard.copy-history-file-content", "y c")
	add("clipboard.copy-commit-hash", "y h")
	add("clipboard.copy-abbreviated-commit-hash", "y i")
	add("clipboard.copy-commit-subject", "y s")
	add("clipboard.copy-commit-message", "y m")
	add("clipboard.copy-commit-body", "y b")
	add("clipboard.copy-commit-url", "y u")
	add("clipboard.copy-commit-author", "y a")
	add("clipboard.copy-commit-tags", "y t")
	add("clipboard.copy-commit-diff clipboard.copy-working-file-diff clipboard.copy-history-file-diff clipboard.copy-diff-selection", "y d")
	add("clipboard.copy-working-tree-diff", "y w")
	add("branch.copy-pull-request-url", "y r")
	add("clipboard.copy-confirmation", "y y")
	add("tag.create-at-selection tag.create-at-current", "n t")
	add("worktree.create worktree.create-menu", "n w")
	add("remote.create", "n r")
	// Fork: n c clones and n r creates a repository (controllers/helpers/fork_clone.go, fork_create_repo.go).
	// Both are also in the empty workspace, where n r is the same key as in Status.
	add("repo.clone", "n c")
	add("repo.create", "n r")
	add("remote.add-fork", "n f")
	add("submodule.create", "n s")
	add("history-file.checkout", "g v f")
	add("branch.pull-current branch.pull-selected", "g l")
	add("branch.update-current branch.update-selected", "u")
	add("branch.upstream-menu branch.set-upstream-to-selection", "b t")
	add("commit.rebase-interactive", "g i")
	add("bisect.options-menu", "g b")
	add("commit.revert", "g v c")
	// Fork: g v n reverts without committing (fork_no_commit.go).
	add("commit.revert-no-commit", "g v n")
	add("branch.merge-rebase-menu", "g o")
	add("branch.git-flow-menu", "g y")
	add("commit.mark-rebase-base", "g r b")
	add("commit.mark-pick", "g r p")
	add("branch.move-commits-to-new", "g m n")
	add("commit.create-with-editor", "e c")
	add("commit.create-without-hooks", "g e n")
	add("commit.reword-with-editor", "e r")
	add("commit.edit-attributes-menu", "g e a")
	add("branch.create-pull-request", "e p c")
	add("branch.pull-request-menu", "e p o")
	add("branch.open-pull-request commit.open-pull-request diff.open-line-pull-request", "e p v")
	add("stash.create", "g s s")
	add("stash.create-menu", "g s o")
	add("stash.pop", "g s p")
	add("stash.apply", "g s a")
	add("patch.toggle-file-selection patch.toggle-selection patch.remove-selection", "g h t")
	add("patch.toggle-all-file-selection", "g h a")
	add("patch.options-menu", "g h o")
	add("submodule.update", "g u s")
	add("submodule.initialize", "g u i")
	add("submodule.bulk-menu", "g u b")
	add("branch.reset-upstream-menu", "g z u")
	add("worktree.discard-menu", "g z w")
	// Fork: g p prunes the remote-tracking branches that the remote no longer has (controllers/fork_remote_prune.go).
	add("remote.prune remote-branch.prune", "g p")
	// Fork: g n sets the name and email of commits (controllers/fork_identity.go).
	add("repo.identity", "g n")
	// Fork: Enter goes in (the inspection key) in every side pane, Files included.
	// The projection narrows each pane to its own inspection key
	// (fork_command_projection.go).
	add("remote.view-branches navigation.open-commits navigation.open-diff-files navigation.open-history-file-diff navigation.focus-diff file.enter submodule.enter", "enter")
	add("navigation.focus-diff", "v")
	// Fork: in Files, v chooses how to go into a conflicted file or submodule entry
	// (fork_files_inspect_menu.go). Declared in menu order: r, s, d. Inapplicable
	// routes are left out, so other entries get no menu. v d also lists the commit
	// listings' changed files, but those routes are in other views.
	add("file.inspect.resolve", "v r")
	add("file.inspect.submodule", "v s")

	add("file.inspect.diff", "v d")
	// Fork: v i says why the file is ignored, in Files and in All files (fork_ignore_explain.go).
	add("file.explain-ignore", "v i")
	// Fork: v b blames the file, or the line of a diff, in the blame view (fork_blame_open.go); in the
	// blame view it blames the version before the line's commit.
	add("blame.open", "v b")
	add("blame.show-message", "<shift+enter>")
	// Fork: t d m detects moved and copied lines in the blame view (fork_blame_toggle_moves.go).
	add("blame.toggle-moves", "t d m")
	// Fork: repository and worktree switching live under s (roadmap items 14 and 18).
	add("repo.switch-menu", "s r")
	add("repo.open-path", "s n")
	add("diff.compare-directories", "n d")
	add("diff.compare-files", "n f")
	add("diff.scratch", "n s")
	// Fork: in the list of n d, Enter opens a folder or goes to a file's diff.
	add("diff.directory.open", "<enter>")
	add("worktree.switch", "s w")
	add("diff.commit.external diff.history-file.external diff.ref.external diff.working-file.external", "e d d")
	add("diff.history-file.working-file", "e d f")
	add("diff.toggle-whitespace", "t d w")
	add("diff.context.increase", "t d +")
	add("diff.context.decrease", "t d -")
	add("diff.toggle-whole-file", "t d a")
	add("diff.toggle-whole-file", "~")
	// Fork: the built-in view's layout, automatic, side by side or inline (fork_context_lines.go).
	add("diff.cycle-layout", "t d s")
	add("diff.cycle-layout", "\\")
	// Fork: the language that a file's text is coloured as (fork_context_lines.go).
	add("diff.syntax-language", "t d l")
	add("diff.rename-threshold.increase", "t d >")
	add("diff.rename-threshold.decrease", "t d <")
	// Fork: commit scope filters, declared before the menu entries so they list first.
	add("filter.commit-ancestors", "w a")
	add("filter.commit-descendants", "w d")
	// Fork: w a and w d on the selected refs of Branches, Remote branches and Tags.
	add("filter.ref-ancestors", "w a")
	add("filter.ref-descendants", "w d")
	add("filter.ref", "w b")
	// Fork: w v shows the selected item's commit in Commits (fork_show_in_commits.go).
	add("commits.show-selected", "w v")
	// Fork: # in Commits goes to a branch, tag or commit (fork_go_to_ref.go).
	add("commits.go-to-ref", "#")
	// Fork: w s in Commits switches the simplified graph (fork_simplified_graph.go).
	add("history.toggle-simplified-graph", "w s")
	// Fork: Right and Left in Commits expand and collapse rows of the simplified graph.
	add("history.expand-commit-row", "<right>")
	add("history.collapse-commit-row", "<left>")
	add("file.filter-menu", "w s")
	add("file.filter-glob", "w g")
	// Fork: w p, w u, w m, w t and w c are flat filter keys (fork_flat_filter_keys.go); w o loses its key.
	add("filter.by-path", "w p")
	add("filter.by-author", "w u")
	add("filter.by-message", "w m")
	add("filter.by-text", "w t")
	add("filter.clear", "w c")
	add("ui.file-tree.toggle", "t t t")
	add("ui.file-tree.collapse-all", "t t c")
	add("ui.file-tree.expand-all", "t t e")
	add("history.all-branches.next", "t l n")
	add("history.all-branches.previous", "t l p")
	add("commit.log-menu", "t l o")
	add("command-log.options-menu", "t l c")
	add("navigation.focus-command-log", "t l f")
	add("commit.select-current-branch-history", "t l s")
	add("branch.sort-menu remote-branch.sort-menu", "t s o")
	add("config.edit-menu", "e a")
	add("app.check-update", "t a u")
	add("app.suspend", "t a s")
	add("app.quit-without-cd", "t a q")
	add("game.snake", "t a g")
	add("navigation.diff.next-hunk", "t n h")
	add("navigation.diff.previous-hunk", "t p h")
	add("navigation.diff.next-file", "t n f")
	add("navigation.diff.previous-file", "t p f")
	add("navigation.diff.switch-pane", "t n d")
	// Fork: t n d in Files shows the next comparison of a working file (fork_working_file_keys.go).
	add("diff.working-file.next-comparison", "t n d")
	add("diff.jump-to-file-menu", "t n j")
	add("selection.diff.toggle-hunk", "b")
	add("selection.list.toggle-range", "t h r")
	paths["selection.diff.toggle-range"] = nil

	// Fork: Space toggles the commit selection in Commits (selection.commit.toggle).
	// No inspection command has a Space route (Enter and v inspect instead).
	add("selection.commit.toggle", "space")
	// Fork: clears the commit selection and keeps a log filter, which Escape removes first.
	add("selection.commit.clear", "t c")
	// Fork: Space and t c select and clear refs in Branches, Remote branches and Tags, as they do
	// commits in Commits (controllers/fork_ref_multi_select.go).
	add("selection.ref.toggle", "space")
	add("selection.ref.clear", "t c")
	// Fork: Space toggles the selected file in the custom patch in Commit files, as
	// g h t does. Enter shows its diff (navigation.open-history-file-diff).
	add("patch.toggle-file-selection", "space")

	// Fork: the commit listings' v opens a menu: d lists the changed files and f
	// every file of the commit. Commits, Sub-commits and Reflog keep it; the
	// projection drops it elsewhere (forkListingPaths in fork_command_projection.go).
	add("navigation.open-diff-files", "v d")
	// On a collapsed row of the simplified graph Enter lists its commits instead
	add("history.list-row-commits", "enter")
	add("navigation.open-tree-files", "v f")
	add("navigation.open-working-tree-files", "v f")
	// 0 focuses the main view from any pane that has one, after the
	// inspection keys so labels list enter first; Files uses the focus-only ID.
	add("navigation.focus-diff navigation.focus-main", "0")

	// Replaced normal routes, and nested copy menus that moved into the flat y
	// menu, intentionally remain recognized with no path.
	// commit.create lost its Enter route: Files commits through c (see
	// file.commit-or-continue) and the palette keeps the command.
	// commit.discard-file-changes has no key by design (Design.md); the palette runs it.
	for _, id := range strings.Fields("commit.create file.refresh file.copy-menu history-file.copy-menu commit.copy-attribute-menu commit.find-fixup-target branch.create-and-checkout branch.reset-menu branch.checkout-by-name filter.options-menu branch.force-checkout file.toggle-stage-all diff.primary-selection diff.discard-selection commit.discard-file-changes") {
		if _, exists := paths[id]; !exists {
			paths[id] = nil
		}
	}

	return paths, ranks
}

// editorControls are the commands whose default keys are the controls of an editor, which may use
// a Ctrl key (see Design.md): saving and undoing or redoing working edits.
var editorControls = map[string]bool{
	"diff.working-file.save": true,
	"diff.working-file.undo": true,
	"diff.working-file.redo": true,
	"diff.editor.save":       true,
}

// ctrlTabCommands are the tab commands. Ctrl+PageUp and Ctrl+PageDown are their keys beside t [ and t ].
var ctrlTabCommands = map[string]bool{
	"navigation.tab.next":     true,
	"navigation.tab.previous": true,
}

// IsEditorControl reports whether a command is a control of an editor, which the no-Ctrl rule for
// core actions does not cover.
func IsEditorControl(commandID string) bool {
	return editorControls[commandID]
}

// AllowsCtrlDefault reports whether a command's default keys may include a Ctrl key: an editor control,
// or a tab command (Design.md, no Ctrl for core actions).
func AllowsCtrlDefault(commandID string) bool {
	return IsEditorControl(commandID) || ctrlTabCommands[commandID]
}

// DefaultPaths returns cloned default normal-command paths for a known ID.
func DefaultPaths(commandID string) ([][]gocui.Key, bool) {
	paths, ok := defaultPaths[commandID]
	if !ok {
		return nil, false
	}
	cloned := make([][]gocui.Key, len(paths))
	for i := range paths {
		cloned[i] = append([]gocui.Key(nil), paths[i]...)
	}
	return cloned, true
}
