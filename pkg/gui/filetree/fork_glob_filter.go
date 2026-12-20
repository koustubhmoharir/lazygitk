package filetree

// GlobFilter is independent of the transient text search. SetGlob changes
// the predicate for the next rebuild, like switching the listing mode.
type GlobFilter interface {
	Glob() *Glob
	SetGlob(*Glob)
	MatchCount() int
	FileCount() int
}

type globState struct {
	glob       *Glob
	matchCount int
}

func (s *globState) Glob() *Glob     { return s.glob }
func (s *globState) SetGlob(g *Glob) { s.glob = g }
func (s *globState) MatchCount() int { return s.matchCount }

func (t *FileTree) FileCount() int       { return len(t.getFiles()) }
func (t *CommitFileTree) FileCount() int { return len(t.getFiles()) }

// EmptyListMessage distinguishes a filter hiding everything from a clean
// working tree or an empty comparison.
func EmptyListMessage(list GlobFilter, fallback string) string {
	if list.Glob() != nil && list.FileCount() > 0 && list.MatchCount() == 0 {
		return "No matching files"
	}
	return fallback
}

// IsPathFiltered controls whether folder operations must enumerate leaves.
// IsFiltering remains specific to the text search and its Escape behaviour.
func (m *FileTreeViewModel) IsPathFiltered() bool { return m.Glob() != nil || m.IsFiltering() }

func (m *CommitFileTreeViewModel) IsPathFiltered() bool { return m.Glob() != nil || m.IsFiltering() }
