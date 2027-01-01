package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type HelperCommon struct {
	*common.Common
	types.IGuiCommon
	IGetContexts
}

type IGetContexts interface {
	Contexts() *context.ContextTree
}

type Helpers struct {
	Refs           *RefsHelper
	Bisect         *BisectHelper
	Suggestions    *SuggestionsHelper
	Files          *FilesHelper
	WorkingTree    *WorkingTreeHelper
	BranchesHelper *BranchesHelper
	Tags           *TagsHelper
	MergeAndRebase *MergeAndRebaseHelper
	CherryPick     *CherryPickHelper
	Host           *HostHelper
	CustomPatch    *CustomPatchHelper
	GPG            *GpgHelper
	Upstream       *UpstreamHelper
	AmendHelper    *AmendHelper
	FixupHelper    *FixupHelper
	Commits        *CommitsHelper
	SuspendResume  *SuspendResumeHelper
	Snake          *SnakeHelper
	// lives in context package because our contexts need it to render to main
	Diff              *DiffHelper
	DiffLine          *DiffLineHelper
	Repos             *ReposHelper
	RecordDirectory   *RecordDirectoryHelper
	Update            *UpdateHelper
	Window            *WindowHelper
	View              *ViewHelper
	Refresh           *RefreshHelper
	Confirmation      *ConfirmationHelper
	Mode              *ModeHelper
	AppStatus         *AppStatusHelper
	InlineStatus      *InlineStatusHelper
	WindowArrangement *WindowArrangementHelper
	Search            *SearchHelper
	Worktree          *WorktreeHelper
	SubCommits        *SubCommitsHelper
	// Fork: external difftool and merge tool selection (fork_external_tool.go).
	ExternalTool *ExternalToolHelper

	// Fork: the blame view, see fork_blame_helper.go.
	Blame *BlameHelper
	// Fork: Escape stops a running command, see fork_stop_operation_helper.go.
	StopOperation *StopOperationHelper

	// Fork: the All files list (v f in Files), see fork_all_files_helper.go.
	AllFiles *AllFilesHelper
}

func NewStubHelpers() *Helpers {
	return &Helpers{
		Refs:              &RefsHelper{},
		Bisect:            &BisectHelper{},
		Suggestions:       &SuggestionsHelper{},
		Files:             &FilesHelper{},
		WorkingTree:       &WorkingTreeHelper{},
		Tags:              &TagsHelper{},
		MergeAndRebase:    &MergeAndRebaseHelper{},
		CherryPick:        &CherryPickHelper{},
		Host:              &HostHelper{},
		CustomPatch:       &CustomPatchHelper{},
		GPG:               &GpgHelper{},
		Upstream:          &UpstreamHelper{},
		AmendHelper:       &AmendHelper{},
		FixupHelper:       &FixupHelper{},
		Commits:           &CommitsHelper{},
		Snake:             &SnakeHelper{},
		Diff:              &DiffHelper{},
		DiffLine:          &DiffLineHelper{},
		Repos:             &ReposHelper{},
		RecordDirectory:   &RecordDirectoryHelper{},
		Update:            &UpdateHelper{},
		Window:            &WindowHelper{},
		View:              &ViewHelper{},
		Refresh:           &RefreshHelper{},
		Confirmation:      &ConfirmationHelper{},
		Mode:              &ModeHelper{},
		AppStatus:         &AppStatusHelper{},
		InlineStatus:      &InlineStatusHelper{},
		WindowArrangement: &WindowArrangementHelper{},
		Search:            &SearchHelper{},
		Worktree:          &WorktreeHelper{},
		SubCommits:        &SubCommitsHelper{},
		ExternalTool:      &ExternalToolHelper{},

		// Fork: the blame view, see fork_blame_helper.go.
		Blame: &BlameHelper{},
		// Fork: see fork_stop_operation_helper.go.
		StopOperation: &StopOperationHelper{},
	}
}
