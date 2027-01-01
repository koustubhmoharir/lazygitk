package types

import (
	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/sasha-s/go-deadlock"
)

type HelperCommon struct {
	*ContextCommon
}

type ContextCommon struct {
	*common.Common
	IGuiCommon
}

type IGuiCommon interface {
	IPopupHandler

	LogAction(action string)
	LogCommand(cmdStr string, isCommandLine bool)
	// Fork: returns the effective key label (a command path in normal panes) of
	// commandID in view, falling back to the global view, or "" if it has no key.
	CommandKeyLabel(commandID string, view string) string
	// we call this when we want to refetch some models and render the result. Internally calls PostRefreshUpdate
	Refresh(RefreshOptions)
	// Like Refresh, but withholds keyboard input until the refreshed state is
	// in place: keys pressed while the refresh is in flight are buffered and
	// replayed once its model and view updates have run, instead of being
	// handled against the stale, pre-refresh state. Use it when the very next
	// keypress may depend on what the refresh produces — e.g. staging a hunk,
	// where the refresh moves the selection to the next stageable hunk that
	// the next press is meant to stage. Keep it to quick, narrow-scoped
	// refreshes: one that includes COMMITS (or refreshes everything) can take
	// very long in large repos and should usually not block input unless
	// there's a very good reason (switching repos is one such example).
	RefreshBlockingInput(RefreshOptions)
	// Like Refresh, but for callers running on a worker goroutine (e.g. inside
	// a WithWaitingStatus handler) rather than the UI thread. The refresh
	// captures the model/context state it needs on the UI thread before doing
	// its git work; knowing which thread the caller is on lets it capture
	// inline (UI thread) or hop across (worker) without racing or deadlocking.
	RefreshFromWorker(RefreshOptions)
	// we call this when we've changed something in the view model but not the actual model,
	// e.g. expanding or collapsing a folder in a file view. Calling 'Refresh' in this
	// case would be overkill, although refresh will internally call 'PostRefreshUpdate'.
	// It re-focuses the context's selection, which scrolls it into view.
	PostRefreshUpdate(Context)
	// Like PostRefreshUpdate, with control over scrolling and whether to update
	// the main view.
	PostRefreshUpdateWithOptions(Context, OnFocusOpts)

	// renders string to a view without resetting its origin
	SetViewContent(view *gocui.View, content string)
	// resets cursor and origin of view. Often used before calling SetViewContent
	ResetViewOrigin(view *gocui.View)

	// this just re-renders the screen
	Render()
	// allows rendering to main views (i.e. the ones to the right of the side panel)
	// in such a way that avoids concurrency issues when there are slow commands
	// to display the output of
	RenderToMainViews(opts RefreshMainOpts)
	// used purely for the sake of RenderToMainViews to provide the pair of main views we want to render to
	MainViewPairs() MainViewPairs

	// return the view buffer manager for the given view, or nil if it doesn't have one
	GetViewBufferManagerForView(view *gocui.View) *tasks.ViewBufferManager

	// return the view buffer manager for the given view, making one if the view has
	// never rendered anything, for saying something about a render still to come
	GetOrCreateViewBufferManagerForView(view *gocui.View) *tasks.ViewBufferManager

	// read enough lines into the given view's buffer to fill it at its current
	// scroll position, plus some read-ahead for smooth scrolling
	ReadLinesToFillView(view *gocui.View)

	// returns true if command completed successfully
	RunSubprocess(cmdObj *oscommands.CmdObj) (bool, error)
	RunSubprocessAndRefresh(*oscommands.CmdObj) error

	Suspend() error
	Resume() error

	// Pause or resume the background routines. Calls nest, so every pause must be balanced
	// by a resume.
	PauseBackgroundRefreshes(pause bool)

	Context() IContextMgr
	ContextForKey(key ContextKey) Context

	GetConfig() config.AppConfigurer
	GetAppState() *config.AppState
	SaveAppState() error
	SaveAppStateAndLogError()

	// Runs the given function on the UI thread (this is for things like showing a popup asking a user for input).
	// Only necessary to call if you're not already on the UI thread i.e. you're inside a goroutine.
	// All controller handlers are executed on the UI thread.
	OnUIThread(f func() error)
	// Like OnUIThread, but for work triggered by a background routine, so it
	// doesn't count towards lazygit being busy (see the *Background methods on
	// gocui.Gui and repo-switch safety).
	OnUIThreadBackground(f func() error)
	// Like OnUIThread, but signals that the callback only modifies view
	// content (e.g. spinner), allows the event loop to skip
	// the expensive layout recalculation when only content changed.
	OnUIThreadContentOnly(f func() error)
	// Like OnUIThreadContentOnly, but for background work (see OnUIThreadBackground).
	OnUIThreadContentOnlyBackground(f func() error)
	// Runs a function in a goroutine. Use this whenever you want to run a goroutine and keep track of the fact
	// that lazygit is still busy. See docs/dev/Busy.md
	OnWorker(f func(gocui.Task) error)
	// Fork: shows a waiting status while f runs on the calling worker, whose task
	// is passed on.
	RunWithWaitingStatus(message string, task gocui.Task, f func(gocui.Task) error) error
	// Like OnWorker, but for a background routine (or work it triggers), so it
	// doesn't count towards lazygit being busy (see OnUIThreadBackground).
	OnWorkerBackground(f func(gocui.Task) error)
	// Function to call at the end of our 'layout' function which renders views
	// For example, you may want a view's line to be focused only after that view is
	// resized, if in accordion mode.
	AfterLayout(f func() error)

	// Wraps a function, attaching the given operation to the given item while
	// the function is executing, and also causes the given context to be
	// redrawn periodically. This allows the operation to be visualized with a
	// spinning loader animation (e.g. when a branch is being pushed).
	WithInlineStatus(item HasUrn, operation ItemOperation, contextKey ContextKey, f func(gocui.Task) error) error

	// returns the gocui Gui struct. There is a good chance you don't actually want to use
	// this struct and instead want to use another method above
	GocuiGui() *gocui.Gui

	Views() Views

	Git() *commands.GitCommand
	OS() *oscommands.OSCommand
	Model() *Model

	Modes() *Modes

	Mutexes() *Mutexes

	State() IStateAccessor

	KeybindingsOpts() KeybindingsOpts
	CallKeybindingHandler(binding *Binding) error
	// Fork: invokes a binding chosen from the command palette (records a palette use).
	CallPaletteKeybindingHandler(binding *Binding) error
	// Fork: clears all command usage counts, both in memory and in the shared counts file.
	ResetCommandUsage() error

	ResetKeybindings()

	// hopefully we can remove this once we've moved all our keybinding stuff out of the gui god struct.
	GetInitialKeybindingsWithCustomCommands() ([]*Binding, []*gocui.ViewMouseBinding)

	// Returns true if we're running an integration test
	RunningIntegrationTest() bool
	// Fork: runs f, which shows the item that the cursor of a list moved to. The main view reads the item only
	// once the cursor rests.
	MoveInList(f func())

	// Returns true if we're in a demo recording/playback
	InDemo() bool
}

type IModeMgr interface {
	IsAnyModeActive() bool
}

type IPopupHandler interface {
	// The global error handler for gocui. Not to be used by application code.
	ErrorHandler(err error) error
	// Shows a notification popup with the given title and message to the user.
	//
	// This is a convenience wrapper around Confirm(), thus the popup can be closed using both 'Enter' and 'ESC'.
	Alert(title string, message string)
	// Shows a popup asking the user for confirmation.
	Confirm(opts ConfirmOpts)
	// Shows a popup asking the user for confirmation if condition is true; otherwise, the HandleConfirm function is called directly.
	ConfirmIf(condition bool, opts ConfirmOpts) error
	// Shows a popup prompting the user for input.
	Prompt(opts PromptOpts)
	WithWaitingStatus(message string, f func(gocui.Task) error) error
	WithWaitingStatusBlockingInput(opts WaitingStatusOpts, f func(gocui.Task) error) error
	Menu(opts CreateMenuOptions) error
	Toast(message string)
	ErrorToast(message string)
	SetToastFunc(func(string, ToastKind))
	GetPromptInput() string
}

type WaitingStatusOpts struct {
	// DiscardBufferedInput prevents keys pressed during an operation from
	// accepting decisions whose options depend on the result.
	DiscardBufferedInput bool

	// The message shown alongside the spinner while the operation runs.
	Message string

	// When set, the working tree state mode (the yellow
	// "Rebasing"/"Merging"/"Cherry-picking"/"Reverting" indicator, along with
	// its abort button) stays hidden until the operation is done. Set it for
	// operations that drive such a state themselves: the state they leave on
	// disk while they run is transient, so surfacing it would flash the
	// indicator on and offer to abort a sequence that lazygit is in the middle
	// of running.
	HideWorkingTreeState bool
}

type ToastKind int

const (
	ToastKindStatus ToastKind = iota
	ToastKindError
)

// MenuAnchor positions an item menu beside its origin in screen coordinates.
type MenuAnchor struct{ X, Y int }

type CreateMenuOptions struct {
	// Fork: context menus accept a row on the first click.
	ActivateOnClick bool
	Anchor          *MenuAnchor
	// Fork: pickers can fit their prompt to the actual menu width and show
	// a diagram beside the selected item using the existing tooltip view.
	PromptForWidth   func(int) string
	SideTooltipWidth int
	// Fork: open a picker on its current value.
	InitialIndex int
	Title        string
	Prompt       string // a message that will be displayed above the menu options
	Items        []*MenuItem
	HideCancel   bool
	OnCancel     func() error // called when the menu is dismissed without selecting an item
	// BeforeAccept runs after disabled-item handling and before the menu is popped.
	// Returning false consumes the press without popping or invoking its callback.
	BeforeAccept func() bool
	// BlockUnmatchedKeys consumes keys that continue a captured prefix menu but
	// do not match any item accelerator, preventing inherited commands from firing.
	BlockUnmatchedKeys         []gocui.Key
	ColumnAlignment            []utils.Alignment
	AllowFilteringKeybindings  bool
	KeepConflictingKeybindings bool // if true, the keybindings that match essential bindings such as confirm or return will not be removed from menu items
	// if true, the menu has a filter row of its own and filters its items as the
	// user types, instead of being filtered through the search prompt. Only for
	// menus whose items don't have keybindings of their own, because those keys
	// would clash with typing.
	FilterAsYouType bool
	// Fork: Delete removes the highlighted item from the menu, once HandleDelete
	// has returned nil. The handler takes the item out of what the menu was made
	// from, so that it is not offered again. See fork_menu_delete.go.
	HandleDelete func(item *MenuItem) error
}

type CreatePopupPanelOpts struct {
	Preview                func(string) bool // Fork: see PromptOpts.Preview
	HasLoader              bool
	Editable               bool
	Title                  string
	Prompt                 string
	HandleConfirm          func() error
	HandleConfirmPrompt    func(string) error
	HandleClose            func() error
	HandleDeleteSuggestion func(int) error

	FindSuggestionsFunc func(string) []*Suggestion
	Mask                bool
	AllowEditSuggestion bool
	AllowEmptyInput     bool
	PreserveWhitespace  bool
	HandleTab           func() (handled bool, err error) // Fork: see PromptOpts.HandleTab
}

type ConfirmOpts struct {
	Title               string
	Prompt              string
	HandleConfirm       func() error
	HandleClose         func() error
	FindSuggestionsFunc func(string) []*Suggestion
	Editable            bool
	Mask                bool
}

type PromptOpts struct {
	// Fork: live preview runs on the UI thread. False keeps invalid input open.
	Preview             func(string) bool
	Title               string
	InitialContent      string
	FindSuggestionsFunc func(string) []*Suggestion
	HandleConfirm       func(string) error
	AllowEditSuggestion bool
	AllowEmptyInput     bool
	PreserveWhitespace  bool
	// CAPTURE THIS
	HandleClose            func() error
	HandleDeleteSuggestion func(int) error
	Mask                   bool
	// Fork: HandleTab runs first when Tab is pressed in the prompt. It returns
	// handled false to fall back to moving focus into the suggestions (roadmap
	// item 14, shell-style completion in the repository path prompt).
	HandleTab func() (handled bool, err error)
}

type MenuSection struct {
	Title  string
	Column int // The column that this section title should be aligned with
}

type DisabledReason struct {
	Text string
	// Inapplicable means the selection/context has no target for this verb,
	// rather than an operation precondition failing. Default shortcuts consume
	// these silently while menus may still explain why the action is unavailable.
	Inapplicable bool

	// Fork: SilentAsSingleKey makes a press of the command's single key do nothing, where a
	// longer key path and a menu item still say why the command is unavailable. It is for a
	// command that a view leaves out on purpose, whose key would otherwise nag.
	SilentAsSingleKey bool

	// When trying to invoke a disabled key binding or menu item, we normally
	// show the disabled reason as a toast; setting this to true shows it as an
	// error panel instead. This is useful if the text is very long, or if it is
	// important enough to show it more prominently, or both.
	ShowErrorInPanel bool

	// If true, the keybinding dispatch mechanism will continue to look for
	// other handlers for the keypress.
	AllowFurtherDispatching bool
}

type MenuWidget int

const (
	MenuWidgetNone MenuWidget = iota
	MenuWidgetRadioButtonSelected
	MenuWidgetRadioButtonUnselected
	MenuWidgetCheckboxSelected
	MenuWidgetCheckboxUnselected
)

func MakeMenuRadioButton(value bool) MenuWidget {
	if value {
		return MenuWidgetRadioButtonSelected
	}
	return MenuWidgetRadioButtonUnselected
}

func MakeMenuCheckBox(value bool) MenuWidget {
	if value {
		return MenuWidgetCheckboxSelected
	}
	return MenuWidgetCheckboxUnselected
}

type MenuItem struct {
	// Binding records the origin when this item proxies a binding (e.g. the
	// command palette), rather than introducing a separate leaf operation.
	Binding *Binding
	// CommandID is the stable, non-translated identity of this action.
	CommandID string
	// Optional mode-dependent metadata, propagated from an underlying binding.
	CommandIDFunc func() string
	// Verb describes the action's semantics independently of its target.
	Verb     string
	VerbFunc func() string
	Label    string

	// alternative to Label. Allows specifying columns which will be auto-aligned
	LabelColumns []string

	// The strings that filtering the menu matches against, for menus that
	// abbreviate their columns to keep them narrow. If nil, LabelColumns are
	// matched, so that a menu only needs to set this if what it displays is not
	// the full text.
	FilterColumns []string

	OnPress func() error

	// Only applies when Label is used
	OpensMenu bool

	// If Keys is non-empty, the user can press any of these keys to invoke the
	// menu item, as opposed to having to navigate to it. Only the first key is
	// shown in the menu; the alternates are matched silently.
	Keys []gocui.Key

	// A widget to show in front of the menu item. Supported widget types are
	// checkboxes and radio buttons,
	// This only handles the rendering of the widget; the behavior needs to be
	// provided by the client.
	Widget MenuWidget

	// The tooltip will be displayed upon highlighting the menu item
	Tooltip string

	// If non-nil, show this in a tooltip, style the menu item as disabled,
	// and refuse to invoke the command
	DisabledReason *DisabledReason
	// Fork: if true, pressing the item always shows its disabled reason, even
	// when the reason is Inapplicable and the binding is a default command,
	// which otherwise consumes the press silently. The command palette sets it.
	ExplainDisabled bool

	// Can be used to group menu items into sections with headers. MenuItems
	// with the same Section should be contiguous, and will automatically get a
	// section header. If nil, the item is not part of a section.
	// Note that pointer comparison is used to determine whether two menu items
	// belong to the same section, so make sure all your items in a given
	// section point to the same MenuSection instance.
	Section *MenuSection
}

// Defining this for the sake of conforming to the HasID interface, which is used
// in list contexts.
func (self *MenuItem) ID() string {
	return self.Label
}

type Model struct {
	CommitFiles     []*models.CommitFile
	Files           []*models.File
	Submodules      []*models.SubmoduleConfig
	Branches        []*models.Branch
	Commits         []*models.Commit
	StashEntries    []*models.StashEntry
	SubCommits      []*models.Commit
	Remotes         []*models.Remote
	Worktrees       []*models.Worktree
	PullRequests    []*models.GithubPullRequest
	PullRequestsMap map[string]*models.GithubPullRequest

	// FilteredReflogCommits are the ones that appear in the reflog panel.
	// When in filtering mode we only include the ones that match the given path
	FilteredReflogCommits []*models.Commit
	// ReflogCommits are the ones used by the branches panel to obtain recency values,
	// and for the undo functionality.
	// If we're not in filtering mode, CommitFiles and FilteredReflogCommits will be
	// one and the same
	ReflogCommits []*models.Commit

	BisectInfo                          *git_commands.BisectInfo
	WorkingTreeStateAtLastCommitRefresh models.WorkingTreeState
	CommitsWereFilteredAtLastRefresh    bool
	RemoteBranches                      []*models.RemoteBranch
	Tags                                []*models.Tag

	// Name of the currently checked out branch. This will be set even when
	// we're on a detached head because we're rebasing or bisecting.
	CheckedOutBranch string

	// Fork: the commit HEAD pointed at when Commits was last refreshed. Empty for an
	// unborn HEAD. SelectHeadCommit selects this commit, because the list can also
	// show other branches above HEAD.
	HeadCommitHash string

	MainBranches *git_commands.MainBranches

	Authors map[string]*models.Author

	HashPool *utils.StringPool

	// Fork: the entries of the All files list, which is not Files and is read apart from it (see
	// controllers/fork_all_files_controller.go). Files is never changed for it.
	AllFiles []*models.File
}

type Mutexes struct {
	SubprocessMutex deadlock.Mutex
}

// A long-running operation associated with an item. For example, we'll show
// that a branch is being pushed from so that there's visual feedback about
// what's happening and so that you can see multiple branches' concurrent
// operations
type ItemOperation int

const (
	ItemOperationNone ItemOperation = iota
	ItemOperationPushing
	ItemOperationPulling
	ItemOperationFastForwarding
	ItemOperationDeleting
	ItemOperationFetching
	ItemOperationCheckingOut
)

type HasUrn interface {
	URN() string
}

// RepoLocation is everything it takes to open a repo again: the directory to
// change to, plus the environment telling git where the repo is for the repos
// git can't find from that directory (see RepoPaths.GitLocationEnvVars), which
// is empty for all the others.
type RepoLocation struct {
	Path               string
	GitLocationEnvVars []string
}

type IStateAccessor interface {
	GetRepoPathStack() *utils.Stack[RepoLocation]
	GetRepoState() IRepoStateAccessor
	// Fork: how the built-in diff view lays out a file, and whether it shows the whole file.
	GetBuiltinDiffViewState() *config.BuiltinDiffViewState
	// Fork: the languages chosen for the files of the repository, and the choice of one (fork_syntax_language.go).
	GetSyntaxChoices() *highlight.Choices
	ChooseSyntaxLanguage(path, language string) (moved string, err error)
	// tells us whether we're currently updating lazygit
	GetUpdating() bool
	SetUpdating(bool)
	GetShowExtrasWindow() bool
	SetShowExtrasWindow(bool)
	GetRetainOriginalDir() bool
	SetRetainOriginalDir(bool)
	GetItemOperation(item HasUrn) ItemOperation
	SetItemOperation(item HasUrn, operation ItemOperation)
	ClearItemOperation(item HasUrn)

	// A counter that is bumped every time we switch to a different repository
	// (see Gui.resetState). A refresh captures it when it starts and carries it
	// through to onUIThreadUnlessRepoChanged, so that a model update computed for
	// one repo can be dropped rather than applied to another if the user switched
	// repos while the refresh was in flight.
	GetRepoGeneration() int
}

type IRepoStateAccessor interface {
	GetViewsSetup() bool
	GetWindowViewNameMap() *utils.ThreadSafeMap[string, string]
	GetStartupStage() StartupStage
	SetStartupStage(stage StartupStage)
	GetCurrentPopupOpts() *CreatePopupPanelOpts
	SetCurrentPopupOpts(*CreatePopupPanelOpts)
	GetScreenMode() ScreenMode
	SetScreenMode(ScreenMode)
	// Fork: the area that the screen mode applies to, and a setter for both at once
	GetScreenModeArea() ScreenModeArea
	SetScreenModeInArea(ScreenMode, ScreenModeArea)
	InSearchPrompt() bool
	GetSearchState() *SearchState
	SetMainPanes(MainPanes)
	GetMainPanes() MainPanes
	GetMergeOrRebaseStartedInLazygit() bool
	SetMergeOrRebaseStartedInLazygit(bool)
}

// startup stages so we don't need to load everything at once
type StartupStage int

const (
	INITIAL StartupStage = iota
	COMPLETE
)

// screen sizing determines how much space your selected window takes up (window
// as in panel, not your terminal's window). Sometimes you want a bit more space
// to see the contents of a panel, and this keeps track of how much maximisation
// you've set
type ScreenMode int

const (
	SCREEN_NORMAL ScreenMode = iota
	SCREEN_HALF
	SCREEN_FULL
)

// Returning this error from a handler quits lazygit like gocui.ErrQuit does,
// and then prints the message in the terminal.
type ErrQuitWithMessage struct {
	Message string
}

func (e ErrQuitWithMessage) Error() string {
	return e.Message
}

func (e ErrQuitWithMessage) Unwrap() error {
	return gocui.ErrQuit
}
