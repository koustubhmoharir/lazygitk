package types

import "github.com/jesseduffield/lazygit/pkg/gocui"

type Views struct {
	Status         *gocui.View
	Submodules     *gocui.View
	Files          *gocui.View
	Branches       *gocui.View
	Remotes        *gocui.View
	Worktrees      *gocui.View
	Tags           *gocui.View
	RemoteBranches *gocui.View
	ReflogCommits  *gocui.View
	Commits        *gocui.View
	Stash          *gocui.View

	Main      *gocui.View
	Secondary *gocui.View
	// Fork: the blame view, in the main window (see fork_blame_pair.go).
	Blame *gocui.View
	// Fork: the merge and diff editors, in the main window (see fork_diff_editor_context.go).
	MergeWorkspace *gocui.View
	DiffEditor     *gocui.View

	Options           *gocui.View
	Confirmation      *gocui.View
	Prompt            *gocui.View
	Menu              *gocui.View
	MenuFilterFrame   *gocui.View
	MenuFilter        *gocui.View
	CommitMessage     *gocui.View
	CommitDescription *gocui.View
	CommitFiles       *gocui.View
	// Fork: the paths that differ between two directories (n d).
	DirDiff       *gocui.View
	SubCommits    *gocui.View
	Information   *gocui.View
	AppStatus     *gocui.View
	Search        *gocui.View
	SearchPrefix  *gocui.View
	StatusSpacer1 *gocui.View
	StatusSpacer2 *gocui.View
	Limit         *gocui.View
	Suggestions   *gocui.View
	Tooltip       *gocui.View
	Extras        *gocui.View

	// for playing the easter egg snake game
	Snake *gocui.View

	// Fork: the list of every file of the working tree, in the files window (see fork_all_files.go).
	AllFiles *gocui.View
}
