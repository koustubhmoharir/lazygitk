package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type WorkingTreeContext struct {
	*filetree.FileTreeViewModel
	*ListContextTrait

	// Fork: the comparison the built-in view shows for a working file, kept for the session
	// (see fork_working_file.go).
	comparison git_commands.WorkingFileComparison
	// Fork: the editing of the working file the built-in view shows, when it has one (see
	// fork_working_file.go).
	edit *filediff.EditSession
	// Fork: asks before the editing of the working file is left, and calls the function when it may be (see GuardLeaving).
	// leaveGuard asks before the editing is left, from the focus it is left from (nil for the focused view).
	leaveGuard func(focus types.Context, then func())
	// Fork: whether the built-in view is the diff renderer that is current.
	builtinDiffSelected func() bool
	// Fork: inspect is what Enter does on the selected entry (see SetInspect).
	inspect func() error
}

var (
	_ types.IListContext        = (*WorkingTreeContext)(nil)
	_ types.IFilterableContext  = (*WorkingTreeContext)(nil)
	_ types.DiffMainViewContext = (*WorkingTreeContext)(nil)
)

func (self *WorkingTreeContext) GetDiffMainViewType() types.DiffMainViewType {
	return types.DiffMainViewTypeStaging
}

func NewWorkingTreeContext(c *ContextCommon) *WorkingTreeContext {
	viewModel := filetree.NewFileTreeViewModel(
		func() []*models.File { return c.Model().Files },
		c.Common,
		c.UserConfig().Gui.ShowFileTree,
	)

	getDisplayStrings := func(_ int, _ int) [][]string {
		if viewModel.Glob() != nil && viewModel.MatchCount() == 0 {
			return [][]string{{"No matching files"}}
		}
		showFileIcons := icons.IsIconEnabled() && c.UserConfig().Gui.ShowFileIcons
		showNumstat := c.UserConfig().Gui.ShowNumstatInFilesView
		lines := presentation.RenderFileTree(viewModel, c.Model().Submodules, showFileIcons, showNumstat, &c.UserConfig().Gui.CustomIcons, c.UserConfig().Gui.ShowRootItemInFileTree, c.Tr)
		return lo.Map(lines, func(line string, _ int) []string {
			return []string{line}
		})
	}

	ctx := &WorkingTreeContext{
		builtinDiffSelected: func() bool { return c.State().GetDiffRendererConfigManager().IsBuiltinSelected() },
		FileTreeViewModel:   viewModel,
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
				View:       c.Views().Files,
				WindowName: "files",
				Key:        FILES_CONTEXT_KEY,
				Kind:       types.SIDE_CONTEXT,
				Focusable:  true,
			})),
			ListRenderer: ListRenderer{
				list:              viewModel,
				getDisplayStrings: getDisplayStrings,
			},
			c: c,
		},
	}

	return ctx
}
