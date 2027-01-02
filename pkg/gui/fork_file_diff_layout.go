package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the built-in view's rows are sized from the width of the pane when they are side by side, so
// a change of that width draws the diff again. Inline text review also needs current wrap geometry.
// The line the user is reading is kept, as when the context size changes (see
// PreserveDiffPositionOnRerender).

// builtinDiffShower is a context whose selected file the built-in view shows as a diff.
type builtinDiffShower interface {
	ShowsBuiltinDiff() bool
}

// builtinFolderPageShower is a context whose selected folder the built-in view shows as a page of its files.
type builtinFolderPageShower interface {
	ShowsBuiltinFolderPage() bool
}

// showsBuiltinPage reports whether the built-in view shows the selection of the context, as a file's diff or
// as a folder's page.
func showsBuiltinPage(side any) bool {
	if shower, ok := side.(builtinFolderPageShower); ok && shower.ShowsBuiltinFolderPage() {
		return true
	}
	shower, ok := side.(builtinDiffShower)
	return ok && shower.ShowsBuiltinDiff()
}

// rerenderDiffLayoutOnWidthChange draws the diff of the main view again when the width it is laid out
// to has changed in a way that changes its side-by-side columns. It is called on each layout pass,
// including when the inline review caret needs new wrap geometry.
func (gui *Gui) rerenderDiffLayoutOnWidthChange() {
	view := gui.Views.Main
	width := gui.helpers.DiffLine.RenderWidth(view)
	oldWidth := gui.PrevLayout.DiffWidth
	gui.PrevLayout.DiffWidth = width
	if width == oldWidth {
		return
	}
	layout := gui.stateAccessor.GetBuiltinDiffViewState().Layout()
	wrap := gui.UserConfig().Gui.WrapLinesInDiffView
	// A commit's page is laid out to the width in either layout.
	showsCommitView := gui.State.Contexts.Normal.ShowsCommitView()
	if !showsCommitView && !types.SplitDiff(layout, width, wrap) && !types.SplitDiff(layout, oldWidth, wrap) {
		// Inline rows wrap in gocui. Updating the caret geometry locally avoids
		// launching another Git task when the width of the diff changes.
		if review := gui.State.Contexts.Normal.Review; review != nil {
			review.Resize(width)
		}
		return
	}
	// The render is made once the layout is settled, when the view's width is known for the render.
	gui.afterLayout(func() error {
		// The normal diff shares its window with blame. Resizing the
		// hidden diff must not replace the blame.
		if gui.mainView() != view {
			return nil
		}
		current := gui.c.Context().CurrentSide()
		if !showsBuiltinPage(current) {
			return nil
		}
		gui.helpers.DiffLine.PreserveDiffPositionOnRerender(view)
		current.HandleRenderToMain()
		return nil
	})
}
