package config

// Fork: BuiltinDiffViewState is how the built-in diff view lays out a file, and whether
// it shows the whole file. It is kept for the session, whichever diff the main view
// shows, so that a choice made in one diff holds in the next.
type BuiltinDiffViewState struct {
	wholeFile bool
	layout    DiffLayout
}

// DiffLayout says how the built-in view lays out the two versions of a file: automatically,
// chosen by the width of the pane, side by side, or inline.
type DiffLayout int

const (
	// DiffLayoutAutomatic is side by side when the pane is wide enough, and inline otherwise.
	DiffLayoutAutomatic DiffLayout = iota
	// DiffLayoutSideBySide shows the old version on the left and the new one on the right.
	DiffLayoutSideBySide
	// DiffLayoutInline shows the removed and added lines one after the other.
	DiffLayoutInline
)

// ShowsWholeFile reports whether the built-in view shows the whole file rather than the
// context around each change.
func (self *BuiltinDiffViewState) ShowsWholeFile() bool {
	return self.wholeFile
}

// ToggleWholeFile switches the built-in view between the whole file and the context size.
func (self *BuiltinDiffViewState) ToggleWholeFile() {
	self.wholeFile = !self.wholeFile
}

// Layout returns how the built-in view lays out its rows.
func (self *BuiltinDiffViewState) Layout() DiffLayout {
	return self.layout
}

// CycleLayout moves the built-in view's layout on to the next one: automatic, side by side, inline,
// and back to automatic.
func (self *BuiltinDiffViewState) CycleLayout() {
	self.layout++
	if self.layout > DiffLayoutInline {
		self.layout = DiffLayoutAutomatic
	}
}
