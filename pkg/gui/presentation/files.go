package presentation

import (
	"strings"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

const (
	EXPANDED_ARROW  = "▼"
	COLLAPSED_ARROW = "▶"
)

func RenderFileTree(
	tree filetree.IFileTree,
	submoduleConfigs []*models.SubmoduleConfig,
	showFileIcons bool,
	showNumstat bool,
	customIconsConfig *config.CustomIconsConfig,
	showRootItem bool,
	tr *i18n.TranslationSet,
) []string {
	collapsedPaths := tree.CollapsedPaths()
	return renderAux(tree.GetRoot().Raw(), collapsedPaths, -1, -1, func(node *filetree.Node[models.File], treeDepth int, visualDepth int, isCollapsed bool) string {
		fileNode := filetree.NewFileNode(node)

		return getFileLine(isCollapsed, fileNode.GetHasUnstagedChanges(), fileNode.GetHasStagedChanges(), treeDepth, visualDepth, showNumstat, showFileIcons, submoduleConfigs, node, customIconsConfig, showRootItem, tr)
	})
}

func RenderCommitFileTree(
	tree *filetree.CommitFileTreeViewModel,
	patchBuilder *patch.PatchBuilder,
	submoduleConfigs []*models.SubmoduleConfig,
	showFileIcons bool,
	customIconsConfig *config.CustomIconsConfig,
) []string {
	collapsedPaths := tree.CollapsedPaths()
	return renderAux(tree.GetRoot().Raw(), collapsedPaths, -1, -1, func(node *filetree.Node[models.CommitFile], treeDepth int, visualDepth int, isCollapsed bool) string {
		status := commitFilePatchStatus(node, tree, patchBuilder)

		return getCommitFileLine(isCollapsed, treeDepth, visualDepth, node, status, IsSubmoduleInCommit(node.File, submoduleConfigs), showFileIcons, customIconsConfig)
	})
}

// Returns the status of a commit file in terms of its inclusion in the custom patch
func commitFilePatchStatus(node *filetree.Node[models.CommitFile], tree *filetree.CommitFileTreeViewModel, patchBuilder *patch.PatchBuilder) patch.PatchStatus {
	// This is a little convoluted because we're dealing with either a leaf or a non-leaf.
	// But this code actually applies to both. If it's a leaf, the status will just
	// be whatever status it is, but if it's a non-leaf it will determine its status
	// based on the leaves of that subtree.
	// Fork: only the files the commit changed can be in the patch, so the unchanged
	// files of the full listing are left out; a folder with none of them is unselected.
	files := tree.ChangedFilesUnder(node)
	if len(files) == 0 || files[0].MergeReview {
		return patch.UNSELECTED
	}
	refName := tree.GetRef().RefName()
	if lo.EveryBy(files, func(file *models.CommitFile) bool {
		return patchBuilder.GetFileStatus(file.Path, refName) == patch.WHOLE
	}) {
		return patch.WHOLE
	} else if lo.EveryBy(files, func(file *models.CommitFile) bool {
		return patchBuilder.GetFileStatus(file.Path, refName) == patch.UNSELECTED
	}) {
		return patch.UNSELECTED
	}
	return patch.PART
}

func renderAux[T any](
	node *filetree.Node[T],
	collapsedPaths *filetree.CollapsedPaths,
	// treeDepth is the depth of the node in the actual file tree. This is different to
	// visualDepth because some directory nodes are compressed e.g. 'pkg/gui/blah' takes
	// up two tree depths, but one visual depth. We need to track these separately,
	// because indentation relies on visual depth, whereas file path truncation
	// relies on tree depth.
	treeDepth int,
	visualDepth int,
	renderLine func(*filetree.Node[T], int, int, bool) string,
) []string {
	if node == nil {
		return []string{}
	}

	isRoot := treeDepth == -1

	if node.IsFile() {
		if isRoot {
			return []string{}
		}
		return []string{renderLine(node, treeDepth, visualDepth, false)}
	}

	arr := []string{}
	if !isRoot {
		isCollapsed := collapsedPaths.IsCollapsed(node.GetInternalPath())
		arr = append(arr, renderLine(node, treeDepth, visualDepth, isCollapsed))
	}

	if collapsedPaths.IsCollapsed(node.GetInternalPath()) {
		return arr
	}

	for _, child := range node.Children {
		arr = append(arr, renderAux(child, collapsedPaths, treeDepth+1+node.CompressionLevel, visualDepth+1, renderLine)...)
	}

	return arr
}

func getFileLine(
	isCollapsed bool,
	hasUnstagedChanges bool,
	hasStagedChanges bool,
	treeDepth int,
	visualDepth int,
	showNumstat,
	showFileIcons bool,
	submoduleConfigs []*models.SubmoduleConfig,
	node *filetree.Node[models.File],
	customIconsConfig *config.CustomIconsConfig,
	showRootItem bool,
	tr *i18n.TranslationSet,
) string {
	previousName, name := fileNameAtDepth(node, treeDepth, showRootItem)
	output := ""

	var nameColor style.TextStyle

	file := node.File

	indentation := strings.Repeat("  ", visualDepth)

	if hasStagedChanges && !hasUnstagedChanges {
		nameColor = style.FgGreen
	} else if hasStagedChanges {
		nameColor = style.FgYellow
	} else {
		nameColor = theme.DefaultTextColor
	}

	if file == nil {
		output += indentation + ""
		arrow := EXPANDED_ARROW
		if isCollapsed {
			arrow = COLLAPSED_ARROW
		}

		arrowStyle := nameColor

		output += arrowStyle.Sprint(arrow) + " "
	} else {
		// Sprinting the space at the end in the specific style is for the sake of
		// when a reverse style is used in the theme, which looks ugly if you just
		// use the default style
		output += indentation + formatFileStatus(file, nameColor) + nameColor.Sprint(" ")
	}

	isSubmodule := file != nil && file.IsSubmodule(submoduleConfigs)
	isLinkedWorktree := file != nil && file.IsWorktree
	isDirectory := file == nil || file.DirectoryKind != models.NotADirectory

	if showFileIcons {
		isRemovedSubmodule := file != nil && file.DirectoryKind == models.RemovedSubmodule
		icon := icons.IconForFile(name, isSubmodule || isRemovedSubmodule, isLinkedWorktree, isDirectory, customIconsConfig)
		paint := color.HEX(icon.Color, false)
		output += paint.Sprint(icon.Icon) + nameColor.Sprint(" ")
	}

	// Fork: the name has the colours of paths rather than nameColor, so it no longer shows what
	// is staged; the status letters and the folder arrows do.
	if file != nil && file.DirectoryKind == models.PlainDirectory {
		name += "/"
	}
	output += styledTreeName(previousName, name, isDirectory || isSubmodule || isLinkedWorktree)

	if label := fileLabel(file, isSubmodule, tr); label != "" {
		output += theme.DefaultTextColor.Sprint(" (" + label + ")")
	}

	if file != nil && showNumstat {
		if lineChanges := formatLineChanges(file.LinesAdded, file.LinesDeleted); lineChanges != "" {
			output += " " + lineChanges
		}
	}

	return output
}

// fileLabel returns what to show in parentheses after the name of an entry of
// the files panel that is something other than a file or directory of this
// repo, or "" if it isn't.
func fileLabel(file *models.File, isSubmodule bool, tr *i18n.TranslationSet) string {
	switch {
	case file == nil:
		return ""
	case isSubmodule:
		return tr.SubmoduleLabel
	case file.IsWorktree:
		return tr.WorktreeLabel
	case file.DirectoryKind == models.RemovedSubmodule:
		return tr.RemovedSubmoduleLabel
	case file.DirectoryKind == models.NestedRepository:
		return tr.NestedRepositoryLabel
	default:
		return ""
	}
}

func formatFileStatus(file *models.File, restColor style.TextStyle) string {
	// Fork: an ignored file is shown in the colour of names, since it is neither a change nor new.
	if file.ShortStatus == filetree.IgnoredStatus {
		return restColor.Sprint(file.ShortStatus)
	}
	firstChar := file.ShortStatus[0:1]
	firstCharCl := style.FgGreen
	switch firstChar {
	case "?":
		firstCharCl = theme.UnstagedChangesColor
	case " ":
		firstCharCl = restColor
	}

	secondChar := file.ShortStatus[1:2]
	secondCharCl := theme.UnstagedChangesColor
	if secondChar == " " {
		secondCharCl = restColor
	}

	return firstCharCl.Sprint(firstChar) + secondCharCl.Sprint(secondChar)
}

func formatLineChanges(linesAdded, linesDeleted int) string {
	output := ""

	if linesAdded != 0 {
		output += style.FgGreen.Sprintf("+%d", linesAdded)
	}

	if linesDeleted != 0 {
		if output != "" {
			output += " "
		}
		output += style.FgRed.Sprintf("-%d", linesDeleted)
	}

	return output
}

func getCommitFileLine(
	isCollapsed bool,
	treeDepth int,
	visualDepth int,
	node *filetree.Node[models.CommitFile],
	status patch.PatchStatus,
	isFolder bool, // Fork: whether a file is drawn as a folder, as a submodule is.
	showFileIcons bool,
	customIconsConfig *config.CustomIconsConfig,
) string {
	indentation := strings.Repeat("  ", visualDepth)
	previousName, name := commitFileNameAtDepth(node, treeDepth)
	commitFile := node.File
	output := indentation

	isDirectory := commitFile == nil

	nameColor := theme.DefaultTextColor

	switch status {
	case patch.WHOLE:
		nameColor = style.FgGreen
	case patch.PART:
		nameColor = style.FgYellow
	case patch.UNSELECTED:
		nameColor = theme.DefaultTextColor
	}

	if isDirectory {
		arrow := EXPANDED_ARROW
		if isCollapsed {
			arrow = COLLAPSED_ARROW
		}

		output += nameColor.Sprint(arrow) + " "
	} else {
		var symbol string
		symbolStyle := nameColor

		switch status {
		case patch.WHOLE:
			symbol = "●"
		case patch.PART:
			symbol = "◐"
		case patch.UNSELECTED:
			symbol = commitFile.ChangeStatus
			symbolStyle = getColorForChangeStatus(symbol)
		}

		// Fork: a file the commit did not change (full listing) has no status letter;
		// a blank keeps its name aligned with the changed files.
		if symbol == "" {
			symbol = " "
		}
		if commitFile.MergeReview && status == patch.UNSELECTED {
			for _, ch := range symbol {
				part := string(ch)
				output += getColorForChangeStatus(part).Sprint(part)
			}
			output += " "
		} else {
			output += symbolStyle.Sprint(symbol) + " "
		}
	}

	isSubmodule := false
	isLinkedWorktree := false

	if showFileIcons {
		icon := icons.IconForFile(utils.EscapeSpecialChars(name), isSubmodule, isLinkedWorktree, isDirectory, customIconsConfig)
		paint := color.HEX(icon.Color, false)
		output += paint.Sprint(icon.Icon) + " "
	}

	// Fork: the name has the colours of paths rather than nameColor, so it no longer shows what
	// is in the patch; the marks, the status letters and the folder arrows do.
	output += styledTreeName(previousName, name, isDirectory || isFolder)
	return output
}

func getColorForChangeStatus(changeStatus string) style.TextStyle {
	switch changeStatus {
	case "A":
		return style.FgGreen
	case "M", "R":
		return style.FgYellow
	case "D":
		return theme.UnstagedChangesColor
	case "C":
		return style.FgCyan
	case "T":
		return style.FgMagenta
	default:
		return theme.DefaultTextColor
	}
}

// Fork: fileNameAtDepth returns the name of a node and, apart from it, the one a rename
// had ("" for any other node), so that each is styled by itself: a file name may hold the arrow
// between them.
func fileNameAtDepth(node *filetree.Node[models.File], depth int, showRootItem bool) (string, string) {
	splitName := split(node.GetInternalPath())
	if depth == 0 && splitName[0] == "." {
		if len(splitName) == 1 {
			return "", "/"
		}
		depth = 1
	}
	name := join(splitName[depth:])

	if node.File != nil && node.File.IsRename() {
		splitPrevName := filetree.SplitFileTreePath(node.File.PreviousPath, showRootItem)

		prevName := node.File.PreviousPath
		// if the file has just been renamed inside the same directory, we can shave off
		// the prefix for the previous path too. Otherwise we'll keep it unchanged
		sameParentDir := len(splitName) == len(splitPrevName) && join(splitName[0:depth]) == join(splitPrevName[0:depth])
		if sameParentDir {
			prevName = join(splitPrevName[depth:])
		}

		return prevName, name
	}

	return "", name
}

// Fork: commitFileNameAtDepth returns the name of a node and, apart from it, the one a rename
// had ("" for any other node), so that each is styled by itself: a file name may hold the arrow
// between them.
func commitFileNameAtDepth(node *filetree.Node[models.CommitFile], depth int) (string, string) {
	splitName := split(node.GetInternalPath())
	showRootItem := splitName[0] == "."
	if depth == 0 && showRootItem {
		if len(splitName) == 1 {
			return "", "/"
		}
		depth = 1
	}
	name := join(splitName[depth:])

	if node.File != nil && node.File.IsRename() {
		splitPrevName := filetree.SplitFileTreePath(node.File.PreviousPath, showRootItem)

		prevName := node.File.PreviousPath
		// if the file has just been renamed inside the same directory, we can shave off
		// the prefix for the previous path too. Otherwise we'll keep it unchanged
		sameParentDir := len(splitName) == len(splitPrevName) && join(splitName[0:depth]) == join(splitPrevName[0:depth])
		if sameParentDir {
			prevName = join(splitPrevName[depth:])
		}

		return prevName, name
	}

	return "", name
}

func split(str string) []string {
	return strings.Split(str, "/")
}

func join(strs []string) string {
	return strings.Join(strs, "/")
}
