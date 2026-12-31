package gui

import (
	"maps"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
)

// Fork: the language that the user chose for the files of a repository (t d l, see
// controllers/fork_context_lines.go). The choices are kept in the repository's Git directory, shared by
// its worktrees, and are read when a repository is opened. They are the same for every worktree of it.

// fileHighlightAppearance is the appearance of the highlighting in this terminal, with the languages chosen
// for the repository. Every place that colours a file's text makes its appearance with it, and it is read on
// the UI thread, as the task that renders it is made.
func (gui *Gui) fileHighlightAppearance() fileHighlightAppearance {
	return fileHighlightAppearance{
		lightBackground: gui.terminalHasLightBackground(),
		trueColor:       gui.g.TrueColor(),
		choices:         gui.syntaxChoices,
	}
}

// syntaxChoicesPath is the file of the choices of the repository that is open, or "" when there is no
// repository, in which case the choices are kept for the session only.
func (gui *Gui) syntaxChoicesPath() string {
	if gui.git == nil {
		return ""
	}
	dir := gui.git.RepoPaths.RepoGitDirPath()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, highlight.ChoicesFileName)
}

// loadSyntaxChoices reads the choices of the repository that is being opened. A file that cannot be read
// is logged, and the repository has no choices until one is made. A malformed file is moved aside when the
// next choice is saved (see highlight.UpdateChoicesFile).
func (gui *Gui) loadSyntaxChoices() {
	path := gui.syntaxChoicesPath()
	if path == "" {
		gui.syntaxChoices = nil
		return
	}
	choices, err := highlight.ReadChoicesFile(gui.Fs, path)
	if err != nil {
		gui.Log.Errorf("%v", err)
	}
	gui.syntaxChoices = choices
}

// ChooseSyntaxLanguage makes the language the choice for the file's key, which the other files of its
// extension (or of its name) take too; an empty language detects it again. The choice is applied for this
// session even if it cannot be saved, and then the error is returned. A malformed file that was moved aside
// is returned as its new name. Choosing what is already chosen changes nothing.
func (gui *Gui) ChooseSyntaxLanguage(path, language string) (moved string, err error) {
	key := highlight.KeyOf(path)
	before := gui.syntaxChoices
	after := before.With(key, language)
	if after == before {
		return "", nil
	}
	choicesPath := gui.syntaxChoicesPath()
	if choicesPath == "" {
		gui.syntaxChoices = after
		return "", nil
	}
	var saved *highlight.Choices
	moved, err = highlight.UpdateChoicesFile(gui.Fs, choicesPath, func(current *highlight.Choices) *highlight.Choices {
		saved = current.With(key, language)
		return saved
	})
	if err != nil {
		// The choice is applied for this session, from what was on screen.
		gui.syntaxChoices = after
		return moved, err
	}
	// The choices as the file has them now, so that another instance's choices are kept here too.
	if maps.Equal(saved.Map(), before.Map()) {
		return moved, nil
	}
	gui.syntaxChoices = saved
	return moved, nil
}
