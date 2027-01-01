package context

import "github.com/jesseduffield/lazygit/pkg/gui/types"

func NewContextTree(c *ContextCommon) *ContextTree {
	commitFilesContext := NewCommitFilesContext(c)

	tree := &ContextTree{
		Global: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:                  types.GLOBAL_CONTEXT,
				View:                  nil, // TODO: see if this breaks anything
				WindowName:            "",
				Key:                   GLOBAL_CONTEXT_KEY,
				Focusable:             false,
				HasUncontrolledBounds: true, // setting to true because the global context doesn't even have a view
			}),
		),
		// Fork: see fork_file_comparison.go.
		Status: NewStatusContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:       types.SIDE_CONTEXT,
				View:       c.Views().Status,
				WindowName: "status",
				Key:        STATUS_CONTEXT_KEY,
				Focusable:  true,
			}),
		),
		Files:           NewWorkingTreeContext(c),
		Submodules:      NewSubmodulesContext(c),
		Menu:            NewMenuContext(c),
		Remotes:         NewRemotesContext(c),
		Worktrees:       NewWorktreesContext(c),
		RemoteBranches:  NewRemoteBranchesContext(c),
		LocalCommits:    NewLocalCommitsContext(c),
		CommitFiles:     commitFilesContext,
		ReflogCommits:   NewReflogCommitsContext(c),
		SubCommits:      NewSubCommitsContext(c),
		Branches:        NewBranchesContext(c),
		Tags:            NewTagsContext(c),
		Stash:           NewStashContext(c),
		Suggestions:     NewSuggestionsContext(c),
		Normal:          NewMainContext(c.Views().Main, "main", NORMAL_MAIN_CONTEXT_KEY, c),
		NormalSecondary: NewMainContext(c.Views().Secondary, "secondary", NORMAL_SECONDARY_CONTEXT_KEY, c),
		// Fork: the blame view, see fork_blame_context.go.
		Blame: NewBlameContext(c),
		// Fork: the pane 0 merge and diff editors.
		MergeWorkspace: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
			Kind: types.MAIN_CONTEXT, View: c.Views().MergeWorkspace, WindowName: "main", Key: MERGE_WORKSPACE_CONTEXT_KEY, Focusable: true, HasSelectableContent: true,
		})),
		DiffEditor:    NewDiffEditorContext(c),
		Confirmation:  NewConfirmationContext(c),
		Prompt:        NewPromptContext(c),
		CommitMessage: NewCommitMessageContext(c),
		CommitDescription: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:                  types.PERSISTENT_POPUP,
				View:                  c.Views().CommitDescription,
				WindowName:            "commitDescription",
				Key:                   COMMIT_DESCRIPTION_CONTEXT_KEY,
				Focusable:             true,
				HasUncontrolledBounds: true,
			}),
		),
		Search: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:       types.PERSISTENT_POPUP,
				View:       c.Views().Search,
				WindowName: "search",
				Key:        SEARCH_CONTEXT_KEY,
				Focusable:  true,
			}),
		),
		CommandLog: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:       types.EXTRAS_CONTEXT,
				View:       c.Views().Extras,
				WindowName: "extras",
				Key:        COMMAND_LOG_CONTEXT_KEY,
				Focusable:  true,
			}),
		),
		Snake: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:       types.SIDE_CONTEXT,
				View:       c.Views().Snake,
				WindowName: "files",
				Key:        SNAKE_CONTEXT_KEY,
				Focusable:  true,
			}),
		),
		Options:       NewDisplayContext(OPTIONS_CONTEXT_KEY, c.Views().Options, "options"),
		AppStatus:     NewDisplayContext(APP_STATUS_CONTEXT_KEY, c.Views().AppStatus, "appStatus"),
		SearchPrefix:  NewDisplayContext(SEARCH_PREFIX_CONTEXT_KEY, c.Views().SearchPrefix, "searchPrefix"),
		Information:   NewDisplayContext(INFORMATION_CONTEXT_KEY, c.Views().Information, "information"),
		Limit:         NewDisplayContext(LIMIT_CONTEXT_KEY, c.Views().Limit, "limit"),
		StatusSpacer1: NewDisplayContext(STATUS_SPACER1_CONTEXT_KEY, c.Views().StatusSpacer1, "statusSpacer1"),
		StatusSpacer2: NewDisplayContext(STATUS_SPACER2_CONTEXT_KEY, c.Views().StatusSpacer2, "statusSpacer2"),
	}

	// Fork: see fork_dir_diff.go.
	tree.DirDiff = NewDirDiffContext(c, tree.Status)

	// Fork: the list of every file of the working tree, see fork_all_files.go.
	tree.AllFiles = NewAllFilesContext(c)

	// Fork: list views never scroll sideways to a search match (see fork_list_search_scroll.go).
	tree.keepListViewsOriginXOnSearch()
	return tree
}
