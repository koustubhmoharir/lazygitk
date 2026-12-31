// Fork: the choices of languages are kept in a file of the repository's Git directory, which its worktrees share.
// It follows the pattern of the commit drafts (context/fork_commit_draft.go).
package highlight

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/filelock"
	"github.com/spf13/afero"
)

// ChoicesFileName is the file of the choices, in the repository's common Git directory.
const ChoicesFileName = "LAZYGITK_SYNTAX_LANGUAGES"

var errMalformedChoices = errors.New("syntax languages file is malformed")

// ReadChoicesFile reads the choices without the lock. A file that does not exist has none. The file is replaced
// atomically, so a read sees the old or the new version. A malformed file is an error here; UpdateChoicesFile is
// what moves it aside.
func ReadChoicesFile(fs afero.Fs, path string) (*Choices, error) {
	buf, err := afero.ReadFile(fs, path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error when retrieving syntax languages: %w", err)
	}
	var languages map[string]string
	if err := json.Unmarshal(buf, &languages); err != nil {
		return nil, fmt.Errorf("%w: %w", errMalformedChoices, err)
	}
	return NewChoices(languages), nil
}

// UpdateChoicesFile applies change to the choices as they are on disk, under the file's lock, and saves the
// result, so that a change made by another lazygitk instance on the repository is kept. A malformed file is
// moved aside, not overwritten, and the choices then start empty; the returned name is where it went, or "".
// On an error the file is unchanged, and the caller decides what to apply in this session.
func UpdateChoicesFile(fs afero.Fs, path string, change func(*Choices) *Choices) (moved string, err error) {
	lock, err := filelock.Acquire(path+".lock", filelock.DefaultTimeout)
	if err != nil {
		return "", err
	}
	defer func() { _ = lock.Release() }()

	choices, err := ReadChoicesFile(fs, path)
	if errors.Is(err, errMalformedChoices) {
		moved, err = utils.MoveAsideCorrupt(fs, path)
		if err != nil {
			return "", err
		}
		choices = nil
	} else if err != nil {
		return "", err
	}
	return moved, writeChoicesFile(fs, path, change(choices))
}

// writeChoicesFile writes the choices through a temporary file. Without any choices the file is removed.
func writeChoicesFile(fs afero.Fs, path string, choices *Choices) error {
	if choices == nil {
		return utils.RemoveIfExists(fs, path)
	}
	buf, err := json.MarshalIndent(choices.Map(), "", "  ")
	if err != nil {
		return err
	}
	return utils.WriteFileAtomically(fs, path, append(buf, '\n'))
}
