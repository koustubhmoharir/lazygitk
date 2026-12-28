package presentation

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: styledTreeName returns the name of an entry of a file tree in the colours of paths, over
// the default text. previousName is the name a rename had, and "" for any other entry.
func styledTreeName(previousName string, name string, isFolder bool) string {
	stylePath := theme.Paths.File
	if isFolder {
		stylePath = theme.Paths.Folder
	}
	styled := func(path string) string {
		return stylePath(utils.EscapeSpecialChars(path), theme.DefaultTextColor)
	}

	if previousName == "" {
		return styled(name)
	}
	return styled(previousName) + theme.DefaultTextColor.Sprint(" → ") + styled(name)
}

// Fork: IsSubmoduleInCommit reports whether a file of a commit is a submodule, as far as is known:
// the full listing marks submodules, and the listing of changed files is compared with the
// submodules that the repository has now. file is nil for a folder.
func IsSubmoduleInCommit(file *models.CommitFile, configs []*models.SubmoduleConfig) bool {
	return file != nil && (file.Submodule || lo.ContainsBy(configs, func(config *models.SubmoduleConfig) bool {
		return config.FullPath() == file.Path
	}))
}
