package context

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
)

func globTitle(title string, filter filetree.GlobFilter) string {
	if filter.Glob() == nil {
		return title
	}
	return fmt.Sprintf("%d/%d %s · %s", filter.MatchCount(), filter.FileCount(), filter.Glob(), title)
}

func (self *WorkingTreeContext) HandleRender() {
	self.ListContextTrait.HandleRender()
	v := self.GetView()
	title := globTitle(self.ListContextTrait.c.Tr.FilesTitle, self)
	v.Title = title
	if len(v.Tabs) > v.TabIndex && v.TabIndex >= 0 {
		v.Tabs[v.TabIndex] = title
	}
}

func (self *CommitFilesContext) HandleRender() {
	self.ListContextTrait.HandleRender()
	self.GetView().Title = self.Title()
}
