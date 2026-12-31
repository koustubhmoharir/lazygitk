package controllers

import (
	"fmt"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: t d a switches the built-in view between the whole file and the context size (see
// ContextLinesController). It is about that view alone, so it is crossed out where the main
// view shows another diff, and its state is a checkbox in the t d menu.

// ToggleWholeFile switches between the whole file and the context size, and re-renders the
// diff with the choice.
func (self *ContextLinesController) ToggleWholeFile() error {
	if self.showsCommitView() {
		return self.openCommitViewFileWhole()
	}
	manager := self.c.State().GetBuiltinDiffViewState()
	manager.ToggleWholeFile()
	if manager.ShowsWholeFile() {
		self.c.Toast(self.c.Tr.DiffWholeFileShown)
	} else {
		self.c.Toast(fmt.Sprintf(self.c.Tr.DiffContextShown, self.c.UserConfig().Git.DiffContextSize))
	}
	return self.rerender()
}

// canToggleWholeFile is the disabled reason for t d a: the switch changes only the built-in
// view, so it applies only while that shows the main view's file.
func (self *ContextLinesController) canToggleWholeFile() *types.DisabledReason {
	if self.showsCommitView() {
		if review := self.focusedCommitViewReview(); review == nil || review.Enter() == context.CommitViewEnterNothing {
			return &types.DisabledReason{Text: self.c.Tr.WholeFileNeedsFileReason}
		}
		return nil
	}
	if !self.showsBuiltinDiff() {
		return &types.DisabledReason{Text: self.c.Tr.WholeFileNeedsBuiltinDiffReason}
	}
	return nil
}

// wholeFileChecked is the state that the menu shows for t d a, which a commit's page doesn't have:
// there the key opens a file.
func (self *ContextLinesController) wholeFileChecked() bool {
	return !self.showsCommitView() && self.c.State().GetBuiltinDiffViewState().ShowsWholeFile()
}

// showsCommitView reports whether the main view shows a commit's page.
func (self *ContextLinesController) showsCommitView() bool {
	return self.c.Contexts().Normal.ShowsCommitView() && self.showsBuiltinDiff()
}

// focusedCommitViewReview returns the review of the focused page, or nil.
func (self *ContextLinesController) focusedCommitViewReview() *context.DiffReview {
	pane := self.c.Contexts().Normal
	// The focused view, or the one a menu is over.
	if self.c.Context().CurrentStatic().GetKey() != pane.GetKey() || pane.Review == nil || pane.Review.Enter == nil {
		return nil
	}
	return pane.Review
}

// openCommitViewFileWhole opens the file under the page's cursor as Enter does, showing the whole
// file, which turns that choice on. A line of the file list opens its file.
func (self *ContextLinesController) openCommitViewFileWhole() error {
	review := self.focusedCommitViewReview()
	if review == nil {
		return nil
	}
	target := review.Target()
	// A folder of Files opens its submodules as Enter does in Files.
	folderPage := self.c.Contexts().Normal.ShowsFolderPage()
	switch {
	case target == nil:
		return nil
	case target.Submodule && !self.c.Contexts().Normal.ShowsWorkingFolder():
		self.c.Toast(self.c.Tr.CommitViewSubmoduleNotOpened)
		return nil
	}
	if target.ListPath != "" {
		target = &context.CommitViewTarget{Path: target.ListPath}
	}
	// The whole file has no folded rows; the row of one stands for the line after it.
	if line := target.Line; line != nil && line.Info.Type == types.DiffLineHunkHeader {
		line.Info.Type = types.DiffLineContext
	}
	manager := self.c.State().GetBuiltinDiffViewState()
	if !manager.ShowsWholeFile() {
		manager.ToggleWholeFile()
		self.c.Toast(self.c.Tr.DiffWholeFileShown)
	}
	pane := self.c.Contexts().Normal
	controller := NewMainViewController(self.c, pane, self.c.Contexts().NormalSecondary)
	if folderPage {
		return controller.enterFolderFile(review, target)
	}
	controller.openCommitViewFile(review, target)
	return nil
}

// CycleLayout moves the built-in view on to its next layout, automatic, side by side or inline, and
// draws the diff again with it, keeping the line the user is reading.
func (self *ContextLinesController) CycleLayout() error {
	self.c.State().GetBuiltinDiffViewState().CycleLayout()
	self.c.Toast(fmt.Sprintf(self.c.Tr.DiffLayoutChanged, self.layoutName()))
	return self.rerender()
}

// canCycleLayout is the disabled reason for the layout key: the layout is the built-in view's alone,
// so the key applies only while that shows the main view's file.
func (self *ContextLinesController) canCycleLayout() *types.DisabledReason {
	if !self.showsBuiltinDiff() {
		return &types.DisabledReason{Text: self.c.Tr.DiffLayoutNeedsBuiltinDiffReason}
	}
	return nil
}

// layoutName names the current layout for the menu and the toast.
func (self *ContextLinesController) layoutName() string {
	switch self.c.State().GetBuiltinDiffViewState().Layout() {
	case config.DiffLayoutSideBySide:
		return self.c.Tr.DiffLayoutSideBySide
	case config.DiffLayoutInline:
		return self.c.Tr.DiffLayoutInline
	default:
		return self.c.Tr.DiffLayoutAutomatic
	}
}

// builtinDiffShower is a side panel whose selected file the built-in view shows as a diff: the
// commit files and the working tree.
type builtinDiffShower interface {
	ShowsBuiltinDiff() bool
}

// showsBuiltinDiff reports whether the main view shows a file, or a folder's page of its files, in the
// built-in view, which is what the side panel beneath it is showing.
func (self *ContextLinesController) showsBuiltinDiff() bool {
	side := self.c.Context().CurrentSide()
	if shower, ok := side.(builtinFolderPageShower); ok && shower.ShowsBuiltinFolderPage() {
		return true
	}
	shower, ok := side.(builtinDiffShower)
	return ok && shower.ShowsBuiltinDiff()
}

// builtinFolderPageShower is a side panel whose selected folder the built-in view shows as a page of its files.
type builtinFolderPageShower interface {
	ShowsBuiltinFolderPage() bool
}

// SyntaxLanguage opens the menu of the languages that the file's text is coloured as, with the one that is
// chosen now marked. A choice applies to every file with the same key (see highlight.KeyOf). The menu is
// filtered by typing, since its items have no keys.
func (self *ContextLinesController) SyntaxLanguage() error {
	path, language, reason := self.syntaxFile()
	if reason != nil {
		return nil
	}
	tr := self.c.Tr
	chosen, hasChoice := self.c.State().GetSyntaxChoices().Language(highlight.KeyOf(path))
	choose := func(name string) func() error {
		return func() error { return self.chooseSyntaxLanguage(path, name, language.Detected) }
	}
	items := []*types.MenuItem{
		{
			LabelColumns: []string{tr.SyntaxDetectAutomatically, self.languageLabel(language.Detected)},
			OnPress:      choose(""),
			Widget:       types.MakeMenuRadioButton(!hasChoice),
		},
		{
			LabelColumns: []string{tr.SyntaxPlainText, ""},
			OnPress:      choose(highlight.PlainText),
			Widget:       types.MakeMenuRadioButton(hasChoice && chosen == highlight.PlainText),
		},
	}
	initial := 0
	if hasChoice && chosen == highlight.PlainText {
		initial = 1
	}
	for _, name := range highlight.Languages() {
		if hasChoice && chosen == name {
			initial = len(items)
		}
		items = append(items, &types.MenuItem{
			LabelColumns: []string{name, ""},
			OnPress:      choose(name),
			Widget:       types.MakeMenuRadioButton(hasChoice && chosen == name),
		})
	}

	name, isExtension := self.syntaxFileName(path)
	title := tr.SyntaxLanguageTitleName
	if isExtension {
		title = tr.SyntaxLanguageTitleExtension
	}
	return self.c.Menu(types.CreateMenuOptions{
		Title:           utils.ResolvePlaceholderString(title, map[string]string{"file": name, "language": self.languageLabelNow(language.Applied)}),
		Items:           items,
		InitialIndex:    initial,
		FilterAsYouType: true,
	})
}

// chooseSyntaxLanguage makes the language the choice for the file's extension or name, and colours the view
// again with it. The toast says what the files are coloured as. An empty language detects it again, and
// detected is the language that the file's text is detected as, which the toast names then.
func (self *ContextLinesController) chooseSyntaxLanguage(path, language, detected string) error {
	moved, err := self.c.State().ChooseSyntaxLanguage(path, language)
	if moved != "" {
		self.c.ErrorToast(utils.ResolvePlaceholderString(self.c.Tr.SyntaxLanguagesMovedAside, map[string]string{"path": moved}))
	}
	if err != nil {
		self.c.ErrorToast(utils.ResolvePlaceholderString(self.c.Tr.SyntaxLanguageNotSaved, map[string]string{"error": err.Error()}))
	} else {
		self.c.Toast(self.syntaxLanguageToast(path, language, detected))
	}
	// A blame is a main pane of its own, so what is beneath it is not the thing to draw again.
	if blame := self.c.Contexts().Blame; blame.Review != nil {
		blame.HandleRenderToMain()
		return nil
	}
	return self.rerender()
}

// syntaxLanguageToast says what the files of the file's key are coloured as now.
func (self *ContextLinesController) syntaxLanguageToast(path, language, detected string) string {
	tr := self.c.Tr
	name, isExtension := self.syntaxFileName(path)
	data := map[string]string{"file": name}
	var template string
	switch {
	case language == highlight.PlainText:
		template = lo.Ternary(isExtension, tr.SyntaxLanguagePlainFiles, tr.SyntaxLanguagePlainFile)
	case language == "":
		data["language"] = self.languageLabelNow(detected)
		template = lo.Ternary(isExtension, tr.SyntaxLanguageDetectedFiles, tr.SyntaxLanguageDetectedFile)
	default:
		data["language"] = language
		template = lo.Ternary(isExtension, tr.SyntaxLanguageSetFiles, tr.SyntaxLanguageSetFile)
	}
	return utils.ResolvePlaceholderString(template, data)
}

// canSyntaxLanguage is the disabled reason for t d l: there is a file's text to colour only where one is shown.
func (self *ContextLinesController) canSyntaxLanguage() *types.DisabledReason {
	_, _, reason := self.syntaxFile()
	return reason
}

// syntaxFile returns the file whose text the main view shows, and the language its renderer found for it. On a
// commit's page, which shows many files, it is the file under the cursor, and the page must be focused to tell.
func (self *ContextLinesController) syntaxFile() (string, highlight.FileLanguage, *types.DisabledReason) {
	noText := &types.DisabledReason{Text: self.c.Tr.SyntaxLanguageNeedsFileReason}
	if self.showsCommitView() {
		review := self.focusedCommitViewReview()
		if review == nil || review.Target == nil {
			return "", highlight.FileLanguage{}, &types.DisabledReason{Text: self.c.Tr.SyntaxLanguageFocusPageReason}
		}
		target := review.Target()
		if target == nil || (target.ListPath == "" && target.Path == "") {
			return "", highlight.FileLanguage{}, &types.DisabledReason{Text: self.c.Tr.SyntaxLanguageFocusPageReason}
		}
		path := target.Path
		if target.ListPath != "" {
			path = target.ListPath
		}
		if target.Submodule || review.Language == nil {
			return "", highlight.FileLanguage{}, noText
		}
		language, ok := review.Language(path)
		if !ok {
			return "", highlight.FileLanguage{}, noText
		}
		return path, language, nil
	}
	// A blame shows the text of a file, and so does a file's content, which has no review.
	if blame := self.c.Contexts().Blame; blame.Review != nil {
		path, language := blame.Review.SyntaxFile()
		return path, language, nil
	}
	pane := self.c.Contexts().Normal
	if content := pane.FileContent(); content != nil {
		return content.Path, content.Language, nil
	}
	if !self.showsBuiltinDiff() || pane.Review == nil || pane.Review.Path == "" || pane.Review.Language == nil {
		return "", highlight.FileLanguage{}, noText
	}
	language, ok := pane.Review.Language(pane.Review.Path)
	if !ok {
		return "", highlight.FileLanguage{}, noText
	}
	return pane.Review.Path, language, nil
}

// syntaxFileName names the file for the menu and the toast: its extension, with its dot, for the files of an
// extension, or else its name as the file has it.
func (self *ContextLinesController) syntaxFileName(path string) (string, bool) {
	if highlight.HasExtension(path) {
		return highlight.KeyOf(path), true
	}
	return filepath.Base(path), false
}

// languageLabel names a language for the menu: the language's name, or "Plain text".
func (self *ContextLinesController) languageLabel(language string) string {
	if language == highlight.PlainText {
		return self.c.Tr.SyntaxPlainText
	}
	return language
}

// languageLabelNow names a language within the title or a toast: its name, or "plain text".
func (self *ContextLinesController) languageLabelNow(language string) string {
	if language == highlight.PlainText {
		return self.c.Tr.SyntaxPlainTextNow
	}
	return language
}
