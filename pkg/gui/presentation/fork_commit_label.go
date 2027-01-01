package presentation

import (
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// CommitLabel names a commit in a prompt by its short hash and its subject in
// quotes, as `H "S"`. The subject is a commit message, so it is made safe for
// a prompt and shortened. A commit without a subject is named by its hash only.
func CommitLabel(hash string, subject string) string {
	label := promptmark.Hash(utils.ShortHash(hash))
	if subject == "" {
		return label
	}
	return label + ` "` + CommitSubject(subject) + `"`
}

// CommitSubject is a commit subject made safe for a prompt and shortened to fit one.
func CommitSubject(subject string) string {
	return utils.TruncateWithEllipsis(MergeSafe(subject), 50)
}
