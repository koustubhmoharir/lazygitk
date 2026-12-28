package utils

import (
	"cmp"
	"slices"
	"strings"

	"github.com/sahilm/fuzzy"
	"github.com/samber/lo"
)

// Fork: the matching of suggestions under a prompt. It is fuzzy whatever
// gui.filterMode says; that setting is only for filtering with `/`.

type suggestionMatchKind uint8

const (
	literalMatch suggestionMatchKind = iota
	fuzzyOnlyMatch
	noMatch
)

// MatchSuggestions returns the indexes of the candidates that match every word of
// input, in display order. Candidates that contain every word come first, in their
// own order. Those that need fuzzy matching follow, best first.
func MatchSuggestions(input string, candidates []string) []int {
	words := strings.Fields(input)
	remaining := lo.Range(len(candidates))
	// The worst way in which any word so far has matched each candidate
	kinds := make([]suggestionMatchKind, len(candidates))
	// The sum of the words' fuzzy scores, which orders the fuzzy-only matches
	scores := make([]int, len(candidates))

	for _, word := range words {
		var notLiteral []int
		for _, i := range remaining {
			if !CaseAwareContains(candidates[i], word) {
				notLiteral = append(notLiteral, i)
				kinds[i] = noMatch
			}
		}
		for _, match := range matchWordFuzzily(word, candidates, notLiteral) {
			kinds[match.Index] = fuzzyOnlyMatch
			scores[match.Index] += match.Score
		}
		remaining = slices.DeleteFunc(remaining, func(i int) bool { return kinds[i] == noMatch })
	}

	literal := make([]int, 0, len(remaining))
	var fuzzyOnly []int
	for _, i := range remaining {
		if kinds[i] == literalMatch {
			literal = append(literal, i)
		} else {
			fuzzyOnly = append(fuzzyOnly, i)
		}
	}
	if len(fuzzyOnly) == 0 {
		return literal
	}

	// Words that a fuzzy-only match contains are not scored yet. Doing that only now
	// spares the literal matches any fuzzy matching.
	for _, word := range words {
		contained := lo.Filter(fuzzyOnly, func(i int, _ int) bool {
			return CaseAwareContains(candidates[i], word)
		})
		for _, match := range matchWordFuzzily(word, candidates, contained) {
			scores[match.Index] += match.Score
		}
	}
	slices.SortStableFunc(fuzzyOnly, func(a, b int) int { return cmp.Compare(scores[b], scores[a]) })

	return append(literal, fuzzyOnly...)
}

// SegmentMatches are the indexes of the names that match one segment of a path, by
// the kind of match. No name is in more than one group.
type SegmentMatches struct {
	Prefix, Substring, Fuzzy []int
}

// All returns the indexes of all the matches, in display order.
func (self SegmentMatches) All() []int {
	return slices.Concat(self.Prefix, self.Substring, self.Fuzzy)
}

// MatchPathSegment matches one segment of a typed path against names. Unlike
// MatchSuggestions it takes spaces literally, because names contain them, and it
// ranks the names that start with the segment first. Case counts only if the
// segment has an uppercase letter. Prefix and Substring keep the order of names;
// Fuzzy is best first. An empty segment puts every name in Prefix.
func MatchPathSegment(segment string, names []string) SegmentMatches {
	caseSensitive := ContainsUppercase(segment)
	var matches SegmentMatches
	var notLiteral []int
	for i, name := range names {
		switch {
		case caseSensitive && strings.HasPrefix(name, segment),
			!caseSensitive && strings.HasPrefix(strings.ToLower(name), strings.ToLower(segment)):
			matches.Prefix = append(matches.Prefix, i)
		case CaseAwareContains(name, segment):
			matches.Substring = append(matches.Substring, i)
		default:
			notLiteral = append(notLiteral, i)
		}
	}

	fuzzyMatches := matchWordFuzzily(segment, names, notLiteral)
	slices.SortStableFunc(fuzzyMatches, func(a, b fuzzy.Match) int { return cmp.Compare(b.Score, a.Score) })
	for _, match := range fuzzyMatches {
		matches.Fuzzy = append(matches.Fuzzy, match.Index)
	}

	return matches
}

// matchWordFuzzily returns the matches of word among the candidates at indexes, in
// the order of indexes. A match's Index is its index in candidates. Spaces in word
// are matched like any other character.
func matchWordFuzzily(word string, candidates []string, indexes []int) fuzzy.Matches {
	matches := fuzzy.FindFromIterNoSort(word, func(yield func(string) bool) {
		for _, i := range indexes {
			if !yield(candidates[i]) {
				return
			}
		}
	})
	for i := range matches {
		matches[i].Index = indexes[matches[i].Index]
	}

	// The library ignores case, but an uppercase letter makes case count
	if ContainsUppercase(word) {
		matches = slices.DeleteFunc(matches, func(match fuzzy.Match) bool {
			return !isSubsequence(word, match.Str)
		})
	}

	return matches
}

// isSubsequence reports whether the runes of needle appear in haystack in order
func isSubsequence(needle, haystack string) bool {
	rest := []rune(needle)
	for _, r := range haystack {
		if len(rest) > 0 && r == rest[0] {
			rest = rest[1:]
		}
	}
	return len(rest) == 0
}
