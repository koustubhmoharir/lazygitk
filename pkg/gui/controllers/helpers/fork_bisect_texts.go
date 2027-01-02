package helpers

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: the texts about a bisect that name commits or the branch it started on. The
// questions are built here so that they can be tested without a running bisect.

var commitHashPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// CommitLabel names a commit by its short hash and its subject, as a prompt does. The subject
// comes from the loaded commits, or from Git when the commit is further back than they go. Without
// a subject, the hash stands alone.
func (self *BisectHelper) CommitLabel(hash string) string {
	subject := ""
	if commit, ok := lo.Find(self.c.Model().Commits, func(commit *models.Commit) bool {
		return commit.Hash() == hash
	}); ok {
		subject = commit.Name
	} else if gitSubject, err := self.c.Git().Commit.GetCommitSubject(hash); err == nil {
		subject = gitSubject
	}
	return bisectCommitLabel(hash, subject)
}

func bisectCommitLabel(hash string, subject string) string {
	label := promptmark.Hash(utils.ShortHash(hash))
	if subject != "" {
		label += " " + presentation.CommitSubject(subject)
	}
	return label
}

// EndPrompt is the question that ends the bisect described by info.
func (self *BisectHelper) EndPrompt(info *git_commands.BisectInfo) string {
	return bisectEndPrompt(self.c.Tr, info.GetStartHash(), otherBisectTerms(info), self.CommitLabel)
}

// FirstBadPrompt is the question after the bisect has found the first bad commit, or the
// commits that may be it when some were skipped. candidates are the hashes of those commits.
func (self *BisectHelper) FirstBadPrompt(info *git_commands.BisectInfo, candidates []string) string {
	return bisectFirstBadPrompt(self.c.Tr, info.GetStartHash(), info.NewTerm(), candidates, self.CommitLabel)
}

func otherBisectTerms(info *git_commands.BisectInfo) bool {
	return info.NewTerm() != "bad" || info.OldTerm() != "good"
}

func bisectEndPrompt(tr *i18n.TranslationSet, start string, otherTerms bool, label func(string) string) string {
	if otherTerms {
		return fmt.Sprintf(tr.BisectEndPromptOtherTerms, bisectStartPhrase(tr, start, label))
	}
	return fmt.Sprintf(tr.BisectEndPrompt, bisectStartPhrase(tr, start, label))
}

func bisectFirstBadPrompt(tr *i18n.TranslationSet, start string, newTerm string, candidates []string, label func(string) string) string {
	startPhrase := bisectStartPhrase(tr, start, label)
	if len(candidates) == 1 {
		return fmt.Sprintf(tr.BisectFirstBad, label(candidates[0]), newTerm, startPhrase)
	}
	lines := make([]string, len(candidates))
	for i, hash := range candidates {
		lines[i] = fmt.Sprintf("%d. %s", i+1, label(hash))
	}
	return fmt.Sprintf(tr.BisectFirstBadSkipped, newTerm, strings.Join(lines, "\n"), startPhrase)
}

// bisectStartPhrase names where the bisect started, which is where Git checks out again: a
// branch, or a commit when HEAD was detached. Without a start, it is only described.
func bisectStartPhrase(tr *i18n.TranslationSet, start string, label func(string) string) string {
	switch {
	case start == "":
		return tr.BisectStartUnknown
	case commitHashPattern.MatchString(start):
		return label(start)
	default:
		return promptmark.Branch(ShortBranchName(start))
	}
}
