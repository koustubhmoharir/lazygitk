package mergeview

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Session keeps the editor's normal, grouped text history. Only conflict
// boundaries need extra history. Alignment is derived on undo and redo.
type Session struct {
	Model   *Model
	Buffer  *filediff.Buffer
	Editor  *filediff.TextEditor
	history [][]Conflict
}

func NewSession(m *Model, tab int) *Session {
	b := filediff.NewBuffer(m.Docs[3])
	return &Session{m, b, filediff.NewTextEditor(b, tab), [][]Conflict{slices.Clone(m.Conflicts)}}
}

func (s *Session) record() {
	n := s.Buffer.UndoDepth()
	s.history = append(s.history[:n], slices.Clone(s.Model.Conflicts))
}

func (s *Session) Edit(change func(*filediff.TextEditor) bool) error {
	return s.Editor.TryChange(change, func(d filediff.Document) error {
		if err := s.Model.Update(d); err != nil {
			return err
		}
		s.record()
		return nil
	})
}

func (s *Session) Undo() {
	if s.Editor.Undo() {
		s.Model.Restore(s.Buffer.Document(), s.history[s.Buffer.UndoDepth()])
	}
}

func (s *Session) Redo() {
	if s.Editor.Redo() {
		s.Model.Restore(s.Buffer.Document(), s.history[s.Buffer.UndoDepth()])
	}
}

func (s *Session) Take(first, end int, sources ...int) error {
	if err := s.Model.Replace(first, end, sources...); err != nil {
		return err
	}
	s.apply()
	return nil
}

func (s *Session) Insert(at int, lines []filediff.Line) error {
	if len(lines) == 0 {
		return Refusal{Reason: NoLinesToInsert}
	}
	if at < 0 || at > len(s.Model.Docs[3].Lines) {
		return utils.BugError("inserting at line %d of %d", at, len(s.Model.Docs[3].Lines))
	}
	id := -1
	for i, c := range s.Model.Conflicts {
		if at > c.from[3] && at < c.to[3] {
			if c.Unresolved {
				return Refusal{Reason: InsertIntoConflict}
			}
			id = i
		}
	}
	if err := s.Model.splice(at, at, lines, id); err != nil {
		return err
	}
	s.apply()
	return nil
}

func (s *Session) apply() {
	old, next := s.Buffer.Document(), s.Model.Docs[3]
	if old.Equal(next) {
		return
	}
	a, b, n := 0, len(old.Lines), len(next.Lines)
	for a < b && a < n && old.Lines[a] == next.Lines[a] {
		a++
	}
	for b > a && n > a && old.Lines[b-1] == next.Lines[n-1] {
		b--
		n--
	}
	s.Buffer.Apply(filediff.Edit{ExistsBefore: old.Exists, ExistsAfter: next.Exists, Replacements: []filediff.Replacement{{Start: a, Removed: old.Lines[a:b], Added: next.Lines[a:n]}}})
	s.Editor.MoveTo(filediff.Position{Line: a}, false)
	s.record()
}
