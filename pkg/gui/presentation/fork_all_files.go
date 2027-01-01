package presentation

import (
	"strings"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: RenderAllFilesTree draws the All files list as Files draws its tree, except for the ignored
// folders: a closed one is one row with an arrow, and an open one is a folder of the tree with its arrow.
// Both carry the status "!!" in the default colour, as the ignored files do.
func RenderAllFilesTree(
	tree filetree.IFileTree,
	isOpenFolder func(path string) bool,
	submoduleConfigs []*models.SubmoduleConfig,
	showFileIcons bool,
	customIconsConfig *config.CustomIconsConfig,
	showRootItem bool,
	tr *i18n.TranslationSet,
) []string {
	collapsedPaths := tree.CollapsedPaths()
	return renderAux(tree.GetRoot().Raw(), collapsedPaths, -1, -1, func(node *filetree.Node[models.File], treeDepth int, visualDepth int, isCollapsed bool) string {
		fileNode := filetree.NewFileNode(node)
		file := node.File
		isClosedFolder := file != nil && file.ShortStatus == filetree.IgnoredStatus && file.DirectoryKind == models.PlainDirectory
		if isClosedFolder {
			// A closed ignored folder is a leaf of the tree, so its arrow is drawn closed here.
			return allFilesFolderLine(node, true, treeDepth, visualDepth, showFileIcons, customIconsConfig, showRootItem)
		}
		// The open folders are keyed by their path without the "./" of the root item.
		if file == nil && isOpenFolder(node.GetPath()) {
			return allFilesFolderLine(node, isCollapsed, treeDepth, visualDepth, showFileIcons, customIconsConfig, showRootItem)
		}
		return getFileLine(isCollapsed, fileNode.GetHasUnstagedChanges(), fileNode.GetHasStagedChanges(), treeDepth, visualDepth, false, showFileIcons, submoduleConfigs, node, customIconsConfig, showRootItem, tr)
	})
}

// allFilesFolderLine draws an ignored folder: its status, its arrow and its name, without a slash.
func allFilesFolderLine(
	node *filetree.Node[models.File],
	isCollapsed bool,
	treeDepth int,
	visualDepth int,
	showFileIcons bool,
	customIconsConfig *config.CustomIconsConfig,
	showRootItem bool,
) string {
	previousName, name := fileNameAtDepth(node, treeDepth, showRootItem)
	nameColor := theme.DefaultTextColor

	arrow := EXPANDED_ARROW
	if isCollapsed {
		arrow = COLLAPSED_ARROW
	}

	output := strings.Repeat("  ", visualDepth) + nameColor.Sprint(filetree.IgnoredStatus) + nameColor.Sprint(" ") + nameColor.Sprint(arrow) + " "
	if showFileIcons {
		icon := icons.IconForFile(utils.EscapeSpecialChars(name), false, false, true, customIconsConfig)
		paint := color.HEX(icon.Color, false)
		output += paint.Sprint(icon.Icon) + nameColor.Sprint(" ")
	}
	return output + styledTreeName(previousName, name, true)
}
