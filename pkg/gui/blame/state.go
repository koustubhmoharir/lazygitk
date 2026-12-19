// Package blame is the state of the blame view that needs no GUI: which version of a file a blame
// is of, the stack of blames that Escape steps back through, and the lines that correspond between
// two versions. The view itself is built in pkg/gui (see fork_blame_*.go).
package blame

// Kind says what a blamed version of a file is.
type Kind int

const (
	// KindCommit is the file as a commit has it.
	KindCommit Kind = iota
	// KindWorking is the file as it is on disk.
	KindWorking
	// KindStaged is the file as the index has it.
	KindStaged
)

// Version is the version of a file that a blame is of.
type Version struct {
	Kind Kind
	// Commit is the full hash of the commit, for KindCommit. It is empty for the other kinds.
	Commit string
	// Path is the path of the file in that version.
	Path string
}

// Frame is one blame in the stack: its version, and the line and scroll position it was left at.
// Cursor is the 0-based index of the selected line, and Origin the index of the line at the top of
// the view.
type Frame struct {
	Version Version
	Cursor  int
	Origin  int
	Column  int // Desired display column in the source, excluding attribution.
}

// Stack holds the blames opened one from another, the last one being the one shown. Escape steps
// back through them, each at the line it was left at.
type Stack struct {
	frames []Frame
}

// Len returns the number of blames in the stack.
func (s *Stack) Len() int {
	return len(s.frames)
}

// Top returns the blame that is shown, and false when there is none.
func (s *Stack) Top() (Frame, bool) {
	if len(s.frames) == 0 {
		return Frame{}, false
	}
	return s.frames[len(s.frames)-1], true
}

// Push shows a new blame on top of the one shown.
func (s *Stack) Push(frame Frame) {
	s.frames = append(s.frames, frame)
}

// SetTop records the position that the blame shown was left at.
func (s *Stack) SetTop(cursor int, origin int) {
	if len(s.frames) == 0 {
		return
	}
	s.frames[len(s.frames)-1].Cursor = cursor
	s.frames[len(s.frames)-1].Origin = origin
}

// SetColumn remembers the source column even across shorter lines.
func (s *Stack) SetColumn(column int) {
	if len(s.frames) > 0 {
		s.frames[len(s.frames)-1].Column = column
	}
}

// StepBack removes the blame shown and returns the one beneath it, which is shown again. It
// returns false when the blame shown is the first one, since stepping back from it leaves the
// blame altogether.
func (s *Stack) StepBack() (Frame, bool) {
	if len(s.frames) < 2 {
		return Frame{}, false
	}
	s.frames = s.frames[:len(s.frames)-1]
	return s.frames[len(s.frames)-1], true
}

// Clear forgets every blame, as leaving the blame altogether does.
func (s *Stack) Clear() {
	s.frames = nil
}
