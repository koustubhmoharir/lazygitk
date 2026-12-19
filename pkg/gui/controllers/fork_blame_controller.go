package controllers

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the keys of the blame view. The blame is a main-window view, and these are its own keys:
// moving through its lines, its search and mouse, Enter and v d for the line's commit files, v b for
// the version before it, w v, y h, y d, e, and Escape, which steps back through the blames (see
// fork_blame_helper.go). The options that the diffs share, t d w, act on it through the diff's
// own key (see ToggleWhitespaceAction). The routes into the blame are in fork_blame_open.go.

type BlameController struct {
	baseController
	c *ControllerCommon
}

var _ types.IController = &BlameController{}

func NewBlameController(c *ControllerCommon) *BlameController {
	self := &BlameController{
		baseController: baseController{},
		c:              c,
	}
	return self
}

func (self *BlameController) followLine() {
	if r := self.context().Review; r != nil {
		r.FollowLine()
	}
	self.helper().UpdateSubtitle()
}

func (self *BlameController) Context() types.Context {
	return self.context()
}

func (self *BlameController) context() *context.BlameContext {
	return self.c.Contexts().Blame
}

func (self *BlameController) helper() *helpers.BlameHelper {
	return self.c.Helpers().Blame
}

func (self *BlameController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	return []*types.Binding{
		{
			Tag:       "navigation",
			Keys:      opts.GetKeys(opts.Config.Universal.PrevItem),
			CommandID: "navigation.diff.previous-line",
			Verb:      "previous-item",
			Handler:   self.moveBy(-1),
		},
		{
			Tag:       "navigation",
			Keys:      opts.GetKeys(opts.Config.Universal.NextItem),
			CommandID: "navigation.diff.next-line",
			Verb:      "next-item",
			Handler:   self.moveBy(1),
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Universal.PrevPage),
			CommandID:   "navigation.page.previous",
			Verb:        "previous-page",
			Handler:     self.pageBy(-1),
			Description: self.c.Tr.PrevPage,
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Universal.NextPage),
			CommandID:   "navigation.page.next",
			Verb:        "next-page",
			Handler:     self.pageBy(1),
			Description: self.c.Tr.NextPage,
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Universal.GotoTop),
			CommandID:   "navigation.diff.first",
			Verb:        "first-item",
			Handler:     self.gotoLine(0),
			Description: self.c.Tr.GotoTop,
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Universal.GotoBottom),
			CommandID:   "navigation.diff.last",
			Verb:        "last-item",
			Handler:     self.gotoLine(-1),
			Description: self.c.Tr.GotoBottom,
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Universal.ScrollLeft),
			CommandID:   "navigation.scroll.left",
			Verb:        "scroll-left",
			Handler:     self.scrollLeft,
			Description: self.c.Tr.ScrollLeft,
		},
		{
			Tag:         "navigation",
			Keys:        opts.GetKeys(opts.Config.Universal.ScrollRight),
			CommandID:   "navigation.scroll.right",
			Verb:        "scroll-right",
			Handler:     self.scrollRight,
			Description: self.c.Tr.ScrollRight,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Universal.StartSearch),
			CommandID:   "search.open",
			Verb:        "search",
			Handler:     self.openSearch,
			Description: self.c.Tr.StartSearch,
			Tag:         "navigation",
		},
		{
			CommandID:         "navigation.open-diff-files",
			Verb:              "view-files",
			Handler:           self.withSelectedLine(self.openCommitFiles),
			GetDisabledReason: self.committedLineReason,
			Description:       self.c.Tr.BlameOpenCommitFiles,
		},
		{
			CommandID:         "blame.show-message",
			Verb:              "show",
			Handler:           self.withSelectedLine(self.showMessage),
			GetDisabledReason: self.committedLineReason,
			Description:       self.c.Tr.BlameShowMessage,
		},
		{
			CommandID:         "blame.open",
			Verb:              "blame",
			Handler:           self.withSelectedLine(self.blamePrevious),
			GetDisabledReason: self.previousReason,
			Description:       self.c.Tr.BlamePrevious,
		},
		{
			CommandID:         "commits.show-selected",
			Verb:              "show",
			Handler:           self.withSelectedLine(self.showCommitInCommits),
			GetDisabledReason: self.committedLineReason,
			Description:       self.c.Tr.ShowInCommits,
		},
		{
			CommandID:         "clipboard.copy-commit-hash",
			Verb:              "copy",
			Handler:           self.withSelectedLine(self.copyCommitHash),
			GetDisabledReason: self.committedLineReason,
			Description:       self.c.Tr.CopyCommitHashToClipboard,
		},
		{
			CommandID:   "clipboard.copy-diff-selection",
			Verb:        "copy",
			Handler:     self.withSelectedLine(self.copyLineText),
			Description: self.c.Tr.BlameCopyLine,
		},
		{
			CommandID:         "file.edit-line",
			Verb:              "edit",
			Handler:           self.editAtLine,
			GetDisabledReason: self.editReason,
			Description:       self.c.Tr.BlameEditAtLine,
		},
		{
			CommandID:   "navigation.return-files",
			Verb:        "return-to-files",
			Keys:        opts.GetKeys(opts.Config.Universal.Return),
			Handler:     self.Escape,
			Description: self.c.Tr.ReturnToFilesPanel,
		},
	}
}

func (self *BlameController) GetMouseKeybindings(opts types.KeybindingsOpts) []*gocui.ViewMouseBinding {
	click := func(mod gocui.Modifier) *gocui.ViewMouseBinding {
		return &gocui.ViewMouseBinding{
			ViewName: self.context().GetViewName(),
			Key:      gocui.MouseLeft,
			Modifier: mod,
			Handler: func(opts gocui.ViewMouseBindingOpts) error {
				if r := self.context().Review; r != nil {
					r.Click(opts.X, opts.Y, mod != gocui.ModNone, opts.IsDoubleClick && mod == gocui.ModNone)
				}
				return nil
			},
		}
	}
	return []*gocui.ViewMouseBinding{
		{
			ViewName: self.context().GetViewName(),
			Key:      gocui.MouseWheelUp,
			Handler: func(gocui.ViewMouseBindingOpts) error {
				self.context().GetViewTrait().ScrollUp(self.c.UserConfig().Gui.ScrollHeight)
				return nil
			},
		},
		{
			ViewName: self.context().GetViewName(),
			Key:      gocui.MouseWheelDown,
			Handler: func(gocui.ViewMouseBindingOpts) error {
				self.context().GetViewTrait().ScrollDown(self.c.UserConfig().Gui.ScrollHeight)
				return nil
			},
		},
		click(gocui.ModNone), click(gocui.ModShift), click(gocui.ModMotion),
	}
}

// GetOnFocus draws the blame, which is the top of the stack, when the focus comes to it: from the pane
// it was opened from, or back from the commit files it listed.
func (self *BlameController) GetOnFocus() func(types.OnFocusOpts) {
	return func(types.OnFocusOpts) {
		self.helper().Show()
	}
}

// GetOnFocusLost remembers where the blame was left. Moving to any pane other than the commit files
// that this blame lists leaves the blames altogether, as leaving a focused diff does.
func (self *BlameController) GetOnFocusLost() func(types.OnFocusLostOpts) {
	return func(opts types.OnFocusLostOpts) {
		self.helper().SaveTop()
		if opts.NewContextKey != context.COMMIT_FILES_CONTEXT_KEY {
			self.helper().Leave()
		}
	}
}

// GetOnRenderToMain redraws the blame when a render of the main view is asked for while it is shown,
// as the diff options do when they change, keeping the line selected.
func (self *BlameController) GetOnRenderToMain() func() {
	return func() {
		self.helper().Redraw()
	}
}

func (self *BlameController) Escape() error {
	if r := self.context().Review; r != nil && r.Selected() {
		r.Clear()
		return nil
	}
	self.helper().StepBack()
	return nil
}

func (self *BlameController) scrollLeft() error {
	self.context().GetViewTrait().ScrollLeft()
	return nil
}

func (self *BlameController) scrollRight() error {
	self.context().GetViewTrait().ScrollRight()
	return nil
}

func (self *BlameController) moveBy(delta int) func() error {
	return func() error {
		result := self.context().Result()
		if result == nil {
			return nil
		}
		self.context().GetViewTrait().FocusPoint(blame.ClampLine(self.selectedIndex()+delta, len(result.Lines)), true)
		self.followLine()
		return nil
	}
}

func (self *BlameController) pageBy(pages int) func() error {
	return func() error {
		return self.moveBy(pages * self.context().GetViewTrait().PageDelta())()
	}
}

// gotoLine selects a line, counted from the top, or from the bottom for a negative index.
func (self *BlameController) gotoLine(index int) func() error {
	return func() error {
		result := self.context().Result()
		if result == nil || len(result.Lines) == 0 {
			return nil
		}
		target := index
		if index < 0 {
			target = len(result.Lines) - 1
		}
		self.context().GetViewTrait().FocusPoint(target, true)
		self.followLine()
		return nil
	}
}

func (self *BlameController) selectedIndex() int {
	result := self.context().Result()
	if result == nil || len(result.Lines) == 0 {
		return 0
	}
	return min(self.context().GetViewTrait().SelectedLineIdx(), len(result.Lines)-1)
}

// withSelectedLine runs a handler on the line the cursor is on, when there is one.
func (self *BlameController) withSelectedLine(handler func(git_commands.BlameLine) error) func() error {
	return func() error {
		_, line, ok := self.helper().SelectedLine()
		if !ok {
			return nil
		}
		return handler(line)
	}
}

func (self *BlameController) openCommitFiles(line git_commands.BlameLine) error {
	self.helper().OpenCommitFiles(line)
	return nil
}

func (self *BlameController) blamePrevious(line git_commands.BlameLine) error {
	return self.helper().ShowPrevious(self.selectedIndex())
}

func (self *BlameController) showCommitInCommits(line git_commands.BlameLine) error {
	return showCommitInCommits(self.c, line.CommitHash)
}

func (self *BlameController) copyCommitHash(line git_commands.BlameLine) error {
	return self.c.OS().CopyToClipboard(line.CommitHash)
}

func (self *BlameController) copyLineText(line git_commands.BlameLine) error {
	return self.c.OS().CopyToClipboard(line.Text)
}

func (self *BlameController) editAtLine() error {
	index, _, ok := self.helper().SelectedLine()
	if !ok {
		return nil
	}
	// The working file is the blamed version, so its lines are numbered as the blame numbers them. The
	// file is the blamed path, which differs from the line's own path when the file was renamed.
	frame, _ := self.context().Stack().Top()
	return self.c.Helpers().Files.EditFileAtLine(frame.Version.Path, index+1)
}

// openSearch searches the blame's lines, as the main view's search does.
func (self *BlameController) openSearch() error {
	self.c.Helpers().Search.OpenSearchPrompt(self.context())
	return nil
}

// showMessage opens the selected commit's message without rendering its diff.
func (self *BlameController) showMessage(line git_commands.BlameLine) error {
	message, err := self.c.Git().Commit.GetCommitMessage(line.CommitHash)
	if err != nil {
		return err
	}
	commit := self.context().Result().Commits[line.CommitHash]
	date := time.Unix(commit.AuthorTime, 0)
	if zone, err := time.Parse("-0700", commit.AuthorTimezone); err == nil {
		date = date.In(zone.Location())
	}
	text := fmt.Sprintf("%s\n%s <%s>\n%s\n\n%s", line.CommitHash, commit.AuthorName, commit.AuthorMail, date.Format("2006-01-02 15:04:05 -0700"), message)
	self.c.Alert(self.c.Tr.BlameShowMessage, strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return '�'
		}
		return r
	}, text))
	return nil
}
