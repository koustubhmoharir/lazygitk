package filediff

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// farApart returns two versions of a text that need more edits than one search makes. Some lines are the same
// on both sides, some are on both but moved, and some repeat.
func farApart(r *rand.Rand, n int) (old, new []Line) {
	words := []string{"}", "", "return nil", "end"}
	for i := range n {
		switch r.IntN(6) {
		case 0:
			line := countedLines("kept", i+1)[i]
			old, new = append(old, line), append(new, line)
		case 1:
			line := Line{Text: words[r.IntN(len(words))], Ending: "\n"}
			old, new = append(old, line), append(new, line)
		case 2:
			line := countedLines("moved", i+1)[i]
			old = append(old, line)
			new = slices.Insert(new, r.IntN(len(new)+1), line)
		case 3:
			old = append(old, Line{Text: words[r.IntN(len(words))], Ending: "\n"})
		default:
			old = append(old, Line{Text: strings.Repeat("o", i%50) + "ld", Ending: "\n"})
			new = append(new, Line{Text: strings.Repeat("n", i%50) + "ew", Ending: "\n"})
		}
	}
	return old, new
}

func TestLineMatcherKeepsMatchesOverTheEditCost(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 10 {
		old, new := farApart(r, 3*maxEditCost)
		blocks := LineMatcher{}.Match(old, new)
		checkBlocks(t, old, new, blocks)
		assert.Equal(t, blocks, LineMatcher{}.Match(old, new))
		assert.Greater(t, len(blocks), maxEditCost/4)
	}
}

// A few lines that are the same in two texts that otherwise have nothing in common are still matched.
func TestLineMatcherAnchorsLinesInAnUnrelatedText(t *testing.T) {
	old, new := countedLines("old", 20000), countedLines("new", 20000)
	same := Line{Text: "same", Ending: "\n"}
	old[7000], new[12000] = same, same
	want := []Block{{0, 7000, 0, 12000}, {7001, 20000, 12001, 20000}}
	assert.Equal(t, want, LineMatcher{}.Match(old, new))
}

// wholeMatcher is a Matcher that gives the whole text as one block.
type wholeMatcher struct{}

func (wholeMatcher) Match(oldLines, newLines []Line) []Block {
	return []Block{{0, len(oldLines), 0, len(newLines)}}
}

func TestDifferGivesTheBlocksOfANewMatch(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	matchers := []Matcher{LineMatcher{}, LineMatcher{IgnoreWhitespace: true}, wholeMatcher{}}
	for range 100 {
		differ := &Differ{}
		old := randomLines(r, r.IntN(60))
		new := mutateLines(r, old)
		matcher := matchers[r.IntN(len(matchers))]
		for range 30 {
			switch r.IntN(6) {
			case 0:
				old = mutateLines(r, old)
			case 1:
				matcher = matchers[r.IntN(len(matchers))]
			case 2:
				new = randomLines(r, r.IntN(60))
			default:
				new = mutateLines(r, new)
			}
			assert.Equal(t, matcher.Match(old, new), differ.Match(matcher, old, new))
		}
	}
}

// The numbers of lines that are gone are not kept for ever.
func TestDifferForgetsLinesThatAreGone(t *testing.T) {
	differ := &Differ{}
	old := countedLines("old", 10)
	for i := range 100 {
		new := countedLines(strings.Repeat("x", i), 100)
		assert.Equal(t, LineMatcher{}.Match(old, new), differ.Match(LineMatcher{}, old, new))
	}
	assert.Less(t, len(differ.ids), 3000)
}
