package presentation

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
)

// RenderDirDiffTree renders the list of n d as a commit's files, which have no patch there.
func RenderDirDiffTree(tree *filetree.CommitFileTreeViewModel, showFileIcons bool, customIconsConfig *config.CustomIconsConfig) []string {
	return renderAux(tree.GetRoot().Raw(), tree.CollapsedPaths(), -1, -1, func(node *filetree.Node[models.CommitFile], treeDepth int, visualDepth int, isCollapsed bool) string {
		return getCommitFileLine(isCollapsed, treeDepth, visualDepth, node, patch.UNSELECTED, false, showFileIcons, customIconsConfig)
	})
}
