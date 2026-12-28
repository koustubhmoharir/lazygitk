package commitrows

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

// makeCommits builds a list from lines of the form "hash parent...". A leading
// "pick " makes the line a TODO entry.
func makeCommits(lines ...string) []*models.Commit {
	hashPool := &utils.StringPool{}
	return lo.Map(lines, func(line string, _ int) *models.Commit {
		action := models.ActionNone
		if rest, ok := strings.CutPrefix(line, "pick "); ok {
			action, line = todo.Pick, rest
		}
		fields := strings.Fields(line)
		return models.NewCommit(hashPool, models.NewCommitOpts{
			Hash: fields[0], Parents: fields[1:], Action: action,
		})
	})
}

func contains(indexes ...int) func(int) bool {
	return func(index int) bool { return slices.Contains(indexes, index) }
}

func TestFindSequences(t *testing.T) {
	scenarios := []struct {
		name        string
		commits     []string
		interesting []string
		expected    []Span
	}{
		{
			name:     "empty list",
			commits:  nil,
			expected: nil,
		},
		{
			name:     "linear history, without its tip and root",
			commits:  []string{"a b", "b c", "c d", "d"},
			expected: []Span{{1, 2}},
		},
		{
			name: "merge and branch point",
			// m merges the lines b-c and d-e, which both start at f
			commits:  []string{"t m", "s t2", "m b d", "b c", "c f", "d e", "e f", "f g", "g h", "h i", "i"},
			expected: []Span{{3, 4}, {5, 6}, {8, 9}},
		},
		{
			name:        "interesting commit splits a sequence",
			commits:     []string{"a b", "b c", "c d", "d e", "e f", "f g", "g"},
			interesting: []string{"d"},
			expected:    []Span{{1, 2}, {4, 5}},
		},
		{
			name:        "a single uninteresting commit is not a sequence",
			commits:     []string{"a b", "b c", "c d", "d"},
			interesting: []string{"c"},
			expected:    nil,
		},
		{
			name:     "interleaved lines are not adjacent",
			commits:  []string{"a c", "b d", "c e", "d f", "e g", "f h", "g", "h"},
			expected: nil,
		},
		{
			name: "adjacent commits that are not parent and child",
			// b and x are both uninteresting, but b's parent is c
			commits:  []string{"a b", "w x", "b c", "x y", "c d", "y z", "d", "z"},
			expected: nil,
		},
		{
			name:     "two sequences next to each other",
			commits:  []string{"a b", "w x", "b c", "c d", "x y", "y z", "d", "z"},
			expected: []Span{{2, 3}, {4, 5}},
		},
		{
			name:     "parent listed before its child",
			commits:  []string{"a b", "c d", "b c", "d"},
			expected: nil,
		},
		{
			name:     "TODO entries are never members",
			commits:  []string{"pick x y", "pick y z", "a b", "b c", "c d", "d"},
			expected: []Span{{3, 4}},
		},
		{
			name: "TODO entry with the hash and parent of a real commit",
			// it is neither a member nor a second child of c
			commits:  []string{"pick b c", "a b", "b c", "c d", "d"},
			expected: []Span{{2, 3}},
		},
		{
			name:     "parent not loaded",
			commits:  []string{"a b", "b c", "c d"},
			expected: []Span{{1, 2}},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			interesting := func(commit *models.Commit) bool {
				return slices.Contains(s.interesting, commit.Hash())
			}
			assert.Equal(t, s.expected, FindSequences(makeCommits(s.commits...), interesting))
		})
	}
}

func TestRows(t *testing.T) {
	scenarios := []struct {
		name      string
		count     int
		sequences []Span
		selected  []int
		expanded  []int
		boundary  []int
		expected  []Span
	}{
		{
			name:     "empty list",
			expected: []Span{},
		},
		{
			name:      "none expanded",
			count:     7,
			sequences: []Span{{1, 2}, {3, 5}},
			expected:  []Span{{0, 0}, {1, 2}, {3, 5}, {6, 6}},
		},
		{
			name:      "all expanded",
			count:     4,
			sequences: []Span{{1, 2}},
			expanded:  []int{1, 2},
			expected:  []Span{{0, 0}, {1, 1}, {2, 2}, {3, 3}},
		},
		{
			name:      "whole sequence selected",
			count:     5,
			sequences: []Span{{1, 3}},
			selected:  []int{0, 1, 2, 3, 4},
			expected:  []Span{{0, 0}, {1, 3}, {4, 4}},
		},
		{
			name:      "partly selected sequence splits where the selection changes",
			count:     7,
			sequences: []Span{{0, 6}},
			selected:  []int{2, 3, 4},
			expected:  []Span{{0, 1}, {2, 4}, {5, 6}},
		},
		{
			name:      "selected stretch next to an expanded commit",
			count:     6,
			sequences: []Span{{0, 5}},
			selected:  []int{1, 2, 3},
			expanded:  []int{3},
			expected:  []Span{{0, 0}, {1, 2}, {3, 3}, {4, 5}},
		},
		{
			name:      "a boundary splits rows, selected or not",
			count:     7,
			sequences: []Span{{0, 6}},
			selected:  []int{4, 5, 6},
			boundary:  []int{2, 5},
			expected:  []Span{{0, 1}, {2, 3}, {4, 4}, {5, 6}},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			rows := Rows(s.count, s.sequences, contains(s.selected...), contains(s.expanded...), contains(s.boundary...))
			assert.Equal(t, s.expected, rows)
		})
	}
}

func TestIndexesToKeepExpanded(t *testing.T) {
	scenarios := []struct {
		name     string
		selected []int
		expected []int
	}{
		{name: "nothing selected", selected: nil, expected: nil},
		{name: "selection outside the sequence", selected: []int{0, 7}, expected: nil},
		{name: "whole sequence selected", selected: []int{1, 2, 3, 4, 5, 6}, expected: nil},
		{name: "some selected", selected: []int{0, 2, 4, 5}, expected: []int{2, 4, 5}},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, IndexesToKeepExpanded(Span{1, 6}, contains(s.selected...)))
		})
	}
}

func TestCollapsingWithSelection(t *testing.T) {
	sequence := Span{1, 8}
	selected := contains(3, 5, 6)
	expanded := contains(IndexesToKeepExpanded(sequence, selected)...)

	assert.Equal(t,
		[]Span{{0, 0}, {1, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 6}, {7, 8}, {9, 9}},
		Rows(10, []Span{sequence}, selected, expanded, contains()))
}

func TestBoundaries(t *testing.T) {
	sequences := []Span{{0, 6}, {7, 8}}
	expanded := contains(2)
	rows := []Span{{0, 1}, {2, 2}, {3, 3}, {4, 6}, {7, 8}}

	// Not next to the expanded commit 2, nor where the second sequence starts
	assert.Equal(t, []int{4}, Boundaries(rows, sequences, expanded))
}

func TestSequenceAt(t *testing.T) {
	sequences := []Span{{1, 2}, {3, 5}, {8, 9}}
	expected := map[int]Span{1: {1, 2}, 2: {1, 2}, 3: {3, 5}, 4: {3, 5}, 5: {3, 5}, 8: {8, 9}, 9: {8, 9}}

	for index := range 11 {
		sequence, found := SequenceAt(sequences, index)
		expectedSequence, expectedFound := expected[index]
		assert.Equal(t, expectedFound, found, "index %d", index)
		assert.Equal(t, expectedSequence, sequence, "index %d", index)
	}

	_, found := SequenceAt(nil, 0)
	assert.False(t, found)
}

func TestRowAt(t *testing.T) {
	rows := []Span{{0, 0}, {1, 3}, {4, 4}, {5, 6}}

	for index, expected := range []int{0, 1, 1, 1, 2, 3, 3} {
		assert.Equal(t, expected, RowAt(rows, index), "index %d", index)
	}
}

// randomHistory returns a mostly linear history with merges, forks, parents that
// are not loaded, and lines that are not adjacent.
func randomHistory(random *rand.Rand) []*models.Commit {
	count := random.Intn(40)
	lines := make([]string, count)
	for i := range lines {
		parent := func() string { return fmt.Sprint(i + 1 + random.Intn(3)) }
		switch random.Intn(10) {
		case 0:
			lines[i] = fmt.Sprintf("%d %d %s", i, i+1, parent())
		case 1:
			lines[i] = fmt.Sprintf("%d %s", i, parent())
		default:
			lines[i] = fmt.Sprintf("%d %d", i, i+1)
		}
		if random.Intn(20) == 0 {
			lines[i] = "pick " + lines[i]
		}
	}
	return makeCommits(lines...)
}

func randomSubset(random *rand.Rand, count int, oneIn int) []bool {
	return lo.Times(count, func(int) bool { return random.Intn(oneIn) == 0 })
}

func TestRowsOfRandomHistories(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	collapsedRows := 0

	for iteration := range 1000 {
		commits := randomHistory(random)
		interesting := randomSubset(random, len(commits), 8)
		expanded := randomSubset(random, len(commits), 8)
		// Selections are runs as well as scattered commits
		selected := randomSubset(random, len(commits), 6)
		if len(commits) > 0 {
			start := random.Intn(len(commits))
			for i := start; i < min(start+random.Intn(15), len(commits)); i++ {
				selected[i] = true
			}
		}

		isInteresting := func(commit *models.Commit) bool {
			return interesting[slices.Index(commits, commit)]
		}
		sequences := FindSequences(commits, isInteresting)
		boundary := randomSubset(random, len(commits), 8)
		isSelected := func(i int) bool { return selected[i] }
		isExpanded := func(i int) bool { return expanded[i] }
		isBoundary := func(i int) bool { return boundary[i] }
		rows := Rows(len(commits), sequences, isSelected, isExpanded, isBoundary)

		// With its boundaries remembered, the rows don't change when the selection is cleared
		found := Boundaries(rows, sequences, isExpanded)
		assert.Equal(t, rows, Rows(len(commits), sequences, contains(), isExpanded,
			func(i int) bool { return boundary[i] || slices.Contains(found, i) }), "iteration %d", iteration)
		for _, i := range found {
			assert.True(t, boundary[i] || selected[i] != selected[i-1], "iteration %d: no boundary at %d", iteration, i)
		}

		next := 0
		for _, row := range rows {
			assert.Equal(t, next, row.Start, "iteration %d: gap or overlap", iteration)
			assert.GreaterOrEqual(t, row.End, row.Start, "iteration %d", iteration)
			next = row.End + 1

			if row.End == row.Start {
				continue
			}
			collapsedRows++

			sequence, found := SequenceAt(sequences, row.Start)
			assert.True(t, found, "iteration %d: row %v outside sequences", iteration, row)
			assert.LessOrEqual(t, row.End, sequence.End, "iteration %d: row %v crosses a sequence", iteration, row)

			for i := row.Start; i <= row.End; i++ {
				assert.Equal(t, selected[row.Start], selected[i], "iteration %d: row %v is partly selected", iteration, row)
				assert.False(t, interesting[i], "iteration %d: row %v holds an interesting commit", iteration, row)
				assert.False(t, expanded[i], "iteration %d: row %v holds an expanded commit", iteration, row)
				assert.False(t, i > row.Start && boundary[i], "iteration %d: row %v crosses a boundary", iteration, row)
				assert.False(t, commits[i].IsTODO(), "iteration %d: row %v holds a TODO entry", iteration, row)
			}
		}
		assert.Equal(t, len(commits), next, "iteration %d: list not covered", iteration)
	}

	// Guard against histories that never give the checks above anything to do
	assert.Greater(t, collapsedRows, 1000)
}
