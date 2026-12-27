package presentation

import "github.com/jesseduffield/lazygit/pkg/gui/style"

// Fork: ChangeStatusStyle is the colour of a status letter in Commit files, for a commit's page
// (see gui/fork_commit_view_page.go).
func ChangeStatusStyle(status string) style.TextStyle {
	return getColorForChangeStatus(status)
}
