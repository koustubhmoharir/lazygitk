package highlight

import (
	"reflect"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// machine runs the rules of one of chroma's regex lexers. Its loop is the one of chroma.LexerState, whose
// time goes into trying each rule of a state at each token, and into the strings and maps it makes of every
// match. This one tries only the rules that can match at the next character (see firstRunes), and makes
// strings only for the rules that need them.
type machine struct {
	lexer *chroma.RegexLexer
	// states are the compiled rules of each state.
	states map[string]*state
}

// maxIdleSteps is the number of matches of no text in a row after which a text is given up. Real ones only
// change the state, a few times.
const maxIdleSteps = 10000

// probeState is a state added to the lexer's own, whose one rule gives away chroma's state of the lexing.
const probeState = "fork-probe"

// state is the rules of one of the lexer's states.
type state struct {
	rules []rule
	// byFirst are the rules that can match a text that starts with each ASCII character.
	byFirst [utf8.RuneSelf][]*rule
	all     []*rule
}

type rule struct {
	index int
	*chroma.CompiledRule
	// token is the type of the whole match, for a rule that gives one token.
	isToken bool
	token   chroma.TokenType
	// groups are the emitters of a rule that gives a token, or the tokens of another lexer, for each
	// of its groups.
	groups []chroma.Emitter
	// needsStrings is set for a rule whose code reads the text of its groups.
	needsStrings bool
}

// newMachine returns the machine of the lexer's rules, or nil when they can't be run by one.
func newMachine(original *chroma.RegexLexer) *machine {
	rules, err := original.Rules()
	if err != nil {
		return nil
	}
	for _, stateRules := range rules {
		for _, r := range stateRules {
			// Code of the lexer's own may change the lexing in ways that only chroma's loop knows.
			if !isPlainMutator(r.Mutator) {
				return nil
			}
		}
	}

	var probed *chroma.LexerState
	withProbe := rules.Merge(chroma.Rules{probeState: {{
		Pattern: ``,
		Mutator: chroma.MutatorFunc(func(s *chroma.LexerState) error {
			probed = s
			s.Stack = nil
			return nil
		}),
	}}})
	lexer, err := chroma.NewLexer(original.Config(), func() chroma.Rules { return withProbe })
	if err != nil {
		return nil
	}
	lexer.SetRegistry(lexers.GlobalLexerRegistry)
	next, err := lexer.Tokenise(&chroma.TokeniseOptions{State: probeState}, "\n")
	if err != nil {
		return nil
	}
	next()
	if probed == nil {
		return nil
	}

	m := &machine{lexer: lexer, states: map[string]*state{}}
	for name, compiled := range probed.Rules {
		m.states[name] = newState(compiled, original.Config())
	}
	return m
}

// isPlainMutator reports whether a mutator only pushes and pops states.
func isPlainMutator(m chroma.Mutator) bool {
	if m == nil {
		return true
	}
	s, ok := m.(chroma.SerialisableMutator)
	if !ok {
		return false
	}
	switch s.MutatorKind() {
	case "push", "pop", "include", "combined":
		return true
	case "mutators":
		field := reflect.Indirect(reflect.ValueOf(m)).FieldByName("Mutators")
		if !field.IsValid() || !field.CanInterface() {
			return false
		}
		mutators, ok := field.Interface().([]chroma.Mutator)
		for _, m := range mutators {
			ok = ok && isPlainMutator(m)
		}
		return ok
	}
	return false
}

func newState(compiled []*chroma.CompiledRule, config *chroma.Config) *state {
	s := &state{rules: make([]rule, len(compiled))}
	for i, c := range compiled {
		r := &s.rules[i]
		r.index, r.CompiledRule = i, c
		switch typ := c.Type.(type) {
		case nil:
		case chroma.TokenType:
			r.isToken, r.token = true, typ
		default:
			r.groups = groupEmitters(typ, len(c.Regexp.GetGroupNumbers())-1)
			r.needsStrings = r.groups == nil
		}
		s.all = append(s.all, r)
		first := firstRunes(c.Pattern, config)
		for ch := range s.byFirst {
			if first.has(ch) {
				s.byFirst[ch] = append(s.byFirst[ch], r)
			}
		}
	}
	return s
}

// groupEmitters returns the emitters of a chroma.ByGroups emitter, when each is one that needs no more
// than the text of its group. It is nil for any other emitter.
func groupEmitters(e chroma.Emitter, groups int) []chroma.Emitter {
	s, ok := e.(chroma.SerialisableEmitter)
	if !ok || s.EmitterKind() != "bygroups" {
		return nil
	}
	field := reflect.Indirect(reflect.ValueOf(e)).FieldByName("Emitters")
	if !field.IsValid() || !field.CanInterface() {
		return nil
	}
	emitters, ok := field.Interface().(chroma.Emitters)
	if !ok || len(emitters) != groups {
		return nil
	}
	for _, e := range emitters {
		if e == nil {
			continue
		}
		s, ok := e.(chroma.SerialisableEmitter)
		if !ok {
			return nil
		}
		switch s.EmitterKind() {
		case "token", "using", "usingself":
		default:
			return nil
		}
	}
	return emitters
}

// run tokenises the text into b. It is chroma.LexerState.Iterator.
func (m *machine) run(text []rune, b *batcher) {
	const root = "root"
	end := len(text)
	if m.lexer.Config().EnsureNL && (end == 0 || text[end-1] != '\n') {
		// The line break is there for the rules to match, and is not tokenised.
		text = append(text[:end:end], '\n')
	}
	s := &chroma.LexerState{
		Lexer:          m.lexer,
		Registry:       lexers.GlobalLexerRegistry,
		Text:           text,
		Stack:          []string{root},
		MutatorContext: map[any]any{},
	}
	pos, idle := 0, 0
	for s.Pos < end && len(s.Stack) > 0 && !b.stop() {
		// Some rules send a text back and forth between states for ever.
		if idle++; s.Pos != pos {
			pos, idle = s.Pos, 0
		} else if idle > maxIdleSteps {
			return
		}
		s.State = s.Stack[len(s.Stack)-1]
		state, ok := m.states[s.State]
		if !ok {
			panic("unknown state " + s.State)
		}
		r, match := state.match(text, s.Pos)
		if r == nil {
			// A line break that no rule takes ends whatever the line was in.
			if text[s.Pos] == '\n' && s.State != root {
				s.Stack = []string{root}
				continue
			}
			b.addRunes(chroma.Error, text[s.Pos:s.Pos+1])
			s.Pos++
			continue
		}
		start := s.Pos
		s.Rule = r.index
		s.Pos += match.length
		if r.needsStrings {
			s.Groups, s.NamedGroups = match.strings()
		}
		if r.Mutator != nil {
			if err := r.Mutator.Mutate(s); err != nil {
				panic(err)
			}
		}
		switch {
		case r.isToken:
			b.addRunes(r.token, text[start:s.Pos])
		case r.groups != nil:
			for i, emitter := range r.groups {
				group := match.group(i + 1)
				if typ, ok := emitter.(chroma.TokenType); ok {
					if typ != chroma.Ignore {
						b.addRunes(typ, group)
					}
				} else if emitter != nil && len(group) > 0 {
					addTokens(b, emitter.Emit([]string{string(group)}, s))
				}
			}
		case r.Type != nil:
			addTokens(b, r.Type.Emit(s.Groups, s))
		}
	}
	if s.Pos != len(text) && len(s.Stack) == 0 {
		b.addRunes(chroma.Error, text[s.Pos:])
	}
}

func addTokens(b *batcher, next chroma.Iterator) {
	for token := next(); token != chroma.EOF && !b.stop(); token = next() {
		if token.Type != chroma.Ignore {
			b.addString(token.Type, token.Value)
		}
	}
}

func runeLen(r rune) int {
	if n := utf8.RuneLen(r); n > 0 {
		return n
	}
	return utf8.RuneLen(utf8.RuneError)
}
