// Package highlight finds the syntax tokens of a file's lines with chroma's lexers. It gives the same
// tokens as chroma, for a fraction of the time and memory, and gives them in batches while it reads on,
// so that a large file can be coloured as it is tokenised and left at any time.
package highlight

import (
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// Token is a run of a line's text of one type. A line's tokens follow each other and spell out its text,
// so that a token needs no text of its own.
type Token struct {
	// Len is the number of bytes of the run.
	Len int32
	typ int16
}

// Type returns the token's type.
func (t Token) Type() chroma.TokenType {
	return chroma.TokenType(t.typ)
}

// Batch is the tokens of some lines of a file, from line First on.
type Batch struct {
	First int
	Lines [][]Token
}

// Lexer tokenises text of one language. It may be used by several goroutines.
type Lexer struct {
	chroma chroma.Lexer
	// machine runs the lexer's rules, and is nil for a lexer that chroma has to run itself.
	machine func() *machine
	// skip is set with machine for a lexer that has another way with some texts, which chroma then runs.
	skip func(text []rune) bool
}

var known sync.Map // chroma.Lexer -> *Lexer

// ForPath returns the lexer for the file at path, or nil when the path names no language.
func ForPath(path string) *Lexer {
	lexer := lexers.Match(path)
	if lexer == nil {
		return nil
	}
	return ForLexer(lexer)
}

// ForLexer returns the lexer that gives the tokens that the chroma lexer does.
func ForLexer(lexer chroma.Lexer) *Lexer {
	if l, ok := known.Load(lexer); ok {
		return l.(*Lexer)
	}
	l := &Lexer{chroma: lexer}
	rules, ok := lexer.(*chroma.RegexLexer)
	if !ok {
		rules, ok = markdownRules(lexer)
		l.skip = hasFrontmatter
	}
	if ok {
		l.machine = sync.OnceValue(func() *machine { return newMachine(rules) })
	}
	actual, _ := known.LoadOrStore(lexer, l)
	return actual.(*Lexer)
}

// markdownRules returns the lexer that chroma's Markdown lexer uses for text without front matter.
func markdownRules(lexer chroma.Lexer) (*chroma.RegexLexer, bool) {
	if lexer != lexers.Markdown {
		return nil, false
	}
	field := reflect.Indirect(reflect.ValueOf(lexer)).FieldByName("Lexer")
	if !field.IsValid() || !field.CanInterface() {
		return nil, false
	}
	rules, ok := field.Interface().(*chroma.RegexLexer)
	return rules, ok
}

func hasFrontmatter(text []rune) bool {
	return len(text) >= 3 && string(text[:3]) == "---"
}

// The first batch comes soon, so that a view can show the start of a file, and the others are less
// frequent, since each has to be taken in by the UI.
const (
	firstBatchAfter = 20 * time.Millisecond
	batchEvery      = 100 * time.Millisecond
)

// Tokenise tokenises the text of a file of numLines lines, and gives emit the tokens of all of them, in
// order and in batches. It stops early when emit returns false, or once stopped does, and then returns
// false. Text that the lexer fails on is plain text from there on.
func (l *Lexer) Tokenise(text []rune, numLines int, stopped func() bool, emit func(Batch) bool) bool {
	b := newBatcher(numLines, stopped, emit)
	l.run(text, b)
	return b.finish()
}

// TokeniseLine returns the tokens of one line that is tokenised on its own, as if it were the whole
// file. text is the line with its line break, if it has one.
func (l *Lexer) TokeniseLine(text string) []Token {
	var tokens []Token
	l.Tokenise([]rune(text), 1, func() bool { return false }, func(b Batch) bool {
		tokens = b.Lines[0]
		return true
	})
	return tokens
}

func (l *Lexer) run(text []rune, b *batcher) {
	// A lexer panics where its rules are wrong for the text.
	defer func() { _ = recover() }()
	if l.machine != nil && (l.skip == nil || !l.skip(text)) {
		if m := l.machine(); m != nil {
			m.run(text, b)
			return
		}
	}
	rest := string(text)
	next, err := l.chroma.Tokenise(nil, rest)
	if err != nil {
		return
	}
	for token := next(); token != chroma.EOF && !b.stop(); token = next() {
		// A lexer made of two loses text that neither can place.
		if !strings.HasPrefix(rest, token.Value) {
			return
		}
		rest = rest[len(token.Value):]
		b.addString(token.Type, token.Value)
	}
}

// batcher collects tokens as lines, and hands them on in batches.
type batcher struct {
	numLines int
	stopped  func() bool
	emit     func(Batch) bool

	batch Batch
	// tokens holds the tokens of the batch's lines, one line after the other. line is where the
	// line that is being read starts in it.
	tokens []Token
	line   int
	due    time.Time
	checks int
	done   bool
}

func newBatcher(numLines int, stopped func() bool, emit func(Batch) bool) *batcher {
	return &batcher{numLines: numLines, stopped: stopped, emit: emit, due: time.Now().Add(firstBatchAfter)}
}

// stop reports whether the tokenising should end: it was told to, or it has all the lines.
func (b *batcher) stop() bool {
	if b.done {
		return true
	}
	// The clock is not read for each token, which takes less time than that.
	b.checks++
	if b.checks%64 != 0 {
		return false
	}
	if b.stopped() {
		b.done = true
	} else if len(b.batch.Lines) > 0 && time.Now().After(b.due) {
		b.flush()
		b.due = time.Now().Add(batchEvery)
	}
	return b.done
}

// flush hands on the lines that are complete.
func (b *batcher) flush() {
	if !b.emit(b.batch) {
		b.done = true
	}
	b.batch = Batch{First: b.batch.First + len(b.batch.Lines)}
	b.tokens, b.line = append([]Token(nil), b.tokens[b.line:]...), 0
}

// finish hands on the rest of the lines. A line that the lexer gave no tokens has none.
func (b *batcher) finish() bool {
	if b.done && b.batch.First+len(b.batch.Lines) < b.numLines {
		return false
	}
	for b.batch.First+len(b.batch.Lines) < b.numLines {
		b.endLine()
	}
	if len(b.batch.Lines) > 0 && !b.emit(b.batch) {
		return false
	}
	return true
}

func (b *batcher) endLine() {
	if b.batch.First+len(b.batch.Lines) >= b.numLines {
		return
	}
	b.batch.Lines = append(b.batch.Lines, b.tokens[b.line:len(b.tokens):len(b.tokens)])
	b.line = len(b.tokens)
	if b.batch.First+len(b.batch.Lines) == b.numLines {
		b.done = true
	}
}

// add adds a run of n bytes, without a line break, to the line.
func (b *batcher) add(typ chroma.TokenType, n int) {
	if n == 0 {
		return
	}
	if last := len(b.tokens) - 1; last >= b.line && b.tokens[last].typ == int16(typ) {
		b.tokens[last].Len += int32(n)
		return
	}
	b.tokens = append(b.tokens, Token{Len: int32(n), typ: int16(typ)})
}

func (b *batcher) addString(typ chroma.TokenType, text string) {
	for {
		end := strings.IndexByte(text, '\n')
		if end < 0 {
			b.add(typ, len(text))
			return
		}
		b.add(typ, end)
		b.endLine()
		text = text[end+1:]
	}
}

func (b *batcher) addRunes(typ chroma.TokenType, text []rune) {
	n := 0
	for _, r := range text {
		switch {
		case r == '\n':
			b.add(typ, n)
			b.endLine()
			n = 0
		case r < 0x80:
			n++
		default:
			n += runeLen(r)
		}
	}
	b.add(typ, n)
}
