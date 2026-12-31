package filediff

import (
	"cmp"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
)

// Reading is what a render read of the two sides of a session: the documents it drew the rows
// from, and the state of what each side is saved to, which a save compares with. A side that is
// edited is not read again, so its document is the edited one, and the state it was loaded in is
// kept.
type Reading struct {
	Old, New Document
	Index    git_commands.TreeEntry
	Working  git_commands.SideContent
	// Files are the files of a session of two files, per side.
	Files [2]git_commands.SideContent
	// Modes are the modes the sides' files have, "" for a side with no file.
	Modes [2]string
	// Differ, when set, is what matched the two versions, and is the session's from now on.
	Differ *Differ
}

// EditSession is the editing of one comparison in the built-in view: of a working file, or of two
// files on disk. It holds the versions the view shows, an edit Buffer for each side that can be
// edited, what each side's target held when it was last loaded or saved, and the side that the
// edit keys act on. It owns no git or GUI state; the view changes it on the UI thread only.
//
// Two files are both edited. Of a working file, which sides can be edited follows the comparison.
// Committed and Working edits the working file (the new side). Committed and Staged edits the
// index (the new side). Staged and Working edits both, with the index as the old side and the
// working file as the new one.
type EditSession struct {
	headHash   string
	path       string
	titlePath  string
	comparison git_commands.WorkingFileComparison
	// files, when set, are the absolute paths of the two files compared, and disk is what each held
	// when it was last loaded or saved. comparison, index and working are then not used. A side
	// with an empty path has typed text and no file yet.
	files *[2]string
	disk  [2]git_commands.SideContent
	// matcher is the one the rows are laid out with, as the last reading was made.
	matcher LineMatcher
	differ  *Differ
	// loaded is set by the first reading, and available by a reading that could draw rows: git's
	// diff is shown instead of rows for a file that can't be compared line by line.
	loaded    bool
	available bool
	// docs are the versions shown, per side: the edited text for an edited side, otherwise the
	// text last read.
	docs [2]Document
	// buffers are the editable sides, and nil for a side that can't be edited.
	buffers [2]*Buffer
	// editors are the text editors of the editable sides, which keep each side's cursor and selection,
	// and are nil with the buffers. tabWidth is the width that the editors give a tab.
	editors  [2]*TextEditor
	tabWidth int
	index    git_commands.TreeEntry
	working  git_commands.SideContent
	// modes are the modes the sides' files had when they were read, for a save that creates one.
	modes [2]string
	// shownVersion is the version of the edits that the rows on screen were drawn from, when hasShown
	// is set. The rows are the sides only while it is the version the session holds (RowsAreCurrent).
	shownVersion uint64
	hasShown     bool
	// active is the side the edit keys change and Ctrl+S saves.
	active Side
	// changes counts the changes made to the edits, so that a reading started before a change
	// is not taken for the sides as they are now.
	changes uint64
	// content counts the replacements of the sides' text: an edit, undo, redo, take, reload, save or
	// refresh that changes a side's lines. It is what the rows of a side are laid out from, so a
	// layout made for one content is valid while the content stays the same.
	content uint64
}

// NewEditSession returns the session of the comparison of the file at path. Nothing is loaded
// yet, so nothing can be edited until the first reading. The new side is active, so Working in
// Staged and Working is the side that is edited first.
func NewEditSession(path string, comparison git_commands.WorkingFileComparison) *EditSession {
	return &EditSession{path: path, comparison: comparison, active: SideNew, tabWidth: defaultTabWidth}
}

// NewFilePairSession returns the session of the comparison of two files, named by their absolute
// paths, the old side first. Both sides are edited, the new one first. An empty path is a side
// with no file, until SavedAs gives it one.
func NewFilePairSession(oldPath string, newPath string) *EditSession {
	return &EditSession{files: &[2]string{oldPath, newPath}, active: SideNew, tabWidth: defaultTabWidth}
}

// OfFiles reports whether the session compares two files on disk, rather than versions of a
// working file.
func (s *EditSession) OfFiles() bool {
	return s.files != nil
}

// FilePath returns the file of a side of a session of two files, or "" for a side with no file.
func (s *EditSession) FilePath(side Side) string {
	return s.files[side]
}

// DiskState returns the file of a side of a session of two files as it was last loaded or saved.
func (s *EditSession) DiskState(side Side) git_commands.SideContent {
	return s.disk[side]
}

// BothSidesEditable reports whether the comparison is one whose two sides can be edited, whether
// or not they are loaded yet.
func (s *EditSession) BothSidesEditable() bool {
	return s.editableSide(SideOld) && s.editableSide(SideNew)
}

// CanEdit reports whether the rows on screen are the sides as they are loaded, so that the edit
// keys can act on them: a reading has been made, and it drew rows rather than git's diff.
func (s *EditSession) CanEdit() bool {
	return s.loaded && s.available
}

// MarkUnavailable records that the last reading could not be drawn as rows, so that nothing can
// be edited until a reading can be.
func (s *EditSession) MarkUnavailable() {
	s.loaded = true
	s.available = false
}

// Unavailable reports whether the last reading could not be drawn as rows: the file is then shown
// as Git's diff, and its edit keys are crossed out with the reason. It is false until a reading.
func (s *EditSession) Unavailable() bool {
	return s.loaded && !s.available
}

// Show records the reading of a render whose rows have just become visible, and the version of the
// edits the render was drawn from. The reading is taken only when no edit has been made since, since
// otherwise the rows on screen are not the sides the session holds: the render of the newer edit
// shows those. Either way, the rows on screen are now the ones the version names.
func (s *EditSession) Show(version uint64, reading Reading, matcher LineMatcher) {
	if version == s.changes {
		s.Refresh(reading, matcher)
	}
	s.hasShown, s.shownVersion = true, version
}

// ShowEdited records that the rows on screen are the sides as the session holds them now, as the diff
// editor draws them: they are drawn from the edits themselves, so the next key may act on them.
func (s *EditSession) ShowEdited() {
	s.hasShown, s.shownVersion = true, s.changes
}

// ShowUnavailable records that the rows on screen are git's diff, drawn from the version of the
// edits, so that nothing can be edited with them. The session is marked unavailable only when that
// version is the one it holds.
func (s *EditSession) ShowUnavailable(version uint64) {
	if version == s.changes {
		s.MarkUnavailable()
	}
	s.hasShown, s.shownVersion = true, version
}

// HideRows records that the rows on screen are not the sides at all, as for an error: nothing shown
// can be edited until a reading is shown.
func (s *EditSession) HideRows() {
	s.hasShown = false
}

// RowsAreCurrent reports whether the rows on screen were drawn from the edits the session holds, so
// that a key can act on them: a take of rows drawn from an older version would take the wrong lines.
func (s *EditSession) RowsAreCurrent() bool {
	return s.hasShown && s.shownVersion == s.changes
}

// CreationMode returns the mode that a save gives a side that has no file. It is the other side's
// mode when that side has a file, so that a file restored after a deletion keeps its permissions, and
// a regular file's mode otherwise. One of two files on disk that was removed gets its own mode back.
func (s *EditSession) CreationMode(side Side) string {
	from := 1 - side
	if s.OfFiles() {
		from = side
	}
	if mode := s.modes[from]; mode != "" {
		return mode
	}
	return "100644"
}

// Version returns the number of changes made to the edits so far.
func (s *EditSession) Version() uint64 {
	return s.changes
}

// Content returns the number of times the text of a side was replaced, which changes with every edit
// and with every reading that changes a side's text (see the content field).
func (s *EditSession) Content() uint64 {
	return s.content
}

// Path returns the path of the file the session edits. Of two files it is the new one, or the old
// one while the new side has none, and "" while neither side has a file.
func (s *EditSession) Path() string {
	if s.OfFiles() {
		return cmp.Or(s.files[SideNew], s.files[SideOld])
	}
	return s.path
}

// TitlePath returns the path that the title of the session's diff and editor shows, which SetTitlePath sets for a
// file that has another path on the old side.
func (s *EditSession) TitlePath() string {
	return cmp.Or(s.titlePath, s.Path())
}

// SetTitlePath sets the path that the title shows.
func (s *EditSession) SetTitlePath(path string) {
	s.titlePath = path
}

// Comparison returns the comparison the session edits.
func (s *EditSession) Comparison() git_commands.WorkingFileComparison {
	return s.comparison
}

// document returns the document of a side in a reading.
func (r Reading) document(side Side) Document {
	if side == SideOld {
		return r.Old
	}
	return r.New
}

// editableSide reports whether the comparison can edit the side.
func (s *EditSession) editableSide(side Side) bool {
	if s.OfFiles() {
		return true
	}
	switch s.comparison {
	case git_commands.ComparisonCommittedWorking, git_commands.ComparisonCommittedStaged:
		return side == SideNew
	case git_commands.ComparisonStagedWorking:
		return true
	}
	return false
}

// isIndexSide reports whether the side is the index's version of the file, rather than the
// working file's. The committed side is neither, and is never edited.
func (s *EditSession) isIndexSide(side Side) bool {
	if s.OfFiles() {
		return false
	}
	switch s.comparison {
	case git_commands.ComparisonCommittedStaged:
		return side == SideNew
	case git_commands.ComparisonStagedWorking:
		return side == SideOld
	case git_commands.ComparisonCommittedWorking:
		return false
	}
	return false
}

// IsWorkingSide reports whether the side is the working file's version of the file.
func (s *EditSession) IsWorkingSide(side Side) bool {
	return s.isWorkingSide(side)
}

// isWorkingSide reports whether the side is the working file's version of the file.
func (s *EditSession) isWorkingSide(side Side) bool {
	return !s.OfFiles() && side == SideNew && s.comparison != git_commands.ComparisonCommittedStaged
}

// Editable reports whether the side can be edited in this comparison.
func (s *EditSession) Editable(side Side) bool {
	return s.buffers[side] != nil
}

// Document returns the version of a side that the view shows: with its edits, when it has any.
func (s *EditSession) Document(side Side) Document {
	if buffer := s.buffers[side]; buffer != nil {
		return buffer.Document()
	}
	return s.docs[side]
}

// Modified reports whether a side has edits that are not saved.
func (s *EditSession) Modified(side Side) bool {
	return s.buffers[side] != nil && s.buffers[side].Modified()
}

// AnyModified reports whether either side has edits that are not saved.
func (s *EditSession) AnyModified() bool {
	return s.Modified(SideOld) || s.Modified(SideNew)
}

// Active returns the side that the edit keys act on.
func (s *EditSession) Active() Side {
	return s.active
}

// CanSwitchSides reports whether both sides can be edited, so that F6 has a side to switch to.
func (s *EditSession) CanSwitchSides() bool {
	return s.Editable(SideOld) && s.Editable(SideNew)
}

// SwitchActive makes the other side the active one, which F6 does. It changes nothing when only
// one side can be edited.
func (s *EditSession) SwitchActive() {
	if s.CanSwitchSides() {
		s.active = 1 - s.active
	}
}

// SwitchActiveToMatch makes the other side the active one, as F6 does, and puts its cursor at the start of
// the line that corresponds to the line the cursor was on, so that the editing goes on at the same place.
// Like SwitchActive, it changes nothing when only one side can be edited.
func (s *EditSession) SwitchActiveToMatch() {
	if !s.CanSwitchSides() || !s.CanEdit() {
		return
	}
	from := s.ActiveEditor().Caret().Cursor.Line
	blocks := s.Blocks()
	s.SwitchActive()
	var line int
	if s.active == SideNew {
		line, _ = NewLineFor(blocks, from, LineCount(s.Document(SideNew).Lines))
	} else {
		line, _ = OldLineFor(blocks, from, LineCount(s.Document(SideOld).Lines))
	}
	editor := s.ActiveEditor()
	editor.MoveTo(Position{Line: line}, false)
	editor.MoveLineStart(false)
}

// IsIndexSide reports whether the side is the index's version of the file, for the save of it.
func (s *EditSession) IsIndexSide(side Side) bool {
	return s.isIndexSide(side)
}

// IndexState returns the index's entry as it was last loaded or saved.
func (s *EditSession) IndexState() git_commands.TreeEntry {
	return s.index
}

// WorkingState returns the working file's content as it was last loaded or saved.
func (s *EditSession) WorkingState() git_commands.SideContent {
	return s.working
}

// Blocks returns the blocks between the two versions shown, which the rows are laid out from.
func (s *EditSession) Blocks() []Block {
	return s.Match(s.matcher)
}

// Match returns the blocks that a matcher finds between the two versions shown.
func (s *EditSession) Match(matcher Matcher) []Block {
	if s.differ == nil {
		s.differ = &Differ{}
	}
	return s.differ.Match(matcher, s.Document(SideOld).Lines, s.Document(SideNew).Lines)
}

// Refresh takes a reading of the sides, as a render makes it, and the matcher its rows are laid
// out with. A side with edits keeps them, and the state it was loaded in, so that saving still
// compares with what the edits were made on. A side without edits takes what was read: its undo
// history is kept when the content is the same, and dropped when it has changed.
func (s *EditSession) Refresh(reading Reading, matcher LineMatcher) {
	s.matcher = matcher
	s.modes = reading.Modes
	if reading.Differ != nil {
		s.differ = reading.Differ
	}
	s.loaded, s.available = true, true
	for _, side := range []Side{SideOld, SideNew} {
		doc := reading.document(side)
		s.docs[side] = doc
		// An edited side keeps its edits, and the state it was loaded in.
		if !s.editableSide(side) || s.Modified(side) {
			continue
		}
		if buffer := s.buffers[side]; buffer == nil || !buffer.Document().Equal(doc) {
			s.setBuffer(side, NewBuffer(doc))
		}
		switch {
		case s.OfFiles():
			s.disk[side] = reading.Files[side]
		case s.isIndexSide(side):
			s.index = reading.Index
		case s.isWorkingSide(side):
			s.working = reading.Working
		}
	}
}

// Take gives the active side the other side's content for the selected lines, as one undoable
// edit. The selections are the old and new lines of the rows on screen. It reports whether the
// edit changed anything.
func (s *EditSession) Take(selectedOld, selectedNew map[int]bool) bool {
	return s.TakeRows(selectedOld, selectedNew, false)
}

// TakeRows applies the selection in the order of the displayed rows.
func (s *EditSession) TakeRows(selectedOld, selectedNew map[int]bool, paired bool) bool {
	if !s.RowsAreCurrent() {
		return false
	}
	target := s.active
	edit := takeRows(s.Document(SideOld), s.Document(SideNew), s.Blocks(), target, selectedOld, selectedNew, paired)
	if edit.IsEmpty() {
		return false
	}
	s.buffers[target].Apply(edit)
	s.resyncEditor(target)
	s.changes++
	s.content++
	return true
}

// TakeEditing takes rows while preserving the editor's caret in the undo history.
func (s *EditSession) TakeEditing(selectedOld, selectedNew map[int]bool, paired bool) bool {
	if !s.RowsAreCurrent() || s.ActiveEditor() == nil {
		return false
	}
	edit := takeRows(s.Document(SideOld), s.Document(SideNew), s.Blocks(), s.active, selectedOld, selectedNew, paired)
	if edit.IsEmpty() {
		return false
	}
	editor := s.ActiveEditor()
	before := editor.caret
	after := Caret{Cursor: ClampPosition(edit.apply(s.Document(s.active)).Lines, before.Cursor)}
	editor.buffer.ApplyEditing(edit, before, after, false)
	editor.caret = after
	editor.wantColumn = editor.columnOf(after.Cursor)
	editor.kind = changeOther
	s.changes++
	s.content++
	return true
}

// CanUndo reports whether the active side has a change to take back.
func (s *EditSession) CanUndo() bool {
	return s.buffers[s.active] != nil && s.buffers[s.active].CanUndo()
}

// CanRedo reports whether the active side has an undone change to make again.
func (s *EditSession) CanRedo() bool {
	return s.buffers[s.active] != nil && s.buffers[s.active].CanRedo()
}

// Undo takes back the last change of the active side, and returns the line it was made at.
func (s *EditSession) Undo() (line int, ok bool) {
	if !s.RowsAreCurrent() || !s.CanUndo() {
		return 0, false
	}
	s.changes++
	s.content++
	line, ok = s.buffers[s.active].Undo()
	s.resyncEditor(s.active)
	return line, ok
}

// Redo makes the last undone change of the active side again, and returns the line it was made at.
func (s *EditSession) Redo() (line int, ok bool) {
	if !s.RowsAreCurrent() || !s.CanRedo() {
		return 0, false
	}
	s.changes++
	s.content++
	line, ok = s.buffers[s.active].Redo()
	s.resyncEditor(s.active)
	return line, ok
}

// Saved records that a side was written with the given state, which is what the save found there
// afterwards: index for the index's side, and working for a file on disk. The side's edits are
// then saved, and its undo history is kept.
func (s *EditSession) Saved(side Side, index git_commands.TreeEntry, working git_commands.SideContent) {
	s.buffers[side].MarkSaved()
	s.changes++
	s.content++
	switch {
	case s.OfFiles():
		s.disk[side] = working
	case s.isIndexSide(side):
		s.index = index
	case s.isWorkingSide(side):
		s.working = working
	}
}

// SavedAs records that a side of a session of two files was written to the file at path, which is
// the side's file from then on. Its undo history is kept, as by Saved.
func (s *EditSession) SavedAs(side Side, path string, state git_commands.SideContent) {
	s.files[side] = path
	s.Saved(side, git_commands.TreeEntry{}, state)
}

// Reload drops a side's edits, so that the next reading takes the state the file has on disk. Its
// undo history goes with them.
func (s *EditSession) Reload(side Side) {
	if buffer := s.buffers[side]; buffer != nil {
		buffer.Discard()
		s.resyncEditor(side)
		s.changes++
		s.content++
	}
}

// ActiveEditor returns the text editor of the active side, which holds that side's cursor and
// selection. It is nil when the side can't be edited, or the sides are not loaded as rows. Moving the
// cursor is not a change of the edits, so the editor's moves are made directly; its changes go
// through Edit.
func (s *EditSession) ActiveEditor() *TextEditor {
	if !s.CanEdit() {
		return nil
	}
	return s.editors[s.active]
}

// Edit makes a change to the text of the active side, through its editor, and counts it as a change of
// the edits, so that rows drawn before it are not taken for the sides as they are now. It reports
// whether the text changed. Unlike Take, it does not need the rows on screen to be current, since typing
// does not select rows.
func (s *EditSession) Edit(change func(*TextEditor) bool) bool {
	editor := s.ActiveEditor()
	if editor == nil || !change(editor) {
		return false
	}
	s.changes++
	s.content++
	return true
}

// SetTabWidth sets how many columns a tab takes in the text editors, which the cursor's column is
// measured in.
func (s *EditSession) SetTabWidth(width int) {
	s.tabWidth = max(width, 1)
	for _, editor := range s.editors {
		if editor != nil {
			editor.tabWidth = s.tabWidth
		}
	}
}

// setBuffer makes the buffer the side's. The side's editor is kept when it has one, so that its cursor
// is clamped into the new text and its selection dropped, rather than starting again at the top.
func (s *EditSession) setBuffer(side Side, buffer *Buffer) {
	s.content++
	s.buffers[side] = buffer
	if s.editors[side] == nil {
		s.editors[side] = NewTextEditor(buffer, s.tabWidth)
		return
	}
	s.editors[side].buffer = buffer
	s.editors[side].resync()
}

// resyncEditor brings the side's cursor into its text after the text changed without its editor.
func (s *EditSession) resyncEditor(side Side) {
	if editor := s.editors[side]; editor != nil {
		editor.resync()
	}
}

// HeadHash is the committed revision of the last displayed reading.
func (s *EditSession) HeadHash() string { return s.headHash }

// SetHeadHash records the revision of the reading shown on screen.
func (s *EditSession) SetHeadHash(hash string) { s.headHash = hash }
