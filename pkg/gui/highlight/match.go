package highlight

import (
	"regexp/syntax"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
)

// ruleMatch is a match of a rule at a position.
type ruleMatch struct {
	length  int
	group   func(i int) []rune
	strings func() ([]string, map[string]string)
}

// match returns the first of the state's rules that matches the text at pos, or nil when none does.
func (s *state) match(text []rune, pos int) (*rule, ruleMatch) {
	candidates := s.all
	if c := text[pos]; c >= 0 && c < utf8.RuneSelf {
		candidates = s.byFirst[c]
	}
	for _, r := range candidates {
		m, err := r.Regexp.FindRunesMatchStartingAt(text, pos)
		if m == nil || err != nil || m.RuneIndex != pos {
			continue
		}
		match := ruleMatch{length: m.RuneLength}
		if r.groups != nil {
			match.group = func(i int) []rune { return m.GroupByNumber(i).Runes() }
		}
		if r.needsStrings {
			match.strings = func() ([]string, map[string]string) {
				all := m.Groups()
				groups := make([]string, 0, len(all))
				named := map[string]string{}
				for _, g := range all {
					named[g.Name] = g.String()
					groups = append(groups, g.String())
				}
				return groups, named
			}
		}
		return r, match
	}
	return nil, ruleMatch{}
}

// firstSet is a set of ASCII characters.
type firstSet struct {
	bits [utf8.RuneSelf]bool
}

func (f *firstSet) has(ch int) bool { return f.bits[ch] }

func (f *firstSet) addAll() {
	for i := range f.bits {
		f.bits[i] = true
	}
}

// firstRunes returns the ASCII characters that a text the pattern matches can start with. It is only a way to
// not try a rule in vain, so it has a character whenever there is a doubt. The pattern is read with Go's own
// syntax, which the patterns of the lexers share for the most part. A pattern that it doesn't have, such as one
// that looks ahead, or that it may read in another way, can start with any character, and so can one that
// matches the empty text.
func firstRunes(pattern string, config *chroma.Config) *firstSet {
	first := &firstSet{}
	flags := syntax.Perl
	if config.CaseInsensitive {
		flags |= syntax.FoldCase
	}
	if config.DotAll {
		flags |= syntax.DotNL
	}
	re, err := syntax.Parse(pattern, flags)
	if err != nil || readsDifferently(pattern) || first.addStarts(re) {
		first.addAll()
		return first
	}
	// The two syntaxes don't have the same rare control characters as whitespace.
	for i := range first.bits {
		if i < ' ' && i != '\t' && i != '\n' && i != '\r' || i == 0x7f {
			first.bits[i] = true
		}
	}
	return first
}

// readsDifferently reports whether a pattern has something that the engine of the lexers' patterns and Go's give
// different meanings: a class taken out of another, a named class such as [[:alpha:]], a class such as [^\W\d]
// that has the opposite of another in it, the opposite of a Unicode class such as \P{Lu}, which they read
// differently where case is ignored, and an escaped digit, which may refer to a group.
func readsDifferently(pattern string) bool {
	if strings.Contains(pattern, "-[") || strings.Contains(pattern, "[:") || strings.Contains(pattern, `\Q`) {
		return true
	}
	inClass := false
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '\\':
			i++
			if i == len(pattern) || pattern[i] >= '0' && pattern[i] <= '9' || pattern[i] == 'P' ||
				inClass && strings.IndexByte("WDSH", pattern[i]) >= 0 {
				return true
			}
		}
	}
	return false
}

// addStarts adds the characters that a match of re can start with, and reports whether re can match the empty
// text, so that what follows it can be at the start too.
func (f *firstSet) addStarts(re *syntax.Regexp) bool {
	switch re.Op {
	case syntax.OpNoMatch:
		return false
	case syntax.OpLiteral:
		if len(re.Rune) == 0 {
			return true
		}
		f.addRune(re.Rune[0], re.Flags&syntax.FoldCase != 0)
		return false
	case syntax.OpCharClass:
		for i := 0; i+1 < len(re.Rune); i += 2 {
			for r := re.Rune[i]; r <= min(re.Rune[i+1], utf8.RuneSelf-1); r++ {
				f.bits[r] = true
			}
		}
		return false
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		for r := range f.bits {
			f.bits[r] = f.bits[r] || r != '\n' || re.Op == syntax.OpAnyChar
		}
		return false
	case syntax.OpCapture, syntax.OpPlus:
		return f.addStarts(re.Sub[0])
	case syntax.OpStar, syntax.OpQuest:
		f.addStarts(re.Sub[0])
		return true
	case syntax.OpRepeat:
		return f.addStarts(re.Sub[0]) || re.Min == 0
	case syntax.OpConcat:
		for _, sub := range re.Sub {
			if !f.addStarts(sub) {
				return false
			}
		}
		return true
	case syntax.OpAlternate:
		empty := false
		for _, sub := range re.Sub {
			empty = f.addStarts(sub) || empty
		}
		return empty
	default:
		// The empty match, and the assertions, which take no text.
		return true
	}
}

func (f *firstSet) addRune(r rune, foldCase bool) {
	if r < utf8.RuneSelf {
		f.bits[r] = true
	}
	if foldCase {
		for ch := range f.bits {
			if strings.EqualFold(string(rune(ch)), string(r)) {
				f.bits[ch] = true
			}
		}
	}
}
