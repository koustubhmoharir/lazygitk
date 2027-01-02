package helpers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// InTheWayError words the refusal of an action because a commit has a file or a
// directory where a submodule is checked out. start is the beginning that says
// what was refused: a template with {{.commit}} and the placeholders of args. Any
// other error is returned as it is.
func InTheWayError(tr *i18n.TranslationSet, start string, args map[string]string, err error) error {
	var way *git_commands.SubmoduleInTheWay
	if !errors.As(err, &way) {
		return err
	}
	object := tr.SubmoduleInTheWayDirectory
	if way.IsFile {
		object = tr.SubmoduleInTheWayFile
	}
	end := utils.ResolvePlaceholderString(tr.SubmoduleInTheWayEnd, map[string]string{
		"object": utils.ResolvePlaceholderString(object, map[string]string{"path": way.At}),
		"path":   way.Path,
	})
	commit := utils.ShortHash(way.Hash)
	if way.Subject != "" {
		commit += " " + presentation.CommitSubject(way.Subject)
	}
	values := map[string]string{"commit": commit}
	for key, value := range args {
		values[key] = value
	}
	return errors.New(utils.ResolvePlaceholderString(start, values) + " " + end)
}
