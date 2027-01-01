package filtering

import (
	"slices"
	"sync/atomic"
)

// Fork: a history search is the search of the whole history for the commits that match a
// text filter without a path (see controllers/helpers/fork_history_search.go). A session
// belongs to one combination of text, message, author, whether all branches are shown, and
// the log's ref. It keeps the hashes found, the tips whose histories have been searched,
// and its state. It lives with the repository's modes, so another repository has its own.

// HistorySearchKey is the combination of filters that a session belongs to.
type HistorySearchKey struct {
	Message string
	Text    string
	Author  string
	All     bool
	Ref     string
}

// HistorySearchState is where a session is.
type HistorySearchState int

const (
	// HistorySearchRunning: the search is reading the history.
	HistorySearchRunning HistorySearchState = iota
	// HistorySearchComplete: the histories of the covered tips have all been searched.
	HistorySearchComplete
	// HistorySearchInterrupted: the search was stopped, or failed, so older commits may
	// be missing. What was found is kept.
	HistorySearchInterrupted
)

// HistorySearch is a session. Its methods are called on the UI thread only, except
// RequestStop and StopRequested, which the search worker may call.
type HistorySearch struct {
	Key   HistorySearchKey
	State HistorySearchState

	found   map[string]bool
	covered map[string]bool
	stop    atomic.Bool
}

// NewHistorySearch returns a running session for key, which has found nothing yet.
func NewHistorySearch(key HistorySearchKey) *HistorySearch {
	return &HistorySearch{
		Key:     key,
		State:   HistorySearchRunning,
		found:   map[string]bool{},
		covered: map[string]bool{},
	}
}

// Running reports whether the search is reading the history.
func (s *HistorySearch) Running() bool {
	return s.State == HistorySearchRunning
}

// Interrupted reports whether the search was stopped or failed.
func (s *HistorySearch) Interrupted() bool {
	return s.State == HistorySearchInterrupted
}

// IsFound reports whether the commit with hash matched.
func (s *HistorySearch) IsFound(hash string) bool {
	return s.found[hash]
}

// AddFound records commits that matched.
func (s *HistorySearch) AddFound(hashes ...string) {
	for _, hash := range hashes {
		s.found[hash] = true
	}
}

// Cover records tips whose whole histories have been searched.
func (s *HistorySearch) Cover(tips ...string) {
	for _, tip := range tips {
		s.covered[tip] = true
	}
}

// IsCovered reports whether the history of tip has been searched.
func (s *HistorySearch) IsCovered(tip string) bool {
	return s.covered[tip]
}

// CoveredTips returns the covered tips, sorted.
func (s *HistorySearch) CoveredTips() []string {
	tips := make([]string, 0, len(s.covered))
	for tip := range s.covered {
		tips = append(tips, tip)
	}
	slices.Sort(tips)
	return tips
}

// RequestStop asks the search to stop before its next commit. It is safe to call from any
// goroutine.
func (s *HistorySearch) RequestStop() {
	s.stop.Store(true)
}

// StopRequested reports whether RequestStop was called. It is safe to call from any goroutine.
func (s *HistorySearch) StopRequested() bool {
	return s.stop.Load()
}
