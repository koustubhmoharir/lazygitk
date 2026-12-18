package filediff

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// Span is a range of bytes in a line: [Start, End).
type Span struct {
	Start, End int
}

// maxWordDiffBytes is the longest line that ChangedSpans compares word by word. A longer
// line is highlighted whole, which bounds the cost of the comparison.
const maxWordDiffBytes = 4096

// ChangedSpans returns the byte ranges of the words that differ between two versions of a
// line. Adjacent changed words, separated only by whitespace, are one span.
//
// When the lines have less than half their words in common, or are too long to compare, it
// returns nil, nil, and the caller should highlight the whole line. Otherwise both results
// are non-nil, and empty when nothing changed.
func ChangedSpans(old, new string) (oldSpans, newSpans []Span) {
	if len(old) > maxWordDiffBytes || len(new) > maxWordDiffBytes {
		return nil, nil
	}
	oldStarts := wordStarts(old)
	newStarts := wordStarts(new)
	oldIDs, newIDs := internPair(wordTexts(old, oldStarts), wordTexts(new, newStarts))
	blocks := diffSequences(oldIDs, newIDs)
	if !mostWordsShared(blocks, len(oldIDs), len(newIDs)) {
		return nil, nil
	}
	oldSpans = blockSpans(old, oldStarts, blocks, Block.oldRange)
	newSpans = blockSpans(new, newStarts, blocks, Block.newRange)
	return oldSpans, newSpans
}

// mostWordsShared reports whether at least half of the words of both lines are shared. Less
// than that, the lines are unrelated, and highlighting only the changed words would be noise.
func mostWordsShared(blocks []Block, oldCount, newCount int) bool {
	changed := 0
	for _, blk := range blocks {
		changed += blk.OldEnd - blk.OldStart
	}
	shared := oldCount - changed
	// This is the Dice coefficient 2*shared/(oldCount+newCount) compared with one half, kept
	// in integers.
	return 4*shared >= oldCount+newCount
}

// blockSpans returns the spans of the words that the blocks cover on one side. side picks
// that side's range of each block. Consecutive spans are merged when only whitespace lies
// between them, so that one change reads as one highlight.
func blockSpans(line string, starts []int, blocks []Block, side func(Block) (int, int)) []Span {
	spans := []Span{}
	for _, blk := range blocks {
		first, end := side(blk)
		if first == end {
			continue
		}
		span := Span{Start: starts[first], End: starts[end]}
		if last := len(spans) - 1; last >= 0 && strings.TrimSpace(line[spans[last].End:span.Start]) == "" {
			spans[last].End = span.End
			continue
		}
		spans = append(spans, span)
	}
	return spans
}

// Word classes, which decide how a grapheme cluster joins its neighbours.
type wordClass int

const (
	classOther wordClass = iota
	classWord
	classSpace
)

// wordStarts returns where each word of line starts, followed by len(line). A word is a run
// of letters, digits and underscores, or a run of whitespace. Any other grapheme cluster is
// a word on its own. Clusters are never split, so a letter with a combining mark stays whole.
func wordStarts(line string) []int {
	starts := []int{}
	prev := classOther
	state := -1
	for pos := 0; pos < len(line); {
		cluster, _, _, next := uniseg.FirstGraphemeClusterInString(line[pos:], state)
		state = next
		class := clusterClass(cluster)
		// Only a run of the same word or whitespace class continues the word before it.
		if pos == 0 || class != prev || class == classOther {
			starts = append(starts, pos)
		}
		prev = class
		pos += len(cluster)
	}
	return append(starts, len(line))
}

// clusterClass returns the class of a grapheme cluster, which is decided by its first rune.
func clusterClass(cluster string) wordClass {
	r, _ := utf8.DecodeRuneInString(cluster)
	switch {
	case unicode.IsSpace(r):
		return classSpace
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return classWord
	default:
		return classOther
	}
}

// wordTexts returns the text of each word of line, given the starts from wordStarts.
func wordTexts(line string, starts []int) []string {
	texts := make([]string, len(starts)-1)
	for i := range texts {
		texts[i] = line[starts[i]:starts[i+1]]
	}
	return texts
}
