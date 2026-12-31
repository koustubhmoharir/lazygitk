package gui

import (
	goContext "context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jesseduffield/lazycore/pkg/boxlayout"
	appTypes "github.com/jesseduffield/lazygit/pkg/app/types"
	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/commandusage"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"

	"github.com/jesseduffield/lazygit/pkg/gui/modes/cherrypicking"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/diffing"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/filtering"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/marked_base_commit"
	"github.com/jesseduffield/lazygit/pkg/gui/popup"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/services/custom_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/status"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/integration/components"
	integrationTypes "github.com/jesseduffield/lazygit/pkg/integration/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/updates"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/sasha-s/go-deadlock"
)

const StartupPopupVersion = 5

// OverlappingEdges determines if panel edges overlap
var OverlappingEdges = false

type Repo string

// Gui wraps the gocui Gui object which handles rendering and events
type Gui struct {
	*common.Common
	g          *gocui.Gui
	gitVersion *git_commands.GitVersion
	git        *commands.GitCommand
	os         *oscommands.OSCommand

	// this is the state of the GUI for the current repo
	State *GuiRepoState

	// Fork: how the built-in diff view lays out a file, and whether it shows the whole file (fork_builtin_diff_view_state.go).
	builtinDiffViewState *config.BuiltinDiffViewState

	// Fork: the languages chosen for files in this repository, read when it is opened (fork_syntax_language.go).
	syntaxChoices *highlight.Choices

	CustomCommandsClient *custom_commands.Client

	// Unlike the other modes, the cherry-picking mode is shared by all repo
	// states, so that you can copy commits in one worktree or repo and paste
	// them in another.
	cherryPicking *cherrypicking.CherryPicking

	// this is a mapping of repos to gui states, so that we can restore the original
	// gui state when returning from a subrepo.
	// In repos with multiple worktrees, we store a separate repo state per worktree.
	RepoStateMap         map[Repo]*GuiRepoState
	Config               config.AppConfigurer
	Updater              *updates.Updater
	statusManager        *status.StatusManager
	waitForIntro         sync.WaitGroup
	viewBufferManagerMap map[string]*tasks.ViewBufferManager
	// holds a mapping of the main section's view names to the writers that link the
	// files named in the diffstat of what is rendered into them
	diffStatLinkWriterMap map[string]*helpers.DiffStatLinkWriter
	stopChan              chan struct{}

	// when lazygit is opened outside a git directory we want to open to the most
	// recent repo with the recent repos popup showing
	showRecentRepos bool
	emptyStart      bool // Fork: show the regular workspace before the first repository opens.
	// Fork: the empty workspace was launched in a bare repository.
	emptyStartInBare bool
	// Fork: n f's prompts, n s, and leaving their comparison; all set with the controllers.
	promptForFileComparison func() error
	openScratchComparison   func() error
	leaveFileComparison     func(then func())
	promptForDirComparison  func() error
	refreshComparison       func()
	testModeStarted         bool // Fork: see handleTestMode.

	Mutexes types.Mutexes

	// when you enter into a submodule we'll append the superproject's location to
	// this array so that you can return to the superproject
	RepoPathStack *utils.Stack[types.RepoLocation]

	// this tells us whether our views have been initially set up
	ViewsSetup bool

	// the label for the key that focuses the main view, worn by whichever of the two
	// main panes that key focuses (see showFocusMainViewJumpLabelOn)
	focusMainViewJumpLabel string

	// Fork: the bindings behind command key labels (see commandKeyLabel) and a
	// per-view cache of their labels. Background goroutines may ask for labels,
	// so the cache is guarded by forkCommandLabelsMu.
	forkCommandLabelsMu   sync.Mutex
	forkCoreBindings      []*types.Binding
	forkCustomBindings    []*types.Binding
	forkCommandLabelCache map[string]map[string]string

	// Fork: the bindings of the last keybinding reset, read by the options bar
	// and the palette (see fork_binding_cache.go).
	forkBindingCache forkBindingCache
	hints            hintBar

	// Fork: per-user command usage counts (see fork_command_usage.go). The store
	// is nil if its path cannot be resolved; recording is then skipped. Uses are
	// tracked while their handlers run, and the timer batches disk flushes.
	commandUsage        *commandusage.Store
	forkUsage           *forkUsageTracker
	forkUsageReset      bool
	forkUsageFlushMu    sync.Mutex
	forkUsageFlushTimer *time.Timer

	// Fork: notices already shown for ignored key settings (roadmap item 13).
	forkKeyConfigNotices forkKeyConfigNotices
	// Fork: startup notices waiting to be shown one after another (fork_startup_notices.go).
	forkNotices *forkNoticeQueue

	Views types.Views

	// Log of the commands/actions logged in the Command Log panel.
	GuiLog []string

	// the extras window contains things like the command log
	ShowExtrasWindow bool

	PopupHandler types.IPopupHandler

	// Active captured command menu, owned and invalidated on the UI thread.
	forkPrefix *forkPrefixFlow

	// Fork: keys ignored briefly after a group key with nothing to offer (fork_key_ignore.go).
	keyIgnore forkKeyIgnore

	// Bumped every time we switch to a different repository (in resetState).
	// Used to drop refresh results that were computed for a repo we've since
	// navigated away from. See RefreshHelper.onUIThreadUnlessRepoChanged.
	repoGeneration atomic.Int32

	// we use this to decide whether we'll return to the original directory that
	// lazygit was opened in, or if we'll retain the one we're currently in.
	RetainOriginalDir bool

	// stores long-running operations associated with items (e.g. when a branch
	// is being pushed). At the moment the rule is to use an item operation when
	// we need to talk to the remote.
	itemOperations      map[string]types.ItemOperation
	itemOperationsMutex deadlock.Mutex

	PrevLayout PrevLayout
	// Fork: the diff editor's state between keys (see fork_diff_editor.go).
	diffEditor diffEditorState
	merge      *mergeWorkspace
	mergePrefs mergePreferences

	// this is the initial dir we are in upon opening lazygit. We hold onto this
	// in case we want to restore it before quitting for users who have set up
	// the feature for changing directory upon quit.
	// The reason we don't just wait until quit time to handle changing directories
	// is because some users want to keep track of the current lazygit directory in an outside
	// process
	InitialDir string

	BackgroundRoutineMgr *BackgroundRoutineMgr
	// for accessing the gui's state from outside this package
	stateAccessor *StateAccessor

	Updating bool

	c       *helpers.HelperCommon
	helpers *helpers.Helpers

	previousLanguageConfig string

	integrationTest integrationTypes.IntegrationTest

	afterLayoutFuncs chan func() error
}

type StateAccessor struct {
	gui *Gui
}

var _ types.IStateAccessor = new(StateAccessor)

func (self *StateAccessor) GetRepoPathStack() *utils.Stack[types.RepoLocation] {
	return self.gui.RepoPathStack
}

func (self *StateAccessor) GetUpdating() bool {
	return self.gui.Updating
}

func (self *StateAccessor) SetUpdating(value bool) {
	self.gui.Updating = value
}

func (self *StateAccessor) GetRepoState() types.IRepoStateAccessor {
	return self.gui.State
}

func (self *StateAccessor) GetRepoGeneration() int {
	return int(self.gui.repoGeneration.Load())
}

// Fork: GetBuiltinDiffViewState returns how the built-in diff view lays out a file (fork_builtin_diff_view_state.go).
func (self *StateAccessor) GetBuiltinDiffViewState() *config.BuiltinDiffViewState {
	return self.gui.builtinDiffViewState
}

// Fork: GetSyntaxChoices returns the languages chosen for the files of the repository (fork_syntax_language.go).
func (self *StateAccessor) GetSyntaxChoices() *highlight.Choices {
	return self.gui.syntaxChoices
}

// Fork: ChooseSyntaxLanguage makes the language the choice for a file (fork_syntax_language.go).
func (self *StateAccessor) ChooseSyntaxLanguage(path, language string) (string, error) {
	return self.gui.ChooseSyntaxLanguage(path, language)
}

// Fork: ShowsBuiltinDiffView reports whether the main view shows a diff with the built-in view, rather than
// Git's own diff. Only the integration tests show Git's own diff, see GitConfig.ShowGitDiff.
func (self *StateAccessor) ShowsBuiltinDiffView() bool {
	return !self.gui.UserConfig().Git.ShowGitDiff
}

func (self *StateAccessor) GetShowExtrasWindow() bool {
	return self.gui.ShowExtrasWindow
}

func (self *StateAccessor) SetShowExtrasWindow(value bool) {
	self.gui.ShowExtrasWindow = value
}

func (self *StateAccessor) GetRetainOriginalDir() bool {
	return self.gui.RetainOriginalDir
}

func (self *StateAccessor) SetRetainOriginalDir(value bool) {
	self.gui.RetainOriginalDir = value
}

func (self *StateAccessor) GetItemOperation(item types.HasUrn) types.ItemOperation {
	self.gui.itemOperationsMutex.Lock()
	defer self.gui.itemOperationsMutex.Unlock()

	return self.gui.itemOperations[item.URN()]
}

func (self *StateAccessor) SetItemOperation(item types.HasUrn, operation types.ItemOperation) {
	self.gui.itemOperationsMutex.Lock()
	defer self.gui.itemOperationsMutex.Unlock()

	self.gui.itemOperations[item.URN()] = operation
}

func (self *StateAccessor) ClearItemOperation(item types.HasUrn) {
	self.gui.itemOperationsMutex.Lock()
	defer self.gui.itemOperationsMutex.Unlock()

	delete(self.gui.itemOperations, item.URN())
}

// we keep track of some stuff from one render to the next to see if certain
// things have changed
type PrevLayout struct {
	Information string
	// Fork: the render width of the main view at the last layout (see rerenderDiffLayoutOnWidthChange).
	DiffWidth int
	// BlameWidth is the width of the painted blame, or -1 while a render is pending.
	BlameWidth int
}

type GuiRepoState struct {
	Model *types.Model
	Modes *types.Modes

	MainPanes types.MainPanes

	SearchState *types.SearchState
	// Lets us not load everything at once. Written and read from refresh
	// workers (the reflog/branches load transitions it INITIAL->COMPLETE), so
	// it's atomic. Holds a types.StartupStage.
	startupStage atomic.Int32

	ContextMgr *ContextMgr
	Contexts   *context.ContextTree

	// WindowViewNameMap is a mapping of windows to the current view of that window.
	// Some views move between windows for example the commitFiles view and when cycling through
	// side windows we need to know which view to give focus to for a given window
	WindowViewNameMap *utils.ThreadSafeMap[string, string]

	// tells us whether we've set up our views for the current repo. We'll need to
	// do this whenever we switch back and forth between repos to get the views
	// back in sync with the repo state
	ViewsSetup bool

	ScreenMode types.ScreenMode
	// Fork: the area that ScreenMode applies to (fork_screen_mode_area.go)
	ScreenModeArea types.ScreenModeArea

	CurrentPopupOpts *types.CreatePopupPanelOpts

	LastBackgroundFetchTime time.Time

	// Whether the rebase/merge/cherry-pick/revert that's currently in progress
	// was started from within lazygit (as opposed to being started externally,
	// e.g. in another terminal or by a coding agent). We only auto-prompt to
	// continue such an operation once its conflicts are resolved if we started
	// it ourselves; for an externally started one, popping up unbidden would be
	// confusing. Reset whenever we observe that no operation is in progress.
	//
	// Written from both the files refresh worker and the merge/rebase result
	// path (which runs on a worker for the async callers), and read from the
	// files refresh worker, so it's atomic.
	mergeOrRebaseStartedInLazygit atomic.Bool
}

var _ types.IRepoStateAccessor = new(GuiRepoState)

func (self *GuiRepoState) GetViewsSetup() bool {
	return self.ViewsSetup
}

func (self *GuiRepoState) GetWindowViewNameMap() *utils.ThreadSafeMap[string, string] {
	return self.WindowViewNameMap
}

func (self *GuiRepoState) GetStartupStage() types.StartupStage {
	return types.StartupStage(self.startupStage.Load())
}

func (self *GuiRepoState) SetStartupStage(value types.StartupStage) {
	self.startupStage.Store(int32(value))
}

func (self *GuiRepoState) GetCurrentPopupOpts() *types.CreatePopupPanelOpts {
	return self.CurrentPopupOpts
}

func (self *GuiRepoState) SetCurrentPopupOpts(value *types.CreatePopupPanelOpts) {
	self.CurrentPopupOpts = value
}

func (self *GuiRepoState) GetMergeOrRebaseStartedInLazygit() bool {
	return self.mergeOrRebaseStartedInLazygit.Load()
}

func (self *GuiRepoState) SetMergeOrRebaseStartedInLazygit(value bool) {
	self.mergeOrRebaseStartedInLazygit.Store(value)
}

func (self *GuiRepoState) GetScreenMode() types.ScreenMode {
	return self.ScreenMode
}

func (self *GuiRepoState) SetScreenMode(value types.ScreenMode) {
	self.ScreenMode = value
	// Fork: setting the mode without the user's + or - means the side area
	// (fork_screen_mode_area.go). The + and - keys use SetScreenModeInArea.
	self.ScreenModeArea = types.SCREEN_AREA_SIDE
}

func (self *GuiRepoState) InSearchPrompt() bool {
	return self.SearchState.SearchType() != types.SearchTypeNone
}

func (self *GuiRepoState) GetSearchState() *types.SearchState {
	return self.SearchState
}

func (self *GuiRepoState) SetMainPanes(value types.MainPanes) {
	self.MainPanes = value
}

func (self *GuiRepoState) GetMainPanes() types.MainPanes {
	return self.MainPanes
}

func (gui *Gui) onSwitchToNewRepo(startArgs appTypes.StartArgs, contextKey types.ContextKey) error {
	first := gui.emptyStart
	err := gui.onNewRepo(startArgs, contextKey)
	if first && err == nil {
		// Fork: run first-repository startup once, after the switch succeeds.
		gui.ViewsSetup = false
		gui.startRepoRoutines()
		return nil
	}
	if err == nil && gui.UserConfig().Git.AutoFetch && gui.UserConfig().Refresher.FetchInterval > 0 {
		if time.Since(gui.State.LastBackgroundFetchTime) > gui.UserConfig().Refresher.FetchIntervalDuration() {
			gui.BackgroundRoutineMgr.triggerImmediateFetch()
		}
	}
	return err
}

func (gui *Gui) onNewRepo(startArgs appTypes.StartArgs, contextKey types.ContextKey) error {
	// Fork: this also runs when switching repos, so nothing is published until
	// the new repo's Git command and config are loaded and checked. Then the
	// config and gui.git are published together, and the repo we were in keeps
	// both if anything fails before that (fork_repo_switch.go). Upstream
	// assigned gui.git first and loaded the config after it.
	git, err := commands.NewGitCommand(
		gui.Common,
		gui.gitVersion,
		gui.os,
		git_config.NewStdCachedGitConfig(gui.Log),
	)
	if err != nil {
		return err
	}

	prepared, err := gui.Config.PrepareRepoUserConfig(gui.getPerRepoConfigFiles(git))
	if err != nil {
		return err
	}
	if err := gui.checkRepoSwitchLanguage(prepared.UserConfig().Gui.Language); err != nil {
		return err
	}
	gui.Config.CommitRepoUserConfig(prepared)
	gui.git = git
	gui.emptyStart = false
	// Fork: the choices of the repository being opened (see loadSyntaxChoices).
	gui.loadSyntaxChoices()

	// Fork: the language was checked above, so this cannot fail on it.
	err = gui.onUserConfigLoaded()
	if err != nil {
		return err
	}

	contextToPush := gui.resetState(startArgs)

	gui.resetHelpersAndControllers()
	gui.resetKeybindings()
	// Fork: notify about ignored key settings in the files just loaded (roadmap
	// item 13). Toasts need the helpers, so this runs after they are reset. At
	// startup, the usage-counts and delta notices are queued first, so that the
	// startup notices appear in a fixed order (fork_startup_notices.go).
	gui.queueForkUsageResetNotice()
	gui.showForkIgnoredKeyConfigNotices()

	// Fork: the terminal title names the repository being viewed.
	gui.updateForkTerminalTitle()

	gui.g.SetFocusHandler(func(Focused bool) error {
		if Focused {
			gui.git.Config.DropConfigCache()

			oldConfig := gui.Config.GetUserConfig()
			reloadErr, didChange := gui.Config.ReloadChangedUserConfigFiles()
			if didChange && reloadErr == nil {
				gui.c.Log.Info("User config changed - reloading")
				reloadErr = gui.onUserConfigLoaded()
				gui.reloadSidePanels()
				gui.resetKeybindings()

				if err := gui.checkForChangedConfigsThatDontAutoReload(oldConfig, gui.Config.GetUserConfig()); err != nil {
					return err
				}
			}

			gui.c.Log.Info("Receiving focus - refreshing")
			gui.helpers.Refresh.Refresh(types.RefreshOptions{DontBlockRepoSwitch: true})
			return reloadErr
		}

		return nil
	})

	gui.g.SetOpenHyperlinkFunc(func(url string, viewname string) error {
		if strings.HasPrefix(url, "lazygit-edit:") {
			re := regexp.MustCompile(`^lazygit-edit://(.+?)(?::(\d*))?$`)
			matches := re.FindStringSubmatch(url)
			if matches == nil {
				return fmt.Errorf(gui.Tr.InvalidLazygitEditURL, url)
			}
			filepath := matches[1]
			if matches[2] != "" {
				lineNumber := utils.MustConvertToInt(matches[2])
				return gui.helpers.Diff.EditFileOfDiffAtLine(filepath, lineNumber, viewname)
			}
			return gui.helpers.Diff.EditFilesOfDiff([]string{filepath})
		}

		if entry, ok := strings.CutPrefix(url, helpers.DiffStatLinkScheme); ok {
			view, err := gui.g.View(viewname)
			if err != nil {
				return nil
			}
			if pane := gui.mainContextForView(view); pane != nil {
				// Fork: a link of a commit's page states the file's whole path.
				if pane.ShowsCommitView() {
					gui.helpers.DiffLine.ClickCommitViewListLink(pane, entry)
				} else {
					gui.helpers.DiffLine.JumpToFileNamedInDiffStat(pane, entry)
				}
			}
			return nil
		}

		if err := gui.os.OpenLink(url); err != nil {
			return fmt.Errorf(gui.Tr.FailedToOpenURL, url, err)
		}

		return nil
	})

	gui.g.SetUpdateQueueHighWaterMarkHandler(func(depth int) {
		gui.c.Log.Infof("User-event queue reached a new high-water mark: %d", depth)
	})

	gui.g.SetOnSelectSearchResultFunc(func(v *gocui.View, selectedLineIdx int) {
		ctx, ok := gui.helpers.View.ContextForView(v.Name())
		if ok {
			if searchableContext, ok := ctx.(types.ISearchableContext); ok {
				searchableContext.OnSearchSelect(selectedLineIdx)
			}
		}
	})

	gui.g.SetRenderSearchStatusFunc(func(v *gocui.View, index int, total int) {
		ctx, ok := gui.helpers.View.ContextForView(v.Name())
		if ok {
			if searchableContext, ok := ctx.(types.ISearchableContext); ok {
				searchableContext.RenderSearchStatus(index, total)
			}
		}
	})

	// if a context key has been given, push that instead, and set its index to 0
	if contextKey != context.NO_CONTEXT {
		contextToPush = gui.c.ContextForKey(contextKey)
		// when we pass a list context, the expectation is that our cursor goes to the top,
		// because e.g. with worktrees, we'll show the current worktree at the top of the list.
		listContext, ok := contextToPush.(types.IListContext)
		if ok {
			listContext.GetList().SetSelection(0)
		}
	}

	gui.c.Context().Push(contextToPush, types.OnFocusOpts{})

	gui.render()

	return nil
}

// getPerRepoConfigFiles lists the repo config files of the repo that git
// works on. It takes that repo's Git command, which is not yet gui.git when
// the repo is being switched to (see onNewRepo).
func (gui *Gui) getPerRepoConfigFiles(git *commands.GitCommand) []*config.ConfigFile {
	repoConfigFiles := []*config.ConfigFile{
		// TODO: add filepath.Join(git.RepoPaths.RepoPath(), ".lazygit.yml"),
		// with trust prompt
		// Fork: these replace upstream's lazygit.yml and .lazygit.yml so the
		// fork does not read upstream's per-repo config files.
		{
			Path:   filepath.Join(git.RepoPaths.RepoGitDirPath(), config.RepoConfigFileName),
			Policy: config.ConfigFilePolicySkipIfMissing,
		},
	}

	prevDir := git.RepoPaths.RepoPath()
	dir := filepath.Dir(prevDir)
	for dir != prevDir {
		repoConfigFiles = utils.Prepend(repoConfigFiles, &config.ConfigFile{
			Path:   filepath.Join(dir, "."+config.RepoConfigFileName),
			Policy: config.ConfigFilePolicySkipIfMissing,
		})
		prevDir = dir
		dir = filepath.Dir(dir)
	}
	return repoConfigFiles
}

func (gui *Gui) onUserConfigLoaded() error {
	userConfig := gui.Config.GetUserConfig()
	gui.Common.SetUserConfig(userConfig)

	if gui.previousLanguageConfig != userConfig.Gui.Language {
		tr, err := i18n.NewTranslationSetFromConfig(gui.Log, userConfig.Gui.Language)
		if err != nil {
			return err
		}
		gui.c.Tr = tr
		gui.previousLanguageConfig = userConfig.Gui.Language
	}

	gui.applyTheme()
	gui.configureViewProperties()

	gui.g.SearchEscapeKeys = config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.Return)
	gui.g.NextSearchMatchKeys = config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.NextMatch)
	gui.g.PrevSearchMatchKeys = config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.PrevMatch)

	gui.g.SetEditKeybindings(
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.MoveWordLeft),
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.MoveWordRight),
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.BackspaceWord),
		config.GetValidatedKeyBindingKeys(userConfig.Keybinding.Universal.ForwardDeleteWord),
	)

	gui.g.ShowListFooter = userConfig.Gui.ShowListFooter

	gui.g.Mouse = userConfig.Gui.MouseEvents

	// originally we could only hide the command log permanently via the config
	// but now we do it via state. So we need to still support the config for the
	// sake of backwards compatibility. We're making use of short circuiting here
	gui.ShowExtrasWindow = userConfig.Gui.ShowCommandLog && !gui.c.GetAppState().HideCommandLog

	if userConfig.Gui.NerdFontsVersion != "" {
		icons.SetNerdFontsVersion(userConfig.Gui.NerdFontsVersion)
	} else if userConfig.Gui.ShowIcons {
		icons.SetNerdFontsVersion("2")
	} else {
		icons.SetNerdFontsVersion("")
	}

	return nil
}

func (gui *Gui) checkForChangedConfigsThatDontAutoReload(oldConfig *config.UserConfig, newConfig *config.UserConfig) error {
	configsThatDontAutoReload := []string{
		"Git.AutoFetch",
		"Git.AutoRefresh",
		"Git.AutoDetectExternalChanges",
		"Refresher.RefreshInterval",
		"Refresher.FetchInterval",
		"Refresher.ExternalChangeCheckInterval",
		"Update.Method",
		"Update.Days",
	}

	changedConfigs := []string{}
	for _, config := range configsThatDontAutoReload {
		old := reflect.ValueOf(oldConfig).Elem()
		new := reflect.ValueOf(newConfig).Elem()
		fieldNames := strings.Split(config, ".")
		userFacingPath := make([]string, 0, len(fieldNames))
		// navigate to the leaves in old and new config
		for _, fieldName := range fieldNames {
			f, _ := old.Type().FieldByName(fieldName)
			userFacingName := f.Tag.Get("yaml")
			if userFacingName == "" {
				userFacingName = fieldName
			}
			userFacingPath = append(userFacingPath, userFacingName)
			old = old.FieldByName(fieldName)
			new = new.FieldByName(fieldName)
		}
		// if the value has changed, ...
		if !old.Equal(new) {
			// ... append it to the list of changed configs
			changedConfigs = append(changedConfigs, strings.Join(userFacingPath, "."))
		}
	}

	if len(changedConfigs) == 0 {
		return nil
	}

	message := utils.ResolvePlaceholderString(
		gui.c.Tr.NonReloadableConfigWarning,
		map[string]string{
			"configs": strings.Join(changedConfigs, "\n"),
		},
	)
	gui.c.Confirm(types.ConfirmOpts{
		Title:  gui.c.Tr.NonReloadableConfigWarningTitle,
		Prompt: message,
	})

	return nil
}

// resetState reuses the repo state from our repo state map, if the repo was
// open before; otherwise it creates a new one.
func (gui *Gui) resetState(startArgs appTypes.StartArgs) types.Context {
	// Bump the repo generation so that any refresh still in flight for the
	// previous repo drops its model update instead of applying it here (see
	// RefreshHelper.onUIThreadUnlessRepoChanged).
	gui.repoGeneration.Add(1)

	var worktreePath string
	if !gui.emptyStart {
		worktreePath = gui.git.RepoPaths.WorktreePath()
	}

	if state := gui.RepoStateMap[Repo(worktreePath)]; state != nil {
		gui.State = state
		// Fork: cached contexts must not bring back filters from an earlier visit.
		state.Contexts.Files.SetGlob(nil)
		state.Contexts.CommitFiles.SetGlob(nil)
		if r := state.Contexts.CommitFiles.Comparison; r != nil {
			r.SavedGlob = nil
		}
		gui.State.ViewsSetup = false

		// The repo we're switching to may have a per-repo config with a different
		// side panel layout, so re-apply it to this repo's contexts.
		gui.applySidePanelConfig()

		// setting this to nil so we don't get stuck based on a popup that was
		// previously opened
		gui.State.CurrentPopupOpts = nil

		return gui.c.Context().Current()
	}

	contextTree := gui.contextTree()

	initialScreenMode := initialScreenMode(startArgs, gui.Config)

	gui.State = &GuiRepoState{
		ViewsSetup: false,
		Model: &types.Model{
			CommitFiles:           nil,
			Files:                 make([]*models.File, 0),
			Commits:               make([]*models.Commit, 0),
			StashEntries:          make([]*models.StashEntry, 0),
			FilteredReflogCommits: make([]*models.Commit, 0),
			ReflogCommits:         make([]*models.Commit, 0),
			BisectInfo:            git_commands.NewNullBisectInfo(),
			Authors:               map[string]*models.Author{},
			MainBranches:          git_commands.NewMainBranches(gui.c.Common, gui.os.Cmd),
			HashPool:              &utils.StringPool{},
			PullRequests:          gui.loadCachedPullRequests(),
			PullRequestsMap:       make(map[string]*models.GithubPullRequest),
		},
		Modes: &types.Modes{
			Filtering:        filtering.New(startArgs.FilterPath, ""),
			CherryPicking:    gui.cherryPicking,
			Diffing:          diffing.New(),
			MarkedBaseCommit: marked_base_commit.New(),
		},
		ScreenMode: initialScreenMode,
		// TODO: only use contexts from context manager
		ContextMgr:  NewContextMgr(gui, contextTree),
		Contexts:    contextTree,
		SearchState: types.NewSearchState(),
	}

	if !gui.emptyStart {
		gui.RepoStateMap[Repo(worktreePath)] = gui.State
	}

	gui.applySidePanelConfig()

	if gui.emptyStart {
		return contextTree.Status
	}
	return initialContext(contextTree, startArgs)
}

func (gui *Gui) loadCachedPullRequests() []*models.GithubPullRequest {
	if gui.emptyStart {
		return nil
	}
	repoPath := gui.git.RepoPaths.RepoPath()
	cachedPRs, err := gui.Config.GetCachedGithubPullRequests(repoPath)
	if err != nil {
		gui.Log.Warnf("error loading GitHub pull request cache: %v", err)
	}

	return lo.Map(cachedPRs, func(cached config.CachedPullRequest, _ int) *models.GithubPullRequest {
		return &models.GithubPullRequest{
			HeadRefName: cached.HeadRefName,
			Number:      cached.Number,
			Title:       cached.Title,
			State:       cached.State,
			ChecksState: cached.ChecksState,
			Url:         cached.Url,
			HeadRepositoryOwner: models.GithubRepositoryOwner{
				Login: cached.HeadRepositoryOwner,
			},
		}
	})
}

func (gui *Gui) getViewBufferManagerForView(view *gocui.View) *tasks.ViewBufferManager {
	manager, ok := gui.viewBufferManagerMap[view.Name()]
	if !ok {
		return nil
	}

	return manager
}

// When scrolling a lazy-loaded view, we read enough lines to fill the viewport
// plus this many extra screenfuls, so that further scrolling has some runway
// and doesn't have to block on reading (and re-rendering) more lines on every
// wheel notch.
const scrollReadAheadScreenfuls = 3

// readLinesToFillView reads enough lines into the view's buffer to cover
// everything currently scrolled into view, plus a few screenfuls of read-ahead.
// Reading is idempotent (see ViewBufferManager.ReadLines), so if the buffer
// already extends far enough this does nothing.
func (gui *Gui) readLinesToFillView(view *gocui.View) {
	if manager := gui.getViewBufferManagerForView(view); manager != nil {
		viewportBottom := view.OriginY() + view.InnerHeight()
		manager.ReadLines(viewportBottom + scrollReadAheadScreenfuls*view.InnerHeight())
	}
}

func (gui *Gui) initialWindowViewNameMap(contextTree *context.ContextTree) *utils.ThreadSafeMap[string, string] {
	result := utils.NewThreadSafeMap[string, string]()

	for _, context := range contextTree.Flatten() {
		result.Set(context.GetWindowName(), context.GetViewName())
	}

	// A side panel's window shows its first configured tab by default, which is
	// not necessarily the context that won the loop above.
	for _, panel := range gui.c.UserConfig().Gui.SidePanels {
		result.Set(panel[0], sidePanelViewNames[panel[0]])
	}

	return result
}

func initialScreenMode(startArgs appTypes.StartArgs, config config.AppConfigurer) types.ScreenMode {
	if startArgs.ScreenMode != "" {
		return parseScreenModeArg(startArgs.ScreenMode)
	} else if startArgs.FilterPath != "" || startArgs.GitArg != appTypes.GitArgNone {
		return types.SCREEN_HALF
	}

	return parseScreenModeArg(config.GetUserConfig().Gui.ScreenMode)
}

func parseScreenModeArg(screenModeArg string) types.ScreenMode {
	switch screenModeArg {
	case "half":
		return types.SCREEN_HALF
	case "full":
		return types.SCREEN_FULL
	default:
		return types.SCREEN_NORMAL
	}
}

func initialContext(contextTree *context.ContextTree, startArgs appTypes.StartArgs) types.IListContext {
	var initialContext types.IListContext = contextTree.Files

	if startArgs.FilterPath != "" {
		initialContext = contextTree.LocalCommits
	} else if startArgs.GitArg != appTypes.GitArgNone {
		switch startArgs.GitArg {
		case appTypes.GitArgStatus:
			initialContext = contextTree.Files
		case appTypes.GitArgBranch:
			initialContext = contextTree.Branches
		case appTypes.GitArgLog:
			initialContext = contextTree.LocalCommits
		case appTypes.GitArgStash:
			initialContext = contextTree.Stash
		default:
			panic("unhandled git arg")
		}
	}

	return initialContext
}

func (gui *Gui) Contexts() *context.ContextTree {
	return gui.State.Contexts
}

// for now the split view will always be on
// NewGui builds a new gui handler
func NewGui(
	cmn *common.Common,
	configurer config.AppConfigurer,
	gitVersion *git_commands.GitVersion,
	updater *updates.Updater,
	showRecentRepos bool,
	initialDir string,
	test integrationTypes.IntegrationTest,
) (*Gui, error) {
	gui := &Gui{
		Common:                cmn,
		gitVersion:            gitVersion,
		Config:                configurer,
		Updater:               updater,
		statusManager:         status.NewStatusManager(cmn.Tr),
		viewBufferManagerMap:  map[string]*tasks.ViewBufferManager{},
		diffStatLinkWriterMap: map[string]*helpers.DiffStatLinkWriter{},
		showRecentRepos:       showRecentRepos,
		RepoPathStack:         &utils.Stack[types.RepoLocation]{},
		RepoStateMap:          map[Repo]*GuiRepoState{},
		cherryPicking:         cherrypicking.New(),
		GuiLog:                []string{},

		// initializing this to true for the time being; it will be reset to the
		// real value after loading the user config:
		ShowExtrasWindow: true,

		InitialDir:       initialDir,
		afterLayoutFuncs: make(chan func() error, 1000),

		itemOperations: make(map[string]types.ItemOperation),
	}

	gui.PopupHandler = popup.NewPopupHandler(
		cmn,
		// Raising a popup or menu pushes a context and mutates the popup views,
		// and it can be triggered from a worker goroutine (e.g. a
		// WithWaitingStatus handler that hits a merge conflict and asks the user
		// how to proceed). Bounce the creation onto the UI thread so it can't
		// race the layout/draw code. Doing it here, at the one point where these
		// producers are injected, keeps every caller oblivious to the threading.
		func(ctx goContext.Context, opts types.CreatePopupPanelOpts) {
			gui.onUIThread(func() error {
				gui.helpers.Confirmation.CreatePopupPanel(ctx, opts)
				return nil
			})
		},
		func() error {
			// Fork: a failed first open has no repository to refresh.
			if !gui.emptyStart {
				gui.c.Refresh(types.RefreshOptions{})
			}
			return nil
		},
		func() { gui.State.ContextMgr.Pop() },
		func() types.Context { return gui.State.ContextMgr.Current() },
		func(opts types.CreateMenuOptions) error {
			gui.onUIThread(func() error { return gui.createMenu(opts) })
			return nil
		},
		func(message string, f func(gocui.Task) error) { gui.helpers.AppStatus.WithWaitingStatus(message, f) },
		func(opts types.WaitingStatusOpts, f func(gocui.Task) error) {
			gui.helpers.AppStatus.WithWaitingStatusBlockingInput(opts, f)
		},
		func(message string, kind types.ToastKind) { gui.helpers.AppStatus.Toast(message, kind) },
		func() string { return gui.Views.Prompt.TextArea.GetContent() },
		func() bool { return gui.c.InDemo() },
	)
	// Fork: a popup opened by a running command claims that command's use
	// (see fork_usage_hook.go). The upstream constructor call is unchanged.
	gui.PopupHandler.(*popup.PopupHandler).SetUsageHook(gui.attachForkUsage)

	guiCommon := &guiCommon{gui: gui, IPopupHandler: gui.PopupHandler}
	helperCommon := &helpers.HelperCommon{IGuiCommon: guiCommon, Common: cmn, IGetContexts: gui}

	credentialsHelper := helpers.NewCredentialsHelper(helperCommon)

	guiIO := oscommands.NewGuiIO(
		cmn.Log,
		gui.LogCommand,
		gui.getCmdWriter,
		credentialsHelper.PromptUserForCredential,
	)

	osCommand := oscommands.NewOSCommand(cmn, configurer, oscommands.GetPlatform(), guiIO)

	gui.os = osCommand
	// Fork: the status line shows the commands that are running (see gui/status/fork_running_time.go).
	gui.statusManager.SetRunningCommands(osCommand.RunningCommands().List)
	// Fork: copies go through OSC 52 on the terminal screen instead of
	// upstream's clipboard tool lookup (fork_clipboard.go).
	osCommand.SetClipboardWriter(writeClipboardOSC52)

	// storing this stuff on the gui for now to ease refactoring
	// TODO: reset these controllers upon changing repos due to state changing
	gui.c = helperCommon

	gui.BackgroundRoutineMgr = &BackgroundRoutineMgr{gui: gui}
	gui.stateAccessor = &StateAccessor{gui: gui}

	gui.builtinDiffViewState = &config.BuiltinDiffViewState{}

	// Fork: the tracker and store need gui.c for logging, so they are set up
	// after it. Popups created earlier only call the hook once a command runs.
	gui.forkUsage = newForkUsageTracker(gui.recordForkUsage)
	gui.openForkCommandUsage()

	return gui, nil
}

var RuneReplacements = map[rune]string{
	// for the commit graph
	graph.MergeSymbol:  "M",
	graph.CommitSymbol: "o",
}

func (gui *Gui) initGocui(headless bool, test integrationTypes.IntegrationTest) (*gocui.Gui, error) {
	runInSandbox := os.Getenv(components.SANDBOX_ENV_VAR) == "true"
	playRecording := test != nil && !runInSandbox

	width, height := 0, 0
	if test != nil {
		if test.RequiresHeadless() {
			if runInSandbox {
				panic("Test requires headless, can't run in sandbox")
			}
			headless = true
		}
		width, height = test.HeadlessDimensions()
	}

	g, err := gocui.NewGui(gocui.NewGuiOpts{
		OutputMode:       gocui.OutputTrue,
		SupportOverlaps:  OverlappingEdges,
		PlayRecording:    playRecording,
		Headless:         headless,
		RuneReplacements: RuneReplacements,
		Width:            width,
		Height:           height,
	})
	if err != nil {
		return nil, err
	}

	return g, nil
}

func (gui *Gui) viewTabMap() map[string][]context.TabView {
	titles := gui.sidePanelTabTitles()
	result := map[string][]context.TabView{}
	for _, panel := range gui.c.UserConfig().Gui.SidePanels {
		if len(panel) < 2 {
			// A single-tab panel shows its view's own title, not a tab strip.
			continue
		}
		result[panel[0]] = lo.Map(panel, func(name string, _ int) context.TabView {
			return context.TabView{
				Tab:      titles[name],
				ViewName: sidePanelViewNames[name],
			}
		})
	}

	return result
}

// The views that each popup panel is made up of. A panel's views share the
// keyboard focus, so clicking from one of them to another stays within the
// panel.
var popupPanelViewGroups = [][]string{
	{"commitMessage", "commitDescription"},
	{"prompt", "suggestions"},
	{"menu", "menuFilterFrame", "menuFilter"},
}

func viewsBelongToSamePopupPanel(viewName string, otherViewName string) bool {
	return lo.SomeBy(popupPanelViewGroups, func(group []string) bool {
		return lo.Contains(group, viewName) && lo.Contains(group, otherViewName)
	})
}

// Run: setup the gui with keybindings and start the mainloop
func (gui *Gui) Run(startArgs appTypes.StartArgs) error {
	g, err := gui.initGocui(Headless(), startArgs.IntegrationTest)
	if err != nil {
		return err
	}

	gui.g = g
	defer gui.g.Close()

	g.ErrorHandler = gui.PopupHandler.ErrorHandler

	terminalName, terminalVersion := g.Terminal()
	gui.c.Log.Infof("Terminal: %s %s", terminalName, terminalVersion)
	gui.c.Log.Infof("Terminal color scheme: %s", g.DetectedColorScheme())
	g.SetColorSchemeChangeHandler(func(colorScheme gocui.DetectedColorScheme) error {
		gui.c.Log.Infof("Terminal color scheme changed: %s", colorScheme)
		gui.applyTheme()
		gui.configureViewProperties()
		if gui.emptyStart {
			gui.drawEmptyWorkspace()
			return nil
		}
		for _, context := range gui.c.Context().AllList() {
			context.HandleRender()
		}
		gui.helpers.Refresh.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.STATUS}})
		gui.helpers.Diff.RenderToMainAgain()
		return nil
	})

	// Fork: an outside press dismisses an item menu before any underlying action.
	gui.g.ConsumeMousePress = gui.dismissOutsideContextMenu
	// Fork: the ignore window (fork_key_ignore.go) is judged against the current context and view.
	gui.g.IgnoreKey = func(key gocui.Key) bool {
		view := gui.g.CurrentView()
		return gui.keyIgnore.ignores(key, gui.State.ContextMgr.Current(), view != nil && view.Editable)
	}
	gui.g.ShouldHandleMouseEvent = func(view *gocui.View, key gocui.KeyName) bool {
		// Fork: the footer acts in the focused context, including a popup.
		// It never switches panes or takes focus from the merge editor.
		if view == gui.Views.Options {
			return key == gocui.MouseLeft || key == gocui.MouseRelease
		}
		// Fork: a side-pane click must pass the same save guard as Escape.
		if !gui.allowMergeMouse(view, key) {
			return false
		}
		if gui.helpers.Confirmation.IsPopupPanelFocused() && gui.currentViewName() != view.Name() &&
			!gocui.IsMouseScrollKey(key) {
			// we ignore click events on views that aren't popup panels, when a popup
			// panel is focused. Unless the clicked-on view is part of the same popup
			// panel as the current one, because we want to allow switching between the
			// views of a panel by clicking.
			if !viewsBelongToSamePopupPanel(gui.currentViewName(), view.Name()) {
				return false
			}
		}

		return true
	}

	// if the deadlock package wants to report a deadlock, we first need to
	// close the gui so that we can actually read what it prints.
	deadlock.Opts.LogBuf = utils.NewOnceWriter(os.Stderr, func() {
		gui.g.Close()
	})
	// disable deadlock reporting if we're not running in debug mode, or if
	// we're debugging an integration test. In this latter case, stopping at
	// breakpoints and stepping through code can easily take more than 30s.
	deadlock.Opts.Disable = !gui.Debug || os.Getenv(components.WAIT_FOR_DEBUGGER_ENV_VAR) != ""

	gui.g.OnSearchEscape = func() error { gui.helpers.Search.Cancel(); return nil }
	// Fork: Escape can stop a running command while input is blocked (see fork_stop_operation_helper.go).
	gui.g.OnBlockedEscape = func() bool { return gui.helpers.StopOperation.Escape() }

	gui.g.SetManager(gocui.ManagerFunc(gui.layout))

	if err := gui.createAllViews(); err != nil {
		return err
	}

	// onNewRepo must be called after g.SetManager because SetManager deletes keybindings
	// Fork: empty startup shares these views and this main loop. Wait for
	// a successful open before starting repository workers.
	if gui.emptyStart {
		if err := gui.setupEmptyWorkspace(); err != nil {
			return err
		}
	} else {
		if err := gui.onNewRepo(startArgs, context.NO_CONTEXT); err != nil {
			return err
		}
		gui.startRepoRoutines()
	}

	gui.c.Log.Info("starting main loop")

	// setting here so we can use it in layout.go
	gui.integrationTest = startArgs.IntegrationTest

	err = gui.g.MainLoop()
	// Fork: persist command usage recorded since the last timer flush.
	gui.stopForkCommandUsage()
	if errors.Is(err, gocui.ErrQuit) {
		// Give the focused context a chance to clean up before we tear down the app.
		gui.c.Context().Current().HandleQuit()
	}
	return err
}

func (gui *Gui) RunAndHandleError(startArgs appTypes.StartArgs) error {
	gui.stopChan = make(chan struct{})
	return utils.SafeWithError(func() error {
		if err := gui.Run(startArgs); err != nil {
			for _, manager := range gui.viewBufferManagerMap {
				manager.Close()
			}

			// The pty teardowns spawned by the manager closes above run on
			// background goroutines that won't get to finish before the
			// process exits; reap their process trees synchronously instead
			// so that they don't outlive lazygit.
			oscommands.TerminateLivePtys()

			close(gui.stopChan)

			// Fork: a listing of compared directories removes its temporary repository.
			gui.stopDirComparisonListing()

			if errors.Is(err, gocui.ErrQuit) && !errors.As(err, &types.ErrQuitWithMessage{}) {
				if gui.c.State().GetRetainOriginalDir() {
					if err := gui.helpers.RecordDirectory.RecordDirectory(gui.InitialDir); err != nil {
						return err
					}
				} else {
					if err := gui.helpers.RecordDirectory.RecordCurrentDirectory(); err != nil {
						return err
					}
				}

				return nil
			}

			return err
		}

		return nil
	})
}

// returns whether command exited without error or not
func (gui *Gui) runSubprocessWithSuspenseAndRefresh(subprocess *oscommands.CmdObj) error {
	_, err := gui.runSubprocessWithSuspense(subprocess)
	if err != nil {
		return err
	}

	gui.c.Refresh(types.RefreshOptions{DontBlockRepoSwitch: true})

	return nil
}

func (gui *Gui) suspend() error {
	if err := gui.g.Suspend(); err != nil {
		return err
	}

	gui.BackgroundRoutineMgr.PauseBackgroundRefreshes(true)
	return nil
}

func (gui *Gui) resume() error {
	if err := gui.g.Resume(); err != nil {
		return err
	}

	gui.BackgroundRoutineMgr.PauseBackgroundRefreshes(false)
	return nil
}

// returns whether command exited without error or not
func (gui *Gui) runSubprocessWithSuspense(subprocess *oscommands.CmdObj) (bool, error) {
	gui.Mutexes.SubprocessMutex.Lock()
	defer gui.Mutexes.SubprocessMutex.Unlock()

	if err := gui.suspend(); err != nil {
		return false, err
	}

	cmdErr := gui.runSubprocess(subprocess)

	if err := gui.resume(); err != nil {
		return false, err
	}

	if cmdErr != nil {
		return false, cmdErr
	}

	return true, nil
}

func (gui *Gui) runSubprocess(cmdObj *oscommands.CmdObj) error {
	gui.LogCommand(cmdObj.ToString(), true)

	subprocess := cmdObj.GetCmd()
	subprocess.Stdout = os.Stdout
	subprocess.Stderr = os.Stderr
	subprocess.Stdin = os.Stdin

	fmt.Fprintf(os.Stdout, "\n%s\n\n", style.FgBlue.Sprint("+ "+strings.Join(subprocess.Args, " ")))

	// Fork: normalize only explicitly accepted subprocess statuses before the
	// generic error/return prompt (e.g. trusted no-index diff's normal status 1).
	err := cmdObj.SubprocessError(subprocess.Run())

	subprocess.Stdout = io.Discard
	subprocess.Stderr = io.Discard
	subprocess.Stdin = nil

	// Fork: a command may mark itself to return without the prompt; see PromptsToReturn.
	if gui.integrationTest == nil && cmdObj.PromptsToReturn(gui.Config.GetUserConfig().PromptToReturnFromSubprocess, err) {
		fmt.Fprintf(os.Stdout, "\n%s", style.FgGreen.Sprint(gui.Tr.PressEnterToReturn))

		// scan to buffer to prevent run unintentional operations when TUI resumes.
		var buffer string
		_, _ = fmt.Scanln(&buffer) // wait for enter press
	}

	return err
}

var isFirstRefreshAfterStartup = true

func (gui *Gui) loadNewRepo() error {
	if err := gui.updateRecentRepoList(); err != nil {
		return err
	}

	// On startup we don't want to block input during the initial refresh (it
	// should be possible to press, say, `4` to jump to the commits panel right
	// after startup without a delay), and we also want panels to show their
	// contents as soon as possible; it doesn't matter so much that it's not in
	// sync, we go from empty to populated here. However, when switching repos
	// it can be confusing that some panels that are slow to update still show
	// the old repo's data while others already show the new one's data, so
	// update the UI only when everything is ready, and also block input to
	// prevent accidentally trying to act on the old, stale data.
	options := types.RefreshOptions{DontBlockRepoSwitch: true}
	refresh := gui.c.Refresh
	if isFirstRefreshAfterStartup {
		isFirstRefreshAfterStartup = false
	} else {
		options.BatchUIUpdates = true
		// Fork: toast the repo name once it has loaded (fork_repo_switch.go).
		options.ThenIfRepoUnchanged = gui.forkRepoSwitchOpenedToast()
		refresh = gui.c.RefreshBlockingInput
	}
	refresh(options)

	if err := gui.os.UpdateWindowTitle(); err != nil {
		return err
	}

	return nil
}

func (gui *Gui) showIntroPopupMessage() {
	gui.waitForIntro.Add(1)

	gui.c.OnUIThread(func() error {
		onConfirm := func() error {
			gui.c.GetAppState().StartupPopupVersion = StartupPopupVersion
			err := gui.c.SaveAppState()
			gui.waitForIntro.Done()
			return err
		}

		introMessage := utils.ResolvePlaceholderString(
			gui.c.Tr.IntroPopupMessage,
			map[string]string{
				"confirmationKey": gui.c.UserConfig().Keybinding.Universal.Confirm.String(),
			},
		)

		gui.c.Confirm(types.ConfirmOpts{
			Title:         "",
			Prompt:        introMessage,
			HandleConfirm: onConfirm,
			HandleClose:   onConfirm,
		})

		return nil
	})
}

func (gui *Gui) showBreakingChangesMessage() {
	_, err := types.ParseVersionNumber(gui.Config.GetVersion())
	if err != nil {
		// We don't have a parseable version, so we'll assume it's a developer
		// build, or a build from HEAD with a version such as 0.40.0-g1234567;
		// in these cases we don't show release notes.
		return
	}

	last := &types.VersionNumber{}
	lastVersionStr := gui.c.GetAppState().LastVersion
	// If there's no saved last version, we show all release notes. This is for
	// people upgrading from a version before we started to save lastVersion.
	// First time new users won't see the release notes because we show them the
	// intro popup instead.
	if lastVersionStr != "" {
		last, err = types.ParseVersionNumber(lastVersionStr)
		if err != nil {
			// The last version was a developer build, so don't show release
			// notes in this case either.
			return
		}
	}

	// Now collect all release notes texts for versions newer than lastVersion.
	// We don't need to bother checking the current version here, because we
	// can't possibly have texts for versions newer than current.
	type versionAndText struct {
		version *types.VersionNumber
		text    string
	}
	texts := []versionAndText{}
	for versionStr, text := range gui.Tr.BreakingChangesByVersion {
		v, err := types.ParseVersionNumber(versionStr)
		if err != nil {
			// Ignore bogus entries in the BreakingChanges map
			continue
		}
		if last.IsOlderThan(v) {
			texts = append(texts, versionAndText{version: v, text: text})
		}
	}

	if len(texts) > 0 {
		sort.Slice(texts, func(i, j int) bool {
			return texts[i].version.IsOlderThan(texts[j].version)
		})
		message := strings.Join(lo.Map(texts, func(t versionAndText, _ int) string { return t.text }), "\n")

		gui.waitForIntro.Add(1)
		gui.c.OnUIThread(func() error {
			onConfirm := func() error {
				gui.waitForIntro.Done()
				return nil
			}

			gui.c.Confirm(types.ConfirmOpts{
				Title:         gui.Tr.BreakingChangesTitle,
				Prompt:        gui.Tr.BreakingChangesMessage + "\n\n" + message,
				HandleConfirm: onConfirm,
				HandleClose:   onConfirm,
			})
			return nil
		})
	}
}

// applyTheme sets the colors of the app from the theme in the user config,
// with the overrides for the terminal's background applied
func (gui *Gui) applyTheme() {
	themeConfig := gui.UserConfig().Gui.ThemeForBackground(gui.terminalHasLightBackground(), gui.terminalBackgroundColor())
	theme.UpdateTheme(themeConfig)
	// Fork: the hard-coded basic blue follows the Catppuccin palette, see
	// fork_basic_colors.go.
	theme.UpdateBasicColors(gui.terminalHasLightBackground())
	authors.SetCustomAuthors(themeConfig.AuthorColors)
	presentation.SetCustomBranches(themeConfig.BranchColorPatterns)

	gui.g.FgColor = theme.InactiveBorderColor
	gui.g.SelFgColor = theme.ActiveBorderColor
	gui.g.FrameColor = theme.InactiveBorderColor
	gui.g.SelFrameColor = theme.ActiveBorderColor
	// Fork: the active tab's title has its own colour, see fork_tab_color.go.
	gui.g.SelTabFgColor = theme.ActiveTabTitleColor(gui.terminalHasLightBackground())

	gui.applyTerminalBackground()
}

// applyTerminalBackground tells the colors that depend on the terminal's
// background whether it is light.
func (gui *Gui) applyTerminalBackground() {
	authors.SetLightBackground(gui.terminalHasLightBackground())
}

// terminalHasLightBackground goes by gui.colorScheme, or by what the terminal
// tells us if that is 'auto'.
func (gui *Gui) terminalHasLightBackground() bool {
	switch gui.UserConfig().Gui.ColorScheme {
	case "dark":
		return false
	case "light":
		return true
	default:
		return gui.g.DetectedColorScheme().ColorScheme == gocui.ColorSchemeLight
	}
}

// terminalBackgroundColor returns the background color that the terminal told
// us, as #rrggbb. It returns "" if the terminal didn't tell us, or if
// gui.colorScheme disagrees with it about whether the background is light.
func (gui *Gui) terminalBackgroundColor() string {
	detected := gui.g.DetectedColorScheme()
	if (detected.ColorScheme == gocui.ColorSchemeLight) != gui.terminalHasLightBackground() {
		return ""
	}
	return detected.Background
}

func (gui *Gui) onUIThread(f func() error) {
	gui.g.Update(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onUIThreadBackground(f func() error) {
	gui.g.UpdateBackground(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onUIThreadContentOnly(f func() error) {
	gui.g.UpdateContentOnly(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onUIThreadContentOnlyBackground(f func() error) {
	gui.g.UpdateContentOnlyBackground(func(*gocui.Gui) error {
		return f()
	})
}

func (gui *Gui) onWorker(f func(gocui.Task) error) {
	gui.g.OnWorker(f)
}

func (gui *Gui) onWorkerBackground(f func(gocui.Task) error) {
	gui.g.OnWorkerBackground(f)
}

func (gui *Gui) getWindowDimensions(informationStr string, appStatus string) map[string]boxlayout.Dimensions {
	return gui.helpers.WindowArrangement.GetWindowDimensions(informationStr, appStatus)
}

func (gui *Gui) afterLayout(f func() error) {
	select {
	case gui.afterLayoutFuncs <- f:
	default:
		// hopefully this never happens
		gui.c.Log.Error("afterLayoutFuncs channel is full, skipping function")
	}
}
