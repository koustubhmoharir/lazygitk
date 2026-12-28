// Fork: Package commitrows works out the rows of the simplified commit graph,
// which shows each sequence of uninteresting commits as a single row.
package commitrows

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// Span is a run of adjacent commits, as indexes into the commit list, both
// inclusive.
type Span struct {
	Start, End int
}

// FindSequences returns, in list order, the maximal sequences of at least two
// uninteresting commits. Besides what the caller finds interesting, TODO entries
// and commits without exactly one parent and one child are never part of one.
func FindSequences(commits []*models.Commit, interesting func(*models.Commit) bool) []Span {
	// TODO entries are not history yet, so they don't make anything a child
	childCounts := make(map[string]int, len(commits))
	for _, commit := range commits {
		if !commit.IsTODO() {
			for _, parent := range commit.Parents() {
				childCounts[parent]++
			}
		}
	}

	uninteresting := func(commit *models.Commit) bool {
		return !commit.IsTODO() && !interesting(commit) &&
			len(commit.Parents()) == 1 && childCounts[commit.Hash()] == 1
	}

	var sequences []Span
	start := -1 // where the current sequence starts, or -1 outside of one
	for i, commit := range commits {
		if !uninteresting(commit) {
			start = -1
			continue
		}

		// Being next to each other in the list doesn't make two commits related
		if start == -1 || commits[i-1].Parents()[0] != commit.Hash() {
			start = i
			continue
		}

		if i == start+1 {
			sequences = append(sequences, Span{Start: start, End: i})
		} else {
			sequences[len(sequences)-1].End = i
		}
	}

	return sequences
}

// Rows returns one span per row of a list of count commits, covering all of them
// in order. The sequences must be in list order, as FindSequences returns them.
// A commit for which boundary is true doesn't share a row with the one above it.
func Rows(count int, sequences []Span, selected, expanded, boundary func(index int) bool) []Span {
	rows := make([]Span, 0, count)
	next := 0 // the first commit that has no row yet

	addSingleRowsUpTo := func(end int) {
		for ; next < end; next++ {
			rows = append(rows, Span{Start: next, End: next})
		}
	}

	for _, sequence := range sequences {
		addSingleRowsUpTo(sequence.Start)

		for next <= sequence.End {
			row := Span{Start: next, End: next}
			if !expanded(next) {
				// A row is never partly selected, so it ends where the selection changes
				isSelected := selected(next)
				for row.End < sequence.End && !expanded(row.End+1) && !boundary(row.End+1) &&
					selected(row.End+1) == isSelected {
					row.End++
				}
			}
			rows = append(rows, row)
			next = row.End + 1
		}
	}
	addSingleRowsUpTo(count)

	return rows
}

// Boundaries returns the commits that start a row of their own only because the
// selection changes there, or because they were a boundary already: the rows on
// both sides are of one sequence, and neither neighbouring commit is expanded.
func Boundaries(rows, sequences []Span, expanded func(index int) bool) []int {
	var boundaries []int
	for _, row := range rows {
		sequence, found := SequenceAt(sequences, row.Start)
		if found && row.Start > sequence.Start && !expanded(row.Start-1) && !expanded(row.Start) {
			boundaries = append(boundaries, row.Start)
		}
	}
	return boundaries
}

// IndexesToKeepExpanded returns the commits of a sequence that stay on rows of
// their own when it is collapsed. These are the selected ones, unless the whole
// sequence is selected, in which case it can be one selected row.
func IndexesToKeepExpanded(sequence Span, selected func(index int) bool) []int {
	var indexes []int
	for i := sequence.Start; i <= sequence.End; i++ {
		if selected(i) {
			indexes = append(indexes, i)
		}
	}

	if len(indexes) == sequence.End-sequence.Start+1 {
		return nil
	}

	return indexes
}

// SequenceAt returns the sequence that holds the commit at index, if any.
func SequenceAt(sequences []Span, index int) (Span, bool) {
	position, found := search(sequences, index)
	if !found {
		return Span{}, false
	}

	return sequences[position], true
}

// RowAt returns the position in rows of the row that holds the commit at index,
// which must be one of the commits that the rows cover.
func RowAt(rows []Span, index int) int {
	position, _ := search(rows, index)
	return position
}

// search looks for the span that holds index among ordered, disjoint spans
func search(spans []Span, index int) (int, bool) {
	return slices.BinarySearchFunc(spans, index, func(span Span, index int) int {
		switch {
		case span.End < index:
			return -1
		case span.Start > index:
			return 1
		default:
			return 0
		}
	})
}
