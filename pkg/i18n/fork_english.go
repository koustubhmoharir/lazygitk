package i18n

import "github.com/jesseduffield/lazygit/pkg/utils/promptmark"

// Fork-owned English strings.
//
// The fork's additions to TranslationSet are kept here rather than in
// english.go, so that english.go and the translation files stay as close to
// upstream as possible. ForkTranslationSet is embedded in TranslationSet, and
// forkEnglishTranslationSet sets its values together with the fork's changes
// to upstream English values. EnglishTranslationSet calls it after building
// the upstream table.

// ForkTranslationSet holds the strings the fork adds to TranslationSet. Its
// fields are promoted, so callers use them as if they were on TranslationSet.
type ForkTranslationSet struct {
	// BranchAlreadyCurrent is the refusal to check out the current branch by name. The
	// upstream text takes no name, so overriding it would change its arguments.
	BranchAlreadyCurrent string
	// CommitPrefixPatternInvalid is the error for a commitPrefix that is not a regular
	// expression, with the reason.
	CommitPrefixPatternInvalid string
	// GitCommandFailedWithLog names the failed action and the key that opens the log.
	GitCommandFailedWithLog string
	// UnstagedFilesBeforeContinue asks whether to stage the changed files before continuing.
	UnstagedFilesBeforeContinue string
	// The simplified commit graph (see gui/context/fork_simplified_graph.go).
	CollapsedCommitCount         string
	ListRowCommits               string
	SimplifiedGraph              string
	SimplifiedGraphWithLogFilter string
	ExpandCommitRow              string
	CollapseCommitRow            string

	// Cherry-pick and revert without committing (fork_no_commit.go).
	CherryPickNoCommitTitle    string
	RevertNoCommitTitle        string
	RevertNoCommitPrompt       string
	NoCommitNotDuringOperation string
	ResolveConflictsFirst      string
	NoCommitStaged             string
	NoCommitNothingChanged     string
	NoCommitConflictTitle      string
	NoCommitConflict           string
	NoCommitNotApplied         string
	NoCommitRefusedFirst       string
	NoCommitRefusedLater       string

	// Stop tracking a file (fork_stop_tracking.go).
	StopTracking                     string
	StopTrackingPrompt               string
	StopTrackingNoHeadPrompt         string
	StopTrackingFolderPrompt         string
	StopTrackingFolderNoHeadPrompt   string
	StopTrackingFilteredPrompt       string
	StopTrackingFilteredNoHeadPrompt string
	StopTrackingLostOne              string
	StopTrackingLostFolderOne        string
	StopTrackingLostMany             string
	StopTrackingNotTracked           string
	StopTrackingNoTrackedInFolder    string
	StopTrackingSubmodule            string
	StopTrackingFolderSubmodule      string

	// Stash (fork_stash.go). The questions are built from these and the staged note.
	StashApplyPrompt              string
	StashPopPrompt                string
	StashPopConflicts             string
	StashStagedBackUnstaged       string
	StashStagedBackUnstagedNotNew string
	StashDropOnePrompt            string
	StashDropManyTitle            string
	StashDropManyPrompt           string
	StashNoTrackedChanges         string
	StashNothingToStash           string
	StashNoStagedChanges          string
	StashNoUnstagedChanges        string

	// Submodules: the bulk menu, its progress and its questions (submodules_controller.go).
	SubmodulesInitializingStatus   string
	SubmodulesUpdatingStatus       string
	SubmodulesDeinitializingStatus string
	SubmodulesDeinitTitle          string
	SubmodulesDeinitPrompt         string
	SubmoduleRemoveTitle           string
	SubmoduleRemovePrompt          string
	SubmoduleUpdatingPath          string

	// Submodule updates: the question of g u s (fork_submodule_update.go).
	SubmoduleUpdateQuestionTitle string
	SubmoduleWillBeCheckedOut    string
	SubmoduleLeftBehindThereOne  string
	SubmoduleLeftBehindThereMany string

	// The built-in view's page of a commit (see gui/fork_commit_view_task.go).
	CommitViewTitle             string
	CommitViewDate              string
	CommitViewCommitLabel       string
	CommitViewMergeLabel        string
	CommitViewAuthorLabel       string
	CommitViewCommitterLabel    string
	CommitViewDateLabel         string
	CommitViewNotes             string
	CommitViewOneFileChanged    string
	CommitViewFilesChanged      string
	CommitViewBinaryCount       string
	CommitViewLargeFile         string
	CommitViewLockFile          string
	CommitViewGeneratedFile     string
	CommitViewSubmoduleMoved    string
	CommitViewSubmoduleAdded    string
	CommitViewSubmoduleRemoved  string
	CommitViewSymlink           string
	CommitViewBinaryFile        string
	CommitViewFiltered          string
	CommitViewNotAFile          string
	CommitViewControlCharacters string
	CommitViewEmptyFile         string
	CommitViewModeChanged       string
	CommitViewCopied            string
	CommitViewRenamed           string
	// What Enter does in the page (see gui/fork_commit_view_review.go).
	CommitViewEnter              string
	CommitViewGoToDiffHint       string
	CommitViewOpenFileHint       string
	CommitViewSubmoduleNotOpened string
	CommitViewFileNotListed      string
	CommitViewOpenFileToWork     string
	StashUntrackedNotListed      string
	BackToFileList               string
	WholeFileNeedsFileReason     string
	LeaveComparisonConfirmTitle  string

	// The other questions Escape asks before it closes something.
	LeaveMergeReviewConfirmTitle string

	// What a question about leaving a merge review or a comparison says it closes.
	LeaveMergeReviewText string
	LeaveComparisonText  string

	// A merge review is asked to compare with something that is not a commit.
	MergeNoSuchCommit string

	// Blame view: its title is "Blame: path (version)", and its version is the working file, the index,
	// or a commit.
	BlameLoading                  string
	BlameBinaryFile               string
	BlameTitle                    string
	BlameViewTitle                string
	BlameWorkingFile              string
	BlameStagedFile               string
	BlameNotCommitted             string
	BlameShowMessage              string
	BlameOpenCommitFiles          string
	BlamePrevious                 string
	BlameCopyLine                 string
	BlameEditAtLine               string
	BlameUncommittedReason        string
	BlameNoHeadReason             string
	BlameShallowReason            string
	BlameAddedFileReason          string
	BlameEditNotWorkingReason     string
	BlameFile                     string
	BlameSubmoduleReason          string
	BlameConflictedReason         string
	BlameNoCommitsReason          string
	BlameUntrackedReason          string
	BlameNoRowReason              string
	BlameNoSidesReason            string
	BlameNoVersionReason          string
	BlameOptionOutsideReason      string
	BlameDetectMoves              string
	FocusPanel                    string
	FileContentTitle              string
	FileContentDeletedTitle       string
	BinaryFileNote                string
	CommitFileUnchanged           string
	CommitFolderUnchanged         string
	FolderListingTitle            string
	FolderListingEntries          string
	FolderListingEntry            string
	FolderListingSubmodule        string
	SubmoduleTitle                string
	SubmoduleCommitLabel          string
	SubmodulePreviousLabel        string
	SubmoduleRemoved              string
	ForkToggleFileStage           string
	CheckoutDetached              string
	MoveCommitsReadingStatus      string
	MoveCommitsFinishingStatus    string
	MoveCommitsTrackedChanges     string
	MoveCommitsChanged            string
	MoveCommitsHeadChanged        string
	MoveCommitsNameOption         string
	MoveCommitsCreateFailed       string
	MoveCommitsCheckoutFailed     string
	MoveCommitsOldBranchChanged   string
	MoveCommitsOldBranchInUse     string
	MoveCommitsIncomplete         string
	MoveCommitsOldBranchNotMoved  string
	MoveCommitsNotFinishedTitle   string
	MoveCommitsNotFinishedOutside string

	MoveCommitsReadingBranchStatus         string
	MoveCommitsFromMainBranchPrompt        string
	MoveCommitsChooseStartPrompt           string
	MoveCommitsFromBaseItem                string
	MoveCommitsFromMainBranchItem          string
	MoveCommitsStackedItem                 string
	MoveCommitsNameTitle                   string
	MoveCommitsNoTrackingBranch            string
	MoveCommitsTrackingGone                string
	MoveCommitsBehind                      string
	MoveCommitsNoUnpushed                  string
	CherryPickEndedOutsideLazygitk         string
	CombineSelected                        string
	CombineSelectCommits                   string
	CombineChecking                        string
	CombineIgnoredPrompt                   string
	CombineReviewTitle                     string
	CombineFreshReview                     string
	CombineApplying                        string
	CombineRepositoryChanged               string
	CombineKeeperTitle                     string
	CombineDescriptionTitle                string
	CombineErrorTitle                      string
	CombineTodosBranches                   string
	CombineTodosNotPending                 string
	CombineTodosStopped                    string
	CombineTodosActionRefused              string
	CombineTodosMergeRefused               string
	CombineTodosBetweenRefused             string
	CombineTodosNotCommit                  string
	CombineTodosFixedRefused               string
	CherryPickMainlineTitle                string
	CherryPickMainlinePrompt               string
	CherryPickMainlineChoice               string
	CherryPickMergeParentDetail            string
	FilteredLogNeedsWholeLog               string
	FilteredLogSelectRangeAgain            string
	FilteredLogRemoveAndContinue           string
	FilteredLogRemove                      string
	CollapseTreeNode                       string
	ExpandTreeNode                         string
	ResetQuestion                          string
	ResetQuestionNamed                     string
	ResetQuestionDetached                  string
	ResetQuestionDetachedNamed             string
	ResetQuestionUnborn                    string
	ResetQuestionUnbornNamed               string
	ResetOverwriteSuffix                   string
	ResetCurrentAt                         string
	ResetHeadAt                            string
	ResetEffectSoft                        string
	ResetEffectMixed                       string
	ResetEffectHard                        string
	ResetLosesTracked                      string
	ResetEndsMerge                         string
	ResetEndsCherryPick                    string
	ResetEndsRevert                        string
	ResetMenuEndsMerge                     string
	ResetMenuEndsCherryPick                string
	ResetMenuEndsRevert                    string
	ResetDiscardTracked                    string
	ResetDiscardTrackedOverwrite           string
	ResetUnstageAll                        string
	ResetNothingToReset                    string
	ResetMenuTitle                         string
	ResetRunningStatus                     string
	ResetNoCommit                          string
	ResetNoUpstream                        string
	ResetNoCurrentBranch                   string
	ResetSelectCommit                      string
	ResetSeveralCommits                    string
	ResetSeveralBranches                   string
	ResetRefusedMerge                      string
	ResetRefusedConflicts                  string
	ResetBranchChangedError                string
	ResetRepositoryChanged                 string
	ResetFilesChangedNote                  string
	ResetStateChangedNote                  string
	BranchActionDetachedHead               string
	BranchActionUnbornHead                 string
	BranchActionRebasePausedError          string
	BranchActionRebasePausedErrorWithKey   string
	BranchActionRebaseNothingChanged       string
	BranchActionMergeQuestion              string
	BranchActionCheckingStatus             string
	BranchActionRebaseQuestion             string
	BranchActionRebaseSelfQuestion         string
	BranchActionRebaseContained            string
	BranchActionRebaseNoOwnCommits         string
	BranchActionRebaseCount                string
	BranchActionRebaseCountOne             string
	BranchActionRebaseMarkedBase           string
	BranchActionRebaseMarkedBaseOne        string
	BranchActionRebaseMarkedBaseNone       string
	BranchActionRebasePublished            string
	BranchActionRebasePublishedOne         string
	BranchActionRebasePublishedOneOf       string
	BranchActionRebasePublishedSome        string
	SelectedRebaseSeveralCommits           string
	SelectedRebaseMenuTitle                string
	SelectedRebaseMergeLeftOut             string
	SelectedRebaseMergeLeftOutOne          string
	SelectedRebaseMergeRedone              string
	SelectedRebaseMergeRedoneOne           string
	BranchActionMergeDiverged              string
	BranchActionMergeDivergedOne           string
	BranchActionMergeFastForward           string
	BranchActionMergeFastForwardOne        string
	BranchActionMergeFastForwardRefused    string
	BranchActionMergeFastForwardRefusedOne string
	BranchActionMergeAlreadyContained      string
	BranchActionMergeSquashQuestion        string
	BranchActionMergeSelfReason            string
	BranchActionMergeMessageNUL            string
	BranchActionMergeTrackingTitle         string
	BranchActionMergeTrackingChoice        string
	BranchActionMergeNoTrackingBranch      string
	BranchActionMergeRepositoryChanged     string
	BranchActionMergeConfigured            string
	BranchActionMergeAllowFF               string
	BranchActionMergeNoFF                  string
	BranchActionMergeDefaultMessage        string
	BranchActionMergeOptions               string
	BranchActionMergeMessageTitle          string
	BranchActionMergeIgnoredTitle          string
	BranchActionMergeIgnoredPrompt         string
	BranchActionMergeAllIgnoredPrompt      string
	BranchActionMergeApproveIgnored        string
	BranchActionMergeSquashConflicts       string
	SquashMergeStagedDisabled              string
	SquashMergeNotAborted                  string
	BranchActionCreateTitle                string
	BranchActionCreateReview               string
	BranchActionCreateNoTracking           string
	BranchActionCreateConfiguredTracking   string
	BranchActionCreateDirectTracking       string
	BranchActionCreateDirectUnavailable    string
	BranchActionDeleteNoRemote             string
	BranchActionDeleteTitle                string
	BranchActionDeleteTitleMany            string
	BranchActionDeleteLocalQuestion        string
	BranchActionDeleteLocalQuestionMany    string
	BranchActionDeleteUnreachableOne       string
	BranchActionDeleteUnreachableMany      string
	BranchActionDeleteRemoteLabel          string
	BranchActionDeleteNoRemoteWithKey      string
	BranchActionDeleteNoTracking           string
	BranchActionDeleteSomeNoTrackingOne    string
	BranchActionDeleteSomeNoTrackingMany   string
	BranchActionDeleteTrackingMissing      string
	BranchActionDeleteUnmapped             string
	BranchActionDeleteChecking             string
	BranchActionDeleteCheckingMany         string
	BranchActionDeleteRemoteQuestion       string
	BranchActionDeleteRemoteQuestionMany   string
	BranchActionDeleteRemoteLine           string
	BranchActionDeleteBothQuestion         string
	BranchActionDeleteBothQuestionMany     string
	BranchActionDeleteBothLine             string
	BranchActionDeleteLeaseOne             string
	BranchActionDeleteLeaseMany            string
	BranchActionDeleteStale                string
	BranchReservedCurrent                  string
	BranchReservedCheckedOut               string
	BranchReservedOperation                string
	BranchReservedOperationHere            string
	BranchActionDeleteChooseRemoteRef      string
	BranchActionDeleteNotBranch            string
	TagDeleteTitle                         string
	TagDeleteTitleMany                     string
	TagDeleteChecking                      string
	TagDeleteCheckingMany                  string
	TagDeleteUnreachableItOne              string
	TagDeleteUnreachableItMany             string
	TagDeleteUnreachableThemOne            string
	TagDeleteUnreachableThemMany           string
	TagDeleteRemoteTitle                   string
	TagDeleteRemoteTitleMany               string
	TagDeletedOnRemote                     string
	TagDeletedOnRemoteMany                 string
	// Fork-owned integration strings are separate to avoid reformatting the
	// upstream table when longer field names are added.
	FilterCommitAncestors                    string
	FilterCommitDescendants                  string
	FilterRefAncestors                       string
	FilterRefDescendants                     string
	ShowingCommitAncestorsOne                string
	ShowingCommitAncestorsMany               string
	ShowingCommitDescendantsOne              string
	ShowingCommitDescendantsMany             string
	FilterRef                                string
	ShowInCommits                            string
	CommitNotInCommitsLog                    string
	ShowInCommitsFilterPrompt                string
	ShowInCommitsRemoveFilter                string
	ShowInCommitsAllBranchesPrompt           string
	ShowInCommitsAllBranches                 string
	ShowInCommitsRepositoryChanged           string
	ShowInCommitsCreateBranchPrompt          string
	ShowInCommitsCreateBranch                string
	GoToRef                                  string
	GoToRefPrompt                            string
	GoToRefNotFound                          string
	GoToRefEmpty                             string
	GoToRefRepositoryChanged                 string
	FilterByPath                             string
	FilterByAuthor                           string
	ClearLogFilter                           string
	ToggleCommitSelection                    string
	ClearCommitSelection                     string
	NoCommitsSelected                        string
	ClearCommitSelectionFirst                string
	CommitSelectionNotOneRange               string
	PrefixNothingAvailableNow                string
	CommitSetCount                           string
	CommitSetCountNotShown                   string
	CommitSetMissingNotice                   string
	CommitSetRewrittenNotice                 string
	CommitScopeNoRef                         string
	ShowingBranchWithUpstream                string
	ShowingBranchNoUpstream                  string
	ShowingRemoteBranchHistory               string
	ShowingTagHistory                        string
	RefScopeLocalWithUpstream                string
	RefScopeTagLabel                         string
	CommitScopeSelectRefs                    string
	ShowingRefAncestorsOne                   string
	ShowingRefDescendantsOne                 string
	ShowingRefAncestorsMany                  string
	ShowingRefDescendantsMany                string
	RefCountBranches                         string
	RefCountRemoteBranches                   string
	RefCountTags                             string
	BranchSyncIntegrationMenu                string
	BranchSyncIntegrationSummary             string
	BranchSyncIntegrationDefault             string
	BranchSyncIntegrationFFOnly              string
	BranchSyncIntegrationMerge               string
	BranchSyncIntegrationNoFF                string
	BranchSyncIntegrationRebase              string
	BranchSyncIntegrationMerges              string
	BranchSyncIntegrationInteractive         string
	BranchSyncIntegrationConfiguredMerge     string
	BranchSyncIntegrationConfiguredRebase    string
	BranchSyncIntegrationReviewTitle         string
	BranchSyncIntegrationAskFastForward      string
	BranchSyncIntegrationAskMerge            string
	BranchSyncIntegrationAskNoFF             string
	BranchSyncIntegrationAskRebase           string
	BranchSyncIntegrationAskRebaseMerges     string
	BranchSyncIntegrationAskInteractive      string
	BranchSyncIntegrationAskConfiguredMerge  string
	BranchSyncIntegrationAskConfiguredRebase string
	BranchSyncIntegrationMergeOptionLine     string
	BranchSyncIntegrationFFOptionLine        string
	BranchSyncIntegrationRebaseOptions       string
	BranchSyncIntegrationReplayBase          string
	BranchSyncIntegrationIgnoredTitle        string
	BranchSyncIntegrationIgnoredPrompt       string
	BranchSyncIntegrationApproveIgnored      string
	BranchSyncIntegrationStatus              string
	BranchSyncMergeSelectedIntoCurrent       string
	BranchSyncRebaseCurrentOntoSelected      string
	BranchSyncResetCurrentToSelected         string
	BranchRenameNamePrompt                   string
	BranchRenameStatus                       string
	BranchRenamedTracking                    string
	BranchRenameExists                       string
	BranchRenameConfigured                   string
	BranchUpstreamRefPrompt                  string
	BranchUpstreamStatus                     string
	BranchSyncStackReviewStatus              string
	BranchSyncStackPreparePush               string
	BranchSyncStackContinue                  string
	BranchSyncStackUpdateTitle               string
	BranchSyncStackUpdateContext             string
	BranchSyncStackUpdatePrompt              string
	BranchSyncStackUpdateExecute             string
	BranchSyncStackUpdateStatus              string
	BranchSyncStackUpdateNoMembers           string
	BranchSyncStackUpdateCurrentStopped      string
	BranchSyncStackUpdatePreflightFailed     string
	BranchSyncStackUpdateCurrentLast         string
	BranchSyncStackUpdateCurrentLabel        string
	BranchSyncStackUpdateNoopLabel           string
	BranchSyncStackUpdateChoice              string
	BranchSyncFastForwardSelected            string
	BranchSyncFastForwardTooltip             string
	BranchSyncFastForwardSkippedTitle        string
	BranchSyncFastForwardNoUpstream          string
	BranchSyncFastForwardDiverged            string
	BranchSyncFastForwardIgnoredPrompt       string
	OpenMergeToolSelected                    string
	StageConflictsRangeDisabledNoKey         string
	// The Files conflict menu takes whole files from one side (fork_conflict_menu.go).
	ConflictMenuTitle               string
	ConflictMenuTitleMany           string
	ConflictUseVersion              string
	ConflictUseCurrentVersion       string
	ConflictUseIncomingVersion      string
	ConflictCurrentSide             string
	ConflictIncomingSide            string
	ConflictDeleteFile              string
	ConflictDeleteFileAsDid         string
	ConflictDeleteFileAsLacks       string
	ConflictFilesDeletedTooltip     string
	ConflictOneFileDeletedTooltip   string
	ConflictOpenMergeEditor         string
	ResolvingConflictedFiles        string
	ConflictManyFiles               string
	ConflictUsePrompt               string
	ConflictDeletePrompt            string
	ConflictDeleteAsDidPrompt       string
	ConflictDeleteAsLacksPrompt     string
	ConflictEditedOne               string
	ConflictEditedMany              string
	ConflictEditsLost               string
	ConflictLogTake                 string
	ConflictChanged                 string
	ConflictedSubmoduleNotAlone     string
	CheckingConflictedFiles         string
	DiscardOneConflictedRestored    string
	DiscardManyConflictedRestored   string
	DiscardOneConflictedDeleted     string
	DiscardManyConflictedDeleted    string
	CheckoutAsBranch                string
	CreateMoveBranchHere            string
	CreateBranchAndCheckout         string
	RebaseOntoSelectedCommit        string
	ChangedFiles                    string
	AllFiles                        string
	AllFilesDynamicTitle            string
	SelectOneCommitForAllFiles      string
	SelectedRebaseTooltip           string
	SelectedRebaseSelectCommit      string
	SelectedRebaseRepositoryChanged string
	SelectedRebaseOrdinary          string
	SelectedRebasePreserveMerges    string
	SelectedRebaseChangedNote       string
	SelectedRebaseApplying          string
	SelectedRebaseIgnoredTitle      string
	SelectedRebaseIgnoredPrompt     string
	SelectedRebaseApproveIgnored    string
	ContinueIgnoredPrompt           string
	ContinueApproveIgnored          string
	RebaseIgnoredChangedNote        string
	RebaseIgnoredApprovalRequired   string
	RebaseRiskAfterCommit           string
	NamedCheckoutNamePrompt         string
	NamedCheckoutTooltip            string
	NamedCheckoutMoveTitle          string
	NamedCheckoutCreateTitle        string
	NamedCheckoutAttachTitle        string
	NamedCheckoutMovePrompt         string
	NamedCheckoutCurrentMovePrompt  string
	NamedCheckoutOldTipLine         string
	NamedCheckoutCurrentFilesLine   string
	// PreviousCheckoutName names the previous checkout in the status of its checkout.
	PreviousCheckoutName                 string
	NamedCheckoutMoveUnreachableOne      string
	NamedCheckoutMoveUnreachableMany     string
	NamedCheckoutChangedNote             string
	NamedCheckoutCreatePrompt            string
	NamedCheckoutAttachPrompt            string
	NamedCheckoutWorkingStatus           string
	NamedCheckoutApplyingStatus          string
	NamedCheckoutSelectCommit            string
	NamedCheckoutSeveralCommits          string
	NamedCheckoutRepositoryChanged       string
	BranchCheckedOutOnlyOnce             string
	CheckoutByNameEmpty                  string
	CheckoutByNameAmbiguous              string
	CheckoutByNameNoRef                  string
	CheckoutByNameRemoteNotLoaded        string
	CheckoutByNameRemoteNotLoadedWithKey string
	CheckoutRemoteBranchChanged          string
	PlaceBranchNamePrompt                string
	PlaceBranchTooltip                   string
	PlaceBranchMoveTitle                 string
	PlaceBranchCreateTitle               string
	PlaceBranchMovePrompt                string
	PlaceBranchOldTipLine                string
	PlaceBranchNoChangeLine              string
	PlaceBranchChangedNote               string
	PlaceBranchCreateAgainPrompt         string
	PlaceBranchAlreadyHere               string
	PlaceBranchWorkingStatus             string
	PlaceBranchMovingStatus              string
	PlaceBranchCreatingStatus            string
	PlaceBranchSelectCommit              string
	PlaceBranchSeveralCommits            string
	PlaceBranchRepositoryChanged         string
	PlaceBranchCurrentBranch             string
	PlaceBranchCheckedOut                string
	BranchSyncRepositoryChanged          string
	BranchSyncRepositoryChangedPush      string
	BranchSyncRepositoryChangedUpdate    string
	BranchSyncRepositoryChangedAfterGit  string
	ExternalToolChooseDiffTitle          string
	ExternalToolChooseMergeTitle         string
	ExternalToolUseTitle                 string
	ExternalToolUseOnce                  string
	ExternalToolSaveDiff                 string
	ExternalToolSaveMerge                string
	ExternalToolNotFoundDiff             string
	ExternalToolNotFoundMerge            string
	ExternalToolNoneConfigured           string
	ExternalToolSearchingDiff            string
	ExternalToolSearchingMerge           string
	BranchSyncNoLongerCurrent            string
	BranchSyncNoLongerCurrentPush        string
	BranchSyncNoLongerCurrentUpdate      string
	BranchSyncNoCommits                  string
	BranchSyncNoCommitsPush              string
	BranchSyncNoCommitsUpdate            string
	BranchSyncReadingTracking            string
	BranchSyncComparingDestination       string
	BranchSyncPreparingPush              string
	BranchSyncSeveralBranchesPush        string
	BranchSyncSeveralBranchesUpdate      string
	BranchSyncRemoteBranchPush           string
	BranchSyncRemoteBranchUpdate         string
	BranchSyncNotLocalBranchPush         string
	BranchSyncNotLocalBranchUpdate       string
	BranchSyncDetachedHeadPush           string
	BranchSyncDetachedHeadUpdate         string
	BranchSyncPushPrompt                 string
	BranchSyncForcePushPrompt            string
	BranchSyncTracksRemoteBranch         string
	BranchSyncTracksInstead              string
	BranchSyncLeaseReplaces              string
	BranchSyncLeaseReplacesLoss          string
	BranchSyncLeaseLossOne               string
	BranchSyncLeaseLossMany              string
	BranchSyncInspecting                 string
	BranchSyncPushMenu                   string
	BranchSyncPushSummary                string
	BranchSyncPushThisBranch             string
	BranchSyncPushDiverged               string
	BranchSyncPushDivergedUntracked      string
	BranchSyncChooseRemote               string
	BranchSyncPullChooseRemote           string
	BranchSyncChooseDestination          string
	BranchSyncSetUpstream                string
	BranchSyncUpstreamAmbiguousTitle     string
	BranchSyncUpstreamAmbiguousPrompt    string
	BranchSyncPushWithoutTracking        string
	BranchSyncForceLease                 string
	BranchSyncDestinationPrompt          string
	BranchSyncReviewTitle                string

	BranchSyncAlreadyAheadToast                    string
	BranchSyncPullFromTitle                        string
	BranchSyncPullNothingChosen                    string
	BranchSyncPullLocalSummary                     string
	BranchSyncPullFetchSummary                     string
	BranchSyncPullThenCurrent                      string
	BranchSyncPullThenOff                          string
	BranchSyncCheckingBranch                       string
	BranchSyncMethodFastForward                    string
	BranchSyncMethodMerge                          string
	BranchSyncMethodRebase                         string
	BranchSyncStackUpdateForwardLabel              string
	BranchSyncStackUpdateIgnoredOne                string
	BranchSyncStackUpdateIgnoredMany               string
	BranchSyncStackUpdateStopped                   string
	BranchSyncStackUpdateStoppedLast               string
	BranchSyncStackUpdateUpdated                   string
	BranchSyncFetchedBranchPrompt                  string
	BranchSyncLocalSourcePrompt                    string
	BranchSyncDivergedTitle                        string
	BranchSyncIntegrationStatementFastForward      string
	BranchSyncIntegrationStatementMerge            string
	BranchSyncIntegrationStatementNoFF             string
	BranchSyncIntegrationStatementRebase           string
	BranchSyncIntegrationStatementRebaseMerges     string
	BranchSyncIntegrationStatementInteractive      string
	BranchSyncIntegrationStatementConfiguredMerge  string
	BranchSyncIntegrationStatementConfiguredRebase string

	SubmoduleUpdateTitle              string
	UpdatingSubmodulesStatus          string
	SubmodulesNotUpdatedTitle         string
	SubmodulesStateUnreadable         string
	SubmoduleLeftBehindOneCommit      string
	SubmoduleLeftBehindCommits        string
	SubmoduleAlreadyAtRecorded        string
	SubmoduleCheckOutRecorded         string
	SubmoduleStashAndCheckOutRecorded string
	SubmoduleStashChanges             string
	SubmoduleUnstagesCommit           string
	SubmoduleUnstageCommit            string
	InspectingSubmodulesStatus        string
	NukeStashesSubmodules             string
	SubmoduleWillBeUnstaged           string
	NukeKeepsNewSubmodules            string
	SubmodulesChangedResetMsg         string
	SubmodulesChangedDiscardMsg       string

	// A file or a directory in the way of a submodule (fork_submodule_in_the_way.go
	// in helpers): the start of each refusal, and the shared end.
	SubmoduleInTheWayFile      string
	SubmoduleInTheWayDirectory string
	SubmoduleInTheWayEnd       string
	SubmoduleInTheWayReset     string
	SubmoduleInTheWayDiscard   string
	SubmoduleInTheWayNuke      string
	SubmoduleInTheWayUpdate    string

	// Submodules that were left alone by an operation (fork_submodule_follow.go).
	SubmoduleLeftAloneElsewhere              string
	SubmoduleLeftAloneInside                 string
	SubmoduleLeftAloneKept                   string
	SubmoduleLeftAloneUnknown                string
	SubmoduleAheadBehind                     string
	SubmoduleAhead                           string
	SubmoduleBehind                          string
	SubmodulesWithChanges                    string
	SubmoduleResetKeep                       string
	SubmoduleResetKeepTooltip                string
	SubmoduleResetStash                      string
	SubmoduleResetStashTooltip               string
	SubmoduleResetKeepsRemoved               string
	SubmoduleResolveWithRecorded             string
	SubmoduleResolvesConflict                string
	SubmoduleNothingToDiscard                string
	SubmoduleNotInHead                       string
	SubmodulePushTitle                       string
	SubmodulePushPrompt                      string
	SubmodulePushOneCommit                   string
	SubmodulePushCommits                     string
	SubmodulePushLine                        string
	SubmodulePushLineNoBranch                string
	SubmodulePushLineNoDestination           string
	SubmodulePushLineDiverged                string
	SubmodulePushThenBranch                  string
	SubmodulePushNoBranchReason              string
	SubmodulePushNoDestinationReason         string
	SubmodulePushDivergedReason              string
	SubmodulePushEnter                       string
	SubmodulePushFetch                       string
	SubmodulePushStatus                      string
	SubmodulePushFetchStatus                 string
	BranchSyncPushStatus                     string
	BranchSyncPushRejectedUnfetched          string
	BranchSyncPushRejectedUnfetchedUntracked string
	BranchSyncPushRejectedBehind             string
	BranchSyncPushRejectedBehindUntracked    string
	BranchSyncPushRejectedLease              string
	BranchSyncLeasePrompt                    string
	BranchSyncLeaseConfirmTitle              string
	BranchSyncLeaseUnmatchedTracking         string
	BranchSyncLeaseUnmatchedTrackingNoLoss   string
	BranchSyncMultipleURLsTitle              string
	BranchSyncMultipleURLsPrompt             string
	BranchSyncApproveMultipleURLs            string
	BranchSyncForceApproveMultipleURLs       string
	BranchSyncForceConfirm                   string
	BranchSyncPushSelected                   string
	BranchSyncPushCurrent                    string
	BranchSyncPullSelected                   string
	BranchSyncPullCurrent                    string
	BranchSyncSelectOneLocalBranch           string
	BranchSyncPushChooseTitle                string
	BranchSyncPullChooseTitle                string
	BranchSyncCommitTipPrompt                string
	ForkUpdateTitle                          string
	ForkUpdateChooseTitle                    string
	ForkUpdateNoTracking                     string
	ForkUpdateTrackingUnclear                string
	ForkUpdateTrackingURL                    string
	ForkUpdateNoRemote                       string
	ForkUpdateNoRefspec                      string
	ForkUpdateNoLocalBranch                  string
	ForkUpdateBranchGone                     string
	ForkUpdateSetTracking                    string
	ForkUpdatePullOptions                    string
	ForkUpdateChooseRemote                   string
	ForkUpdateTrackedRemote                  string
	ForkUpdateMergeOptions                   string
	ForkUpdateMoreOptions                    string
	ForkUpdateFastForward                    string
	ForkUpdateMerge                          string
	ForkUpdateRebase                         string
	ForkUpdateMergeAlways                    string
	ForkUpdateRebaseMerges                   string
	ForkUpdateInteractiveRebase              string
	ForkUpdateConfiguredDefault              string
	ForkUpdateCheckoutToIntegrate            string
	ForkUpdateChanged                        string
	ForkUpdateComparing                      string
	ForkUpdateCheckingOverwrites             string
	ForkUpdatePreparingFetch                 string
	ForkUpdateMergingTracked                 string
	ForkUpdateRebasingOnto                   string
	ForkTrackingPrompt                       string
	ForkTrackingAhead                        string
	ForkTrackingUpToDate                     string
	BranchSyncNoCurrentLocalBranch           string
	BranchSyncFetchForReview                 string
	BranchSyncReviewLocalUpdate              string
	BranchSyncChooseUpstreamBranch           string
	BranchSyncUpstreamBranchPrompt           string
	BranchSyncChooseTrackingRef              string
	BranchSyncTrackingRefPrompt              string
	BranchSyncFetchReviewTitle               string
	BranchSyncFetchReviewPrompt              string
	BranchSyncUpdateReviewTitle              string
	BranchSyncUpdateReviewPrompt             string
	BranchSyncAlreadyAhead                   string
	BranchSyncOffBranchOnly                  string
	BranchSyncUpdateDiverged                 string
	ForkAuthRetry                            string
	ForkAuthRetrySkipped                     string
	ForkAuthRetryOneURL                      string
	ForkAuthRetryNotHTTPS                    string
	ForkAuthRetryPassword                    string
	ForkAuthRetryQuery                       string
	ForkAuthRetryGCMInteractive              string
	ForkAuthRetryTerminalPrompt              string
	ForkAuthRetryGCMProvider                 string
	ForkAuthRetrySettingsUnreadable          string
	ForkAuthRetryCredentialInteractive       string
	ForkAuthRetryProvider                    string
	ForkAuthRetryClientID                    string
	ForkAuthRetryAuthorizeEndpoint           string
	ForkAuthRetryTokenEndpoint               string
	ForkAuthRetryNoHelper                    string
	ForkAuthRetryHelperNotGCM                string
	ForkAuthRetryHelperNotOnly               string
	ForkAuthRetryLocalBranches               string
	BranchSyncFetchStatus                    string
	BranchSyncUpdateStatus                   string
	ContinueOperation                        string
	ContinueOperationHint                    string
	ContinueUnmergedFiles                    string
	SkipCommittedPickDisabled                string
	// The Files panel's commit, amend, discard, ignore and staging texts.
	NoChangesToCommit                  string
	NoChangesToAmend                   string
	NothingStagedNestedRepository      string
	NothingStagedNestedWorktree        string
	NothingStagedAmendPrompt           string
	CommitFailedAction                 string
	AmendFailedAction                  string
	RewordFailedAction                 string
	GitCommandFailedNoKey              string
	AmendNotDuringOperation            string
	AmendUnmergedFiles                 string
	AmendPushedNote                    string
	AmendHeadPrompt                    string
	AmendHeadMoved                     string
	AmendConflictContinueRebase        string
	AmendConflictContinueRevert        string
	AmendConflictAmendPrevious         string
	AmendConflictRebaseStopped         string
	AmendConflictRebaseContinue        string
	AmendConflictRebaseSquash          string
	AmendConflictOntoHead              string
	AmendConflictSquashStopped         string
	AmendConflictSquashContinue        string
	AmendConflictSquashAmend           string
	AmendConflictRevertStopped         string
	AmendConflictRevertContinue        string
	AmendConflictRevertSquash          string
	NoOperationToContinue              string
	DiscardUnstagedNothingStaged       string
	DiscardFilePrompt                  string
	DiscardFilesPrompt                 string
	DiscardItemsPrompt                 string
	DiscardFileRestored                string
	DiscardFileDeleted                 string
	DiscardFolderDeleted               string
	DiscardOneRestored                 string
	DiscardManyRestored                string
	DiscardOneDeleted                  string
	DiscardOneFolderDeleted            string
	DiscardManyDeleted                 string
	DiscardManyItemsDeleted            string
	DiscardCannotBeUndone              string
	DiscardUnstagedKeepsStaged         string
	DiscardOneUntrackedDeleted         string
	DiscardOneUntrackedFolderDeleted   string
	DiscardManyUntrackedDeleted        string
	DiscardManyUntrackedItemsDeleted   string
	AmendPushedNoteNamed               string
	NothingToStageForSubmodules        string
	IgnoreTrackedKeepPrompt            string
	IgnoreTrackedFolderPrompt          string
	IgnoreTrackedFolderKeepPrompt      string
	IgnoreTrackedFilteredPrompt        string
	IgnoreTrackedFilteredKeepPrompt    string
	RecallOlderCommitDraft             string
	RecallNewerCommitDraft             string
	CommitDraftPosition                string
	CommitDraftNotSavedOnCancel        string
	CommitDraftNotSavedBeforeSubmit    string
	CommitDraftNotSavedBeforeEditor    string
	CommitDraftNotSavedOnRecall        string
	CommitDraftsMovedAside             string
	RewordFailed                       string
	RewordFailedRebaseStopped          string
	RewordFailedRebaseStoppedNoKey     string
	RewordFailedMessageKept            string
	HistoryTargetChanged               string
	HistoryRepositoryChanged           string
	FindingCommitStatus                string
	LoadingCommitsStatus               string
	CommandPaletteFocusedSectionTitle  string
	CommandPaletteAvailableIn          string
	DiffWithWorkingTree                string
	DiffWithPreviousCommit             string
	DiffWithSelectedCommit             string
	HistoricalDiffCommitPrompt         string
	DiffWithWorkingFile                string
	HistoricalDiffMissingSelection     string
	HistoricalDiffRootCommit           string
	HistoricalDiffSingleCommitOnly     string
	HistoricalDiffFileOnly             string
	HistoricalDiffRootSelected         string
	HistoricalDiffSelectFile           string
	HistoricalDiffWorkingFilePrompt    string
	HistoricalDiffMissingWorkingFile   string
	HistoricalDiffDeletedFile          string
	CompareSinceSplit                  string
	CompareSinceSplitTitle             string
	CompareIsCurrentBranch             string
	CompareContainedByBranch           string
	CompareContainedByHead             string
	CompareNoHistoryWithBranch         string
	CompareNoHistoryWithHead           string
	CompareSameCommit                  string
	CompareNoRevision                  string
	CompareNoInput                     string
	ComparePairCommits                 string
	ComparePairBranches                string
	ComparePairTags                    string
	ComparePairSelectCommits           string
	ComparePairSelectBranches          string
	ComparePairSelectTags              string
	ComparePairCountCommits            string
	ComparePairCountBranches           string
	ComparePairCountTags               string
	ComparisonLeaveFirst               string
	ComparisonUnavailable              string
	ComparisonComparingMerge           string
	ComparisonComparingRevisions       string
	ComparisonNoDifferences            string
	ComparisonPreviewTitle             string
	DiffWorkingFileWithHead            string
	DiffWorkingFileWithStaged          string
	DiffWorkingFileWithCommit          string
	WorkingFileCommitPrompt            string
	WorkingFileUntracked               string
	WorkingFileNoUnstagedChanges       string
	WorkingFileUnbornHead              string
	WorkingFileNoPathsMatchFilter      string
	CopyCommitHash                     string
	CopyAbbreviatedCommitHash          string
	CopyCommitSubject                  string
	CopyCommitMessage                  string
	CopyCommitMessageBody              string
	CopyCommitURL                      string
	CopyCommitDiff                     string
	CopyCommitAuthor                   string
	CopyCommitTags                     string
	CopyFileNameToClipboard            string
	CopyAbsoluteFilePathToClipboard    string
	CopyFileDiffToClipboard            string
	CopyAllFilesDiffToClipboard        string
	CopyFileContentToClipboard         string
	RepoSwitchLoading                  string
	RepoSwitchOpenedToast              string
	CommandUsageReset                  string
	IgnoredKeyConfig                   string
	ResetCommandUsageCounts            string
	ResetCommandUsageCountsPrompt      string
	OpenRepoByPath                     string
	InspectFile                        string
	InspectFileTooltip                 string
	InspectResolveConflict             string
	InspectEnterSubmodule              string
	InspectShowDiff                    string
	InspectNotApplicable               string
	NoPreviousBranch                   string
	PreviousCheckoutUnavailable        string
	ResetIgnoredTitle                  string
	ResetIgnoredPrompt                 string
	ResetApproveIgnored                string
	RepoPathPrompt                     string
	CompareFiles                       string
	CompareDirectories                 string
	DirDiffTitle                       string
	DirDiffComparing                   string
	DirDiffNoDifferences               string
	DirDiffSummary                     string
	DirDiffUnreadable                  string
	DirDiffLeftPrompt                  string
	DirDiffRightPrompt                 string
	DirDiffSameDirectory               string
	DirDiffNoSuchDirectory             string
	DirDiffNotDirectory                string
	DirDiffOpen                        string
	DirActionMenuTitle                 string
	DirActionLeftLabel                 string
	DirActionRightLabel                string
	DirActionCopyToRight               string
	DirActionCopyToLeft                string
	DirActionDeleteLeft                string
	DirActionDeleteRight               string
	DirActionAllSame                   string
	DirActionNoneOnLeft                string
	DirActionNoneOnRight               string
	DirActionChecking                  string
	DirActionCopying                   string
	DirActionDeleting                  string
	DirActionFileCount                 string
	DirActionConfirmCopy               string
	DirActionConfirmDelete             string
	DirActionAndMore                   string
	DirActionOverwritesNone            string
	DirActionOverwrites                string
	DirActionEmptiedFolders            string
	DirActionAbsentOnLeft              string
	DirActionAbsentOnRight             string
	DirActionEqual                     string
	DirActionRefused                   string
	DirActionFolderNote                string
	DirActionCannotBeUndone            string
	DirActionCopied                    string
	DirActionDeleted                   string
	DirActionFailed                    string
	DirActionChanged                   string
	DirActionBlocked                   string
	DirActionIsDirectory               string
	DirActionSpecial                   string
	LeaveComparison                    string
	FileComparisonLeftPrompt           string
	FileComparisonRightPrompt          string
	FileComparisonNoSuchFile           string
	FileComparisonNotRegular           string
	FileComparisonSameFile             string
	FileComparisonControlCharacter     string
	FileComparisonNoDifferences        string
	CompareScratch                     string
	ScratchUntitledLeft                string
	ScratchUntitledRight               string
	ScratchNoDifferences               string
	ScratchSaveAsPrompt                string
	ScratchNoSuchDirectory             string
	ScratchIsDirectory                 string
	ScratchOtherSidesFile              string
	ScratchOverwriteTitle              string
	ScratchOverwritePrompt             string
	ErrRepoPathNotDirectory            string
	ErrRepoPathNotGitRepo              string
	NoConflictedFilesSelected          string
	ForkCannotSelfUpdate               string
	ForkFetchAllRemotes                string
	ForkFetchNoRemotes                 string
	ForkFetchMenuPrompt                string
	ForkFetchRefspecTitle              string
	ForkFetchRefspecIntro              string
	ForkFetchRefspecItem               string
	ForkFetchRefspecFastForward        string
	ForkFetchRefspecForced             string
	ForkFetchRefspecBoth               string
	ForkFetchRefspecConfirm            string
	ForkFetchBackgroundSkippedToast    string
	RebaseOntoTrackingBranch           string
	RebaseOntoTrackingBranches         string
	RebaseOntoTrackingBranchTooltip    string
	RebaseOntoTrackingChooserTitle     string
	RebaseOntoTrackingUpstreamChoice   string
	RebaseOntoTrackingCheckoutFirst    string
	RebaseOntoTrackingSelectCheckedOut string
	RebaseOntoTrackingNoCandidates     string
	DiffFoldedLines                    string
	DiffNoFinalNewlineNote             string
	DiffCarriageReturnNote             string
	ToggleWholeFileInDiffView          string
	ToggleWholeFileInDiffViewTooltip   string
	DiffWholeFileShown                 string
	WholeFileNeedsBuiltinDiffReason    string
	CycleDiffLayoutInDiffView          string
	CycleDiffLayoutInDiffViewTooltip   string
	DiffLayoutMenuLabel                string
	DiffLayoutChanged                  string
	DiffLayoutNeedsBuiltinDiffReason   string
	DiffLayoutAutomatic                string
	DiffLayoutSideBySide               string
	DiffLayoutInline                   string
	// The syntax language of a file (t d l, see controllers/fork_context_lines.go). The "now" in a title is
	// the language, or SyntaxPlainTextNow; the files of an extension are named by their extension.
	SyntaxLanguageInDiffView        string
	SyntaxLanguageInDiffViewTooltip string
	SyntaxLanguageTitleExtension    string
	SyntaxLanguageTitleName         string
	SyntaxDetectAutomatically       string
	SyntaxPlainText                 string
	SyntaxPlainTextNow              string
	SyntaxLanguageSetFiles          string
	SyntaxLanguageSetFile           string
	SyntaxLanguageDetectedFiles     string
	SyntaxLanguageDetectedFile      string
	SyntaxLanguagePlainFiles        string
	SyntaxLanguagePlainFile         string
	SyntaxLanguageNeedsFileReason   string
	SyntaxLanguageFocusPageReason   string
	SyntaxLanguageNotSaved          string
	SyntaxLanguagesMovedAside       string
	WorkingSideCommitted            string
	WorkingSideStaged               string
	WorkingSideWorking              string
	WorkingSideWorkingFile          string
	WorkingSideStagedVersion        string
	WorkingComparisonLabel          string
	WorkingComparisonNoChanges      string
	WorkingComparisonHiddenStaged   string
	NextWorkingComparison           string
	NoWorkingComparisonReason       string
	WorkingEditUnavailable          string
	WorkingTakeLines                string
	WorkingTakeLinesTooltip         string
	WorkingNothingToSave            string
	WorkingNothingToUndo            string
	WorkingNothingToRedo            string
	SaveWorkingSide                 string
	UndoWorkingEdit                 string
	RedoWorkingEdit                 string
	SwitchWorkingSide               string
	EditWorkingFile                 string
	DiffEditorTitle                 string
	BackToDiff                      string
	WorkingEditingSide              string
	WorkingUnsavedSides             string
	WorkingSaveDeletesFile          string
	WorkingSaveRemovesFromIndex     string
	WorkingUnsavedTitle             string
	WorkingUnsavedPrompt            string
	WorkingUnsavedSave              string
	WorkingUnsavedDiscard           string
	WorkingUnsavedCancel            string
	WorkingChangedTitle             string
	WorkingChangedPrompt            string
	WorkingChangedOverwrite         string
	WorkingChangedReload            string
	WorkingChangedCancel            string

	// Fork: discarding files from a commit (fork_discard_from_commit_prompt.go).
	DiscardFromCommitOnePrompt   string
	DiscardFromCommitManyPrompt  string
	DiscardFromCommitRebasedOne  string
	DiscardFromCommitRebasedMany string

	// Interactive rebase menu (g i): its two starts, and the reason that edit and move
	// are disabled outside a rebase.
	InteractiveRebaseBranchItem        string
	InteractiveRebaseSelectedItem      string
	InteractiveRebaseCollapsedItem     string
	DropCommitsTitle                   string
	DropMergeCommitTitle               string
	DropOnePrompt                      string
	DropCommitsPrompt                  string
	DropMergePrompt                    string
	DropMergedOne                      string
	DropMergedOneWithTip               string
	DropMergedMany                     string
	DropMergedManyWithTip              string
	DropMergedSomeOne                  string
	DropMergedSomeMany                 string
	HistoryRewrittenOneAfterIt         string
	HistoryRewrittenManyAfterIt        string
	HistoryRewrittenOneAfterThem       string
	HistoryRewrittenManyAfterThem      string
	DropNotDuringCherryPickOrRevert    string
	AmendOlderDuringRebase             string
	RevertCollapsedCommitsPrompt       string
	TitleWithCommitCount               string
	InteractiveRebaseItemWithCount     string
	InteractiveRebaseSelectedTooltip   string
	ReplayCommitsOne                   string
	ReplayCommitsMany                  string
	StartInteractiveRebaseFirst        string
	StartInteractiveRebaseFirstWithKey string

	// t l s (select commits of the current branch) is disabled in Reflog, which has no branch.
	SelectBranchCommitsNotInReflog string
	SelectBranchCommitsNotInRow    string

	// The commit finder (commit.find-fixup-target) finds the commit and stages nothing.
	BaseCommitNotInCheckedOutBranch string
	MultipleBaseCommitsFound        string

	// The Status page in the main view (controllers/fork_status_page.go).
	StatusPageForkOf             string
	StatusPageDonate             string
	StatusPageRepositories       string
	StatusPageRecentRepositories string
	StatusPageOpenByPath         string
	StatusPageFindYourWay        string
	StatusPageEveryCommand       string
	StatusPageSidePanes          string
	StatusPageMainView           string
	StatusPageSideTabs           string
	StatusPageGoesIn             string
	StatusPageGoesBack           string
	StatusPageScreenModes        string
	StatusPageMouse              string
	StatusPageEveryday           string
	StatusPageFetch              string
	StatusPageUpdate             string
	StatusPagePush               string
	StatusPageCommit             string
	StatusPageCompare            string
	StatusPageDirectories        string
	StatusPageFiles              string
	StatusPageTypedText          string
	StatusPageGuide              string

	// The page of a folder of the working tree, which lists its files (see gui/controllers/fork_working_folder_page.go).
	WorkingFolderConflict       string
	WorkingFolderNested         string
	WorkingFolderWorktree       string
	WorkingFolderSubmoduleDirty string
	WorkingFolderReadOnly       string
	// Stopping a running command with Escape (see gui/controllers/helpers/fork_stop_operation_helper.go).
	StopRunningCommand         string
	StopCommandTitle           string
	StopCommandPrompt          string
	StopMayStopHalfway         string
	StopMayStopHalfwayContinue string
	StopSeveralOperations      string
	StatusStopping             string
	StatusCommandSeparator     string
	StatusEscToStop            string
	StatusElapsedSeconds       string
	StatusElapsedMinutes       string
	LockFileTitle              string
	LockFilePrompt             string
	LockFileChangedToast       string

	// The merge editor (see gui/fork_merge_messages.go and gui/fork_merge_keys.go).
	MergeNoConflicts         string
	MergeBinary              string
	MergeSymlink             string
	MergeSymlinkInConflict   string
	MergeSubmodule           string
	MergeSubmoduleInConflict string
	MergeNotRegular          string
	MergeFolderNotInRepo     string
	MergeNotHash             string
	MergeNotMerge            string
	MergeTooManyParents      string
	MergeNoCommonHistory     string
	MergeMergeBases          string
	MergeIndexStaged         string
	MergeIndexRemoved        string
	MergeIndexChanged        string
	MergeMarkersDamaged      string
	MergeMixedConflict       string
	MergePartialConflict     string
	MergeEditAcrossConflicts string
	MergeNoLinesToInsert     string
	MergeInsertIntoConflict  string
	MergeOnlyFinalEditable   string
	MergeFinalCommitEdit     string
	MergeFinalCommitTake     string
	MergeNoFinalPane         string
	MergeTakeInText          string
	MergePartialLine         string
	MergeFocusToInsert       string
	MergeOnlyMergeTake       string
	MergePressEscFirst       string
	MergeExternalWithEdits   string
	// Information in the bottom line of the merge editor.
	MergeSaved             string
	MergeNoOtherConflicts  string
	MergeNoOtherChanges    string
	MergeDividerHint       string
	MergeSelectFilePreview string
	MergeLoading           string
	// Titles, prompts and disabled reasons of the merge editor and its review.
	MergeToolTitle          string
	MergeCompareTitle       string
	MergeCompareCommitTitle string
	MergeSelectFile         string
	MergeTakeTitle          string
	MergeTakeLines          string
	MergeLayoutTitle        string
	MergeReferenceTitle     string
	MergeNoCommit           string
	// The names of the versions, and the words of the titles and of the status.
	MergeVersionBase      string
	MergeVersionJ         string
	MergeVersionK         string
	MergeVersionFinal     string
	MergeVersionMerge     string
	MergeAbsent           string
	MergeVs               string
	MergeStateReview      string
	MergeStateUnresolved  string
	MergeStateConflict    string
	MergeStateRows        string
	MergeUnresolvedMarker string
	MergeModeEdit         string
	MergeModeRow          string
	MergeModeText         string
	// Labels of menu items.
	MergeChoiceOpenExternal       string
	MergeChoiceMergeCommit        string
	MergeChoiceAnotherCommit      string
	MergeChoiceWorkingTree        string
	MergeChoiceTakeOriginal       string
	MergeChoiceDeleteRegion       string
	MergeChoiceTakeJ              string
	MergeChoiceTakeK              string
	MergeChoiceRestoreBase        string
	MergeChoiceJThenK             string
	MergeChoiceKThenJ             string
	MergeChoiceInsertBefore       string
	MergeChoiceInsertAfter        string
	MergeChoiceBase               string
	MergeChoiceJ                  string
	MergeChoiceK                  string
	MergeChoiceOriginalMerge      string
	MergeLayoutHorizontal         string
	MergeLayoutHorizontalJK       string
	MergeLayoutVertical           string
	MergeLayoutVerticalJK         string
	MergeLayoutQuadrants          string
	MergeLayoutQuadrantsK         string
	MergeLayoutThreeInputs        string
	MergeLayoutBaseVsJ            string
	MergeLayoutBaseVsK            string
	MergeLayoutBaseVsFinal        string
	MergeLayoutJVsK               string
	MergeLayoutJVsFinal           string
	MergeLayoutKVsFinal           string
	MergeLayoutMergeVsFinal       string
	MergeLayoutResize             string
	MergeLayoutRestoreProportions string
	// Labels of the hints at the bottom.
	MergeHintText      string
	MergeHintRow       string
	MergeHintCopy      string
	MergeHintTake      string
	MergeHintTakeJ     string
	MergeHintTakeK     string
	MergeHintBlock     string
	MergeHintConflict  string
	MergeHintEdit      string
	MergeHintPrevious  string
	MergeHintNext      string
	MergeHintFocus     string
	MergeHintLayout    string
	MergeHintReference string
	MergeHintDetails   string
	MergeHintBack      string
	MergeHintChoices   string
	MergeHintSave      string
	MergeHintReview    string

	// The F2 menus of a remote and of a submodule's URL (see gui/controllers/fork_edit_remote.go and
	// fork_edit_submodule_url.go). Prompt titles are plain: lazygit shows them without resolving marks.
	EditURLMenuTitle              string
	EditURLChange                 string
	EditRemoteURLPrompt           string
	EditRemoteUseSSH              string
	EditRemoteUseHTTPS            string
	EditRemoteUseSSHOrHTTPS       string
	EditRemoteSetPushURL          string
	EditRemoteChangePushURL       string
	EditRemotePushURLPrompt       string
	EditRemoteRemovePushURL       string
	EditRemoteRename              string
	EditRemoteNamePrompt          string
	EditRemoteSeveralURLs         string
	EditRemoteSeveralPushURLs     string
	EditRemoteEmptyURL            string
	EditRemoteEmptyName           string
	EditRemoteLogURL              string
	EditRemoteLogPushURL          string
	EditRemoteLogRemovePushURL    string
	EditRemoteLogRename           string
	EditSubmoduleURLPrompt        string
	EditSubmoduleForWhomTitle     string
	EditSubmoduleForWhomPrompt    string
	EditSubmoduleOnlyThisClone    string
	EditSubmoduleOnlyThisCloneTip string
	EditSubmoduleEveryone         string
	EditSubmoduleEveryoneTip      string
	EditSubmoduleNotInitialized   string
	EditSubmoduleRelativeURL      string
	EditSubmoduleLogThisClone     string
	EditSubmoduleCloneURLPartFail string
	EditSubmoduleCloneURLLine     string
	// Why a URL has no form in the other protocol. The port text takes SSH or HTTPS.
	URLRefusalPort        string
	URLRefusalAzureDevOps string
	URLRefusalCodeCommit  string
	URLRefusalHostAlias   string
	URLRefusalNoUser      string
	URLRefusalPath        string
	URLRefusalUnsupported string

	// Fork: n c and n r (controllers/helpers/fork_clone.go, fork_create_repo.go). Prompts mark
	// folders; toasts, alerts and titles do not.
	CloneRepository              string
	CreateRepository             string
	OpenRepository               string
	CloneURLPrompt               string
	CloneIntoPrompt              string
	CreateRepoPrompt             string
	InitialBranchPrompt          string
	CloningStatus                string
	ClonedToast                  string
	CreatedRepoToast             string
	CloneFolderNotEmpty          string
	FolderIsFile                 string
	CloneSubmodulesFailed        string
	CloneSubmodulesFailedUnnamed string
	CloneIncompleteStill         string
	CreateOpenRepoPrompt         string
	CreateInBareRepo             string
	CreateInGitDir               string
	CreateInsideRepoPrompt       string
	InvalidBranchName            string

	// Fork: g n, the name and email that commits are made with (controllers/helpers/fork_identity.go).
	ForkIdentityMenuTitle     string
	ForkIdentityAction        string
	ForkIdentityTooltip       string
	ForkIdentityRemoveLocal   string
	ForkIdentityOnlyRepo      string
	ForkIdentityAllRepos      string
	ForkIdentityBothFrom      string
	ForkIdentityNameFrom      string
	ForkIdentityEmailFrom     string
	ForkIdentityNoName        string
	ForkIdentityNoEmail       string
	ForkIdentityNamePrompt    string
	ForkIdentityEmailPrompt   string
	ForkIdentitySetToast      string
	ForkIdentityKeptToast     string
	ForkIdentityRemovedToast  string
	ForkIdentityRemovedNone   string
	ForkIdentityNoNameNow     string
	ForkIdentityNoEmailNow    string
	ForkIdentityCommitRefused string

	// Fork: prune of the remote-tracking branches that the remote no longer has (controllers/fork_remote_prune.go).
	ForkPruneRemote          string
	ForkPruneTooltip         string
	ForkPruneAction          string
	ForkPruneChecking        string
	ForkPruneNothing         string
	ForkPruneTitle           string
	ForkPruneQuestionOne     string
	ForkPruneQuestionMany    string
	ForkPruneAndMore         string
	ForkPruneUnreachableOne  string
	ForkPruneUnreachableMany string
	ForkPruneRemovedOne      string
	ForkPruneRemovedMany     string
	ForkPruneFailed          string

	// Fork: Delete in a menu with a delete handler (controllers/fork_menu_delete.go).
	ForkMenuRemoveFromList string

	// Fork: F2 on a worktree, and its menu (controllers/fork_worktree_edit_menu.go, helpers/fork_worktree_edit.go).
	EditWorktreeMenuTitle          string
	EditWorktreeTooltip            string
	WorktreeMove                   string
	WorktreeMoveDisabledMain       string
	WorktreeMoveDisabledLocked     string
	WorktreeMoveDisabledMissing    string
	WorktreeMoveDisabledSubmodules string
	WorktreeMovePrompt             string
	WorktreeMoveTargetExists       string
	WorktreeMovingStatus           string
	WorktreeMovedToast             string
	MoveWorktreeAction             string
	WorktreeLock                   string
	WorktreeLockTooltip            string
	WorktreeLockDisabledMain       string
	WorktreeLockPrompt             string
	WorktreeLockedToast            string
	LockWorktreeAction             string
	WorktreeUnlock                 string
	WorktreeUnlockWithReason       string
	WorktreeUnlockedToast          string
	UnlockWorktreeAction           string
	WorktreeRepair                 string
	WorktreeRepairDisabled         string
	WorktreeRepairPrompt           string
	WorktreeRepairNotFolder        string
	WorktreeRepairingStatus        string
	WorktreeRepairedToast          string
	RepairWorktreeAction           string

	// Fork: All files, the list of every file of the working tree (controllers/fork_all_files_controller.go).
	FilterIgnoredFiles       string
	FilterLabelIgnoredFiles  string
	AllFilesFolderUnreadable string
	FileDeletedOnDisk        string
	AllFilesContentTitle     string
	IgnoredBySubtitle        string
	AllFilesFolderEmpty      string
	FileNotRegular           string

	// Fork: the actions of All files: deleting ignored files, staging them, and v i (controllers/fork_all_files_delete.go,
	// fork_all_files_stage.go, fork_ignore_explain.go).
	DeleteIgnoredFiles           string
	DeleteIgnoredFilePrompt      string
	DeleteIgnoredFolderPrompt    string
	DeleteIgnoredFolderOnePrompt string
	DeleteIgnoredRepository      string
	DeleteIgnoredTrackedStay     string
	DeleteIgnoredTrackedStays    string
	DeleteIgnoredRepoStays       string
	DeleteIgnoredReposStay       string
	DeleteIgnoredMoreNames       string
	DeleteIgnoredNotIgnored      string
	DeleteIgnoredNoneInIt        string
	DeleteIgnoredAlreadyRunning  string
	DeletedFiles                 string
	DeletedOneFile               string
	DeleteIgnoredReport          string
	DeleteIgnoredStopped         string
	DeleteIgnoredFirstError      string
	StopDeletingIgnored          string
	StageIgnoredFile             string
	StageIgnoredFolder           string
	StageIgnoredFilePrompt       string
	StageIgnoredFolderPrompt     string
	StageIgnoredFolderOnePrompt  string
	StageIgnoredOnItsOwn         string
	NoChangesToStage             string
	NoRuleIgnores                string
	AlreadyIgnored               string
	ExplainIgnore                string
	OpenIgnoreRule               string
	IgnoreByRuleExplanation      string
	IgnoreByFolderExplanation    string
	IgnoreTrackedExplanation     string
	IgnoreKeptExplanation        string
	DeleteIgnoredFiltered        string
	DeletingIgnoredFiles         string

	// Fork: the message and text filters, and the history search (fork_search.go,
	// fork_history_search.go).
	FilterByMessage     string
	FilterByText        string
	FilterMessagePrompt string
	FilterTextPrompt    string
	FilterMessageLabel  string
	FilterTextLabel     string
	FilterPathLabel     string
	FilterAuthorLabel   string
	FilterSearchStopped string
	SearchingHistory    string
	SearchStoppedToast  string
	StopSearching       string
	NoCommitFound       string
	SearchingCommits    string

	// Occurrences of the text filter in a commit's page and files.
	NextOccurrence     string
	PreviousOccurrence string
	NoOccurrences      string

	// Wording of c p, c n, g c, g i, < and > (see "Wording of messages" in Design.md).
	ReviewChangedNote                  string
	CherryPickOneQuestion              string
	CherryPickManyQuestion             string
	CherryPickNoCommitOneQuestion      string
	CherryPickNoCommitManyQuestion     string
	CherryPickDetachedAt               string
	CherryPickHiddenOne                string
	CherryPickHiddenMany               string
	CherryPickNotLoadedOne             string
	CherryPickNotLoadedMany            string
	CherryPickHiddenSuffix             string
	CherryPickNotLoadedSuffix          string
	CherryPickWillBeStaged             string
	CherryPickMainlineSameParent       string
	CherryPickMainlineParentOne        string
	CherryPickRepositoryChanged        string
	CherryPickRepositoryChangedAfter   string
	CherryPickChecking                 string
	CombineReviewQuestion              string
	CombineReplaces                    string
	CombineRebasedOne                  string
	CombineRebasedMany                 string
	CombineStalePrompt                 string
	CombineEditMessage                 string
	CommitsNotInHeadOne                string
	CommitsNotInHeadMany               string
	CombineMergeInWay                  string
	CombineMergeSelected               string
	CombineNotOneLine                  string
	CombineShallow                     string
	CombineNeedsMessage                string
	CombineTodosNotPendingOne          string
	CombineTodosDisabledForGPG         string
	CombineNotDuringCherryPickOrRevert string
	CombineTodosReplaces               string
	NoOwnCommitsMerge                  string
	NoOwnCommitsOnMain                 string
	NoOwnCommitsRoot                   string
	RebaseUnbornBranch                 string
	MoveNoRowDown                      string
	MoveNoRowUp                        string
	MoveAlreadyApplied                 string
	MoveNotDuringCherryPickOrRevert    string
	MoveLineAn                         string
	MoveLineA                          string

	// Wording of b f and b t (see "Wording of messages" in Design.md).
	BranchSyncFastForwardNothing           string
	BranchSyncFastForwardSymbolic          string
	BranchSyncRepositoryChangedFastForward string
	BranchTrackingRepositoryChanged        string
	BranchTrackingMenuTitle                string
	BranchTrackingPromptNone               string
	BranchTrackingPromptMissing            string
	BranchTrackingPromptTracks             string
	BranchTrackingViewUpstream             string
	BranchTrackingViewUpstreamNone         string
	BranchTrackingViewBase                 string
	BranchTrackingViewBaseNone             string
	BranchTrackingStop                     string
	BranchTrackingStopNone                 string
	BranchTrackingChange                   string
	BranchTrackingSetNone                  string
	BranchTrackingReset                    string
	BranchTrackingResetNone                string
	BranchTrackingRebase                   string
	BranchTrackingRebaseNone               string
	BranchTrackingResetTooltip             string
	BranchTrackingRebaseTooltip            string
	BranchTrackingNoCopy                   string
	BranchTrackingNoneReason               string
	BranchTrackingMissing                  string
	BranchTrackingNotCommit                string
	BranchTrackingEmpty                    string
	BranchTrackingNotFound                 string
	BranchTrackingBoth                     string
	BranchTrackingItself                   string
	BranchTrackingSymbolic                 string
	BranchTrackingAmbiguous                string
	BranchTrackingNowTracks                string
	BranchTrackingNowNone                  string
	BranchTrackingAlready                  string
	BranchTrackingRemoteQuestion           string
	BranchTrackingRemoteOther              string
	BranchTrackingDetached                 string

	// Wording of the commands that need the whole log (see fork_filter_guard.go).
	FilteredLogBisect            string
	FilteredLogInteractiveRebase string
	FilteredLogMoveCommits       string

	// Wording of the log filters, searches and copies (see "Wording of messages" in Design.md).
	CommitScopeNotCommit                   string
	RefScopeNotCommit                      string
	RefScopeDetachedHead                   string
	FileStatusMenuTitle                    string
	ShowInCommitsAllBranchesDetachedPrompt string
	StagedFileDiffCopied                   string
	UnstagedFileDiffCopied                 string
	StagedAllFilesDiffCopied               string
	UnstagedAllFilesDiffCopied             string
	UntrackedFileNoDiff                    string
	UntrackedAllNoDiff                     string
	UntrackedFolderNoDiff                  string
	NoChangedFiles                         string

	// Creating a tag (see captured_tag_create.go).
	TagCheckingSource string
	TagCheckingName   string
	TagMoveTitle      string
	TagReplaceTitle   string
	TagMovePrompt     string
	TagReplacePrompt  string
	TagNameEmpty      string
	TagNameInvalid    string
	TagSymbolicRef    string
	TagSourceChanged  string
	TagHeadChanged    string
	TagChanged        string

	// Worktrees (see worktree_helper.go and branches_helper.go).
	WorktreeUsesBranch                       string
	WorktreeMissing                          string
	WorktreeBranchNoTracking                 string
	WorktreeBranchTrackingGone               string
	RemoveWorktreeAndDeleteNamedBranch       string
	RemoveWorktreeAndDeleteNamedBothBranches string
	DetachWorktreeAndDeleteNamedBranch       string
	DetachWorktreeAndDeleteNamedBothBranches string
	BranchNameExists                         string

	// Remotes (see remotes_controller.go).
	ForkRemoteUrlDiffers     string
	ForkUrlUnsupported       string
	RemoveRemoteTitle        string
	RemoveRemoteOneBranch    string
	RemoveRemoteManyBranches string

	// Repositories and comparisons (see fork_open_repo_path.go, fork_file_comparison.go).
	ErrRepositoryMissingAt string
	EmptyWorkspaceStatus   string
	EmptyWorkspaceTitle    string

	// Bisect: the questions about ending it, and the name of a commit that is to be skipped when no
	// commit is checked out yet (see fork_bisect_texts.go).
	BisectSkipFirst           string
	BisectEndPrompt           string
	BisectEndPromptOtherTerms string
	BisectStartUnknown        string
	BisectFirstBad            string
	BisectFirstBadSkipped     string

	// Pull requests: the reasons and prompts of the branch and commit commands (see
	// fork_pull_request_texts.go).
	PullRequestNoRemoteBranch string
	PullRequestNotOnOrigin    string
	PullRequestNotFound       string
	PullRequestCommitNotIn    string
	PullRequestCommitsNotIn   string
	PullRequestTargetBranch   string
	PullRequestChooseBranches string

	// View settings: the menus of the commit log and of the branches' sort order, the
	// diff's context size and the rename threshold (see "Wording of messages" in Design.md).
	LogShowGraphTitle        string
	LogShowGraphAlways       string
	LogShowGraphNever        string
	LogShowGraphWhenMaximize string
	LogOrderTitle            string
	LogOrderTopo             string
	LogOrderDate             string
	LogOrderAuthorDate       string
	LogOrderDefault          string
	SortOrderLocalTitle      string
	SortOrderRemoteTitle     string
	ContextLinesShowingOne   string
	ContextLinesShowingNone  string
	ContextLinesShowing      string

	// Start-up, configuration, custom commands and messages without a key (see "Wording of messages" in Design.md).
	CrashReport                 string
	GitNotFound                 string
	GitCannotReadVersion        string
	GitTooOld                   string
	NotInRepository             string
	NotARepositoryValue         string
	CurrentDirectoryGone        string
	NoGitRepositoryAt           string
	PathWithWorkTreeOrGitDir    string
	CantOpenDirectory           string
	CantWriteTempDirectory      string
	NoPanelToStartIn            string
	ConfigCantRead              string
	ConfigHasError              string
	EnumInvalid                 string
	SidePanelsNoTabs            string
	SidePanelsUnknown           string
	SidePanelsRepeated          string
	SidePanelsEmpty             string
	SidePanelsMustInclude       string
	SpinnerFramesEmpty          string
	SpinnerFramesWidth          string
	MigrationUpdated            string
	MigrationWriteFailed        string
	MigrationKeyFailed          string
	MigrationFailed             string
	CustomCommandUnknownContext string
	CustomCommandNoContext      string
	CustomCommandMenuFields     string
	CustomCommandPromptType     string
	CustomCommandFilterInvalid  string
	CustomCommandValueFormat    string
	CustomCommandLabelFormat    string
	CustomCommandPresetAndCmd   string
	CustomCommandPresetUnknown  string
	CredentialUsernameNamed     string
	CredentialPasswordNamed     string
	CredentialPassphraseNamed   string
	CommandFailedNoOutput       string
	CommandStoppedBySignal      string
	CopiedItemToast             string

	// Restoring whole files from a commit or a comparison into the working tree (fork_restore_files.go).
	RestoreFilesDescription string
	RestoreFilesTooltip     string
	TakeFilesDescription    string
	RestoreSideTitle        string
	RestoreLeftItem         string
	RestoreRightItem        string
	RestorePathTitle        string
	RestorePathPrompt       string
	RestoreFilesQuestion    string
	RestoreFileQuestion     string
	RestoreFrom             string
	RestoreReplaceLine      string
	RestoreDeleteLine       string
	RestoreCreateLine       string
	RestoreAbsentLine       string
	RestoreFromLine         string
	RestoreUnstagedLostMany string
	RestoreUnstagedLostOne  string
	RestoreStagedKept       string
	RestoreChecking         string
	RestoringFiles          string
	RestoringFile           string
	RestoreStopped          string
	RestoreSameDestination  string

	// Diffs, comparisons, the merge review, a commit's page, git-flow, the copy of a pull request URL and the branch at a commit (see "Wording of messages" in Design.md).
	DiffToggleTextDescription       string
	RangeNeedsShiftReason           string
	PressSpaceForRowsReason         string
	MoveToOtherSideDescription      string
	ThisSideNotEditable             string
	OtherSideNotEditable            string
	ReverseComparisonDescription    string
	ComparePreviewFiles             string
	ComparePreviewCompare           string
	ComparePreviewSwap              string
	FilterByPatternDescription      string
	FilterByPatternTitle            string
	FilesMatchedPatternSubtitle     string
	ReviewMergeDescription          string
	MergeFilesFilter                string
	MergeNoFilesMatch               string
	CommitViewSymlinkTo             string
	CommitViewSymlinkChanged        string
	CommitViewMadeExecutable        string
	CommitViewNoLongerExecutable    string
	GitFlowNotSetUp                 string
	NotGitFlowBranchNamed           string
	CopiedCreatePullRequestURLToast string
	CommitTipBranchTitle            string
	SelectOneCommitReason           string
	CommitNotBranchTipReason        string
}

// forkEnglishTranslationSet applies the fork's English strings and its changes
// to upstream English values. It runs after EnglishTranslationSet has built the
// upstream table.
// ignoredOverwriteNote is the second paragraph of every ignored-file review.
const ignoredOverwriteNote = "Git may overwrite the files below and can't restore them. Back up the ones you need first."

func forkEnglishTranslationSet(set *TranslationSet) {
	upstream := *set
	set.ForkTranslationSet = ForkTranslationSet{
		BranchAlreadyCurrent:          "%s is already the current branch.",
		CommitPrefixPatternInvalid:    "The commitPrefix pattern in your configuration is not a valid regular expression: %s",
		GitCommandFailedWithLog:       "%s. Git's output is in the command log (%s).",
		UnstagedFilesBeforeContinue:   "Some files have unstaged changes. Stage them and continue the %s?",
		BlameLoading:                  "Loading the blame...",
		BlameBinaryFile:               "Binary file: it has no lines to blame.",
		BlameTitle:                    "Blame: %s (%s)",
		BlameViewTitle:                "Blame",
		BlameWorkingFile:              "working file",
		BlameStagedFile:               "staged",
		BlameNotCommitted:             "Not committed yet",
		BlameShowMessage:              "Show commit message",
		BlameOpenCommitFiles:          "Show the commit's changed files",
		BlamePrevious:                 "Blame the version before this line's commit",
		BlameCopyLine:                 "Copy the selected line",
		BlameEditAtLine:               "Edit the working file at this line",
		BlameUncommittedReason:        "This line is not committed yet",
		BlameNoHeadReason:             "There is no commit to compare with",
		BlameShallowReason:            "The history before this commit is not in this clone",
		BlameAddedFileReason:          "This commit added the file",
		BlameEditNotWorkingReason:     "Only the working file can be edited at a line",
		BlameFile:                     "Blame the file",
		BlameSubmoduleReason:          "A submodule has no blame; enter it to blame its files",
		BlameConflictedReason:         "A conflicted file has no version to blame yet",
		BlameNoCommitsReason:          "The repository has no commits yet",
		BlameUntrackedReason:          "An untracked file has no history",
		BlameNoRowReason:              "Only a line of a file's diff can be blamed",
		BlameNoSidesReason:            "This diff has no file to blame a row of",
		BlameNoVersionReason:          "This side of the diff has no version to blame",
		BlameOptionOutsideReason:      "Only in the blame view",
		BlameDetectMoves:              "Detect moved and copied lines",
		FocusPanel:                    "Focus %s panel",
		FileContentTitle:              "File content",
		FileContentDeletedTitle:       "File content before this commit (deleted)",
		BinaryFileNote:                "Binary file, not shown",
		CommitFileUnchanged:           "This file is unchanged in this commit.",
		CommitFolderUnchanged:         "Nothing under this directory changed in this commit.",
		FolderListingTitle:            "Directory: {{.path}}",
		FolderListingEntries:          "({{.count}} entries)",
		FolderListingEntry:            "(1 entry)",
		FolderListingSubmodule:        "(submodule)",
		SubmoduleTitle:                "Submodule: {{.path}}",
		SubmoduleCommitLabel:          "Commit:",
		SubmodulePreviousLabel:        "Previous:",
		SubmoduleRemoved:              "none, removed by this commit",
		ForkToggleFileStage:           "Toggle staging of selected files",
		CheckoutDetached:              "Checkout detached HEAD",
		MoveCommitsReadingStatus:      "Checking the unpushed commits",
		MoveCommitsFinishingStatus:    "Resetting %s to %s",
		MoveCommitsTrackedChanges:     "Commit, stash or discard the changes to tracked files first.",
		MoveCommitsChanged:            "%s changed in the meantime, so no commits were moved.",
		MoveCommitsHeadChanged:        "Another branch was checked out in the meantime, so no commits were moved.",
		MoveCommitsNameOption:         `A branch name can't start with "-".`,
		MoveCommitsCreateFailed:       "Could not create branch %s, so no commits were moved. Git said: %v",
		MoveCommitsCheckoutFailed:     "%s was created but could not be checked out. The commits are on both branches, and %s was not reset. Git said: %v",
		MoveCommitsOldBranchChanged:   "%s was not reset, because it changed in the meantime. It still has the commits, and %s has them too.",
		MoveCommitsOldBranchInUse:     "%s was not reset, because it is in use in another worktree. It still has the commits, and %s has them too.",
		MoveCommitsIncomplete:         "%s was not reset and still has the commits, because %s doesn't have a copy of each one.",
		MoveCommitsOldBranchNotMoved:  "%s has the commits, but %s could not be reset. Git said: %v",
		MoveCommitsNotFinishedTitle:   "Commits not moved completely",
		MoveCommitsNotFinishedOutside: "The cherry-pick onto " + promptmark.Branch("{{.newBranch}}") + " was ended outside lazygitk, so " + promptmark.Branch("{{.oldBranch}}") + " was not reset and still has the commits.",

		MoveCommitsReadingBranchStatus:           "Checking the commits of %s",
		MoveCommitsFromMainBranchPrompt:          "Move the unpushed commits of " + promptmark.Branch("{{.branchName}}") + " to a new branch? " + promptmark.Branch("{{.branchName}}") + " will be reset to " + promptmark.RemoteBranch("{{.upstreamBranchName}}") + ".",
		MoveCommitsChooseStartPrompt:             "Where should the new branch start? The unpushed commits of " + promptmark.Branch("{{.branchName}}") + " will move to it, and " + promptmark.Branch("{{.branchName}}") + " will be reset to " + promptmark.RemoteBranch("{{.upstreamBranchName}}") + ".",
		MoveCommitsFromBaseItem:                  "From " + promptmark.Branch("%s") + " (cherry-picks the commits)",
		MoveCommitsFromMainBranchItem:            "From the main branch (cherry-picks the commits)",
		MoveCommitsStackedItem:                   "From " + promptmark.Branch("%s") + " (keeps the commits as they are)",
		MoveCommitsNameTitle:                     "New branch name:",
		MoveCommitsNoTrackingBranch:              "%s has no tracking branch, so its unpushed commits are not known.",
		MoveCommitsTrackingGone:                  "The tracking branch of %s was deleted, or not fetched yet, so its unpushed commits are not known.",
		MoveCommitsBehind:                        "%s is behind %s. Pull first.",
		MoveCommitsNoUnpushed:                    "%s has no unpushed commits.",
		CherryPickEndedOutsideLazygitk:           "The cherry-pick ended outside lazygitk, so the picked commits stay selected.",
		CombineSelected:                          "Combine selected commits",
		CombineSelectCommits:                     "Select two or more commits to combine.",
		CombineChecking:                          "Checking the commits to combine",
		CombineIgnoredPrompt:                     "Combine even if ignored files are overwritten?\n\n" + ignoredOverwriteNote,
		CombineReviewTitle:                       "Combine commits",
		CombineFreshReview:                       "Check again",
		CombineApplying:                          "Combining %d commits",
		CombineRepositoryChanged:                 "lazygitk switched to another repository, so nothing was combined.",
		CombineKeeperTitle:                       "Summary of the combined commit",
		CombineDescriptionTitle:                  "Description (all the messages, oldest first)",
		CombineErrorTitle:                        "Commits not combined",
		CombineTodosBranches:                     promptmark.Warn("These branches will contain the combined changes:") + " %s",
		CombineTodosNotPending:                   "Already applied by the rebase, so they can't be combined now. Combine them after the rebase is finished: %s",
		CombineTodosStopped:                      "The rebase is stopped on this commit's conflicts. Resolve them first.",
		CombineTodosActionRefused:                "Commit %s is set to %s, which can't be combined. Set it back with %s first.",
		CombineTodosMergeRefused:                 "A merge commit can't be combined: %s",
		CombineTodosBetweenRefused:               "A %s line lies between the selected commits. Select commits with no such line between them.",
		CombineTodosNotCommit:                    "Only commits can be combined, not update-ref or exec lines.",
		CombineTodosFixedRefused:                 "Commit %s can't be combined: it is a fixup with no commit to go into.",
		CherryPickMainlineTitle:                  "Cherry-pick the changes relative to which parent?",
		CherryPickMainlinePrompt:                 "Parent 1 is usually the branch that was merged into.",
		CherryPickMainlineChoice:                 "Parent " + promptmark.Count("%d") + " of each merge",
		CherryPickMergeParentDetail:              " (its changes relative to parent %d, %s)",
		FilteredLogNeedsWholeLog:                 "This command needs the whole log.",
		FilteredLogSelectRangeAgain:              "You will have to select the range again.",
		FilteredLogRemoveAndContinue:             "Remove the filter and continue",
		FilteredLogRemove:                        "Remove the filter",
		CollapseTreeNode:                         "Collapse directory or select parent",
		ExpandTreeNode:                           "Expand directory or select first child",
		ResetQuestion:                            "Reset %s to %s",
		ResetQuestionNamed:                       "Reset %s to %s, %s",
		ResetQuestionDetached:                    "Move HEAD to %s",
		ResetQuestionDetachedNamed:               "Move HEAD to %s, %s",
		ResetQuestionUnborn:                      "Create %s at %s",
		ResetQuestionUnbornNamed:                 "Create %s at %s, %s",
		ResetOverwriteSuffix:                     " and overwrite the files below",
		ResetCurrentAt:                           "%s is currently at %s.",
		ResetHeadAt:                              "HEAD is currently at %s.",
		ResetEffectSoft:                          "The index and working tree will not be reset.",
		ResetEffectMixed:                         "The index will be reset. The working tree will not.",
		ResetEffectHard:                          "The index and working tree will be reset.",
		ResetLosesTracked:                        promptmark.Warn("All uncommitted changes to tracked files will be lost."),
		ResetEndsMerge:                           "This also ends the merge in progress.",
		ResetEndsCherryPick:                      "This also ends the cherry-pick in progress.",
		ResetEndsRevert:                          "This also ends the revert in progress.",
		ResetMenuEndsMerge:                       "A mixed or hard reset also ends the merge in progress.",
		ResetMenuEndsCherryPick:                  "A mixed or hard reset also ends the cherry-pick in progress.",
		ResetMenuEndsRevert:                      "A mixed or hard reset also ends the revert in progress.",
		ResetDiscardTracked:                      "Discard all uncommitted changes to tracked files?",
		ResetDiscardTrackedOverwrite:             "Discard all uncommitted changes to tracked files and overwrite the files below?",
		ResetUnstageAll:                          "Unstage all changes?",
		ResetNothingToReset:                      "There is nothing to reset.",
		ResetMenuTitle:                           "Reset %s",
		ResetRunningStatus:                       "Resetting %s",
		ResetNoCommit:                            "Can't reset: there is no commit yet.",
		ResetNoUpstream:                          "Can't reset: %s doesn't track a remote branch.",
		ResetNoCurrentBranch:                     "Can't reset: no branch is checked out.",
		ResetSelectCommit:                        "Select a commit to reset to.",
		ResetSeveralCommits:                      "Several commits are selected. Select the one to reset to.",
		ResetSeveralBranches:                     "Several branches are selected. Select the one to reset to.",
		ResetRefusedMerge:                        "Can't do a soft reset during a merge. Finish or abort it first.",
		ResetRefusedConflicts:                    "Can't do a soft reset: some files have conflicts. Resolve them first.",
		ResetBranchChangedError:                  "The current branch or the commit to reset to has changed, so nothing was reset. Start again.",
		ResetRepositoryChanged:                   "The repository changed, so nothing was reset.",
		ResetFilesChangedNote:                    "The list of files has changed since you were asked.",
		ResetStateChangedNote:                    "The repository has changed since you were asked.",
		BranchActionDetachedHead:                 "HEAD (detached)",
		BranchActionUnbornHead:                   "(unborn)",
		BranchActionRebasePausedError:            "The rebase stopped without conflicts. Continue, skip or abort it.",
		BranchActionRebasePausedErrorWithKey:     "The rebase stopped without conflicts. Continue, skip or abort it (%s).",
		BranchActionRebaseNothingChanged:         "%s already contains %s, so nothing will change.",
		BranchActionMergeConfigured:              "Merge",
		BranchActionMergeAllowFF:                 "Fast-forward only",
		BranchActionMergeNoFF:                    "Merge, always with a merge commit",
		BranchActionMergeDefaultMessage:          "Merge branch %q into %q",
		BranchActionMergeOptions:                 "\n\n" + promptmark.Label("Configured options:") + " %s",
		BranchActionMergeMessageTitle:            "Squash commit message",
		BranchActionCheckingStatus:               "Checking %s",
		BranchActionRebaseQuestion:               "Rebase %s onto %s?",
		BranchActionRebaseSelfQuestion:           "Rebase %s onto which branch?",
		BranchActionRebaseContained:              "%s already contains %s.",
		BranchActionRebaseNoOwnCommits:           "%s has no commits of its own, so it will move to %s.",
		BranchActionRebaseCount:                  "%d commits will be rebased.",
		BranchActionRebaseCountOne:               "1 commit will be rebased.",
		BranchActionRebaseMarkedBase:             "Only the %d commits after the marked base %s will be rebased.",
		BranchActionRebaseMarkedBaseOne:          "Only the commit after the marked base %s will be rebased.",
		BranchActionRebaseMarkedBaseNone:         "No commits after the marked base %s will be rebased.",
		BranchActionRebasePublished:              "These commits are already on %s, so you will have to force push.",
		BranchActionRebasePublishedOne:           "This commit is already on %s, so you will have to force push.",
		BranchActionRebasePublishedOneOf:         "1 of these commits is already on %s, so you will have to force push.",
		BranchActionRebasePublishedSome:          "%d of these commits are already on %s, so you will have to force push.",
		SelectedRebaseSeveralCommits:             "Several commits are selected. Select the one to rebase onto.",
		SelectedRebaseMenuTitle:                  "Rebase %s onto %s?",
		SelectedRebaseMergeLeftOut:               "Its %d merge commits will be left out. Changes made by hand in them will be lost.",
		SelectedRebaseMergeLeftOutOne:            "Its 1 merge commit will be left out. Changes made by hand in it will be lost.",
		SelectedRebaseMergeRedone:                "Its %d merges will be done again. Conflicts may have to be resolved again.",
		SelectedRebaseMergeRedoneOne:             "Its 1 merge will be done again. Conflicts may have to be resolved again.",
		BranchActionMergeQuestion:                "Merge %s into %s?",
		BranchActionMergeDiverged:                "%[1]s has %[2]d commits that %[3]s doesn't.",
		BranchActionMergeDivergedOne:             "%[1]s has 1 commit that %[2]s doesn't.",
		BranchActionMergeFastForward:             "%[1]s can fast-forward by %[2]d commits.",
		BranchActionMergeFastForwardOne:          "%[1]s can fast-forward by 1 commit.",
		BranchActionMergeFastForwardRefused:      "Can't fast-forward: %[1]s has %[2]d commits that %[3]s doesn't.",
		BranchActionMergeFastForwardRefusedOne:   "Can't fast-forward: %[1]s has 1 commit that %[2]s doesn't.",
		BranchActionMergeAlreadyContained:        "%s already contains %s.",
		BranchActionMergeSquashQuestion:          "Squash %s into %s and commit?",
		BranchActionMergeSelfReason:              "This is the current branch. Select the branch to merge into it.",
		BranchActionMergeMessageNUL:              "The commit message contains a NUL character.",
		BranchActionMergeTrackingTitle:           "Merge which tracking branch into %s?",
		BranchActionMergeTrackingChoice:          "%s (tracking branch)",
		BranchActionMergeNoTrackingBranch:        "%s has no tracking branch here. Fetch first, or push it to create one.",
		BranchActionMergeRepositoryChanged:       "The repository changed, so the merge was not started.",
		BranchActionMergeIgnoredTitle:            "Ignored files may be overwritten",
		BranchActionMergeIgnoredPrompt:           "Merge even if ignored files are overwritten?\n\nGit may overwrite the files below and can't restore them. Back up the ones you need first.",
		BranchActionMergeAllIgnoredPrompt:        "Merge even if ignored files are overwritten?\n\nThe configured merge strategy doesn't let lazygitk predict which files change, so all ignored files are listed. Git can't restore the ones it overwrites. Back up the ones you need first.",
		BranchActionMergeApproveIgnored:          "Merge and allow overwriting",
		BranchActionMergeSquashConflicts:         "The squash stopped at conflicts. Resolve and stage them, then commit, or abort.",
		SquashMergeStagedDisabled:                "Can't squash: there are staged changes. Commit or unstage them first.",
		SquashMergeNotAborted:                    "The squash merge was not aborted. Files that were changed after they were staged must be staged again first.",
		BranchActionCreateTitle:                  "Create branch and check it out",
		BranchActionCreateReview:                 "Create branch %q and check it out.\n" + promptmark.Label("Source:") + " %s (%s)\n" + promptmark.Label("Current HEAD:") + " %s (%s)\nChoose upstream tracking:",
		BranchActionCreateNoTracking:             "Do not set up upstream tracking",
		BranchActionCreateConfiguredTracking:     "Use Git's configured tracking policy",
		BranchActionCreateDirectTracking:         "Track the selected source branch directly",
		BranchActionCreateDirectUnavailable:      "Direct tracking needs a local or remote branch source.",
		BranchActionDeleteNoRemote:               "This repository has no remotes. Add one in Remotes.",
		BranchActionDeleteTitle:                  "Delete %s?",
		BranchActionDeleteTitleMany:              "Delete %d branches?",
		BranchActionDeleteLocalQuestion:          "Delete " + promptmark.Branch("%s") + "?",
		BranchActionDeleteLocalQuestionMany:      "Delete " + promptmark.Count("%d") + " branches?",
		BranchActionDeleteUnreachableOne:         promptmark.Count("%d") + " commit would become unreachable from any branch.",
		BranchActionDeleteUnreachableMany:        promptmark.Count("%d") + " commits would become unreachable from any branch.",
		BranchActionDeleteRemoteLabel:            "Delete remote branch %s",
		BranchActionDeleteNoRemoteWithKey:        "This repository has no remotes. Add one with %s in Remotes.",
		BranchActionDeleteNoTracking:             "%s doesn't track a remote branch. To delete one, select it in Remotes.",
		BranchActionDeleteSomeNoTrackingOne:      "%d of the %d selected branches doesn't track a remote branch.",
		BranchActionDeleteSomeNoTrackingMany:     "%d of the %d selected branches don't track a remote branch.",
		BranchActionDeleteTrackingMissing:        "%s, which %s tracks, doesn't exist here. It was deleted on the remote or never fetched.",
		BranchActionDeleteUnmapped:               "Can't delete %s: the fetch settings of %s don't say which branch on the remote it stands for.",
		BranchActionDeleteChecking:               "Checking %s",
		BranchActionDeleteCheckingMany:           "Checking %d branches",
		BranchActionDeleteRemoteQuestion:         "Delete " + promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + "?",
		BranchActionDeleteRemoteQuestionMany:     "Delete " + promptmark.Count("%d") + " remote branches?",
		BranchActionDeleteRemoteLine:             promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + " (" + promptmark.Hash("%s") + ")",
		BranchActionDeleteBothQuestion:           "Delete " + promptmark.Branch("%s") + " and " + promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + "?",
		BranchActionDeleteBothQuestionMany:       "Delete " + promptmark.Count("%d") + " branches and their remote branches?",
		BranchActionDeleteBothLine:               promptmark.Branch("%s") + ", and " + promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + " (" + promptmark.Hash("%s") + ")",
		BranchActionDeleteLeaseOne:               "This will be rejected if " + promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + " is no longer at " + promptmark.Hash("%s") + ".",
		BranchActionDeleteLeaseMany:              "Each deletion will be rejected if the branch on the remote is no longer at the commit shown.",
		BranchActionDeleteStale:                  "%s was not deleted on %s, because it is no longer at %s. Fetch, then review it again.",
		BranchReservedCurrent:                    "Can't %s %s: it is the current branch.",
		BranchReservedCheckedOut:                 "Can't %s %s: it is checked out in the worktree at %s.",
		BranchReservedOperation:                  "Can't %s %s: a %s in the worktree at %s uses it.",
		BranchReservedOperationHere:              "Can't %s %s: the %s in progress uses it.",
		BranchActionDeleteChooseRemoteRef:        "%s tracks several branches. Delete which one?",
		BranchActionDeleteNotBranch:              "This ref is not a remote branch under refs/heads/.",
		TagDeleteTitle:                           "Delete %s?",
		TagDeleteTitleMany:                       "Delete %d tags?",
		TagDeleteChecking:                        "Checking %s",
		TagDeleteCheckingMany:                    "Checking %d tags",
		TagDeleteUnreachableItOne:                "Deleting it here would make " + promptmark.Count("%d") + " commit unreachable from any branch or tag.",
		TagDeleteUnreachableItMany:               "Deleting it here would make " + promptmark.Count("%d") + " commits unreachable from any branch or tag.",
		TagDeleteUnreachableThemOne:              "Deleting them here would make " + promptmark.Count("%d") + " commit unreachable from any branch or tag.",
		TagDeleteUnreachableThemMany:             "Deleting them here would make " + promptmark.Count("%d") + " commits unreachable from any branch or tag.",
		TagDeleteRemoteTitle:                     "Delete %s on which remote?",
		TagDeleteRemoteTitleMany:                 "Delete %d tags on which remote?",
		TagDeletedOnRemote:                       "Deleted %s on %s",
		TagDeletedOnRemoteMany:                   "Deleted %d tags on %s",
		FilterCommitAncestors:                    "Show only the selected commits and their ancestors",
		FilterCommitDescendants:                  "Show only the selected commits and their descendants",
		FilterRefAncestors:                       "Show selected refs and their ancestors",
		FilterRefDescendants:                     "Show selected refs and their descendants",
		ShowingCommitAncestorsOne:                "Showing %d commit and its ancestors",
		ShowingCommitAncestorsMany:               "Showing %d commits and their ancestors",
		ShowingCommitDescendantsOne:              "Showing %d commit and its descendants",
		ShowingCommitDescendantsMany:             "Showing %d commits and their descendants",
		FilterRef:                                "Show branch / tag",
		ShowInCommits:                            "Show in Commits",
		CommitNotInCommitsLog:                    "%s is not on any branch or tag, so Commits can't show it.",
		ShowInCommitsFilterPrompt:                "The log filter hides %s: %s.",
		ShowInCommitsRemoveFilter:                "Remove the filter and show %s",
		ShowInCommitsAllBranchesPrompt:           "Commits shows only the current branch, which doesn't contain %s.",
		ShowInCommitsAllBranches:                 "Show all branches and go to %s",
		ShowInCommitsRepositoryChanged:           "lazygitk switched to another repository, so the commit was not shown.",
		ShowInCommitsCreateBranchPrompt:          "%s is not on any branch or tag, so Commits can't show it.",
		ShowInCommitsCreateBranch:                "Create a branch at %s and show it",
		GoToRef:                                  "Go to branch, tag or commit",
		GoToRefPrompt:                            "Go to branch, tag or commit",
		GoToRefNotFound:                          "%s is not a branch, tag or commit.",
		GoToRefEmpty:                             "Enter a branch, tag or commit.",
		GoToRefRepositoryChanged:                 "lazygitk switched to another repository, so the commit was not shown.",
		FilterByPath:                             "Filter by path",
		FilterByAuthor:                           "Filter by author",
		ClearLogFilter:                           "Clear the log filter",
		ToggleCommitSelection:                    "Toggle selection",
		ClearCommitSelection:                     "Clear selection",
		NoCommitsSelected:                        "No commits selected",
		ClearCommitSelectionFirst:                "Clear the selection first with t c.",
		CommitSelectionNotOneRange:               "The selected commits are not one uninterrupted range",
		PrefixNothingAvailableNow:                "Nothing here is available now",
		CommitSetCount:                           "%d selected",
		CommitSetCountNotShown:                   "%d selected, %d not shown",
		CommitSetMissingNotice:                   "These selected commits no longer exist, so they were removed from the selection: %s",
		CommitSetRewrittenNotice:                 "No branch, tag or HEAD reaches these selected commits any more, as if they were rewritten outside the selection. They stay selected: %s",
		CommitScopeNoRef:                         "No branch or tag points at this commit.",
		ShowingBranchWithUpstream:                "Showing %s and %s",
		ShowingBranchNoUpstream:                  "Showing %s, without a tracking branch",
		ShowingRemoteBranchHistory:               "Showing %s and its history",
		ShowingTagHistory:                        "Showing tag %s and its history",
		RefScopeLocalWithUpstream:                promptmark.Branch("%s") + " and " + promptmark.RemoteBranch("%s"),
		RefScopeTagLabel:                         "tag " + promptmark.Tag("%s"),
		CommitScopeSelectRefs:                    "No branch or tag is selected.",
		ShowingRefAncestorsOne:                   "Showing %s and its ancestors",
		ShowingRefDescendantsOne:                 "Showing %s and its descendants",
		ShowingRefAncestorsMany:                  "Showing %s and their ancestors",
		ShowingRefDescendantsMany:                "Showing %s and their descendants",
		RefCountBranches:                         "%d branches",
		RefCountRemoteBranches:                   "%d remote branches",
		RefCountTags:                             "%d tags",
		BranchSyncIntegrationMenu:                "How should %s be updated?",
		BranchSyncIntegrationSummary:             "It is at %s, and %s at %s.",
		BranchSyncIntegrationDefault:             "As Git is configured",
		BranchSyncIntegrationFFOnly:              "Fast-forward only",
		BranchSyncIntegrationMerge:               "Merge, or fast-forward if possible",
		BranchSyncIntegrationNoFF:                "Merge, always with a merge commit",
		BranchSyncIntegrationRebase:              "Rebase",
		BranchSyncIntegrationMerges:              "Rebase, and keep merge commits",
		BranchSyncIntegrationInteractive:         "Interactive rebase",
		BranchSyncIntegrationConfiguredMerge:     "As Git is configured: merge",
		BranchSyncIntegrationConfiguredRebase:    "As Git is configured: rebase",
		BranchSyncIntegrationReviewTitle:         "Update",
		BranchSyncIntegrationAskFastForward:      "Fast-forward " + promptmark.Branch("%[1]s") + " to %[2]s (" + promptmark.Hash("%[3]s") + ")?",
		BranchSyncIntegrationAskMerge:            "Merge %[2]s (" + promptmark.Hash("%[3]s") + ") into " + promptmark.Branch("%[1]s") + "?",
		BranchSyncIntegrationAskNoFF:             "Merge %[2]s (" + promptmark.Hash("%[3]s") + ") into " + promptmark.Branch("%[1]s") + " with a merge commit?",
		BranchSyncIntegrationAskRebase:           "Rebase " + promptmark.Branch("%[1]s") + " onto %[2]s (" + promptmark.Hash("%[3]s") + ")?",
		BranchSyncIntegrationAskRebaseMerges:     "Rebase " + promptmark.Branch("%[1]s") + " onto %[2]s (" + promptmark.Hash("%[3]s") + "), keeping merge commits?",
		BranchSyncIntegrationAskInteractive:      "Start an interactive rebase of " + promptmark.Branch("%[1]s") + " onto %[2]s (" + promptmark.Hash("%[3]s") + ")?",
		BranchSyncIntegrationAskConfiguredMerge:  "Merge %[2]s (" + promptmark.Hash("%[3]s") + ") into " + promptmark.Branch("%[1]s") + " as configured in Git?",
		BranchSyncIntegrationAskConfiguredRebase: "Rebase " + promptmark.Branch("%[1]s") + " onto %[2]s (" + promptmark.Hash("%[3]s") + ") as configured in Git?",
		BranchSyncIntegrationMergeOptionLine:     promptmark.Label("branch.%s.mergeOptions:") + " %s",
		BranchSyncIntegrationFFOptionLine:        promptmark.Label("pull.ff:") + " %s",
		BranchSyncIntegrationRebaseOptions:       "The rebase will use your rebase settings in Git, except rebase.updateRefs, which will be off: other branches will not be moved.",
		BranchSyncIntegrationReplayBase:          "The tracked branch was rewritten, so only the commits of " + promptmark.Branch("%s") + " after " + promptmark.Hash("%s") + " will be rebased.",
		BranchSyncIntegrationIgnoredTitle:        "Ignored files may be overwritten",
		BranchSyncIntegrationIgnoredPrompt:       "\n\n" + promptmark.Warn("The ignored files below may be overwritten.") + " Git has no copies of them, so they can't be recovered.",
		BranchSyncIntegrationApproveIgnored:      "Update anyway",
		BranchSyncIntegrationStatus:              "Updating %s",
		BranchSyncMergeSelectedIntoCurrent:       "Merge selected branch into current…",
		BranchSyncRebaseCurrentOntoSelected:      "Rebase current onto selected branch…",
		BranchSyncResetCurrentToSelected:         "Reset the current branch to this…",
		BranchRenameNamePrompt:                   "New name for %s:",
		BranchRenameStatus:                       "Renaming %s",
		BranchRenamedTracking:                    "Renamed to %s. It still tracks %s.",
		BranchRenameExists:                       "A branch named %s already exists.",
		BranchRenameConfigured:                   "Git's configuration already has settings for a branch named %s. Remove the [branch \"%s\"] section first.",
		BranchUpstreamRefPrompt:                  "Which branch should %s track?",
		BranchUpstreamStatus:                     "Changing the tracking branch of %s",
		BranchSyncStackReviewStatus:              "Reviewing push for branch %q",
		BranchSyncStackPreparePush:               "Review this branch's push",
		BranchSyncStackContinue:                  "Continue with the other branches",
		BranchSyncStackUpdateTitle:               "Update these %d branches?",
		BranchSyncStackUpdateContext:             "Branch " + promptmark.Count("%d") + " of " + promptmark.Count("%d") + ". No branch will change until you agree to all updates at the end.\n\n",
		BranchSyncStackUpdatePrompt:              "They will be updated in the order below. If one fails, the branches after it will not be updated, and the ones before it will stay updated.",
		BranchSyncStackUpdateExecute:             "Update the branches",
		BranchSyncStackUpdateStatus:              "Updating %d branches",
		BranchSyncStackUpdateNoMembers:           "No other branches are stacked below %s.",
		BranchSyncStackUpdateCurrentStopped:      "The update of %s stopped.",
		BranchSyncStackUpdatePreflightFailed:     "No branch was updated, because %s can't be updated.\n\n%w",
		BranchSyncStackUpdateCurrentLast:         ", last",
		BranchSyncStackUpdateCurrentLabel:        promptmark.Branch("%s") + ": %s " + promptmark.Hash("%s"),
		BranchSyncStackUpdateNoopLabel:           promptmark.Branch("%s") + ": no change",
		BranchSyncStackUpdateChoice:              "Pull this branch and the branches stacked below it…",
		BranchSyncFastForwardSelected:            "Fast-forward to the tracking branch (without fetching)",
		BranchSyncFastForwardTooltip:             "Move each selected branch to its tracking branch as it exists locally, without fetching. Your uncommitted changes are kept, and you are asked before ignored files are overwritten. Branches that could not be moved are listed at the end, with the reason.",
		BranchSyncFastForwardSkippedTitle:        "Not fast-forwarded",
		BranchSyncFastForwardNoUpstream:          "has no tracking branch",
		BranchSyncFastForwardDiverged:            "has diverged from %s",
		BranchSyncFastForwardIgnoredPrompt:       "Fast-forward " + promptmark.Branch("%s") + " even if ignored files are overwritten?",
		OpenMergeToolSelected:                    "Open merge tool",
		StageConflictsRangeDisabledNoKey:         "The selection includes files with conflicts. Resolve them one by one first.",
		CreateMoveBranchHere:                     "Create/move branch here…",
		CreateBranchAndCheckout:                  "Create branch and check it out…",
		RebaseOntoSelectedCommit:                 "Rebase current branch onto this commit…",
		ChangedFiles:                             "Changed files",
		AllFiles:                                 "All files",
		AllFilesDynamicTitle:                     "All files (%s)",
		SelectOneCommitForAllFiles:               "Select one commit to list all its files.",
		SelectedRebaseTooltip:                    "Rebase the checked-out branch onto the selected commit. Requires no tracked changes; never stashes or updates other branch refs. Independent of the marked base.",
		SelectedRebaseSelectCommit:               "Select a commit to rebase onto.",
		SelectedRebaseRepositoryChanged:          "The repository changed, so the rebase was not started.",
		SelectedRebaseOrdinary:                   "Rebase into a single line, without merge commits",
		SelectedRebasePreserveMerges:             "Rebase and redo the merges",
		SelectedRebaseChangedNote:                "%s or the commits to rebase have changed since you were asked.",
		SelectedRebaseApplying:                   "Rebasing current branch",
		SelectedRebaseIgnoredTitle:               "Ignored files may be overwritten",
		SelectedRebaseIgnoredPrompt:              "Rebase even if ignored files are overwritten?\n\n" + ignoredOverwriteNote,
		SelectedRebaseApproveIgnored:             "Rebase and allow overwriting",
		ContinueIgnoredPrompt:                    "Continue even if ignored files are overwritten?\n\n" + ignoredOverwriteNote,
		ContinueApproveIgnored:                   "Continue and allow overwriting",
		RebaseIgnoredChangedNote:                 "The list of ignored files has changed since you were asked.",
		RebaseIgnoredApprovalRequired:            "The rebase was not started, because it may overwrite ignored files that you haven't reviewed. Start it again.",
		RebaseRiskAfterCommit:                    "The new commit was created, but it was left where it was made: moving it would overwrite ignored files.",
		CheckoutAsBranch:                         "Checkout as branch",
		NamedCheckoutNamePrompt:                  "Check out %s as branch:",
		NamedCheckoutTooltip:                     "Check out the selected commit under a literal new or existing local branch name. Git carries dirty changes when safe; files are never forced and changes are never stashed. Coordinate with other Git writers while checkout runs.",
		NamedCheckoutMoveTitle:                   "Move branch and check out",
		NamedCheckoutCreateTitle:                 "Create branch and check out",
		NamedCheckoutAttachTitle:                 "Check out branch",
		NamedCheckoutMovePrompt:                  "Move " + promptmark.Branch("%s") + " to %s and check it out?",
		NamedCheckoutCurrentMovePrompt:           "Move " + promptmark.Branch("%s") + ", the current branch, to %s?",
		NamedCheckoutOldTipLine:                  promptmark.Branch("%s") + " is currently at %s.",
		NamedCheckoutCurrentFilesLine:            "The working tree will be updated to match.",
		PreviousCheckoutName:                     "the previous checkout",
		NamedCheckoutMoveUnreachableOne:          "1 of its commits would become unreachable from any branch.",
		NamedCheckoutMoveUnreachableMany:         promptmark.Count("%d") + " of its commits would become unreachable from any branch.",
		NamedCheckoutChangedNote:                 promptmark.Branch("%s") + " or the current branch has changed since you were asked.",
		NamedCheckoutCreatePrompt:                "Create " + promptmark.Branch("%s") + " at %s and check it out?",
		NamedCheckoutAttachPrompt:                "Check out " + promptmark.Branch("%s") + ", which is at %s?",
		NamedCheckoutWorkingStatus:               "Checking %s",
		NamedCheckoutApplyingStatus:              "Checking out %s",
		NamedCheckoutSelectCommit:                "Select a commit to check out.",
		NamedCheckoutSeveralCommits:              "Several commits are selected. Only one can be checked out.",
		NamedCheckoutRepositoryChanged:           "The repository changed, so nothing was checked out.",
		BranchCheckedOutOnlyOnce:                 "A branch can be checked out in only one worktree at a time.",
		CheckoutByNameEmpty:                      "Enter a branch, tag or commit.",
		CheckoutByNameAmbiguous:                  "%s can mean %s. Enter the one you want.",
		CheckoutByNameNoRef:                      "%s doesn't exist.",
		CheckoutByNameRemoteNotLoaded:            "%s is not in the list yet. Refresh and try again.",
		CheckoutByNameRemoteNotLoadedWithKey:     "%s is not in the list yet. Refresh (%s) and try again.",
		CheckoutRemoteBranchChanged:              "%s has changed since you selected it. Check it out again.",
		PlaceBranchNamePrompt:                    "Create or move a branch to %s without checking it out:",
		PlaceBranchTooltip:                       "Create or move a local branch to the selected commit without changing HEAD, the index or working files.",
		PlaceBranchMoveTitle:                     "Move branch",
		PlaceBranchCreateTitle:                   "Create branch",
		PlaceBranchMovePrompt:                    "Move " + promptmark.Branch("%s") + " to %s?",
		PlaceBranchOldTipLine:                    promptmark.Branch("%s") + " is currently at %s.",
		PlaceBranchNoChangeLine:                  "The current branch and working tree will not change.",
		PlaceBranchChangedNote:                   promptmark.Branch("%s") + " has changed since you were asked.",
		PlaceBranchCreateAgainPrompt:             promptmark.Branch("%s") + " no longer exists. Create it at %s?",
		PlaceBranchAlreadyHere:                   "%s is already at %s.",
		PlaceBranchWorkingStatus:                 "Checking %s",
		PlaceBranchMovingStatus:                  "Moving %s",
		PlaceBranchCreatingStatus:                "Creating %s",
		PlaceBranchSelectCommit:                  "Select a commit to create or move a branch to.",
		PlaceBranchSeveralCommits:                "Several commits are selected. Select the one to create or move a branch to.",
		PlaceBranchRepositoryChanged:             "The repository changed, so no branch was created or moved.",
		PlaceBranchCurrentBranch:                 "%s is the current branch. Use the s commands to move it.",
		PlaceBranchCheckedOut:                    "%s is checked out in the worktree at %s, so it can only be moved there.",
		BranchSyncRepositoryChanged:              "lazygitk switched to another repository. Start this action again.",
		BranchSyncRepositoryChangedPush:          "%s was not pushed, because lazygitk switched to another repository.",
		BranchSyncRepositoryChangedUpdate:        "%s was not updated, because lazygitk switched to another repository.",
		BranchSyncRepositoryChangedAfterGit:      "lazygitk switched to another repository before it could check the result of updating %s. Look at %s there for conflicts.",
		ExternalToolChooseDiffTitle:              "Which diff tool should be used?",
		ExternalToolChooseMergeTitle:             "Which merge tool should be used?",
		ExternalToolUseTitle:                     "Use %s",
		ExternalToolUseOnce:                      "Only this time",
		ExternalToolSaveDiff:                     "Always, and save it as diff.tool in your global Git configuration",
		ExternalToolSaveMerge:                    "Always, and save it as merge.tool in your global Git configuration",
		ExternalToolNotFoundDiff:                 "No diff tool was found. Install one, or set diff.tool in your Git configuration.",
		ExternalToolNotFoundMerge:                "No merge tool was found. Install one, or set merge.tool in your Git configuration.",
		ExternalToolNoneConfigured:               "None is configured in Git.",
		ExternalToolSearchingDiff:                "Looking for diff tools",
		ExternalToolSearchingMerge:               "Looking for merge tools",
		BranchSyncNoLongerCurrent:                "%s is no longer the current branch. Try again.",
		BranchSyncNoLongerCurrentPush:            "%s was not pushed, because it is no longer the current branch.",
		BranchSyncNoLongerCurrentUpdate:          "%s was not updated, because it is no longer the current branch.",
		BranchSyncNoCommits:                      "%s has no commits yet.",
		BranchSyncNoCommitsPush:                  "%s has no commits yet, so there is nothing to push.",
		BranchSyncNoCommitsUpdate:                "%s has no commits yet, so it can't be updated.",
		BranchSyncReadingTracking:                "Reading the tracking settings of %s",
		BranchSyncComparingDestination:           "Comparing %s with %s/%s",
		BranchSyncPreparingPush:                  "Preparing to push %s",
		BranchSyncSeveralBranchesPush:            "Several branches are selected. Only one branch can be pushed at a time.",
		BranchSyncSeveralBranchesUpdate:          "Several branches are selected. Only one branch can be updated at a time.",
		BranchSyncRemoteBranchPush:               "This is a remote branch. Only local branches can be pushed.",
		BranchSyncRemoteBranchUpdate:             "This is a remote branch. Only local branches can be updated.",
		BranchSyncNotLocalBranchPush:             "These are not the commits of a local branch, so there is no branch to push.",
		BranchSyncNotLocalBranchUpdate:           "These are not the commits of a local branch, so there is no branch to update.",
		BranchSyncDetachedHeadPush:               "HEAD is detached, so there is no branch to push.",
		BranchSyncDetachedHeadUpdate:             "HEAD is detached, so there is no branch to update.",
		BranchSyncPushPrompt:                     "Push " + promptmark.Branch("%s") + " to " + promptmark.Remote("%s") + "/" + promptmark.RemoteBranch("%s") + "?",
		BranchSyncForcePushPrompt:                promptmark.Warn("Force push") + " " + promptmark.Branch("%s") + " to " + promptmark.Remote("%s") + "/" + promptmark.RemoteBranch("%s") + "?",
		BranchSyncTracksRemoteBranch:             promptmark.Branch("%s") + " will track " + promptmark.Remote("%s") + "/" + promptmark.RemoteBranch("%s") + ".",
		BranchSyncTracksInstead:                  promptmark.Branch("%s") + " will track " + promptmark.Remote("%s") + "/" + promptmark.RemoteBranch("%s") + " instead of %s.",
		BranchSyncLeaseReplaces:                  "This replaces the remote branch. The push will still be rejected if the remote branch is no longer at " + promptmark.Hash("%s") + ".",
		BranchSyncLeaseReplacesLoss:              "This replaces the remote branch. %s The push will still be rejected if the remote branch is no longer at " + promptmark.Hash("%s") + ".",
		BranchSyncLeaseLossOne:                   promptmark.Warn("1 commit on the remote branch may become unreachable."),
		BranchSyncLeaseLossMany:                  promptmark.Warn("%d commits on the remote branch may become unreachable."),
		BranchSyncInspecting:                     "Checking where the branch will start",
		BranchSyncPushMenu:                       "Push",
		BranchSyncPushSummary:                    promptmark.Label("Branch:") + " " + promptmark.Branch("%s") + " at " + promptmark.Hash("%s") + "\n" + promptmark.Label("Remote:") + " " + promptmark.Remote("%s") + "\n" + promptmark.Label("Remote branch:") + " " + promptmark.RemoteBranch("%s"),
		BranchSyncPushThisBranch:                 "Push",
		BranchSyncPushDiverged:                   "%s has commits that %s doesn't have. Update %s first, or force push.",
		BranchSyncPushDivergedUntracked:          "%s has commits that %s doesn't have. Merge them first, or force push.",
		BranchSyncChooseRemote:                   "Choose remote…",
		BranchSyncPullChooseRemote:               "Choose another remote…",
		BranchSyncChooseDestination:              "Choose remote branch…",
		BranchSyncSetUpstream:                    "Track this remote branch",
		BranchSyncUpstreamAmbiguousTitle:         "Tracking settings can't be changed",
		BranchSyncUpstreamAmbiguousPrompt:        "Nothing has been pushed. Git can't make " + promptmark.Branch("%s") + " track " + promptmark.Remote("%s") + "/" + promptmark.RemoteBranch("%s") + ", because its current tracking settings are duplicated, inherited or invalid.\n\nPush without changing them?",
		BranchSyncPushWithoutTracking:            "Push without changing tracking",
		BranchSyncForceLease:                     "Force push (with lease)…",
		BranchSyncDestinationPrompt:              "Remote branch",
		BranchSyncReviewTitle:                    "Push",

		BranchSyncAlreadyAheadToast:                    "%s already contains %s.",
		BranchSyncPullFromTitle:                        "Pull %s from where?",
		BranchSyncPullNothingChosen:                    "Choose the remote and the branch to pull from.",
		BranchSyncPullLocalSummary:                     promptmark.Branch("%s") + " will be updated from the local branch " + promptmark.Branch("%s") + ".",
		BranchSyncPullFetchSummary:                     promptmark.RemoteBranch("%s") + " will be fetched from " + promptmark.Remote("%s") + " into " + promptmark.RemoteBranch("%s") + ". %s",
		BranchSyncPullThenCurrent:                      "You will then be asked how to update " + promptmark.Branch("%s") + ".",
		BranchSyncPullThenOff:                          promptmark.Branch("%s") + " will then be fast-forwarded if you agree.",
		BranchSyncCheckingBranch:                       "Checking %s",
		BranchSyncMethodFastForward:                    "fast-forward",
		BranchSyncMethodMerge:                          "merge",
		BranchSyncMethodRebase:                         "rebase",
		BranchSyncStackUpdateForwardLabel:              promptmark.Branch("%s") + ": " + promptmark.Hash("%s") + " → " + promptmark.Hash("%s"),
		BranchSyncStackUpdateIgnoredOne:                promptmark.Count("1") + " ignored file will be overwritten, as you agreed.",
		BranchSyncStackUpdateIgnoredMany:               promptmark.Count("%d") + " ignored files will be overwritten, as you agreed.",
		BranchSyncStackUpdateStopped:                   "%s could not be updated, so the branches after it were not either.",
		BranchSyncStackUpdateStoppedLast:               "%s could not be updated.",
		BranchSyncStackUpdateUpdated:                   "Already updated: %s.",
		BranchSyncFetchedBranchPrompt:                  "Branch to fetch:",
		BranchSyncLocalSourcePrompt:                    "Local branch to update from:",
		BranchSyncDivergedTitle:                        "%s can't be fast-forwarded",
		BranchSyncIntegrationStatementFastForward:      promptmark.Branch("%[1]s") + " will be fast-forwarded to %[2]s (" + promptmark.Hash("%[3]s") + ").",
		BranchSyncIntegrationStatementMerge:            "%[2]s (" + promptmark.Hash("%[3]s") + ") will be merged into " + promptmark.Branch("%[1]s") + ".",
		BranchSyncIntegrationStatementNoFF:             "%[2]s (" + promptmark.Hash("%[3]s") + ") will be merged into " + promptmark.Branch("%[1]s") + " with a merge commit.",
		BranchSyncIntegrationStatementRebase:           promptmark.Branch("%[1]s") + " will be rebased onto %[2]s (" + promptmark.Hash("%[3]s") + ").",
		BranchSyncIntegrationStatementRebaseMerges:     promptmark.Branch("%[1]s") + " will be rebased onto %[2]s (" + promptmark.Hash("%[3]s") + "), keeping merge commits.",
		BranchSyncIntegrationStatementInteractive:      "An interactive rebase of " + promptmark.Branch("%[1]s") + " onto %[2]s (" + promptmark.Hash("%[3]s") + ") will start.",
		BranchSyncIntegrationStatementConfiguredMerge:  "%[2]s (" + promptmark.Hash("%[3]s") + ") will be merged into " + promptmark.Branch("%[1]s") + " as configured in Git.",
		BranchSyncIntegrationStatementConfiguredRebase: promptmark.Branch("%[1]s") + " will be rebased onto %[2]s (" + promptmark.Hash("%[3]s") + ") as configured in Git.",

		SubmoduleUpdateTitle:      "Update submodule",
		UpdatingSubmodulesStatus:  "Updating submodules",
		SubmodulesNotUpdatedTitle: "Submodules not updated",
		SubmodulesStateUnreadable: "The submodules' state could not be read: {{.error}}",

		SubmoduleInTheWayFile:      "a file at {{.path}}",
		SubmoduleInTheWayDirectory: "a directory at {{.path}}",
		SubmoduleInTheWayEnd:       "has {{.object}}, so the submodule {{.path}} would be overwritten, and Git can't restore its untracked and ignored files. Back up what you need and remove the submodule first.",
		SubmoduleInTheWayReset:     "Can't reset: {{.commit}}",
		SubmoduleInTheWayDiscard:   "Can't discard the changes of {{.path}}: {{.commit}}",
		SubmoduleInTheWayNuke:      "Can't discard all changes: {{.commit}}",
		SubmoduleInTheWayUpdate:    "Can't update {{.path}}: {{.commit}}",

		SubmoduleLeftAloneElsewhere:              "{{.path}} was not updated, because it was not at the recorded commit before. It is at {{.head}}{{.counts}}, and {{.recorded}} is recorded now.",
		SubmoduleLeftAloneInside:                 "{{.path}} was not updated, because its submodule {{.inner}} was not at its recorded commit before. {{.recorded}} is recorded for {{.path}} now.",
		SubmoduleLeftAloneKept:                   "The changes in {{.path}} were kept. It is at {{.head}}{{.counts}}, and {{.recorded}} is recorded now.",
		SubmoduleLeftAloneUnknown:                "{{.path}} was not updated. {{.recorded}} is recorded now.",
		SubmoduleAheadBehind:                     "({{.ahead}} ahead, {{.behind}} behind)",
		SubmoduleAhead:                           "({{.count}} ahead)",
		SubmoduleBehind:                          "({{.count}} behind)",
		SubmoduleLeftBehindOneCommit:             promptmark.Count("1") + " commit in " + promptmark.Folder("{{.path}}") + " is on no branch and may become unreachable.",
		SubmoduleLeftBehindCommits:               promptmark.Count("{{.count}}") + " commits in " + promptmark.Folder("{{.path}}") + " are on no branch and may become unreachable.",
		SubmoduleAlreadyAtRecorded:               "{{.path}} is already at the commit that this repository records.",
		SubmoduleCheckOutRecorded:                "Check out {{.commit}}",
		SubmoduleStashAndCheckOutRecorded:        "Stash its changes and check out {{.commit}}",
		SubmoduleStashChanges:                    "Stash its changes",
		SubmoduleUnstagesCommit:                  "Also unstages the submodule's new commit.",
		SubmoduleUnstageCommit:                   "Unstage the new commit",
		InspectingSubmodulesStatus:               "Checking the submodules",
		NukeStashesSubmodules:                    "Uncommitted changes in these submodules will be stashed, with untracked files:\n{{.paths}}",
		SubmoduleWillBeUnstaged:                  "The staged change of submodule {{.path}} in {{.parent}} will be unstaged.",
		NukeKeepsNewSubmodules:                   "New submodules will stay in their directories, untracked: {{.paths}}",
		SubmodulesChangedResetMsg:                "The submodules changed in the meantime, so nothing was reset.",
		SubmodulesChangedDiscardMsg:              "The submodules changed in the meantime, so nothing was discarded.",
		SubmodulesWithChanges:                    "Submodules with changes: {{.paths}}",
		SubmoduleResetKeep:                       "Keep the changes in submodules",
		SubmoduleResetKeepTooltip:                "Resets this repository only. Submodules with changes keep their files and commits, so they may then differ from the commit that this repository records. The others will be updated.",
		SubmoduleResetStash:                      "Stash the changes in submodules",
		SubmoduleResetStashTooltip:               "The changes in submodules will be stashed, and the submodules will be updated to the commits that this repository records after the reset.",
		SubmoduleResetKeepsRemoved:               "Submodules that the commit doesn't have will stay in their directories as they are: {{.paths}}",
		SubmoduleResolveWithRecorded:             "Resolve with {{.commit}}, which HEAD records",
		SubmoduleResolvesConflict:                "Resolves the conflict, and checks out that commit in the submodule.",
		SubmoduleNothingToDiscard:                "{{.path}} has no changes of its own. Its submodules may have some.",
		SubmoduleNotInHead:                       "HEAD has no submodule at this path, so there is no commit to go back to.",
		SubmodulePushTitle:                       "Submodule commits not pushed",
		SubmodulePushPrompt:                      promptmark.Branch("%s") + " needs submodule commits that are on no remote, so others could not check the submodules out.",
		SubmodulePushOneCommit:                   promptmark.Count("1") + " commit",
		SubmodulePushCommits:                     promptmark.Count("%d") + " commits",
		SubmodulePushLine:                        promptmark.Folder("%s") + ": %s on " + promptmark.Branch("%s") + " to " + promptmark.RemoteBranch("%s"),
		SubmodulePushLineNoBranch:                promptmark.Folder("%s") + ": %s, no branch to push",
		SubmodulePushLineNoDestination:           promptmark.Folder("%s") + ": %s on " + promptmark.Branch("%s") + ", no push destination",
		SubmodulePushLineDiverged:                promptmark.Folder("%s") + ": %s on " + promptmark.Branch("%s") + " to " + promptmark.RemoteBranch("%s") + ", which has diverged",
		SubmodulePushThenBranch:                  "Push submodules, then " + promptmark.Branch("%s"),
		SubmodulePushNoBranchReason:              "%s: no branch to push; enter it and check out or create a branch with the commits",
		SubmodulePushNoDestinationReason:         "%s: branch %s has no push destination",
		SubmodulePushDivergedReason:              "%s: branch %s has diverged from %s",
		SubmodulePushEnter:                       "Enter " + promptmark.Folder("%s"),
		SubmodulePushFetch:                       "Fetch submodules and check again",
		SubmodulePushStatus:                      "Pushing submodules for %q",
		SubmodulePushFetchStatus:                 "Fetching submodules for %q",
		BranchSyncPushStatus:                     "Pushing %s",
		BranchSyncPushRejectedUnfetched:          "%s was not pushed, because the remote branch has commits that you haven't fetched. Update %s (u), then push again.",
		BranchSyncPushRejectedUnfetchedUntracked: "%s was not pushed, because the remote branch has commits that you haven't fetched. Fetch and merge them, then push again.",
		BranchSyncPushRejectedBehind:             "%s was not pushed, because the remote branch has commits that %s doesn't have. Update %s (u), then push again.",
		BranchSyncPushRejectedBehindUntracked:    "%s was not pushed, because the remote branch has commits that %s doesn't have. Merge them, then push again.",
		BranchSyncPushRejectedLease:              "%s was not pushed. Git rejected the push, possibly because the remote branch is no longer at %s.",
		BranchSyncLeasePrompt:                    "Force push only if the remote branch is at the same commit as this ref (e.g. refs/remotes/%s/%s)",
		BranchSyncLeaseConfirmTitle:              "Force push",
		BranchSyncLeaseUnmatchedTracking:         promptmark.Remote("%s") + " pushes to a different URL than it fetches from, so the remote branch may have other commits than the ones counted here.",
		BranchSyncLeaseUnmatchedTrackingNoLoss:   promptmark.Remote("%s") + " pushes to a different URL than it fetches from, so the remote branch may have commits that were not fetched from there.",
		BranchSyncMultipleURLsTitle:              "Push to several URLs",
		BranchSyncMultipleURLsPrompt:             promptmark.Branch("%s") + " will be pushed to all the URLs below. If one push fails, the others may still succeed.",
		BranchSyncApproveMultipleURLs:            "Push to all",
		BranchSyncForceApproveMultipleURLs:       "Force push to all (with lease)",
		BranchSyncForceConfirm:                   "Force push (with lease)",
		BranchSyncPushSelected:                   "Push selected branch…",
		BranchSyncPushCurrent:                    "Push checked-out branch",
		BranchSyncPullSelected:                   "Pull the selected branch…",
		BranchSyncPullCurrent:                    "Pull the current branch",
		BranchSyncSelectOneLocalBranch:           "Select exactly one local branch.",
		BranchSyncPushChooseTitle:                "Push which branch?",
		BranchSyncPullChooseTitle:                "Pull which branch?",
		BranchSyncCommitTipPrompt:                "Several branches point at this commit.",
		ForkUpdateTitle:                          "Update",
		ForkUpdateChooseTitle:                    "Update which branch?",
		ForkUpdateNoTracking:                     promptmark.Branch("%s") + " doesn't track any branch.",
		ForkUpdateTrackingUnclear:                promptmark.Branch("%s") + " can't be updated, because its tracking settings are duplicated, inherited or invalid.",
		ForkUpdateTrackingURL:                    promptmark.Branch("%s") + " tracks " + promptmark.RemoteBranch("%s") + " at a URL and not on a named remote, so it can't be updated here.",
		ForkUpdateNoRemote:                       promptmark.Branch("%s") + " tracks " + promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + ", but there is no remote with that name.",
		ForkUpdateNoRefspec:                      promptmark.Branch("%s") + " tracks " + promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + ", but the fetch refspecs of " + promptmark.Remote("%s") + " don't include that branch.",
		ForkUpdateNoLocalBranch:                  promptmark.Branch("%s") + " tracks the local branch " + promptmark.Branch("%s") + ", which doesn't exist.",
		ForkUpdateBranchGone:                     promptmark.Branch("%s") + " tracks " + promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + ", but that branch no longer exists there.",
		ForkUpdateSetTracking:                    "Set tracking branch…",
		ForkUpdatePullOptions:                    "Pull with options…",
		ForkUpdateChooseRemote:                   "Choose the remote to fetch from.",
		ForkUpdateTrackedRemote:                  "%s (tracked by %s)",
		ForkUpdateMergeOptions:                   "Merge options…",
		ForkUpdateMoreOptions:                    "More options…",
		ForkUpdateFastForward:                    "Fast-forward",
		ForkUpdateMerge:                          "Merge",
		ForkUpdateRebase:                         "Rebase",
		ForkUpdateMergeAlways:                    "Merge (always create a merge commit)",
		ForkUpdateRebaseMerges:                   "Rebase, keeping merge commits",
		ForkUpdateInteractiveRebase:              "Interactive rebase",
		ForkUpdateConfiguredDefault:              "As configured in Git",
		ForkUpdateCheckoutToIntegrate:            "Check out " + promptmark.Branch("%s") + " to merge or rebase it.",
		ForkUpdateChanged:                        "%s was not updated, because the branch or its remote settings changed in the meantime. Try again.",
		ForkUpdateComparing:                      "Comparing %s with %s",
		ForkUpdateCheckingOverwrites:             "Checking which files the update of %s would overwrite",
		ForkUpdatePreparingFetch:                 "Preparing to fetch %s from %s",
		ForkUpdateMergingTracked:                 "Merging %s into %s",
		ForkUpdateRebasingOnto:                   "Rebasing %s onto %s",
		ForkTrackingPrompt:                       promptmark.Label("Branch:") + " %s  %s  %s\n" + promptmark.Label("Tracking:") + " %s  %s  %s\nAhead: %d  Behind: %d",
		ForkTrackingAhead:                        "Already up to date (ahead by %d)",
		ForkTrackingUpToDate:                     "Already up to date",
		BranchSyncNoCurrentLocalBranch:           "There is no checked-out local branch.",
		BranchSyncFetchForReview:                 "Fetch and continue",
		BranchSyncReviewLocalUpdate:              "Continue",
		BranchSyncChooseUpstreamBranch:           "Choose another branch to fetch…",
		BranchSyncUpstreamBranchPrompt:           "Branch on %s to fetch:",
		BranchSyncChooseTrackingRef:              "Choose where to fetch it into…",
		BranchSyncTrackingRefPrompt:              "Remote-tracking branch to fetch into:",
		BranchSyncFetchReviewTitle:               "Fetch the branch?",
		BranchSyncFetchReviewPrompt:              promptmark.RemoteBranch("%s") + " on " + promptmark.Remote("%s") + " will be fetched into " + promptmark.RemoteBranch("%s") + ". " + promptmark.Branch("%s") + " will not change yet.",
		BranchSyncUpdateReviewTitle:              "Fast-forward %s?",
		BranchSyncUpdateReviewPrompt:             "It will move from " + promptmark.Hash("%s") + " to %s.",
		BranchSyncAlreadyAhead:                   promptmark.Branch("%s") + " already contains %s.",
		BranchSyncOffBranchOnly:                  "%s is checked out now. Start the pull again.",
		BranchSyncUpdateDiverged:                 "It has diverged from " + promptmark.RemoteBranch("%s") + ". Check it out to merge or rebase it.",
		ForkAuthRetry:                            "Authentication failed. Retrying with fresh credentials…",
		ForkAuthRetrySkipped:                     "Not retried with fresh credentials: {{.reason}}",
		ForkAuthRetryOneURL:                      "remote {{.remote}} has more than one URL",
		ForkAuthRetryNotHTTPS:                    "the remote URL {{.url}} is not https://",
		ForkAuthRetryPassword:                    "the remote URL contains a password",
		ForkAuthRetryQuery:                       "the remote URL {{.url}} has a query or fragment",
		ForkAuthRetryGCMInteractive:              "GCM_INTERACTIVE forbids prompts",
		ForkAuthRetryTerminalPrompt:              "GIT_TERMINAL_PROMPT forbids prompts",
		ForkAuthRetryGCMProvider:                 "GCM_PROVIDER is {{.provider}}, not generic or auto",
		ForkAuthRetrySettingsUnreadable:          "Git could not read the credential settings for {{.url}}",
		ForkAuthRetryCredentialInteractive:       "credential.interactive forbids prompts for {{.url}}",
		ForkAuthRetryProvider:                    "credential.provider is {{.provider}} for {{.url}}",
		ForkAuthRetryClientID:                    "credential.oauthClientId is not set for {{.url}}",
		ForkAuthRetryAuthorizeEndpoint:           "credential.oauthAuthorizeEndpoint is not set for {{.url}}",
		ForkAuthRetryTokenEndpoint:               "credential.oauthTokenEndpoint is not set for {{.url}}",
		ForkAuthRetryNoHelper:                    "no credential helper is set for {{.url}}",
		ForkAuthRetryHelperNotGCM:                "credential.helper does not name Git Credential Manager for {{.url}}",
		ForkAuthRetryHelperNotOnly:               "Git Credential Manager is not the only credential helper",
		ForkAuthRetryLocalBranches:               "the fetch refspecs of {{.remote}} may write to local branches",
		BranchSyncFetchStatus:                    "Fetching %s from %s",
		BranchSyncUpdateStatus:                   "Fast-forwarding %s",
		ContinueOperation:                        "Continue the operation in progress",
		ContinueOperationHint:                    "Continue %s",
		ContinueUnmergedFiles:                    "The %s can't continue, because these files still have conflicts. Resolve and stage them first:\n\n- %s",
		SkipCommittedPickDisabled:                "This commit has already been applied, so there is nothing to skip.",
		NoChangesToCommit:                        "There are no changes to commit.",
		NoChangesToAmend:                         "There are no changes to amend the commit with.",
		NothingStagedNestedRepository:            "Nothing is staged, and lazygitk can't stage everything, because %s is a Git repository of its own. Stage the files you want to %s, or ignore %s (%s).",
		NothingStagedNestedWorktree:              "Nothing is staged, and lazygitk can't stage everything, because %s is a worktree. Stage the files you want to %s, or ignore %s (%s).",
		NothingStagedAmendPrompt:                 "Nothing is staged. Stage all changes, including untracked files, and amend %s with them?",
		CommitFailedAction:                       "The commit failed",
		AmendFailedAction:                        "Amending failed",
		RewordFailedAction:                       "Rewording failed",
		GitCommandFailedNoKey:                    "%s. Git's output is in the command log.",
		AmendNotDuringOperation:                  "A commit can't be amended during a %s. Continue or abort the %s first.",
		AmendUnmergedFiles:                       "Some files still have conflicts. Resolve and stage them before you amend.",
		AmendPushedNote:                          "It is already on %s, so you will have to force push.",
		AmendHeadPrompt:                          "Amend %s with the staged changes?",
		AmendHeadMoved:                           "Not amended, because HEAD moved to another commit in the meantime. Try again.",
		AmendConflictContinueRebase:              "Continue the rebase",
		AmendConflictContinueRevert:              "Continue the revert",
		AmendConflictAmendPrevious:               "Amend the previous commit",
		AmendConflictRebaseStopped:               "The rebase stopped at a conflict in %s.",
		AmendConflictRebaseContinue:              "Continuing will commit your resolution as that commit.",
		AmendConflictRebaseSquash:                "Amending will " + promptmark.Warn("squash it into the previous commit") + ", %s. The message and author of %s will be lost. You can still continue the rebase afterwards.",
		AmendConflictOntoHead:                    "Amending will " + promptmark.Warn("squash it into ") + "%s" + promptmark.Warn(", which is not one of the commits being rebased") + ". Your branch will get a changed copy of that commit instead of the original. The message and author of %s will be lost. You can still continue the rebase afterwards.",
		AmendConflictSquashStopped:               "The rebase stopped at a conflict while squashing %s into %s.",
		AmendConflictSquashContinue:              "Continuing will squash your resolution into it and combine the messages as the rebase asks.",
		AmendConflictSquashAmend:                 "Amending will squash it too, but keep only the message of the previous commit. You can still continue the rebase afterwards.",
		AmendConflictRevertStopped:               "The revert of %s stopped at a conflict.",
		AmendConflictRevertContinue:              "Continuing will commit your resolution as its own commit.",
		AmendConflictRevertSquash:                "Amending will " + promptmark.Warn("squash it into the previous commit") + ", %s, so the revert will have no commit of its own.",
		NoOperationToContinue:                    "There is no merge, rebase, cherry-pick or revert to continue.",
		DiscardUnstagedNothingStaged:             "Nothing is staged here, so this would be the same as discarding all changes.",
		DiscardFilePrompt:                        "Discard the changes to %s?",
		DiscardFilesPrompt:                       "Discard the changes to %d files?",
		DiscardItemsPrompt:                       "Discard the changes to %d files and directories?",
		DiscardFileRestored:                      "It will go back to the last commit.",
		DiscardFileDeleted:                       promptmark.Warn("It is a new file and will be deleted."),
		DiscardFolderDeleted:                     promptmark.Warn("It is a new directory and will be deleted."),
		DiscardOneRestored:                       "1 file will go back to the last commit.",
		DiscardManyRestored:                      "%d files will go back to the last commit.",
		DiscardOneDeleted:                        promptmark.Warn("1 new file will be deleted."),
		DiscardOneFolderDeleted:                  promptmark.Warn("1 new directory will be deleted."),
		DiscardManyDeleted:                       promptmark.Warn("%d new files will be deleted."),
		DiscardManyItemsDeleted:                  promptmark.Warn("%d new files and directories will be deleted."),
		DiscardCannotBeUndone:                    "This can't be undone.",
		DiscardUnstagedKeepsStaged:               "Discarding only the unstaged changes will keep what is staged.",
		DiscardOneUntrackedDeleted:               promptmark.Warn("1 untracked file will be deleted."),
		DiscardOneUntrackedFolderDeleted:         promptmark.Warn("1 untracked directory will be deleted."),
		DiscardManyUntrackedDeleted:              promptmark.Warn("%d untracked files will be deleted."),
		DiscardManyUntrackedItemsDeleted:         promptmark.Warn("%d untracked files and directories will be deleted."),
		AmendPushedNoteNamed:                     "%s is already on %s, so you will have to force push.",
		NothingToStageForSubmodules:              "Only a new commit of a submodule can be staged. Commit the changes inside the submodules first.",
		IgnoreTrackedKeepPrompt:                  "Stop tracking {{.path}} and add it to {{.rule}}? The file will stay on your disk.",
		IgnoreTrackedFolderPrompt:                "Stop tracking {{.path}} and add it to {{.rule}}? The files will stay on your disk, but their deletion from the repository will be staged.",
		IgnoreTrackedFolderKeepPrompt:            "Stop tracking {{.path}} and add it to {{.rule}}? The files will stay on your disk.",
		IgnoreTrackedFilteredPrompt:              "Stop tracking the {{.count}} matching files in {{.path}} and add them to {{.rule}}? The files will stay on your disk, but their deletion from the repository will be staged.",
		IgnoreTrackedFilteredKeepPrompt:          "Stop tracking the {{.count}} matching files in {{.path}} and add them to {{.rule}}? The files will stay on your disk.",
		RecallOlderCommitDraft:                   "Recall older cancelled message",
		RecallNewerCommitDraft:                   "Recall newer cancelled message",
		CommitDraftPosition:                      "Draft {{.index}} of {{.total}}",
		CommitDraftNotSavedOnCancel:              "The draft could not be saved, so the message box stays open: {{.error}}",
		CommitDraftNotSavedBeforeSubmit:          "The draft could not be saved, so the commit was not started and the message box stays open: {{.error}}",
		CommitDraftNotSavedBeforeEditor:          "The draft could not be saved, so the message was not opened in the editor: {{.error}}",
		CommitDraftNotSavedOnRecall:              "The draft could not be saved, so the shown text was not changed and the drafts did not move: {{.error}}",
		CommitDraftsMovedAside:                   "The commit drafts file could not be read, so it was moved to {{.path}}. The drafts start empty.",
		RewordFailed:                             "Rewording failed: {{.error}}",
		RewordFailedRebaseStopped:                "The rebase is still stopped. Press {{.key}} to abort or continue it before you try again.",
		RewordFailedRebaseStoppedNoKey:           "The rebase is still stopped. Abort or continue it before you try again.",
		RewordFailedMessageKept:                  "Your message is saved. Press Up in the message box to get it back.",
		HistoryTargetChanged:                     "The current branch changed, so nothing was done. Start again.",
		HistoryRepositoryChanged:                 "The repository changed, so nothing was done. Start again.",
		CommandPaletteFocusedSectionTitle:        "%s and global",
		CommandPaletteAvailableIn:                "Available in %s",
		FindingCommitStatus:                      "Finding commit",
		LoadingCommitsStatus:                     "Loading commits",
		DiffWithWorkingTree:                      "Compare with the working files",
		DiffWithPreviousCommit:                   "Compare with the previous commit",
		DiffWithSelectedCommit:                   "Compare with another commit or branch…",
		HistoricalDiffCommitPrompt:               "Compare %s with:",
		DiffWithWorkingFile:                      "Compare with a working file…",
		HistoricalDiffMissingSelection:           "Select a commit to compare.",
		HistoricalDiffRootCommit:                 "This is the first commit, so there is no previous commit to compare it with.",
		HistoricalDiffSingleCommitOnly:           "Several commits are selected. Only one can be compared at a time.",
		HistoricalDiffFileOnly:                   "Several files are selected. Only one can be compared at a time.",
		HistoricalDiffRootSelected:               "The top directory can't be compared this way. Select a file or directory in it.",
		HistoricalDiffSelectFile:                 "Select a file. A directory can't be compared this way.",
		HistoricalDiffWorkingFilePrompt:          "Compare %s at %s with file:",
		HistoricalDiffMissingWorkingFile:         "The working file is missing. Use Compare with a working file… to choose another file.",
		HistoricalDiffDeletedFile:                "%s deleted this file, so there is nothing to compare.",
		CompareSinceSplit:                        "Changes since it split from the current branch",
		CompareSinceSplitTitle:                   "%s since it split from %s",
		CompareIsCurrentBranch:                   "%s is the current branch. Select another one to see its changes since they split.",
		CompareContainedByBranch:                 "The current branch, %s, already contains %s, so it has no changes of its own.",
		CompareContainedByHead:                   "HEAD already contains %s, so it has no changes of its own.",
		CompareNoHistoryWithBranch:               "%s and the current branch, %s, have no common history.",
		CompareNoHistoryWithHead:                 "%s and HEAD have no common history.",
		CompareSameCommit:                        "%s and %s are the same commit, so there is nothing to compare.",
		CompareNoRevision:                        "No commit, branch or tag is named %s.",
		CompareNoInput:                           "Type a commit, branch or tag.",
		ComparePairCommits:                       "Compare the two selected commits",
		ComparePairBranches:                      "Compare the two selected branches",
		ComparePairTags:                          "Compare the two selected tags",
		ComparePairSelectCommits:                 "Select two commits with Space, or a range with Shift, to compare them.",
		ComparePairSelectBranches:                "Select two branches with Space, or a range with Shift, to compare them.",
		ComparePairSelectTags:                    "Select two tags with Space, or a range with Shift, to compare them.",
		ComparePairCountCommits:                  "%d commits are selected. Only two can be compared.",
		ComparePairCountBranches:                 "%d branches are selected. Only two can be compared.",
		ComparePairCountTags:                     "%d tags are selected. Only two can be compared.",
		ComparisonLeaveFirst:                     "Leave the current comparison before opening another one.",
		ComparisonUnavailable:                    "This is not available in a comparison.",
		ComparisonComparingMerge:                 "Comparing merge trees…",
		ComparisonComparingRevisions:             "Comparing revisions…",
		ComparisonNoDifferences:                  "No differences",
		ComparisonPreviewTitle:                   "Compare revisions",
		DiffWorkingFileWithHead:                  "Compare with HEAD",
		DiffWorkingFileWithStaged:                "Compare with the staged version",
		DiffWorkingFileWithCommit:                "Compare with a commit or branch…",
		WorkingFileCommitPrompt:                  "Compare %s with:",
		WorkingFileUntracked:                     "This file is untracked, so there is no committed version to compare it with.",
		WorkingFileNoUnstagedChanges:             "This file has no unstaged changes.",
		WorkingFileUnbornHead:                    "There are no commits yet, so there is nothing to compare with.",
		WorkingFileNoPathsMatchFilter:            "no files in this directory match the current filter",
		CopyCommitHash:                           "Copy commit hash",
		CopyAbbreviatedCommitHash:                "Copy abbreviated commit hash",
		CopyCommitSubject:                        "Copy commit subject",
		CopyCommitMessage:                        "Copy commit message",
		CopyCommitMessageBody:                    "Copy commit message body",
		CopyCommitURL:                            "Copy commit URL",
		CopyCommitDiff:                           "Copy commit diff",
		CopyCommitAuthor:                         "Copy commit author",
		CopyCommitTags:                           "Copy commit tags",
		CopyFileNameToClipboard:                  "Copy file name",
		CopyAbsoluteFilePathToClipboard:          "Copy absolute path",
		CopyFileDiffToClipboard:                  "Copy file diff",
		CopyAllFilesDiffToClipboard:              "Copy all files diff",
		CopyFileContentToClipboard:               "Copy file content",
		RepoSwitchLoading:                        "Loading…",
		RepoSwitchOpenedToast:                    "Opened {{.repo}}",
		CommandUsageReset:                        "Command usage counts were unreadable and have been reset.",
		IgnoredKeyConfig:                         "Key settings are fixed in lazygitk; ignored %s in %s",
		ResetCommandUsageCounts:                  "Reset command usage counts",
		ResetCommandUsageCountsPrompt:            "Reset all command usage counts?",
		OpenRepoByPath:                           "Open repository by path",
		InspectFile:                              "Inspect file",
		InspectFileTooltip:                       "Focus the selected file's diff. A conflicted file opens its resolution, and a submodule entry enters the submodule.",
		InspectResolveConflict:                   "Resolve conflict",
		InspectEnterSubmodule:                    "Enter submodule",
		InspectShowDiff:                          "Show diff",
		InspectNotApplicable:                     "Not available for this entry",
		NoPreviousBranch:                         "No branch was checked out before the current one.",
		PreviousCheckoutUnavailable:              "The previous checkout %q is no longer a local branch or a commit, so it cannot be returned to. Check out the target explicitly.",
		ResetIgnoredTitle:                        "Untracked or ignored files will be overwritten",
		ResetIgnoredPrompt:                       "They are untracked or ignored, and Git can't restore them. Back up the ones you need first.",
		ResetApproveIgnored:                      "Reset and allow overwriting",
		RepoPathPrompt:                           "Repository directory path:",
		CompareFiles:                             "Compare two files",
		CompareDirectories:                       "Compare two directories",
		DirDiffTitle:                             "Compared directories",
		DirDiffComparing:                         "Comparing…",
		DirDiffNoDifferences:                     "No differences",
		DirDiffSummary:                           "{{.name}}\n\n{{.added}} added, {{.deleted}} deleted, {{.modified}} modified",
		DirDiffUnreadable:                        "{{.count}} could not be read. {{.reason}}",
		DirDiffLeftPrompt:                        "Left directory path:",
		DirDiffRightPrompt:                       "Right directory path:",
		DirDiffSameDirectory:                     "That is the left directory. Choose another.",
		DirDiffNoSuchDirectory:                   "No such directory: {{.path}}",
		DirDiffNotDirectory:                      "Not a directory: {{.path}}",
		DirDiffOpen:                              "Open directory or go to diff",
		DirActionMenuTitle:                       "Copy or delete files",
		DirActionLeftLabel:                       "Left:",
		DirActionRightLabel:                      "Right:",
		DirActionCopyToRight:                     "Copy left to right ({{.left}} → {{.right}})",
		DirActionCopyToLeft:                      "Copy right to left ({{.right}} → {{.left}})",
		DirActionDeleteLeft:                      "Delete from left ({{.name}})",
		DirActionDeleteRight:                     "Delete from right ({{.name}})",
		DirActionAllSame:                         "The selected files are the same on both sides",
		DirActionNoneOnLeft:                      "No selected file is on the left",
		DirActionNoneOnRight:                     "No selected file is on the right",
		DirActionChecking:                        "Checking files",
		DirActionCopying:                         "Copying",
		DirActionDeleting:                        "Deleting",
		DirActionFileCount:                       "{{.count}} files",
		DirActionConfirmCopy:                     "Copy {{.what}} into {{.target}}, from {{.source}}?",
		DirActionConfirmDelete:                   "Delete {{.what}} from {{.target}}?",
		DirActionAndMore:                         "and {{.count}} more",
		DirActionOverwritesNone:                  "No existing file is overwritten.",
		DirActionOverwrites:                      "Existing files that are overwritten: {{.count}}.",
		DirActionEmptiedFolders:                  "Directories that this leaves empty are removed too.",
		DirActionAbsentOnLeft:                    "Left alone, as they have no file on the left: {{.count}}.",
		DirActionAbsentOnRight:                   "Left alone, as they have no file on the right: {{.count}}.",
		DirActionEqual:                           "Left alone, as they are now the same on both sides: {{.count}}.",
		DirActionRefused:                         "Left alone, as they can't be changed: {{.count}}. First: {{.reason}}",
		DirActionFolderNote:                      "A directory stands for the files that are listed in it and pass the filters. Ignored and equal files are not touched.",
		DirActionCannotBeUndone:                  "This can't be undone.",
		DirActionCopied:                          "Files copied: {{.count}}.",
		DirActionDeleted:                         "Files deleted: {{.count}}.",
		DirActionFailed:                          "Failed or changed: {{.count}}. First: {{.reason}}",
		DirActionChanged:                         "{{.path}} changed since the confirmation",
		DirActionBlocked:                         "{{.path}} is below a link or a file",
		DirActionIsDirectory:                     "{{.path}} is a directory",
		DirActionSpecial:                         "{{.path}} is not a file or a link",
		LeaveComparison:                          "Leave comparison",
		FileComparisonLeftPrompt:                 "Left file path:",
		FileComparisonRightPrompt:                "Right file path:",
		FileComparisonNoSuchFile:                 "No such file: {{.path}}",
		FileComparisonNotRegular:                 "Not a regular file: {{.path}}",
		FileComparisonSameFile:                   "That is the left file. Choose another.",
		FileComparisonControlCharacter:           "A path with a control character can't be compared: {{.path}}",
		FileComparisonNoDifferences:              "The two files have the same content",
		CompareScratch:                           "Compare typed text",
		ScratchUntitledLeft:                      "Untitled left",
		ScratchUntitledRight:                     "Untitled right",
		ScratchNoDifferences:                     "There are no differences",
		ScratchSaveAsPrompt:                      "Save %s as",
		ScratchNoSuchDirectory:                   "No such directory: {{.path}}",
		ScratchIsDirectory:                       "That is a directory: {{.path}}",
		ScratchOtherSidesFile:                    "That is the file of the other side. Choose another.",
		ScratchOverwriteTitle:                    "Overwrite the file?",
		ScratchOverwritePrompt:                   promptmark.Path("{{.path}}") + " already exists.",
		ErrRepoPathNotDirectory:                  "Not a directory: {{.path}}",
		ErrRepoPathNotGitRepo:                    "Not a Git repository: {{.path}}",
		NoConflictedFilesSelected:                "No conflicted files selected",
		ForkCannotSelfUpdate:                     "This build of lazygitk cannot update itself. Rebuild it from source to update.",
		ForkFetchAllRemotes:                      "Fetch all remotes",
		ForkFetchNoRemotes:                       "No remotes are configured. Add one in Remotes first.",
		ForkFetchMenuPrompt:                      "There is no remote named origin. Which one do you want to fetch?",
		ForkFetchRefspecTitle:                    "Fetch will change local branches",
		ForkFetchRefspecIntro:                    "Fetching will also change your local branches, because these remotes have refspecs that write to them:",
		ForkFetchRefspecItem:                     "- %s: %s",
		ForkFetchRefspecFastForward:              "Git will fast-forward these local branches to the remote branches.",
		ForkFetchRefspecForced:                   "Git will set each of these local branches to the commit of the remote branch. " + promptmark.Warn("Local commits that are not on the remote will be removed from the branch") + ", but can still be found in the reflog.",
		ForkFetchRefspecBoth:                     "Git will fast-forward these local branches to the remote branches. Where the refspec starts with +, it will set the branch to the commit of the remote branch even if that is no fast-forward: " + promptmark.Warn("local commits that are not on the remote will be removed from the branch") + ", but can still be found in the reflog.",
		ForkFetchRefspecConfirm:                  "Fetch anyway?",
		ForkFetchBackgroundSkippedToast:          "Not fetched automatically: %s, because that would also change local branches. To review and fetch, press f in Remotes.",
		RebaseOntoTrackingBranch:                 "Rebase onto tracking branch {{.ref}}", // the call site marks the ref (promptmark.RefAs)
		RebaseOntoTrackingBranches:               "Rebase onto a tracking branch…",
		RebaseOntoTrackingBranchTooltip:          "Rebase the checked-out branch onto its remote tracking branch.",
		RebaseOntoTrackingChooserTitle:           "Rebase '{{.branch}}' onto",
		RebaseOntoTrackingUpstreamChoice:         "{{.ref}} (tracking branch)",
		RebaseOntoTrackingCheckoutFirst:          "Check out {{.branch}} first.",
		RebaseOntoTrackingSelectCheckedOut:       "Select the current branch {{.branch}} in Branches first.",
		RebaseOntoTrackingNoCandidates:           "{{.branch}} has no tracking branch here.",
		DiffFoldedLines:                          "⋯ %d unchanged lines",
		DiffNoFinalNewlineNote:                   "[no final newline]",
		DiffCarriageReturnNote:                   "␍",
		ToggleWholeFileInDiffView:                "Show the whole file",
		ToggleWholeFileInDiffViewTooltip:         "Show the whole file rather than the context around each change, in the built-in diff view. The choice stays for this session.",
		DiffWholeFileShown:                       "Showing the whole file",
		WholeFileNeedsBuiltinDiffReason:          "Only the built-in diff view shows the whole file",
		CycleDiffLayoutInDiffView:                "Cycle the diff layout",
		CycleDiffLayoutInDiffViewTooltip:         "Cycle the built-in diff view between automatic, side by side and inline. Automatic is side by side when the pane is wide enough. The choice stays for this session.",
		DiffLayoutMenuLabel:                      "Layout: %s",
		DiffLayoutChanged:                        "Diff layout: %s",
		DiffLayoutNeedsBuiltinDiffReason:         "Only the built-in diff view has a layout to choose",
		DiffLayoutAutomatic:                      "automatic",
		DiffLayoutSideBySide:                     "side by side",
		DiffLayoutInline:                         "inline",
		SyntaxLanguageInDiffView:                 "Syntax language",
		SyntaxLanguageInDiffViewTooltip:          "Choose the language that this file is coloured as. The choice applies to every file with the same extension in this repository, or to every file with the same name if it has no extension.",
		SyntaxLanguageTitleExtension:             "Language for {{.file}} files (now {{.language}})",
		SyntaxLanguageTitleName:                  "Language for {{.file}} (now {{.language}})",
		SyntaxDetectAutomatically:                "Detect automatically",
		SyntaxPlainText:                          "Plain text",
		SyntaxPlainTextNow:                       "plain text",
		SyntaxLanguageSetFiles:                   "{{.file}} files are now coloured as {{.language}}.",
		SyntaxLanguageSetFile:                    "{{.file}} is now coloured as {{.language}}.",
		SyntaxLanguageDetectedFiles:              "{{.file}} files are now coloured as detected ({{.language}}).",
		SyntaxLanguageDetectedFile:               "{{.file}} is now coloured as detected ({{.language}}).",
		SyntaxLanguagePlainFiles:                 "{{.file}} files are now coloured as plain text.",
		SyntaxLanguagePlainFile:                  "{{.file}} is now coloured as plain text.",
		SyntaxLanguageNeedsFileReason:            "No file's text is shown here.",
		SyntaxLanguageFocusPageReason:            "Focus the page and move to a file first.",
		SyntaxLanguageNotSaved:                   "The choice could not be saved, so it applies only until lazygitk is closed: {{.error}}",
		SyntaxLanguagesMovedAside:                "The syntax languages file could not be read, so it was moved to {{.path}}. The choices start empty.",
		WorkingSideCommitted:                     "Committed",
		WorkingSideStaged:                        "Staged",
		WorkingSideWorking:                       "Working",
		WorkingSideWorkingFile:                   "the working file",
		WorkingSideStagedVersion:                 "the staged version",
		WorkingComparisonLabel:                   "%s ↔ %s",
		WorkingComparisonNoChanges:               "No changes between %s and %s",
		WorkingComparisonHiddenStaged:            "staged changes undone in the working file are hidden; %s shows them",
		NextWorkingComparison:                    "Next comparison of the file",
		NoWorkingComparisonReason:                "Comparisons of a file are shown by the built-in view",
		WorkingEditUnavailable:                   "Git's diff of this file can't be edited; the built-in view shows it only for text files",
		WorkingTakeLines:                         "Take the other side's lines",
		WorkingTakeLinesTooltip:                  "Take the other side's version of the selected lines into this side, as an unsaved edit. Ctrl+S saves the side.",
		WorkingNothingToSave:                     "%s has no unsaved changes.",
		WorkingNothingToUndo:                     "Nothing to undo in %s.",
		WorkingNothingToRedo:                     "Nothing to redo in %s.",
		SaveWorkingSide:                          "Save the side",
		UndoWorkingEdit:                          "Undo edit",
		RedoWorkingEdit:                          "Redo edit",
		SwitchWorkingSide:                        "Switch the side that is edited",
		EditWorkingFile:                          "Edit the file",
		DiffEditorTitle:                          "Editing the file in the diff",
		BackToDiff:                               "Back to the diff",
		WorkingEditingSide:                       "editing %s",
		WorkingUnsavedSides:                      "unsaved: %s",
		WorkingSaveDeletesFile:                   "saving deletes the file from disk",
		WorkingSaveRemovesFromIndex:              "saving takes the file out of the index",
		WorkingUnsavedTitle:                      "Unsaved changes",
		WorkingUnsavedPrompt:                     "Save the changes to %s?",
		WorkingUnsavedSave:                       "Save",
		WorkingUnsavedDiscard:                    "Discard",
		WorkingUnsavedCancel:                     "Keep editing",
		WorkingChangedTitle:                      "File changed",
		WorkingChangedPrompt:                     "%s has changed since you started editing.",
		WorkingChangedOverwrite:                  "Overwrite it with your edits",
		WorkingChangedReload:                     "Reload it and lose your edits",
		WorkingChangedCancel:                     "Keep editing",
		DiscardFromCommitOnePrompt:               "Remove the changes to %s from %s? The change will be lost.",
		DiscardFromCommitManyPrompt:              "Remove the changes to " + promptmark.Count("%d") + " files from %s? The changes will be lost.",
		DiscardFromCommitRebasedOne:              "The commit after it will be rebased, which may cause conflicts.",
		DiscardFromCommitRebasedMany:             "The " + promptmark.Count("%d") + " commits after it will be rebased, which may cause conflicts.",
		InteractiveRebaseBranchItem:              "All commits of the branch",
		InteractiveRebaseSelectedItem:            "From the selected commit",
		InteractiveRebaseCollapsedItem:           "From the %d selected commits",
		DropCommitsTitle:                         "Drop commits",
		DropMergeCommitTitle:                     "Drop merge commit",
		DropOnePrompt:                            "Drop %s?",
		DropCommitsPrompt:                        "Drop " + promptmark.Count("%d") + " commits?",
		DropMergePrompt:                          "Drop the merge %s?",
		DropMergedOne:                            "The commit it merged will also leave this branch.",
		DropMergedOneWithTip:                     "The commit it merged, %s, will also leave this branch.",
		DropMergedMany:                           "The " + promptmark.Count("%d") + " commits it merged will also leave this branch.",
		DropMergedManyWithTip:                    "The " + promptmark.Count("%d") + " commits it merged, up to %s, will also leave this branch.",
		DropMergedSomeOne:                        promptmark.Count("1") + " of the " + promptmark.Count("%d") + " commits it merged will also leave this branch.",
		DropMergedSomeMany:                       promptmark.Count("%d") + " of the " + promptmark.Count("%d") + " commits it merged will also leave this branch.",
		HistoryRewrittenOneAfterIt:               "The commit after it will be rebased.",
		HistoryRewrittenManyAfterIt:              "The " + promptmark.Count("%d") + " commits after it will be rebased.",
		HistoryRewrittenOneAfterThem:             "The commit after them will be rebased.",
		HistoryRewrittenManyAfterThem:            "The " + promptmark.Count("%d") + " commits after them will be rebased.",
		DropNotDuringCherryPickOrRevert:          "Can't drop commits during a cherry-pick or revert.",
		AmendOlderDuringRebase:                   "During a rebase, only the last commit can be amended.",
		RevertCollapsedCommitsPrompt:             "Are you sure you want to revert the %d selected commits?",
		TitleWithCommitCount:                     "%s (%d commits)",
		InteractiveRebaseItemWithCount:           "%s (%s)",
		InteractiveRebaseSelectedTooltip:         "The rebase pauses right after the selected commit so you can change it. If a range is selected, it pauses after each of its commits. Only the commits above the oldest selected commit are rebased.",
		ReplayCommitsOne:                         promptmark.Count("%d") + " commit to rebase",
		ReplayCommitsMany:                        promptmark.Count("%d") + " commits to rebase",
		StartInteractiveRebaseFirst:              "Start an interactive rebase first",
		StartInteractiveRebaseFirstWithKey:       "Start an interactive rebase first (%s)",
		SelectBranchCommitsNotInReflog:           "The reflog has no branch, so it has no branch commits to select",
		SelectBranchCommitsNotInRow:              "This list is only a part of a branch; select the branch's commits in Commits",
		BaseCommitNotInCheckedOutBranch:          "The base commit for this change is not in the history of the checked-out branch",
		CommitViewTitle:                          "Commit",
		CommitViewDate:                           "%s (%s ago)",
		CommitViewCommitLabel:                    "commit",
		CommitViewMergeLabel:                     "Merge:",
		CommitViewAuthorLabel:                    "Author:",
		CommitViewCommitterLabel:                 "Committer:",
		CommitViewDateLabel:                      "Date:",
		CommitViewNotes:                          "Notes:",
		CommitViewOneFileChanged:                 "1 file changed",
		CommitViewFilesChanged:                   "%d files changed",
		CommitViewBinaryCount:                    "Bin",
		CommitViewLargeFile:                      "Large change, not shown: +%d -%d",
		CommitViewLockFile:                       "Lock file, not shown: +%d -%d",
		CommitViewGeneratedFile:                  "Generated file, not shown: +%d -%d",
		CommitViewSubmoduleMoved:                 "Submodule %s → %s",
		CommitViewSubmoduleAdded:                 "Submodule added at %s",
		CommitViewSubmoduleRemoved:               "Submodule removed, was at %s",
		CommitViewSymlink:                        "Symbolic link, not shown",
		CommitViewBinaryFile:                     "Binary file",
		CommitViewFiltered:                       "A Git filter applies to the file, so it is not shown",
		CommitViewNotAFile:                       "Not a regular file",
		CommitViewControlCharacters:              "Not shown: the path has control characters",
		CommitViewEmptyFile:                      "Empty file",
		CommitViewModeChanged:                    "Mode changed from %s to %s",
		CommitViewCopied:                         "Copied without changes",
		CommitViewRenamed:                        "Renamed without changes",
		CommitViewEnter:                          "Go to the diff, or open the file, under the cursor",
		CommitViewGoToDiffHint:                   "Go to diff",
		CommitViewOpenFileHint:                   "Open file",
		CommitViewSubmoduleNotOpened:             "A submodule has no file diff to open",
		CommitViewFileNotListed:                  "The commit's file list doesn't have this file",
		CommitViewOpenFileToWork:                 "Open the file with Enter to work with its lines",
		StashUntrackedNotListed:                  "The untracked files of a stash are not listed on their own.",
		BackToFileList:                           "Back to the file list",
		WholeFileNeedsFileReason:                 "Put the cursor on a file of the focused commit view",
		LeaveComparisonConfirmTitle:              "Leave the comparison?",
		LeaveMergeReviewConfirmTitle:             "Leave the merge review?",
		MultipleBaseCommitsFound:                 "Multiple base commits found",
		StatusPageForkOf:                         "lazygitk is a fork of lazygit, the original program by Jesse Duffield: %s",
		StatusPageDonate:                         "Donate to Jesse Duffield: %s",
		StatusPageRepositories:                   "Repositories",
		StatusPageRecentRepositories:             "recent repositories",
		StatusPageOpenByPath:                     "open a repository by path",
		StatusPageFindYourWay:                    "Find your way",
		StatusPageEveryCommand:                   "every command, with its keys",
		StatusPageSidePanes:                      "side panes",
		StatusPageMainView:                       ", %s for the main view",
		StatusPageSideTabs:                       "previous, next tab of a side pane",
		StatusPageGoesIn:                         "%s goes in",
		StatusPageGoesBack:                       "%s goes back",
		StatusPageScreenModes:                    "enlarge or shrink the pane",
		StatusPageMouse:                          "The mouse works too: click to select,\nright-click for a menu, and click the\nkeys in the bottom bar to run them",
		StatusPageEveryday:                       "Everyday",
		StatusPageFetch:                          "fetch",
		StatusPageUpdate:                         "update",
		StatusPagePush:                           "push",
		StatusPageCommit:                         "commit (in Files)",
		StatusPageCompare:                        "Compare",
		StatusPageDirectories:                    "directories",
		StatusPageFiles:                          "files",
		StatusPageTypedText:                      "typed text",
		StatusPageGuide:                          "Guide",
		CollapsedCommitCount:                     "%d commits",
		ListRowCommits:                           "List the row's commits",
		SimplifiedGraph:                          "Simplified graph",
		SimplifiedGraphWithLogFilter:             "A log filtered by message, text, path or author has no graph",
		ExpandCommitRow:                          "Expand collapsed commits",
		CollapseCommitRow:                        "Collapse commits",
		EditURLMenuTitle:                         "Edit %s",
		EditURLChange:                            "Change the URL",
		EditRemoteURLPrompt:                      "URL of %s:",
		EditRemoteUseSSH:                         "Use SSH: %s",
		EditRemoteUseHTTPS:                       "Use HTTPS: %s",
		EditRemoteUseSSHOrHTTPS:                  "Use SSH or HTTPS",
		EditRemoteSetPushURL:                     "Set a separate push URL",
		EditRemoteChangePushURL:                  "Change the push URL: %s",
		EditRemotePushURLPrompt:                  "Push URL of %s:",
		EditRemoteRemovePushURL:                  "Remove the push URL",
		EditRemoteRename:                         "Rename",
		EditRemoteNamePrompt:                     "New name of %s:",
		EditRemoteSeveralURLs:                    "%s has %d URLs. Edit them in the Git configuration.",
		EditRemoteSeveralPushURLs:                "%s has %d push URLs. Edit them in the Git configuration.",
		EditRemoteEmptyURL:                       "The URL can't be empty.",
		EditRemoteEmptyName:                      "The name can't be empty.",
		EditRemoteLogURL:                         "Change the URL of %s",
		EditRemoteLogPushURL:                     "Change the push URL of %s",
		EditRemoteLogRemovePushURL:               "Remove the push URL of %s",
		EditRemoteLogRename:                      "Rename %s to %s",
		EditSubmoduleURLPrompt:                   "URL of %s:",
		EditSubmoduleForWhomTitle:                "Change the URL of %s for whom?",
		EditSubmoduleForWhomPrompt:               "New URL: %s",
		EditSubmoduleOnlyThisClone:               "Only this clone",
		EditSubmoduleOnlyThisCloneTip:            "Changes this clone's Git configuration and the submodule's remote. .gitmodules stays as it is. A later git submodule sync undoes it.",
		EditSubmoduleEveryone:                    "Everyone, in .gitmodules",
		EditSubmoduleEveryoneTip:                 "Changes .gitmodules, which you then commit, and this clone.",
		EditSubmoduleNotInitialized:              "Initialize the submodule first.",
		EditSubmoduleRelativeURL:                 "A relative URL works only in .gitmodules.",
		EditSubmoduleLogThisClone:                "Change the URL of %s for this clone",
		EditSubmoduleCloneURLPartFail:            "The URL of %s was changed in this clone, but its remote was not: %s",
		EditSubmoduleCloneURLLine:                "This clone uses: %s",
		URLRefusalPort:                           "The URL has a port, so its %s form isn't known.",
		URLRefusalAzureDevOps:                    "Azure DevOps addresses differ between SSH and HTTPS, so the URL can't be converted.",
		URLRefusalCodeCommit:                     "AWS CodeCommit uses other user names over SSH, so the URL can't be converted.",
		URLRefusalHostAlias:                      "The SSH host has no dot, so it names an alias in the SSH configuration and its HTTPS form isn't known.",
		URLRefusalNoUser:                         "The SSH address has no user name, so its HTTPS form isn't known.",
		URLRefusalPath:                           "An absolute path, or one starting with ~, means something else in the other protocol, so the URL can't be converted.",
		URLRefusalUnsupported:                    "This is not an HTTP(S) or SSH address of a repository, so it has no other form.",

		// What a question about leaving a merge review or a comparison says it closes.
		LeaveMergeReviewText: "This closes the review of %s.",
		LeaveComparisonText:  "This closes the comparison of %s with %s.",

		// Stop tracking a file (fork_stop_tracking.go).
		StopTracking:                     "Stop tracking",
		StopTrackingPrompt:               "Stop tracking {{.path}}? It stays on your disk, but anyone who pulls the commit loses their copy.",
		StopTrackingNoHeadPrompt:         "Stop tracking {{.path}}? It stays on your disk.",
		StopTrackingFolderPrompt:         "Stop tracking the {{.count}} files in {{.path}}? They stay on your disk, but anyone who pulls the commit loses their copies.",
		StopTrackingFolderNoHeadPrompt:   "Stop tracking the {{.count}} files in {{.path}}? They stay on your disk.",
		StopTrackingFilteredPrompt:       "Stop tracking the {{.count}} matching files in {{.path}}? They stay on your disk, but anyone who pulls the commit loses their copies.",
		StopTrackingFilteredNoHeadPrompt: "Stop tracking the {{.count}} matching files in {{.path}}? They stay on your disk.",
		StopTrackingLostOne:              "Its staged version differs from the file on your disk and is lost.",
		StopTrackingLostFolderOne:        "The staged version of 1 file differs from the one on your disk and is lost.",
		StopTrackingLostMany:             "The staged versions of {{.count}} files differ from those on your disk and are lost.",
		StopTrackingNotTracked:           "It isn't tracked.",
		StopTrackingNoTrackedInFolder:    "No file in it is tracked.",
		StopTrackingSubmodule:            "It is a submodule. Remove it in the Submodules tab.",
		StopTrackingFolderSubmodule:      "It contains a submodule. Remove that in the Submodules tab first.",

		// Stash (fork_stash.go).
		StashApplyPrompt:              "The changes of {{.stash}} will be added to your files.",
		StashPopPrompt:                "The changes of {{.stash}} will be added to your files, and the stash will be dropped.",
		StashPopConflicts:             "If there are conflicts, the stash will be kept.",
		StashStagedBackUnstaged:       "Staged changes will come back unstaged.",
		StashStagedBackUnstagedNotNew: "Staged changes will come back unstaged, except for new files.",
		StashDropOnePrompt:            "The changes in {{.stash}} will be lost.",
		StashDropManyTitle:            "Drop {{.count}} stashes?",
		StashDropManyPrompt:           "The changes in them will be lost.",
		StashNoTrackedChanges:         "There are no changes to tracked files.",
		StashNothingToStash:           "There is nothing to stash.",
		StashNoStagedChanges:          "There are no staged changes.",
		StashNoUnstagedChanges:        "There are no unstaged changes to tracked files.",

		// Submodules: the bulk menu, its progress and its questions (submodules_controller.go).
		SubmodulesInitializingStatus:   "Initializing the submodules",
		SubmodulesUpdatingStatus:       "Updating the submodules",
		SubmodulesDeinitializingStatus: "Deinitializing the submodules",
		SubmodulesDeinitTitle:          "Deinitialize all submodules?",
		SubmodulesDeinitPrompt:         "Their directories will be emptied, and uncommitted changes in them will be lost. Their local repositories will stay.",
		SubmoduleRemoveTitle:           "Remove the submodule %s?",
		SubmoduleRemovePrompt:          "Its directory and its local repository will be deleted, with any uncommitted changes and unpushed commits.",
		SubmoduleUpdatingPath:          "Updating {{.path}}",

		// Submodule updates: the question of g u s (fork_submodule_update.go).
		SubmoduleUpdateQuestionTitle: "Update the submodule?",
		SubmoduleWillBeCheckedOut:    "{{.commit}} will be checked out in " + promptmark.Folder("{{.path}}") + ".",
		SubmoduleLeftBehindThereOne:  promptmark.Count("1") + " commit there is on no branch and may become unreachable.",
		SubmoduleLeftBehindThereMany: promptmark.Count("{{.count}}") + " commits there are on no branch and may become unreachable.",

		// Cherry-pick and revert without committing (fork_no_commit.go).
		CherryPickNoCommitTitle:    "Cherry-pick without committing",
		RevertNoCommitTitle:        "Revert without committing",
		RevertNoCommitPrompt:       "Revert these commits in this order:\n%s\n\nThe changes will be staged, not committed.",
		NoCommitNotDuringOperation: "Finish or abort the %s first.",
		ResolveConflictsFirst:      "Resolve the conflicts first.",
		NoCommitStaged:             "The changes are staged",
		NoCommitNothingChanged:     "These commits change nothing here",
		NoCommitConflictTitle:      "Conflict",
		NoCommitConflict:           "%s %s has conflicts. Resolve them and commit as usual.",
		NoCommitNotApplied:         "These commits were not applied:",
		NoCommitRefusedFirst:       "Nothing was changed. Git said: %s",
		NoCommitRefusedLater:       "%s %s was not applied. Git said: %s",

		// Fork: n c and n r.
		CloneRepository:              "Clone repository",
		CreateRepository:             "Create repository",
		OpenRepository:               "Open repository",
		CloneURLPrompt:               "URL to clone:",
		CloneIntoPrompt:              "Clone into:",
		CreateRepoPrompt:             "Create a repository in:",
		InitialBranchPrompt:          "Initial branch:",
		CloningStatus:                "Cloning {{.name}}",
		ClonedToast:                  "Cloned into {{.path}}",
		CreatedRepoToast:             "Created a repository in {{.path}}",
		CloneFolderNotEmpty:          "{{.path}} already exists and isn't empty.",
		FolderIsFile:                 "{{.path}} is a file.",
		CloneSubmodulesFailed:        "Cloned into {{.path}}, but these submodules were not checked out:",
		CloneSubmodulesFailedUnnamed: "Cloned into {{.path}}, but its submodules could not all be checked out.",
		CloneIncompleteStill:         "The incomplete clone is still in {{.path}}.",
		CreateOpenRepoPrompt:         "{{.path}} is already a repository. Open it?",
		CreateInBareRepo:             "{{.path}} is a bare repository, or is inside one.",
		CreateInGitDir:               "{{.path}} is inside a .git directory.",
		CreateInsideRepoPrompt:       "{{.path}} is inside the repository {{.top}}. Create a separate repository there?",
		InvalidBranchName:            "{{.name}} isn't a valid branch name.",

		ForkIdentityMenuTitle:     "Name and email",
		ForkIdentityAction:        "Set the name and email",
		ForkIdentityTooltip:       "Set the name and email that commits are made with, here or in all repositories.",
		ForkIdentityRemoveLocal:   "Remove this repository's own name and email",
		ForkIdentityOnlyRepo:      "Only this repository",
		ForkIdentityAllRepos:      "All repositories",
		ForkIdentityBothFrom:      "{{.name}} <{{.email}}>, from {{.origin}}",
		ForkIdentityNameFrom:      "Name: {{.name}}, from {{.origin}}",
		ForkIdentityEmailFrom:     "Email: {{.email}}, from {{.origin}}",
		ForkIdentityNoName:        "No name is set.",
		ForkIdentityNoEmail:       "No email is set.",
		ForkIdentityNamePrompt:    "Name:",
		ForkIdentityEmailPrompt:   "Email:",
		ForkIdentitySetToast:      "Commits here are now by {{.identity}}",
		ForkIdentityKeptToast:     "This repository keeps its own: {{.identity}}",
		ForkIdentityRemovedToast:  "This repository now uses {{.identity}}",
		ForkIdentityRemovedNone:   "No name or email is set now",
		ForkIdentityNoNameNow:     "No name is set now.",
		ForkIdentityNoEmailNow:    "No email is set now.",
		ForkIdentityCommitRefused: "Git can't commit, because no name or email is set.",

		ForkPruneRemote:          "Prune",
		ForkPruneTooltip:         "Remove the remote-tracking branches that the remote no longer has. Local branches stay.",
		ForkPruneAction:          "Prune remote-tracking branches",
		ForkPruneChecking:        "Checking {{.remote}}",
		ForkPruneNothing:         "All branches of {{.remote}} still exist there",
		ForkPruneTitle:           "Prune {{.remote}}",
		ForkPruneQuestionOne:     "Remove 1 remote-tracking branch that no longer exists on {{.remote}}?",
		ForkPruneQuestionMany:    "Remove {{.count}} remote-tracking branches that no longer exist on {{.remote}}?",
		ForkPruneAndMore:         "and {{.count}} more",
		ForkPruneUnreachableOne:  "This would make 1 commit unreachable from any branch.",
		ForkPruneUnreachableMany: "This would make {{.count}} commits unreachable from any branch.",
		ForkPruneRemovedOne:      "Removed 1 remote-tracking branch of {{.remote}}",
		ForkPruneRemovedMany:     "Removed {{.count}} remote-tracking branches of {{.remote}}",
		ForkPruneFailed:          "Nothing was removed. Git said: {{.error}}",

		ForkMenuRemoveFromList: "Remove from the list",

		EditWorktreeMenuTitle:          "Edit %s",
		EditWorktreeTooltip:            "Move, lock or unlock, or repair the selected worktree.",
		WorktreeMove:                   "Move",
		WorktreeMoveDisabledMain:       "The main worktree can't be moved.",
		WorktreeMoveDisabledLocked:     "It is locked. Unlock it first.",
		WorktreeMoveDisabledMissing:    "Its directory is missing. Use Repair if it was moved.",
		WorktreeMoveDisabledSubmodules: "Git can't move a worktree with submodules.",
		WorktreeMovePrompt:             "New directory path of %s:",
		WorktreeMoveTargetExists:       "{{.path}} already exists.",
		WorktreeMovingStatus:           "Moving {{.name}}",
		WorktreeMovedToast:             "Moved to {{.path}}",
		MoveWorktreeAction:             "Move worktree",
		WorktreeLock:                   "Lock",
		WorktreeLockTooltip:            "A locked worktree can't be moved or removed, and Git keeps its data when its directory is missing, such as on a USB disk.",
		WorktreeLockDisabledMain:       "The main worktree can't be locked.",
		WorktreeLockPrompt:             "Why is it locked? (optional)",
		WorktreeLockedToast:            "Locked {{.name}}",
		LockWorktreeAction:             "Lock worktree",
		WorktreeUnlock:                 "Unlock",
		WorktreeUnlockWithReason:       "Unlock (%s)",
		WorktreeUnlockedToast:          "Unlocked {{.name}}",
		UnlockWorktreeAction:           "Unlock worktree",
		WorktreeRepair:                 "Repair",
		WorktreeRepairDisabled:         "Its directory is where Git expects it.",
		WorktreeRepairPrompt:           "Where is %s now?",
		WorktreeRepairNotFolder:        "{{.path}} isn't the directory of {{.name}}.",
		WorktreeRepairingStatus:        "Repairing {{.name}}",
		WorktreeRepairedToast:          "{{.name}} is now at {{.path}}",
		RepairWorktreeAction:           "Repair worktree",

		FilterIgnoredFiles:       "Show only ignored files",
		FilterLabelIgnoredFiles:  "(only ignored)",
		AllFilesFolderUnreadable: "{{.path}} can't be read: {{.reason}}",
		FileDeletedOnDisk:        "It is deleted on disk.",
		AllFilesContentTitle:     "Content",
		IgnoredBySubtitle:        "Ignored by {{.pattern}} in {{.source}}, line {{.line}}",
		AllFilesFolderEmpty:      "This directory is empty.",
		FileNotRegular:           "It is neither a file, a directory nor a link, so it has no content to show.",

		DeleteIgnoredFiles:           "Delete ignored files",
		DeleteIgnoredFilePrompt:      "Delete {{.path}} from disk ({{.size}})? It is ignored, so Git has no copy.",
		DeleteIgnoredFolderPrompt:    "Delete the {{.count}} ignored files in {{.where}} from disk ({{.size}})? Git has no copy of them.",
		DeleteIgnoredFolderOnePrompt: "Delete the 1 ignored file in {{.where}} from disk ({{.size}})? Git has no copy of it.",
		DeleteIgnoredRepository:      "the repository",
		DeleteIgnoredTrackedStay:     "1 tracked file in it stays.",
		DeleteIgnoredTrackedStays:    "{{.count}} tracked files in it stay.",
		DeleteIgnoredRepoStays:       "1 repository in it stays: {{.names}}.",
		DeleteIgnoredReposStay:       "{{.count}} repositories in it stay: {{.names}}.",
		DeleteIgnoredMoreNames:       "and {{.count}} more",
		DeleteIgnoredNotIgnored:      "Only ignored files can be deleted here. Use Files to discard changes.",
		DeleteIgnoredNoneInIt:        "No file in it is ignored.",
		DeleteIgnoredAlreadyRunning:  "Ignored files are already being deleted. Escape stops them.",
		DeletedFiles:                 "Deleted {{.count}} files",
		DeletedOneFile:               "Deleted 1 file",
		DeleteIgnoredReport:          "Deleted: {{.deleted}}. Left: {{.left}}.",
		DeleteIgnoredStopped:         "The deletion was stopped.",
		DeleteIgnoredFirstError:      "First error: {{.error}}",
		StopDeletingIgnored:          "Stop deleting",
		StageIgnoredFile:             "Stage an ignored file",
		StageIgnoredFolder:           "Stage ignored files",
		StageIgnoredFilePrompt:       "{{.path}} is ignored by {{.rule}} in {{.source}}, line {{.line}}. Stage it anyway? Git then tracks it.",
		StageIgnoredFolderPrompt:     "{{.path}} is ignored by {{.rule}} in {{.source}}, line {{.line}}. Stage its {{.count}} files anyway? Git then tracks them.",
		StageIgnoredFolderOnePrompt:  "{{.path}} is ignored by {{.rule}} in {{.source}}, line {{.line}}. Stage its 1 file anyway? Git then tracks it.",
		StageIgnoredOnItsOwn:         "Stage an ignored file or directory on its own.",
		NoChangesToStage:             "It has no changes.",
		NoRuleIgnores:                "No rule ignores it.",
		AlreadyIgnored:               "It is already ignored.",
		ExplainIgnore:                "Why is this ignored?",
		OpenIgnoreRule:               "Open the rule",
		IgnoreByRuleExplanation:      "{{.rule}} in {{.source}}, line {{.line}}, ignores it.",
		IgnoreByFolderExplanation:    "{{.rule}} in {{.source}}, line {{.line}}, ignores the directory {{.folder}}, and with it everything inside. A rule for the file alone can't undo that.",
		IgnoreTrackedExplanation:     "{{.rule}} in {{.source}}, line {{.line}}, matches it, but the file is tracked, so the rule has no effect. Stop tracking it to have it ignored.",
		IgnoreKeptExplanation:        "{{.rule}} in {{.source}}, line {{.line}}, keeps it from being ignored.",
		DeleteIgnoredFiltered:        "A filter hides files of this directory. Clear it to delete the directory's ignored files.",
		DeletingIgnoredFiles:         "Deleting ignored files",

		// Wording of c p, c n, g c, g i, < and >.
		ReviewChangedNote:                  "The current branch or the ignored files changed, so please check again.",
		CherryPickOneQuestion:              "Cherry-pick this commit onto %s?",
		CherryPickManyQuestion:             "Cherry-pick " + promptmark.Count("%d") + " commits onto %s?",
		CherryPickNoCommitOneQuestion:      "Apply the changes of this commit to %s without committing?",
		CherryPickNoCommitManyQuestion:     "Apply the changes of " + promptmark.Count("%d") + " commits to %s without committing?",
		CherryPickDetachedAt:               "the detached HEAD at " + promptmark.Hash("%s"),
		CherryPickHiddenOne:                promptmark.Warn("%d of these is hidden by the current filter."),
		CherryPickHiddenMany:               promptmark.Warn("%d of these are hidden by the current filter."),
		CherryPickNotLoadedOne:             promptmark.Warn("%d of these is not loaded in the list."),
		CherryPickNotLoadedMany:            promptmark.Warn("%d of these are not loaded in the list."),
		CherryPickHiddenSuffix:             " (hidden by the filter)",
		CherryPickNotLoadedSuffix:          " (not loaded in the list)",
		CherryPickWillBeStaged:             "The changes will be staged.",
		CherryPickMainlineSameParent:       "The same parent number is used for every merge. To use different ones, cherry-pick them separately.",
		CherryPickMainlineParentOne:        "Parent %d: " + promptmark.Hash("%s") + " %s",
		CherryPickRepositoryChanged:        "lazygitk switched to another repository, so nothing was cherry-picked.",
		CherryPickRepositoryChangedAfter:   "lazygitk switched to another repository before it could check the result of the cherry-pick.",
		CherryPickChecking:                 "Checking the commits to cherry-pick",
		CombineReviewQuestion:              "Combine " + promptmark.Count("%d") + " commits into one?",
		CombineReplaces:                    "The combined commit will take the place of the oldest one.",
		CombineRebasedOne:                  promptmark.Count("%d") + " other commit will be rebased.",
		CombineRebasedMany:                 promptmark.Count("%d") + " other commits will be rebased.",
		CombineStalePrompt:                 "The current branch or the ignored files changed, so nothing was combined. Your message is kept.",
		CombineEditMessage:                 "Edit the message",
		CommitsNotInHeadOne:                "This commit is not on the current branch, so it can't be changed: %s",
		CommitsNotInHeadMany:               "These commits are not on the current branch, so they can't be changed: %s",
		CombineMergeInWay:                  "These commits can't be combined, because that would rebase the merge %s.",
		CombineMergeSelected:               "A merge can't be combined: %s",
		CombineNotOneLine:                  "These commits can't be combined, because they are not on one line of history.",
		CombineShallow:                     "These commits can't be combined, because the history of this shallow clone ends at %s.",
		CombineNeedsMessage:                "The combined commit needs a message.",
		CombineTodosNotPendingOne:          "Already applied by the rebase, so it can't be combined now. Combine it after the rebase is finished: %s",
		CombineTodosDisabledForGPG:         "Commits can't be combined during a rebase while Git signs commits. If an agent enters your passphrase, set git.overrideGpg to true in the config file.",
		CombineNotDuringCherryPickOrRevert: "Commits can't be combined during a cherry-pick or revert.",
		CombineTodosReplaces:               "The combined commit will take the place of the oldest one. The commits will be combined when you continue the rebase.",
		NoOwnCommitsMerge:                  "The latest commit is a merge, so there are no commits after it to rebase.",
		NoOwnCommitsOnMain:                 "All commits of this branch are already on a main branch.",
		NoOwnCommitsRoot:                   "There is no merge or main branch below these commits to start the rebase from. Start from a selected commit instead.",
		RebaseUnbornBranch:                 "The branch has no commits yet.",
		MoveNoRowDown:                      "There is no pending commit below to move past.",
		MoveNoRowUp:                        "There is no pending commit above to move past.",
		MoveAlreadyApplied:                 "Only commits that the rebase has not applied yet can be moved.",
		MoveNotDuringCherryPickOrRevert:    "Commits can't be moved during a cherry-pick or revert.",
		MoveLineAn:                         "An %s line can't be moved.",
		MoveLineA:                          "A %s line can't be moved.",

		// Wording of b f and b t (see "Wording of messages" in Design.md).
		BranchSyncFastForwardNothing:           "Nothing to fast-forward.",
		BranchSyncFastForwardSymbolic:          "its tracking branch %s is a symbolic ref, which can't be used here",
		BranchSyncRepositoryChangedFastForward: "lazygitk switched to another repository, so the fast-forward was stopped.",
		BranchTrackingRepositoryChanged:        "lazygitk switched to another repository, so the tracking branch of %s was not changed.",
		BranchTrackingMenuTitle:                "Tracking branch of %s",
		BranchTrackingPromptNone:               promptmark.Branch("%s") + " has no tracking branch.",
		BranchTrackingPromptMissing:            promptmark.Branch("%s") + " tracks %s, which does not exist here. It was deleted, or not fetched yet.",
		BranchTrackingPromptTracks:             promptmark.Branch("%s") + " tracks %s.",
		BranchTrackingViewUpstream:             "Show how it differs from %s",
		BranchTrackingViewUpstreamNone:         "Show how it differs from the tracking branch",
		BranchTrackingViewBase:                 "Show how it differs from the base branch %s",
		BranchTrackingViewBaseNone:             "Show how it differs from the base branch",
		BranchTrackingStop:                     "Stop tracking %s",
		BranchTrackingStopNone:                 "Stop tracking",
		BranchTrackingChange:                   "Change the tracking branch…",
		BranchTrackingSetNone:                  "Set the tracking branch…",
		BranchTrackingReset:                    "Reset the current branch to %s…",
		BranchTrackingResetNone:                "Reset the current branch to the tracking branch…",
		BranchTrackingRebase:                   "Rebase the current branch onto %s…",
		BranchTrackingRebaseNone:               "Rebase the current branch onto the tracking branch…",
		BranchTrackingResetTooltip:             "This resets the current branch, not %s.",
		BranchTrackingRebaseTooltip:            "This rebases the current branch, not %s.",
		BranchTrackingNoCopy:                   "tracks %s of %s, which has no copy in this repository",
		BranchTrackingNoneReason:               "%s has no tracking branch.",
		BranchTrackingMissing:                  "%s does not exist here. It was deleted, or not fetched yet.",
		BranchTrackingNotCommit:                "%s does not point to a commit",
		BranchTrackingEmpty:                    "Enter the branch to track.",
		BranchTrackingNotFound:                 "There is no branch %s here. Fetch first if it is new.",
		BranchTrackingBoth:                     "%[1]s is both a local and a remote branch. Enter refs/heads/%[1]s or refs/remotes/%[1]s.",
		BranchTrackingItself:                   "A branch can't track itself.",
		BranchTrackingSymbolic:                 "%s is a symbolic ref. Enter the branch it points to.",
		BranchTrackingAmbiguous:                "The tracking branch of %s is set more than once, or outside this repository's own configuration, so lazygitk can't change it.",
		BranchTrackingNowTracks:                "%s now tracks %s.",
		BranchTrackingNowNone:                  "%s has no tracking branch now.",
		BranchTrackingAlready:                  "%s already tracks %s.",
		BranchTrackingRemoteQuestion:           "Make " + promptmark.Branch("%s") + " track %s?",
		BranchTrackingRemoteOther:              "It tracks %s now.",
		BranchTrackingDetached:                 "HEAD is detached, so there is no current branch to set it for.",

		// Wording of bisect (see "Wording of messages" in Design.md).
		BisectSkipFirst:           "Skip %s",
		BisectEndPrompt:           "%s will be checked out again, and the good and bad marks will be removed.",
		BisectEndPromptOtherTerms: "%s will be checked out again, and the marks will be removed.",
		BisectStartUnknown:        "The commit or branch where the bisect started",
		BisectFirstBad:            "%s is the first %s commit. %s will be checked out again.",
		BisectFirstBadSkipped:     "The first %s commit is one of these, but some were skipped:\n\n%s\n\n%s will be checked out again.",

		// Wording of pull requests (see "Wording of messages" in Design.md).
		PullRequestNoRemoteBranch: "%s doesn't track a remote branch. Push it first.",
		PullRequestNotOnOrigin:    "%s is not on origin. Push it first.",
		PullRequestNotFound:       "No pull request was found for %s.",
		PullRequestCommitNotIn:    "%s is not in the pull request of %s.",
		PullRequestCommitsNotIn:   "Not all of these commits are in the pull request of %s.",
		PullRequestTargetBranch:   "Target branch on %s:",
		PullRequestChooseBranches: "Create a pull request between chosen branches",

		// Wording of the view settings (see "Wording of messages" in Design.md).
		LogShowGraphTitle:        "Show the graph:",
		LogShowGraphAlways:       "Always",
		LogShowGraphNever:        "Never",
		LogShowGraphWhenMaximize: "When the pane is maximized",
		LogOrderTitle:            "Order of commits:",
		LogOrderTopo:             "Children before parents, branches kept together (topo-order)",
		LogOrderDate:             "Children before parents, otherwise by commit date (date-order)",
		LogOrderAuthorDate:       "Children before parents, otherwise by author date (author-date-order)",
		LogOrderDefault:          "By commit date, newest first (default)",
		SortOrderLocalTitle:      "Order of local branches:",
		SortOrderRemoteTitle:     "Order of remote branches:",
		ContextLinesShowingOne:   "Showing 1 line around changes",
		ContextLinesShowingNone:  "Showing no lines around changes",
		ContextLinesShowing:      "Showing %d lines around changes",

		// Wording of the commands that need the whole log (see fork_filter_guard.go).
		FilteredLogBisect:            "Bisecting needs the whole log.",
		FilteredLogInteractiveRebase: "An interactive rebase needs the whole log.",
		FilteredLogMoveCommits:       "Moving commits needs the whole log.",

		// Wording of the log filters, searches and copies (see "Wording of messages" in Design.md).
		CommitScopeNotCommit:                   "Only commits have ancestors and descendants. Other lines of a rebase are selected.",
		RefScopeNotCommit:                      "Only a commit can have a branch or tag.",
		RefScopeDetachedHead:                   "HEAD is detached, so there is no branch to show.",
		FileStatusMenuTitle:                    "Show which files?",
		ShowInCommitsAllBranchesDetachedPrompt: "Commits shows only the commits of HEAD, which don't include %s.",
		StagedFileDiffCopied:                   "Staged diff of %s copied",
		UnstagedFileDiffCopied:                 "Unstaged diff of %s copied",
		StagedAllFilesDiffCopied:               "Staged diff of all files copied",
		UnstagedAllFilesDiffCopied:             "Unstaged diff of all files copied",
		UntrackedFileNoDiff:                    "An untracked file has no diff.",
		UntrackedAllNoDiff:                     "All the changed files are untracked, so there is no diff.",
		UntrackedFolderNoDiff:                  "All the changed files in the directory are untracked, so there is no diff.",
		NoChangedFiles:                         "There are no changed files.",

		TagCheckingSource: "Checking %s",
		TagCheckingName:   "Checking the tag %s",
		TagMoveTitle:      "Move the tag?",
		TagReplaceTitle:   "Replace the tag?",
		TagMovePrompt:     promptmark.Tag("{{.tagName}}") + " already exists at {{.oldLocation}}. Move it to {{.newLocation}}?",
		TagReplacePrompt:  promptmark.Tag("{{.tagName}}") + " already exists at {{.oldLocation}}. Replace it?",
		TagNameEmpty:      "A tag needs a name.",
		TagNameInvalid:    "{{.name}} isn't a valid tag name.",
		TagSymbolicRef:    "{{.name}} is a symbolic ref, so it can't be moved.",
		TagSourceChanged:  "%s or HEAD changed in the meantime, so the tag was not created.",
		TagHeadChanged:    "HEAD changed in the meantime, so the tag was not created.",
		TagChanged:        "The tag %s or Git's settings for tags changed in the meantime, so the tag was not created.",

		WorktreeUsesBranch:                       "The worktree {{.worktreeName}} uses {{.branchName}}.",
		WorktreeMissing:                          "There is no worktree at {{.path}}. It was moved or removed.",
		WorktreeBranchNoTracking:                 "{{.branchName}} has no tracking branch.",
		WorktreeBranchTrackingGone:               "The tracking branch of {{.branchName}} was deleted, or not fetched yet.",
		RemoveWorktreeAndDeleteNamedBranch:       "Remove worktree and delete {{.branchName}}",
		RemoveWorktreeAndDeleteNamedBothBranches: "Remove worktree, delete {{.branchName}} and {{.upstreamName}}",
		DetachWorktreeAndDeleteNamedBranch:       "Detach HEAD in the worktree and delete {{.branchName}}",
		DetachWorktreeAndDeleteNamedBothBranches: "Detach HEAD in the worktree, delete {{.branchName}} and {{.upstreamName}}",
		BranchNameExists:                         "A branch named %s already exists.",

		ForkRemoteUrlDiffers:     "The remote {{.remoteName}} already exists with another URL: {{.url}}",
		ForkUrlUnsupported:       "The fork's URL can't be made from that of origin: {{.url}}",
		RemoveRemoteTitle:        "Remove the remote {{.remoteName}}?",
		RemoveRemoteOneBranch:    promptmark.Count("1") + " branch will lose its tracking branch.",
		RemoveRemoteManyBranches: promptmark.Count("%d") + " branches will lose their tracking branch.",

		ErrRepositoryMissingAt: "There is no repository at {{.path}}. It was moved or deleted.",
		EmptyWorkspaceStatus:   "No repository open",
		EmptyWorkspaceTitle:    "Repositories",
	}
	// Fork: the message and text filters, and the history search.
	set.FilterByMessage = "Filter by message"
	set.FilterByText = "Filter by added or removed text"
	set.FilterMessagePrompt = "Text to find in commit messages:"
	set.FilterTextPrompt = "Added or removed text to find:"
	set.FilterMessageLabel = "Message: %s"
	set.FilterTextLabel = "Text: %s"
	set.FilterPathLabel = "Path: %s"
	set.FilterAuthorLabel = "Author: %s"
	set.FilterSearchStopped = "stopped"
	set.SearchingHistory = "Searching the history"
	set.SearchStoppedToast = "Search stopped, so older commits may be missing"
	set.StopSearching = "Stop searching"
	set.NoCommitFound = "No commit found"
	set.SearchingCommits = "Searching…"

	// Occurrences of the text filter in a commit's page and files.
	set.NextOccurrence = "Next occurrence"
	set.PreviousOccurrence = "Previous occurrence"
	set.NoOccurrences = "No occurrence of a text filter (w t) is shown"
	// Fork: a command that needs the whole log asks to remove the log filter and continue; see fork_filter_guard.go.
	set.MustExitFilterModeTitle = "Remove the log filter?"
	set.MoveCommitsToNewBranchTooltip = "Moves the unpushed commits of the current branch to a new branch, and resets the current branch to its tracking branch. For when you forgot to create a branch first. The selection does not matter."
	// Fork: the message panel of a new tag; its summary is the name.
	set.TagMessageTitle = "Message (optional; makes an annotated tag)"
	set.CannotMoveCommitsFromDetachedHead = "HEAD is detached, so there is no branch to move commits from."
	// Fork: the worktree messages of n w, the worktree menus and their tooltips.
	set.NewWorktreeForBranchTitle = "Branch for the new worktree (a new name creates a branch):"
	set.NewBranchAndWorktreeFromRef = "New branch from {{.ref}}"
	set.NewLocalBranchAndWorktreeFromRef = "New branch that tracks {{.ref}}"
	set.WorktreeForRef = "Check out {{.ref}}"
	set.DetachedWorktreeAtRef = "Detached HEAD at {{.ref}}"
	set.NewBranchAndWorktreeName = "New branch and directory name:"
	set.NewWorktreeName = "New directory name:"
	set.NewWorktreePath = "New worktree directory path:"
	set.WorktreeLocationTitle = "Where should the worktree be?"
	set.WorktreeLocationPromptNewBranch = "New branch {{.name}} from {{.base}}:"
	set.WorktreeLocationPromptTrackingBranch = "New branch {{.name}} that tracks {{.ref}}:"
	set.WorktreeLocationPromptCheckout = "Worktree for {{.branchName}}:"
	set.WorktreeLocationPromptDetached = "Detached HEAD at {{.ref}}:"
	set.WorktreeLocationOther = "Another directory…"
	set.BranchCheckedOutByWorktree = "{{.branchName}} is already checked out in the worktree {{.worktreeName}}."
	set.AlreadyInWorktree = "This is the current worktree."
	set.CantDeleteMainWorktree = "The main worktree can't be removed."
	set.CantDeleteCurrentWorktree = "The current worktree can't be removed. Switch to another one first."
	set.RemoveWorktreeAndDeleteBranch = "Remove worktree and delete its branch"
	set.RemoveWorktreeAndDeleteBothBranches = "Remove worktree, delete its branch and the tracking branch"
	set.RemoveWorktreeMenuTitle = "Remove the worktree {{.worktreeName}}?"
	set.WorktreeNotCheckedOutOnBranch = "HEAD is detached in this worktree, so there is no branch to delete."
	set.DetachWorktreeTooltip = "Detaches HEAD in the worktree, so the branch can be checked out elsewhere. Its files stay as they are."
	set.RemoveWorktreeTooltip = "Deletes the directory of the worktree, and Git's data about it. Its branch stays unless you choose to delete it."
	set.RemoveWorktreeTitle = "Remove the worktree?"
	set.ForceRemoveWorktreePrompt = "Remove {{.worktreeName}} anyway? It has uncommitted changes, untracked files or submodules. They will be deleted with it."
	set.AddingWorktree = "Creating the worktree"
	set.RemovingWorktree = "Removing the worktree"
	set.NewRemoteName = "Remote name:"
	set.NewRemoteUrl = "Remote URL:"
	set.AddForkRemoteUsername = "Fork owner (owner:branch also checks out the branch):"
	set.NoOriginRemote = "The fork's URL is made from that of origin, and there is no remote named origin."
	set.AddForkRemoteTooltip = "Adds the remote of a fork: its URL is that of origin with another owner. Can also check out a branch of it."
	set.RemoveRemotePrompt = "Its remote-tracking branches will be removed here. Nothing changes on the remote."
	set.RemoveRemoteTooltip = "Removes the remote and its remote-tracking branches here. Nothing changes on the remote."
	set.NewSubmoduleUrl = "Submodule URL:"
	set.NewSubmoduleName = "Submodule name:"
	set.NewSubmodulePath = "Submodule directory path:"
	set.SwitchRepo = "Switch to a recent repository"
	set.CantSwitchWhileOperationInProgress = "Wait for the running operation to finish before switching to another repository."
	// "Nuke working tree" stashes in submodules and updates them without force.
	set.AndResetSubmodules = "And update submodules"
	set.NukeDescription = "If you want to make all the changes in the worktree go away, this is the way to do it. Uncommitted changes in submodules are stashed there, and the submodules return to the commits that HEAD records. The confirmation lists what is affected."
	// Fork: g i opens a menu that chooses where the rebase starts, so the edit key no longer
	// starts one and the strings that said so change. See fork_interactive_rebase_menu.go.
	set.EditCommit = "Edit (pause the rebase after this commit)"
	set.EditCommitTooltip = "During an interactive rebase, mark the selected commit so that the rebase pauses after it when you continue, to allow you to make changes."
	set.QuickStartInteractiveRebaseTooltip = "Choose where the rebase starts. All commits of the branch starts from the base of the branch, which is the first merge commit or main branch commit below it, and pauses before its first commit. From the selected commit pauses right after it, so that you can change it. When the rebase is paused, use the rebase options menu to continue or abort it."
	set.CannotCherryPickNonCommit = "Only commits can be cherry-picked, not other lines of a rebase."
	// Fork: the commit finder finds the commit these changes belong to and shows it; it stages nothing.
	set.FindBaseCommitForFixup = "Find the commit these changes belong to"
	set.FindBaseCommitForFixupTooltip = "Find the commit in this branch that these changes belong to, and show it in Commits. It only finds: nothing is staged or changed."
	// Fork: shown for u as well as for p, so the text is about the branch and not about the key that was pressed.
	set.CantPullOrPushSameBranchTwice = "This branch is already being pushed or pulled."
	// Fork: the stash menu, its questions and tooltips (fork_stash.go).
	set.StashChanges = "Message for the stash (optional):"
	set.StashOptions = "What should be stashed?"
	set.StashAllChanges = "Changes to tracked files"
	set.StashAllChangesKeepIndex = "Changes to tracked files, but keep the staged ones here too"
	set.StashIncludeUntrackedChanges = "Changes to tracked files, and untracked files"
	set.StashStagedChanges = "Only the staged changes"
	set.StashUnstagedChanges = "Only the unstaged changes of tracked files"
	set.StashTooltip = "Stashes the changes to tracked files. Other choices are in the stash menu."
	set.ViewStashOptionsTooltip = "Choose what to stash: tracked files, untracked files, or only the staged or unstaged changes."
	set.StashApply = "Apply the stash?"
	set.StashApplyTooltip = "Adds the changes of the stash to your files. The stash stays."
	set.StashPop = "Pop the stash?"
	set.StashPopTooltip = "Adds the changes of the stash to your files, and drops the stash unless there are conflicts."
	set.StashDrop = "Drop the stash?"
	set.StashDropTooltip = "Deletes the stash."
	set.RenameStashPrompt = "New message of {{.stashName}}:"
	set.ApplyingStashStatus = "Applying the stash"
	set.PoppingStashStatus = "Popping the stash"
	set.NewBranchFromStashTooltip = "Creates a new branch at the stash's commit, which holds its changes, and checks it out. The stash stays."
	// Fork: the bulk submodule menu, and the tooltips of the submodule commands (submodules_controller.go).
	set.BulkSubmoduleOptions = "All submodules"
	set.BulkInitSubmodules = "Initialize all"
	set.BulkUpdateSubmodules = "Update all"
	set.BulkUpdateRecursiveSubmodules = "Initialize and update all, with their own submodules"
	set.BulkDeinitSubmodules = "Deinitialize all"
	set.InitSubmoduleTooltip = "Adds the submodule's URL to this clone's configuration. Update then clones it."
	set.SubmoduleUpdateTooltip = "Checks out the commit that this repository records, and clones or fetches the submodule if needed."
	set.RemoveSubmoduleTooltip = "Removes the submodule from this repository, and deletes its directory and its local repository."
	set.Actions.InitialiseSubmodule = "Initialize submodule"
	set.Actions.BulkInitialiseSubmodules = "Initialize all submodules"
	set.Actions.BulkDeinitialiseSubmodules = "Deinitialize all submodules"
	set.Actions.BulkUpdateRecursiveSubmodules = "Initialize and update all submodules, with their own submodules"
	// Fork: the Files panel's texts, changed in the wording pass (docs-master/fork/Tracker.md).
	set.NoCommitToAmend = "There is no commit to amend yet."
	set.NoFilesStagedTitle = "Nothing staged"
	set.NoFilesStagedPrompt = "Nothing is staged. Stage all changes, including untracked files, and commit them?"
	set.CommitWithoutMessageErr = "Enter a commit message."
	set.StageConflictsRangeDisabled = "The selection includes files with conflicts. Resolve them one by one first ({{.goIntoKey}})."
	set.NothingToStageForSubmodule = "Only a new commit of a submodule can be staged. Commit the changes inside {{.path}} first."
	set.NotMergingOrRebasing = "There is no merge, rebase, cherry-pick or revert in progress."
	set.ConflictsResolved = "All conflicts are resolved. Continue the %s?"
	set.ErrStageDirWithInlineMergeConflicts = "The selection has unresolved conflicts. Resolve them first."
	set.DiscardUnstagedDisabled = "There are no unstaged changes here."
	set.MultiSelectNotSupportedForSubmodules = "The selection includes a submodule. Discard its changes separately."
	set.MultiSelectNotSupportedForWorktrees = "The selection includes a worktree. Remove it separately."
	set.DiscardNestedRepositoriesPrompt = "Discard these too? " + promptmark.Warn("They can't be recovered:")
	set.CheckingNestedRepositories = "Checking nested repositories for uncommitted changes"
	set.IgnoreTrackedPrompt = "Stop tracking {{.path}} and add it to .gitignore? The file will stay on your disk, but its deletion from the repository will be staged."
	set.ExcludeTrackedPrompt = "Stop tracking {{.path}} and add it to .git/info/exclude? The file will stay on your disk, but its deletion from the repository will be staged."
	set.Actions.IgnoreFileErr = ".gitignore can't be ignored from here."
	set.Actions.ExcludeGitIgnoreErr = ".gitignore can't be excluded from here."
	// Fork: the merge menu's squash choices, named as they are in the merge's prompts.
	set.SquashMergeUncommitted = "Squash and leave staged"
	set.SquashMergeCommitted = "Squash and commit"
	set.SimpleRebase = "Rebase onto {{.ref}}"
	set.InteractiveRebase = "Interactive rebase onto {{.ref}}"
	set.CantRebaseOntoSelf = "This is the current branch. Select the branch to rebase it onto."
	// Fork: the checkout that the pull blocks.
	// Fork: the rebase's update-ref lines, and the refusal of a merge drop with other commits.
	set.DropUpdateRefPrompt = "Remove the selected update-ref lines?\n\nThe branches they name will not be moved by this rebase."
	set.DroppingMergeRequiresSingleSelection = "Merge commits can only be dropped one at a time."
	set.CantCheckoutBranchWhilePulling = "Can't check out another branch while the current branch is being updated."
	// Fork: the reset tooltips state what the mode does to the index and working tree.
	set.ResetSoftTooltip = "The index and working tree will not be reset."
	set.ResetMixedTooltip = "The index will be reset. The working tree will not."
	set.ResetHardTooltip = "The index and working tree will be reset. All uncommitted changes to tracked files will be lost."
	// Fork: the page of a folder of the working tree names what its files have.
	set.WorkingFolderConflict = "Conflict: not shown here"
	set.WorkingFolderNested = "Another Git repository"
	set.WorkingFolderWorktree = "A worktree of this repository"
	set.WorkingFolderSubmoduleDirty = "Submodule has uncommitted changes"
	set.WorkingFolderReadOnly = "Open the file with Enter to change it"
	// Fork: stopping a running command with Escape.
	set.StopRunningCommand = "Stop the running command"
	set.StopCommandTitle = "Stop the command"
	set.StopCommandPrompt = "Stop `%s`? %s"
	set.StopMayStopHalfway = "It may stop halfway."
	set.StopMayStopHalfwayContinue = "It may stop halfway, and you may have to abort or continue the %s."
	set.StopSeveralOperations = "Several operations are running."
	set.StatusStopping = "stopping"
	set.StatusCommandSeparator = " · "
	set.StatusEscToStop = "(esc to stop)"
	set.StatusElapsedSeconds = "%ds"
	set.StatusElapsedMinutes = "%dm %02ds"
	set.LockFileTitle = "Lock file left behind"
	set.LockFilePrompt = "The stopped command left `index.lock` behind, which blocks other Git commands. Delete it?"
	set.LockFileChangedToast = "The lock file changed since it was found, so it was not deleted."
	// Fork: taking a side of conflicted files. The labels name the branch or the commit of a side,
	// and say so when the side deleted the file.
	set.ConflictMenuTitle = "Resolve %s"
	set.ConflictMenuTitleMany = "Resolve %d conflicted files"
	set.ConflictUseVersion = "Use the version of %s"
	set.ConflictUseCurrentVersion = "Use the current version"
	set.ConflictUseIncomingVersion = "Use the incoming version"
	set.ConflictCurrentSide = "the current side"
	set.ConflictIncomingSide = "the incoming side"
	set.ConflictDeleteFile = "Delete the file"
	set.ConflictDeleteFileAsDid = "Delete the file, as %s did"
	set.ConflictDeleteFileAsLacks = "Delete the file, which %s does not have"
	set.ConflictFilesDeletedTooltip = promptmark.Warn("%d files will be deleted.")
	set.ConflictOneFileDeletedTooltip = promptmark.Warn("1 file will be deleted.")
	set.ConflictOpenMergeEditor = "Resolve in the merge editor"
	set.ResolvingConflictedFiles = "Resolving conflicts"
	set.ConflictManyFiles = "%d files"
	set.ConflictUsePrompt = "Use the version of %s for %s?"
	set.ConflictDeletePrompt = "Delete %s?"
	set.ConflictDeleteAsDidPrompt = "Delete %s, as %s did?"
	set.ConflictDeleteAsLacksPrompt = "Delete %s, which %s does not have?"
	set.ConflictEditedOne = "The file has been edited since the conflict. %s"
	set.ConflictEditedMany = "%d of them have been edited since the conflict. %s"
	set.ConflictEditsLost = promptmark.Warn("Those edits will be lost.")
	set.ConflictLogTake = "Use the version of %s for %s"
	set.ConflictChanged = "The conflicts have changed since the menu was opened. Open the menu again."
	set.ConflictedSubmoduleNotAlone = "The selection includes a conflicted submodule. Resolve it on its own."
	set.CheckingConflictedFiles = "Checking the conflicted files"
	// Fork: x discards the conflicted files of a mixed selection; they go back to the current side.
	set.DiscardOneConflictedRestored = "1 conflicted file will go back to the version of the current side."
	set.DiscardManyConflictedRestored = "%d conflicted files will go back to the version of the current side."
	set.DiscardOneConflictedDeleted = promptmark.Warn("1 conflicted file will be deleted, since the current side does not have it.")
	set.DiscardManyConflictedDeleted = promptmark.Warn("%d conflicted files will be deleted, since the current side does not have them.")
	// Fork: the title of discarding files from a commit (commits_files_controller.go).
	set.DiscardFileChangesTitle = "Remove from commit"
	// The merge editor (see gui/fork_merge_messages.go and gui/fork_merge_keys.go).
	set.MergeNoConflicts = "%s has no conflicts."
	set.MergeBinary = "%s is a binary file, so the merge editor can't show it."
	set.MergeSymlink = "%s is a symbolic link in at least one version, so it can't be merged line by line."
	set.MergeSymlinkInConflict = "%s is a symbolic link in at least one version, so it can't be merged line by line. Press x in Files to take one side's version."
	set.MergeSubmodule = "%s is a submodule."
	set.MergeSubmoduleInConflict = "%s is a submodule. Press x in Files to choose which commit to use."
	set.MergeNotRegular = "%s is not a regular file, so the merge editor can't show it."
	set.MergeFolderNotInRepo = "%s is not a directory inside the repository, so %s can't be opened."
	set.MergeNotHash = "Enter a commit hash, branch or tag."
	set.MergeNoSuchCommit = "\"%s\" is not a commit, branch or tag in this repository."
	set.MergeNotMerge = "This is not a merge commit."
	set.MergeTooManyParents = "Only merges with two parents are supported by this program. This merge commit has %d parents."
	set.MergeNoCommonHistory = "The two parents of this merge have no common history, so it can't be reviewed."
	set.MergeMergeBases = "Only merges with one merge base are supported by this program. This merge has %d merge bases."
	set.MergeIndexStaged = "Not saved: %s was staged outside this editor, so Git no longer lists it as conflicted."
	set.MergeIndexRemoved = "Not saved: %s was removed from the index outside this editor."
	set.MergeIndexChanged = "Not saved: the base, current or incoming version of %s in the index is no longer the one you opened."
	set.MergeMarkersDamaged = "The conflict markers at line %d are incomplete or damaged."
	set.MergeMixedConflict = "The selection includes lines inside and outside a conflict. Select one or the other."
	set.MergePartialConflict = "Select the whole conflict. Once it is resolved, you can take single lines."
	set.MergeEditAcrossConflicts = "This edit reaches into another conflict. Edit one at a time."
	set.MergeNoLinesToInsert = "There are no lines to insert."
	set.MergeInsertIntoConflict = "Take J, K or Base first, then insert lines."
	set.MergeOnlyFinalEditable = "Only Final can be edited."
	set.MergeFinalCommitEdit = "Final is a commit here, so it can't be edited."
	set.MergeFinalCommitTake = "Final is a commit here, so it can't be changed."
	set.MergeNoFinalPane = "This layout doesn't show Final. Choose another layout with \\ to take changes."
	set.MergeTakeInText = "Press Space to go back to selecting rows, then take changes."
	set.MergePartialLine = "Select whole lines to take changes."
	set.MergeFocusToInsert = "Focus J, K or Base to insert lines from it."
	set.MergeOnlyMergeTake = "Only the merge commit's lines can be taken here (x m)."
	set.MergePressEscFirst = "Press Esc to stop editing first."
	set.MergeExternalWithEdits = "Save or discard your edits before you open the merge tool."
	// Information in the bottom line of the merge editor.
	set.MergeSaved = "Saved. Stage the file in Files when it is resolved."
	set.MergeNoOtherConflicts = "No other conflicts."
	set.MergeNoOtherChanges = "No other changes."
	set.MergeDividerHint = "Divider %d   Tab Next   Arrows Resize   Enter Done"
	set.MergeSelectFilePreview = "Select a file"
	set.MergeLoading = "Loading…"
	// Titles, prompts and disabled reasons of the merge editor and its review.
	set.MergeToolTitle = "Merge tool"
	set.MergeCompareTitle = "Compare the merge with"
	set.MergeCompareCommitTitle = "Compare the merge with commit:"
	set.MergeSelectFile = "Select a file."
	set.MergeTakeTitle = "Take into Work   %d selected rows"
	set.MergeTakeLines = "%4d lines   %s"
	set.MergeLayoutTitle = "Choose a layout"
	set.MergeReferenceTitle = "Compare Final against"
	set.MergeNoCommit = "No commit for this version"
	// The names of the versions, and the words of the titles and of the status.
	set.MergeVersionBase = "Base"
	set.MergeVersionJ = "J"
	set.MergeVersionK = "K"
	set.MergeVersionFinal = "Final"
	set.MergeVersionMerge = "Merge"
	set.MergeAbsent = "(absent)"
	set.MergeVs = "vs"
	set.MergeStateReview = "Review"
	set.MergeStateUnresolved = "%d unresolved / %d"
	set.MergeStateConflict = "Conflict %d"
	set.MergeStateRows = "%d rows"
	set.MergeUnresolvedMarker = "◆ Unresolved %d   x Take"
	set.MergeModeEdit = "EDIT"
	set.MergeModeRow = "ROW"
	set.MergeModeText = "TEXT"
	// Labels of menu items.
	set.MergeChoiceOpenExternal = "Open external merge tool"
	set.MergeChoiceMergeCommit = "Merge commit"
	set.MergeChoiceAnotherCommit = "Another commit…"
	set.MergeChoiceWorkingTree = "Working tree"
	set.MergeChoiceTakeOriginal = "Take original merge"
	set.MergeChoiceDeleteRegion = "Delete region"
	set.MergeChoiceTakeJ = "Take J"
	set.MergeChoiceTakeK = "Take K"
	set.MergeChoiceRestoreBase = "Restore Base"
	set.MergeChoiceJThenK = "J followed by K"
	set.MergeChoiceKThenJ = "K followed by J"
	set.MergeChoiceInsertBefore = "Insert before Final cursor"
	set.MergeChoiceInsertAfter = "Insert after Final cursor"
	set.MergeChoiceBase = "Base"
	set.MergeChoiceJ = "J"
	set.MergeChoiceK = "K"
	set.MergeChoiceOriginalMerge = "Original merge"
	set.MergeLayoutHorizontal = "Horizontal    B / J K / F"
	set.MergeLayoutHorizontalJK = "Horizontal    J K / F"
	set.MergeLayoutVertical = "Vertical      B | J over K | F"
	set.MergeLayoutVerticalJK = "Vertical      J over K | F"
	set.MergeLayoutQuadrants = "Quadrants     B J / K F"
	set.MergeLayoutQuadrantsK = "Quadrants     B K / J F"
	set.MergeLayoutThreeInputs = "Three inputs  J B K / F"
	set.MergeLayoutBaseVsJ = "Base vs J"
	set.MergeLayoutBaseVsK = "Base vs K"
	set.MergeLayoutBaseVsFinal = "Base vs Final"
	set.MergeLayoutJVsK = "J vs K"
	set.MergeLayoutJVsFinal = "J vs Final"
	set.MergeLayoutKVsFinal = "K vs Final"
	set.MergeLayoutMergeVsFinal = "Merge vs Final"
	set.MergeLayoutResize = "Resize"
	set.MergeLayoutRestoreProportions = "Restore proportions"
	// Labels of the hints at the bottom.
	set.MergeHintText = "Text"
	set.MergeHintRow = "Row"
	set.MergeHintCopy = "Copy"
	set.MergeHintTake = "Take"
	set.MergeHintTakeJ = "Take J"
	set.MergeHintTakeK = "Take K"
	set.MergeHintBlock = "Block"
	set.MergeHintConflict = "Conflict"
	set.MergeHintEdit = "Edit"
	set.MergeHintPrevious = "Previous"
	set.MergeHintNext = "Next"
	set.MergeHintFocus = "Focus"
	set.MergeHintLayout = "Layout"
	set.MergeHintReference = "Reference"
	set.MergeHintDetails = "Details"
	set.MergeHintBack = "Back"
	set.MergeHintChoices = "Choices"
	set.MergeHintSave = "Save"
	set.MergeHintReview = "Review"
	// Fork: mark values and warnings in upstream prompts without changing their text.
	// Wording of b t and the remote branch's track action (see "Wording of messages" in Design.md).
	set.ViewBranchUpstreamOptions = "Tracking branch"
	set.ViewBranchUpstreamOptionsTooltip = "Show, set, change or remove the tracking branch of the selected branch, or reset or rebase the current branch onto it."
	set.UpstreamNotSetError = "The selected branch has no tracking branch (or the tracking branch is not stored locally)"
	set.Upstream = "Tracking branch"
	set.SetAsUpstream = "Track with the current branch"
	set.SetAsUpstreamTooltip = "Make the current branch track the selected remote branch."
	set.SetUpstreamTitle = "Tracking branch"
	// Wording of the log filters, searches and copies (see "Wording of messages" in Design.md).
	set.EnterFileName = "File or directory to filter by:"
	set.EnterAuthor = "Author to filter by (part of the name or email):"
	set.FilteringMenuTitle = "Filter the log"
	set.NoFilter = "Show all files"
	set.WillCancelExistingFilterTooltip = "This replaces the current filter."
	set.ExitTextFilterMode = "%s: Remove the filter"
	set.StartFilter = "Filter this list"
	set.StartSearch = "Search in this view"
	set.CopyFileDiffTooltip = "Copies the staged changes if there are any, otherwise the unstaged ones."
	set.ErrCannotCopyContentOfDirectory = "Only the content of a file can be copied, not of a directory."
	set.CommitHasNoMessageBody = "The commit message has only a subject."
	set.CommitHasNoTags = "The commit has no tags."
	// Wording of bisect (see "Wording of messages" in Design.md).
	set.Bisect.Mark = "Mark %s as %s"
	set.Bisect.MarkStart = "Start with %s as %s"
	set.Bisect.SkipCurrent = "Skip %s, which is checked out"
	set.Bisect.SkipSelected = "Skip %s, which is selected"
	set.Bisect.ResetOption = "End the bisect"
	set.Bisect.ResetTitle = "End the bisect?"
	set.Bisect.CompleteTitle = "End the bisect?"
	set.Bisect.ChooseTerms = "Start with other terms than good and bad…"
	set.Bisect.OldTermPrompt = `Term for older commits, instead of "good":`
	set.Bisect.NewTermPrompt = `Term for newer commits, instead of "bad":`
	set.Actions.ResetBisect = "End bisect"
	set.Actions.BisectSkip = "Skip for bisect"
	set.Actions.BisectMark = "Mark for bisect"
	// Wording of pull requests (see "Wording of messages" in Design.md).
	set.DefaultBranch = "the default branch"
	set.SelectBranch = "another branch…"
	set.SelectTargetRemote = "Which remote has the target branch?"
	set.CreatePullRequest = "Create a pull request"
	set.CreatePullRequestOptions = "Create a pull request"
	set.OpenPullRequestInBrowser = "Open the pull request in the browser"
	set.OpenPullRequestAtSelectedLine = "Open the pull request at the selected line"
	set.NoPullRequestForBranch = "No pull request was found for this branch."
	// Wording of the view settings (see "Wording of messages" in Design.md).
	set.LogMenuTitle = "Commit log"
	set.ShowGitGraph = "Show the graph"
	set.SortCommits = "Order of commits"
	set.ToggleShowGitGraphAll = "Show or hide the commits of other branches and tags (--all)"
	set.ShowGitGraphTooltip = "Show or hide the git graph in the commit log.\n\ngit.log.showGraph in the configuration sets the default."
	set.SortCommitsTooltip = "Change the sort order of the commits in the commit log.\n\ngit.log.order in the configuration sets the default."
	set.ToggleWhitespaceInDiffView = "Show or hide whitespace changes"
	set.ToggleWhitespaceInDiffViewTooltip = "Toggle whether or not whitespace changes are shown in the diff view.\n\ngit.ignoreWhitespaceInDiffView in the configuration sets the default."
	set.IncreaseContextInDiffView = "Show more lines around changes"
	set.IncreaseContextInDiffViewTooltip = "Increase the amount of the context shown around changes in the diff view.\n\ngit.diffContextSize in the configuration sets the default."
	set.DecreaseContextInDiffView = "Show fewer lines around changes"
	set.DecreaseContextInDiffViewTooltip = "Decrease the amount of the context shown around changes in the diff view.\n\ngit.diffContextSize in the configuration sets the default."
	set.IncreaseRenameSimilarityThreshold = "Require files to be more similar to show a rename"
	set.IncreaseRenameSimilarityThresholdTooltip = "Increase the similarity threshold for a deletion and addition pair to be treated as a rename.\n\ngit.renameSimilarityThreshold in the configuration sets the default."
	set.DecreaseRenameSimilarityThreshold = "Require files to be less similar to show a rename"
	set.DecreaseRenameSimilarityThresholdTooltip = "Decrease the similarity threshold for a deletion and addition pair to be treated as a rename.\n\ngit.renameSimilarityThreshold in the configuration sets the default."
	set.RenameSimilarityThresholdChanged = "Files that are at least %d%% similar are shown as renamed"
	set.SuspendApp = "Suspend lazygitk"
	set.CannotSuspendApp = "Not available on Windows."
	set.SortOrderPromptLocalBranches = "git.localBranchSortOrder in the configuration sets the default."
	set.SortOrderPromptRemoteBranches = "git.remoteBranchSortOrder in the configuration sets the default."
	set.SortByDate = "By date of the last commit"
	set.SortByRecency = "By last checkout"
	set.SortAlphabetical = "By name"

	// Wording of start-up, configuration, custom commands and messages without a key (see "Wording of messages" in Design.md).
	set.CrashReport = "lazygitk crashed. Please report it with the text below at %s"
	set.GitNotFound = "Git was not found. Install Git %s or newer."
	set.GitCannotReadVersion = "Can't read the version of Git: %s"
	set.GitTooOld = "Git %s or newer is needed. This is Git %s."
	set.NotInRepository = "%s is not in a Git repository."
	set.NotARepositoryValue = "notARepository in the configuration is %s. It must be prompt, create, skip or quit."
	set.CurrentDirectoryGone = "The current directory no longer exists."
	set.NoGitRepositoryAt = "There is no Git repository at %s."
	set.PathWithWorkTreeOrGitDir = "--path can't be used with --work-tree or --git-dir."
	set.CantOpenDirectory = "Can't open the directory %s: %s"
	set.CantWriteTempDirectory = "Can't write to the temporary directory %s."
	set.NoPanelToStartIn = "There is no panel %s to start in. Use status, branch, log or stash."
	set.ConfigCantRead = "Can't read the configuration %s: %s"
	set.ConfigHasError = "The configuration %s has an error: %s"
	set.EnumInvalid = "%s is %s. It must be one of: %s."
	set.SidePanelsNoTabs = "gui.sidePanels has a panel without tabs."
	set.SidePanelsUnknown = "gui.sidePanels has an unknown panel %s. It must be one of: %s."
	set.SidePanelsRepeated = "gui.sidePanels lists %s more than once."
	set.SidePanelsEmpty = "gui.sidePanels is empty."
	set.SidePanelsMustInclude = "gui.sidePanels must include %s."
	set.SpinnerFramesEmpty = "gui.spinner.frames is empty."
	set.SpinnerFramesWidth = "The frames in gui.spinner.frames must all have the same width."
	set.MigrationUpdated = "Updated %s for this version:"
	set.MigrationWriteFailed = "%s must be updated for this version, but it can't be written: %s"
	set.MigrationKeyFailed = "Can't update %s in %s for this version: %s"
	set.MigrationFailed = "Can't update %s for this version: %s"
	set.CustomCommandUnknownContext = "The custom command %s has an unknown context %s. It must be one of: %s."
	set.CustomCommandNoContext = "The custom command %s has no context. Use global to offer it everywhere."
	set.CustomCommandMenuFields = "The custom command %s has commandMenu, so it can only have id, key and description besides."
	set.CustomCommandPromptType = "A prompt of the custom command %s has the type %s. It must be input, menu, menuFromCommand or confirm."
	set.CustomCommandFilterInvalid = "The filter of a custom command's prompt is not a valid regular expression: %s"
	set.CustomCommandValueFormat = "The valueFormat of a custom command's prompt is not a valid template: %s"
	set.CustomCommandLabelFormat = "The labelFormat of a custom command's prompt is not a valid template: %s"
	set.CustomCommandPresetUnknown = "A prompt of a custom command has the suggestions preset %s. It must be one of: authors, branches, files, refs, remotes, remoteBranches, tags."
	set.CustomCommandPresetAndCmd = "A prompt of a custom command has both a preset and a command for suggestions. Keep only one."
	set.CredentialUsernameNamed = "Username for %s:"
	set.CredentialPasswordNamed = "Password for %s:"
	set.CredentialPassphraseNamed = "Passphrase of the SSH key %s:"
	set.CommandFailedNoOutput = "%s failed with exit code %s and printed nothing."
	set.CommandStoppedBySignal = "%s was stopped by %s."
	set.CopiedItemToast = "Copied %s"
	set.ConfirmQuit = "Quit lazygitk?"
	set.CredentialsUsername = "Username:"
	set.CredentialsPassword = "Password:"
	set.CredentialsPassphrase = "Passphrase of the SSH key:"
	set.CredentialsPIN = "PIN of the SSH key:"
	set.CredentialsToken = "Token for the SSH key:"
	set.PressEnterToReturn = "Press Enter to return to lazygitk"
	set.RangeSelectNotSupported = "Select only one item for this."
	set.FailedToOpenURL = "Can't open %s: %v"
	set.InvalidLazygitEditURL = "Can't open %s: it is not a valid lazygit-edit address."
	set.ToggleShowCommandLog = "Show or hide the command log"
	set.FocusCommandLog = "Focus the command log"
	set.CommandLogHeader = "Press %s to hide or focus this panel.\n"
	set.NotEnoughSpace = "The window is too small."
	set.NonReloadableConfigWarningTitle = "Settings changed"
	set.NonReloadableConfigWarning = "Restart lazygitk to use these settings:\n\n{{configs}}"
	set.RestoreFilesDescription = "Restore files in the working tree"
	set.RestoreFilesTooltip = "Restore whole files. What is staged stays as it is."
	set.TakeFilesDescription = "Take whole files into the working tree"
	set.RestoreSideTitle = "Restore the files from which side?"
	set.RestoreLeftItem = "Left: %s"
	set.RestoreRightItem = "Right: %s"
	set.RestorePathTitle = "Restore to which path?"
	set.RestorePathPrompt = "%s was renamed from %s."
	set.RestoreFilesQuestion = "Restore these files?"
	set.RestoreFileQuestion = "Restore this file?"
	set.RestoreFrom = "From:"
	set.RestoreReplaceLine = "Replace %s"
	set.RestoreDeleteLine = "Delete %s"
	set.RestoreCreateLine = "Create %s"
	set.RestoreAbsentLine = "%s is already absent"
	set.RestoreFromLine = " from %s"
	set.RestoreUnstagedLostMany = "Unstaged changes in them will be lost."
	set.RestoreUnstagedLostOne = "Unstaged changes in it will be lost."
	set.RestoreStagedKept = "Staged changes stay staged."
	set.RestoreChecking = "Checking the files"
	set.RestoringFiles = "Restoring %d files"
	set.RestoringFile = "Restoring %s"
	set.RestoreStopped = "Restored %d of %d files, then stopped: %w"
	set.RestoreSameDestination = "Several of the files would be restored to %s. Restore them one at a time."
	set.DiffToggleTextDescription = "Select whole rows or text"
	set.RangeNeedsShiftReason = "Select a range with Shift and the arrow keys."
	set.PressSpaceForRowsReason = "Press Space to select rows first."
	set.MoveToOtherSideDescription = "Move to the other side"
	set.ThisSideNotEditable = "This side can't be edited."
	set.OtherSideNotEditable = "The other side can't be edited. To look at it, press Esc, then F6."
	set.ReverseComparisonDescription = "Swap the sides of the comparison"
	set.ComparePreviewFiles = "Files:"
	set.ComparePreviewCompare = "Compare"
	set.ComparePreviewSwap = "Swap left and right"
	set.FilterByPatternDescription = "Filter files by pattern"
	set.FilterByPatternTitle = "Filter files by pattern:"
	set.FilesMatchedPatternSubtitle = "%d of %d files · Space separates patterns · ! excludes · ** recursive"
	set.ReviewMergeDescription = "Review the merge"
	set.MergeFilesFilter = "Filter the files of the merge"
	set.MergeNoFilesMatch = "No files match this filter."
	set.CommitViewSymlinkTo = "Symbolic link to %s"
	set.CommitViewSymlinkChanged = "Symbolic link changed from %s to %s"
	set.CommitViewMadeExecutable = "Made executable"
	set.CommitViewNoLongerExecutable = "No longer executable"
	set.GitFlowNotSetUp = "git-flow is not set up in this repository. Install it, then run git flow init."
	set.NotGitFlowBranchNamed = "%s is not a git-flow branch."
	set.CopyPullRequestURL = "Copy the URL to open or create the pull request"
	set.PullRequestURLCopiedToClipboard = "Copied the pull request's URL"
	set.CopiedCreatePullRequestURLToast = "Copied the URL that creates a pull request"
	set.CommitTipBranchTitle = "Which of the branches at this commit?"
	set.SelectOneCommitReason = "Select one commit."
	set.CommitNotBranchTipReason = "The selected commit is not the tip of a local branch."

	markUpstreamPrompts(set)
	forkOverrideVerbMismatches = overrideVerbMismatches(&upstream, set)
}
