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
