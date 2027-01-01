package gui

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/services/custom_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/status"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

func (gui *Gui) Helpers() *helpers.Helpers {
	return gui.helpers
}

// Note, the order of controllers determines the order in which keybindings appear
// in the keybinding menu: the earlier that the controller is attached to a context,
// the lower in the list the keybindings will appear.
func (gui *Gui) resetHelpersAndControllers() {
	for _, context := range gui.Contexts().Flatten() {
		context.ClearAllAttachedControllerFunctions()
	}
	// Fork: cached bindings capture the controllers and repo state that are
	// replaced here, so the cache is dropped until resetKeybindings repopulates it.
	gui.clearForkBindingCache()

	helperCommon := gui.c
	recordDirectoryHelper := helpers.NewRecordDirectoryHelper(helperCommon)
	reposHelper := helpers.NewRecentReposHelper(helperCommon, recordDirectoryHelper, gui.onSwitchToNewRepo)
	rebaseHelper := helpers.NewMergeAndRebaseHelper(helperCommon)
	refsHelper := helpers.NewRefsHelper(helperCommon, rebaseHelper)
	suggestionsHelper := helpers.NewSuggestionsHelper(helperCommon)
	worktreeHelper := helpers.NewWorktreeHelper(helperCommon, reposHelper, refsHelper, suggestionsHelper)

	setCommitSummary := gui.getCommitMessageSetTextareaTextFn(func() *gocui.View { return gui.Views.CommitMessage })
	setCommitDescription := gui.getCommitMessageSetTextareaTextFn(func() *gocui.View { return gui.Views.CommitDescription })
	getCommitSummary := func() string {
		return gui.Views.CommitMessage.TextArea.GetContent()
	}

	getCommitDescription := func() string {
		return gui.Views.CommitDescription.TextArea.GetContent()
	}
	getUnwrappedCommitDescription := func() string {
		return gui.Views.CommitDescription.TextArea.GetUnwrappedContent()
	}
	commitsHelper := helpers.NewCommitsHelper(helperCommon,
		getCommitSummary,
		setCommitSummary,
		getCommitDescription,
		getUnwrappedCommitDescription,
		setCommitDescription,
	)

	gpgHelper := helpers.NewGpgHelper(helperCommon)
	viewHelper := helpers.NewViewHelper(helperCommon, gui.State.Contexts)
	customPatchHelper := helpers.NewCustomPatchHelper(helperCommon)
	searchHelper := helpers.NewSearchHelper(helperCommon)

	refreshHelper := helpers.NewRefreshHelper(
		helperCommon,
		refsHelper,
		rebaseHelper,
		worktreeHelper,
		searchHelper,
	)
	diffLineHelper := helpers.NewDiffLineHelper(helperCommon)
	filesHelper := helpers.NewFilesHelper(helperCommon)
	externalToolHelper := helpers.NewExternalToolHelper(helperCommon)
	diffHelper := helpers.NewDiffHelper(helperCommon, diffLineHelper, filesHelper, externalToolHelper)
	cherryPickHelper := helpers.NewCherryPickHelper(
		helperCommon,
		rebaseHelper,
	)
	bisectHelper := helpers.NewBisectHelper(helperCommon)
	windowHelper := helpers.NewWindowHelper(helperCommon, viewHelper)
	modeHelper := helpers.NewModeHelper(
		helperCommon,
		customPatchHelper,
		cherryPickHelper,
		rebaseHelper,
		bisectHelper,
	)
	appStatusHelper := helpers.NewAppStatusHelper(
		helperCommon,
		func() *status.StatusManager { return gui.statusManager },
		modeHelper,
	)

	gui.helpers = &helpers.Helpers{
		Refs:            refsHelper,
		Host:            helpers.NewHostHelper(helperCommon),
		CustomPatch:     customPatchHelper,
		Bisect:          bisectHelper,
		Suggestions:     suggestionsHelper,
		Files:           filesHelper,
		AllFiles:        helpers.NewAllFilesHelper(helperCommon),
		WorkingTree:     helpers.NewWorkingTreeHelper(helperCommon, refsHelper, commitsHelper, gpgHelper, rebaseHelper, externalToolHelper),
		Tags:            helpers.NewTagsHelper(helperCommon, commitsHelper, gpgHelper),
		BranchesHelper:  helpers.NewBranchesHelper(helperCommon, worktreeHelper),
		GPG:             helpers.NewGpgHelper(helperCommon),
		MergeAndRebase:  rebaseHelper,
		CherryPick:      cherryPickHelper,
		Upstream:        helpers.NewUpstreamHelper(helperCommon, suggestionsHelper.GetRemoteBranchesSuggestionsFunc),
		AmendHelper:     helpers.NewAmendHelper(helperCommon, gpgHelper),
		FixupHelper:     helpers.NewFixupHelper(helperCommon),
		Commits:         commitsHelper,
		SuspendResume:   helpers.NewSuspendResumeHelper(helperCommon),
		Snake:           helpers.NewSnakeHelper(helperCommon),
		Diff:            diffHelper,
		DiffLine:        diffLineHelper,
		Repos:           reposHelper,
		RecordDirectory: recordDirectoryHelper,
		Update:          helpers.NewUpdateHelper(helperCommon, gui.Updater),
		Window:          windowHelper,
		View:            viewHelper,
		Refresh:         refreshHelper,
		Confirmation:    helpers.NewConfirmationHelper(helperCommon),
		Mode:            modeHelper,
		AppStatus:       appStatusHelper,
		InlineStatus:    helpers.NewInlineStatusHelper(helperCommon, windowHelper, appStatusHelper),
		WindowArrangement: helpers.NewWindowArrangementHelper(
			gui.c,
			windowHelper,
			modeHelper,
			appStatusHelper,
		),
		Search:       searchHelper,
		Worktree:     worktreeHelper,
		SubCommits:   helpers.NewSubCommitsHelper(helperCommon, refreshHelper),
		ExternalTool: externalToolHelper,

		// Fork: the blame view, see fork_blame_helper.go.
		Blame: helpers.NewBlameHelper(helperCommon),
		// Fork: Escape stops a running command, see fork_stop_operation_helper.go.
		StopOperation: helpers.NewStopOperationHelper(helperCommon, func() *status.StatusManager { return gui.statusManager }),
	}

	gui.CustomCommandsClient = custom_commands.NewClient(
		helperCommon,
		gui.helpers,
	)

	common := controllers.NewControllerCommon(helperCommon, gui)

	listControllerFactory := controllers.NewListControllerFactory(common)
	menuListController := listControllerFactory.Create(gui.State.Contexts.Menu)
	suggestionsListController := listControllerFactory.Create(gui.State.Contexts.Suggestions)

	// Fork: share the popup controllers before the first repository opens.
	// Attach the suggestions list first so Up on its first row returns to the prompt.
	contexts := gui.State.Contexts
	controllers.AttachControllers(contexts.Menu, controllers.NewMenuController(common, menuListController), menuListController)
	controllers.AttachControllers(contexts.Confirmation, controllers.NewConfirmationController(common))
	controllers.AttachControllers(contexts.Prompt, controllers.NewPromptController(common))
	controllers.AttachControllers(contexts.Suggestions, suggestionsListController, controllers.NewSuggestionsController(common, suggestionsListController))
	// Fork: comparing two files needs no repository (see controllers/fork_file_comparison.go).
	controllers.AttachFileComparison(common)
	gui.promptForFileComparison = func() error { return controllers.PromptForFileComparison(common) }
	gui.openScratchComparison = func() error {
		controllers.OpenScratchComparison(common)
		return nil
	}
	gui.leaveFileComparison = func(then func()) { controllers.LeaveFileComparison(common, then) }
	gui.promptForDirComparison = func() error { return controllers.PromptForDirComparison(common) }
	gui.refreshComparison = func() { controllers.RefreshComparison(common) }
	// Fork: the list of n d, which takes the list controllers below (see fork_dir_comparison.go).
	controllers.AttachControllers(contexts.DirDiff,
		controllers.NewDirDiffController(common),
		controllers.NewSwitchToFocusedMainViewController(common, contexts.DirDiff))
	if gui.emptyStart {
		gui.attachWithoutRepository(common)
		return
	}

	syncController := controllers.NewSyncController(
		common,
	)

	submodulesController := controllers.NewSubmodulesController(common)

	bisectController := controllers.NewBisectController(common)

	commitMessageController := controllers.NewCommitMessageController(
		common,
	)

	commitDescriptionController := controllers.NewCommitDescriptionController(
		common,
	)

	remoteBranchesController := controllers.NewRemoteBranchesController(common)

	localCommitsController := controllers.NewLocalCommitsController(common, syncController.HandlePull)
	tagsController := controllers.NewTagsController(common)
	filesController := controllers.NewFilesController(
		common,
	)
	// Fork: the list of every file of the working tree, which v f in Files opens (see fork_all_files_controller.go).
	// It comes after Files, whose staging and ignoring commands it shares.
	controllers.AttachControllers(contexts.AllFiles,
		controllers.NewAllFilesController(common, filesController),
		controllers.NewSwitchToFocusedMainViewController(common, contexts.AllFiles),
		controllers.NewFilterControllerFactory(common).Create(contexts.AllFiles),
		controllers.NewListControllerFactory(common).Create(contexts.AllFiles))
	// Fork: the blame view's keys, and the route into it from the focused diff (see fork_blame_controller.go).
	blameController := controllers.NewBlameController(common)
	remotesController := controllers.NewRemotesController(
		common,
		func(branches []*models.RemoteBranch) { gui.State.Model.RemoteBranches = branches },
	)
	worktreesController := controllers.NewWorktreesController(common)
	globalController := controllers.NewGlobalController(common)
	contextLinesController := controllers.NewContextLinesController(common)
	renameSimilarityThresholdController := controllers.NewRenameSimilarityThresholdController(common)
	verticalScrollControllerFactory := controllers.NewVerticalScrollControllerFactory(common)

	branchesController := controllers.NewBranchesController(common)
	gitFlowController := controllers.NewGitFlowController(common)
	stashController := controllers.NewStashController(common)
	commitFilesController := controllers.NewCommitFilesController(common)
	mainViewController := controllers.NewMainViewController(common, gui.State.Contexts.Normal, gui.State.Contexts.NormalSecondary)
	secondaryViewController := controllers.NewMainViewController(common, gui.State.Contexts.NormalSecondary, gui.State.Contexts.Normal)
	snakeController := controllers.NewSnakeController(common)
	reflogCommitsController := controllers.NewReflogCommitsController(common)
	subCommitsController := controllers.NewSubCommitsController(common)
	statusController := controllers.NewStatusController(common)
	commandLogController := controllers.NewCommandLogController(common)
	jumpToSideWindowController := controllers.NewJumpToSideWindowController(common, gui.handleNextTab)

	sideWindowControllerFactory := controllers.NewSideWindowControllerFactory(common, gui.handlePrevTab, gui.handleNextTab)

	filterControllerFactory := controllers.NewFilterControllerFactory(common)
	for _, context := range gui.c.Context().AllFilterable() {
		controllers.AttachControllers(context, filterControllerFactory.Create(context))
	}

	searchControllerFactory := controllers.NewSearchControllerFactory(common)
	for _, context := range gui.c.Context().AllSearchable() {
		controllers.AttachControllers(context, searchControllerFactory.Create(context))
	}

	// allow for navigating between side window contexts
	for _, context := range []types.Context{
		gui.State.Contexts.Status,
		gui.State.Contexts.Remotes,
		gui.State.Contexts.Worktrees,
		gui.State.Contexts.Tags,
		gui.State.Contexts.Branches,
		gui.State.Contexts.RemoteBranches,
		gui.State.Contexts.Files,
		gui.State.Contexts.Submodules,
		gui.State.Contexts.ReflogCommits,
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.CommitFiles,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.Stash,
	} {
		controllers.AttachControllers(context, sideWindowControllerFactory.Create(context))
	}

	for _, context := range []controllers.CanSwitchToSubCommits{
		gui.State.Contexts.Branches,
		gui.State.Contexts.RemoteBranches,
		gui.State.Contexts.Tags,
		gui.State.Contexts.ReflogCommits,
	} {
		controllers.AttachControllers(context, controllers.NewSwitchToSubCommitsController(
			common, context,
		))
	}
	// Fork: v in Worktrees shows the worktree's commits (roadmap item 22).
	// Its double-click keeps switching worktree, as upstream.
	controllers.AttachControllers(gui.State.Contexts.Worktrees,
		controllers.NewSwitchToSubCommitsController(common, gui.State.Contexts.Worktrees).WithoutDoubleClick())

	for _, context := range []controllers.CanSwitchToDiffFiles{
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.Stash,
	} {
		controllers.AttachControllers(context, controllers.NewSwitchToDiffFilesController(
			common, context,
		))
	}
	// Fork: v in Reflog lists the commit's changed files (browse a commit's
	// files). Its double-click keeps entering sub-commits, as upstream.
	controllers.AttachControllers(gui.State.Contexts.ReflogCommits,
		controllers.NewSwitchToDiffFilesController(common, gui.State.Contexts.ReflogCommits).WithoutDoubleClick())

	for _, context := range []types.Context{
		gui.State.Contexts.Status,
		gui.State.Contexts.Files,
		gui.State.Contexts.Branches,
		gui.State.Contexts.RemoteBranches,
		gui.State.Contexts.Tags,
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.ReflogCommits,
		gui.State.Contexts.SubCommits,
		gui.State.Contexts.CommitFiles,
		gui.State.Contexts.Stash,
	} {
		controller := controllers.NewSwitchToFocusedMainViewController(common, context)
		if context == gui.State.Contexts.Files {
			// Fork: the focus-diff key in Files runs the Files inspection (the same
			// conflict-aware route as Enter) instead of only focusing the read-only
			// main view. Upstream's focus-only handler is replaced here.
			controller = controller.WithInspect(filesController.InspectSelected)
			// Fork: a file of a folder's page does what Enter does in Files (fork_working_folder_open.go).
			gui.State.Contexts.Files.SetInspect(filesController.InspectSelected)
		}
		controllers.AttachControllers(context, controller)
	}

	for _, context := range []controllers.ContainsCommits{
		gui.State.Contexts.LocalCommits,
		gui.State.Contexts.ReflogCommits,
		gui.State.Contexts.SubCommits,
	} {
		controllers.AttachControllers(context, controllers.NewBasicCommitsController(common, context))
	}

	controllers.AttachControllers(gui.State.Contexts.ReflogCommits,
		reflogCommitsController,
	)

	controllers.AttachControllers(gui.State.Contexts.SubCommits,
		subCommitsController,
	)

	// TODO: add scroll controllers for main panels (need to bring some more functionality across for that e.g. reading more from the currently displayed git command)
	controllers.AttachControllers(gui.State.Contexts.Blame, blameController)
	// Fork: the diff editor's keys (see fork_diff_editor_controller.go).
	controllers.AttachControllers(gui.State.Contexts.DiffEditor, controllers.NewDiffEditorController(common, gui.State.Contexts.DiffEditor))
	gui.connectDiffEditor()
	for _, pane := range []types.DiffPaneContext{gui.State.Contexts.Normal, gui.State.Contexts.NormalSecondary} {
		controllers.AttachControllers(pane, controllers.NewBlameDiffController(common, pane))
	}
	controllers.AttachControllers(gui.State.Contexts.Normal,
		mainViewController,
		verticalScrollControllerFactory.Create(gui.State.Contexts.Normal),
	)

	controllers.AttachControllers(gui.State.Contexts.NormalSecondary,
		secondaryViewController,
		verticalScrollControllerFactory.Create(gui.State.Contexts.NormalSecondary),
	)

	controllers.AttachControllers(gui.State.Contexts.Files,
		filesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Tags,
		tagsController,
		// Fork: the flat `y` copy menu's commit actions for the selected tag's commit.
		controllers.NewRefCommitCopyController(common, gui.State.Contexts.Tags, func() string {
			if tag := gui.State.Contexts.Tags.GetSelected(); tag != nil {
				return tag.FullRefName()
			}
			return ""
		}),
	)

	controllers.AttachControllers(gui.State.Contexts.Submodules,
		submodulesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Branches,
		branchesController,
		gitFlowController,
		// Fork: the flat `y` copy menu's commit actions for the selected branch's commit.
		controllers.NewRefCommitCopyController(common, gui.State.Contexts.Branches, func() string {
			if branch := gui.State.Contexts.Branches.GetSelected(); branch != nil {
				return branch.FullRefName()
			}
			return ""
		}),
	)

	controllers.AttachControllers(gui.State.Contexts.LocalCommits,
		localCommitsController,
		bisectController,
	)

	controllers.AttachControllers(gui.State.Contexts.CommitFiles,
		commitFilesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Remotes,
		remotesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Worktrees,
		worktreesController,
	)

	controllers.AttachControllers(gui.State.Contexts.Stash,
		stashController,
	)

	controllers.AttachControllers(gui.State.Contexts.CommitMessage,
		commitMessageController,
	)

	controllers.AttachControllers(gui.State.Contexts.CommitDescription,
		commitDescriptionController,
		verticalScrollControllerFactory.Create(gui.State.Contexts.CommitDescription),
	)

	controllers.AttachControllers(gui.State.Contexts.RemoteBranches,
		remoteBranchesController,
		// Fork: the flat `y` copy menu's commit actions for the selected remote branch's commit.
		controllers.NewRefCommitCopyController(common, gui.State.Contexts.RemoteBranches, func() string {
			if remoteBranch := gui.State.Contexts.RemoteBranches.GetSelected(); remoteBranch != nil {
				return remoteBranch.FullRefName()
			}
			return ""
		}),
	)

	controllers.AttachControllers(gui.State.Contexts.Status,
		statusController,
	)

	controllers.AttachControllers(gui.State.Contexts.CommandLog,
		commandLogController,
	)

	controllers.AttachControllers(gui.State.Contexts.Search,
		controllers.NewSearchPromptController(common),
	)

	controllers.AttachControllers(gui.State.Contexts.Global,
		globalController,
		contextLinesController,
		renameSimilarityThresholdController,
		jumpToSideWindowController,
		syncController,
	)

	controllers.AttachControllers(gui.State.Contexts.Snake,
		snakeController,
	)

	// this must come last so that we've got our click handlers defined against the context
	for _, context := range gui.c.Context().AllList() {
		if context == gui.State.Contexts.Menu {
			// already attached above, next to the menu controller that delegates to it
			continue
		}
		if context == gui.State.Contexts.Suggestions {
			// Fork: already attached above, next to the suggestions controller that delegates to it
			continue
		}
		controllers.AttachControllers(context, listControllerFactory.Create(context))
	}
}

func (gui *Gui) getCommitMessageSetTextareaTextFn(getView func() *gocui.View) func(string) {
	return func(text string) {
		// using a getView function so that we don't need to worry about when the view is created
		view := getView()
		view.ClearTextArea()
		view.TextArea.TypeString(text)
		view.RenderTextArea()
	}
}
