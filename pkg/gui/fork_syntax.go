package gui

import (
	"runtime"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the syntax colours of a file that is only read (the editors have fork_file_edit_highlight.go). A
// file is tokenised as a whole, since a comment or a string may span lines, and that takes seconds for a
// large one. So it is done on a goroutine, from the top, and the view is drawn without waiting for it. A
// line that is shown before its tokens are there is tokenised alone, which gives the same tokens for most
// lines, and is drawn again once it has them (see fork_lazy_rows.go).

// syntaxSlots bounds how many files are tokenised at once, so that the UI and git keep some of the CPU.
var syntaxSlots = make(chan struct{}, max(1, runtime.GOMAXPROCS(0)/2))

// maxAloneBytes is the longest line that is tokenised alone, which happens while it is drawn. A longer one
// stays plain until the whole file's tokens have reached it.
const maxAloneBytes = 4096

// fileSyntax holds the tokens of a file's lines, as far as they are there. Its methods may be called from
// any goroutine.
type fileSyntax struct {
	// lexer is nil for a file that is shown as plain text.
	lexer *highlight.Lexer
	lines []filediff.Line
	// raw says that the lines are shown as they are, with their control characters.
	raw bool

	mutex sync.Mutex
	// tokens are those of the lines before reached.
	tokens  [][]highlight.Token
	reached int
	// ended is set once no more tokens come. The lines that have none then stay as they are.
	ended bool
	// news is closed and replaced when reached or ended changes.
	news chan struct{}
}

func newFileSyntax(lexer *highlight.Lexer, lines []filediff.Line) *fileSyntax {
	return &fileSyntax{lexer: lexer, lines: lines, news: make(chan struct{})}
}

// start tokenises the lines before upTo on a goroutine, until stopped says that nobody wants them. arrived is
// called there each time that some have come.
func (s *fileSyntax) start(upTo int, stopped func() bool, arrived func()) {
	if s.lexer == nil || upTo == 0 {
		s.take(highlight.Batch{}, true)
		return
	}
	go utils.Safe(func() {
		syntaxSlots <- struct{}{}
		defer func() { <-syntaxSlots }()
		defer s.take(highlight.Batch{}, true)
		if stopped() {
			return
		}
		s.lexer.Tokenise(shownRunes(s.lines, s.raw), upTo, stopped, func(b highlight.Batch) bool {
			s.take(b, false)
			arrived()
			return true
		})
	})
}

func (s *fileSyntax) take(b highlight.Batch, ended bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.tokens = append(s.tokens, b.Lines...)
	s.reached = len(s.tokens)
	s.ended = s.ended || ended
	close(s.news)
	s.news = make(chan struct{})
}

// has reports whether line i is not going to get other tokens than it has now.
func (s *fileSyntax) has(i int) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return i < s.reached || s.ended
}

// wait waits until the lines before upTo have their tokens, or until late is closed.
func (s *fileSyntax) wait(upTo int, late <-chan struct{}) {
	for {
		s.mutex.Lock()
		done, news := s.reached >= upTo || s.ended, s.news
		s.mutex.Unlock()
		if done {
			return
		}
		select {
		case <-news:
		case <-late:
			return
		}
	}
}

// tokensOf returns the tokens of line i, whose shown text is given. When they are not there yet, the line is
// tokenised alone if alone is set, and is one token of plain text otherwise.
func (s *fileSyntax) tokensOf(i int, shown string, alone bool) []highlight.Token {
	s.mutex.Lock()
	var tokens []highlight.Token
	found := i < s.reached
	if found {
		tokens = s.tokens[i]
	}
	s.mutex.Unlock()
	if !found && alone && s.lexer != nil {
		tokens = tokeniseAlone(s.lexer, shown, s.lines[i].Ending)
	}
	return tokens
}

// tokeniseAlone tokenises one line on its own, with its line break if it has one.
func tokeniseAlone(lexer *highlight.Lexer, shown string, ending string) []highlight.Token {
	if len(shown) > maxAloneBytes {
		return nil
	}
	if ending != "" {
		shown += "\n"
	}
	return lexer.TokeniseLine(shown)
}

// chromaTokens returns the tokens of a line with the pieces of its shown text that they stand for. Text that
// no token covers is plain. A token that ends inside a character takes the whole of it, as the view would
// show the parts of a character that is in two colours as characters of their own.
func chromaTokens(tokens []highlight.Token, shown string) []chroma.Token {
	result := make([]chroma.Token, 0, len(tokens)+1)
	start, end := 0, 0
	for _, token := range tokens {
		end = min(end+int(token.Len), len(shown))
		if end <= start {
			continue
		}
		next := end
		if end < len(shown) && (shown[end-1] >= utf8.RuneSelf || shown[end] >= utf8.RuneSelf) {
			for next = start; next < end; {
				next = filediff.ClusterEnd(shown, next)
			}
		}
		result = append(result, chroma.Token{Type: token.Type(), Value: shown[start:next]})
		start = next
	}
	if start < len(shown) {
		result = append(result, chroma.Token{Type: chroma.Text, Value: shown[start:]})
	}
	return result
}

// shownRunes returns the text that a file's lines are tokenised as: each line with its control characters in
// caret notation (see showControlCharacters) unless raw is set, and a line break after each line that has an
// ending.
func shownRunes(lines []filediff.Line, raw bool) []rune {
	size := 0
	for _, line := range lines {
		size += len(line.Text) + 1
	}
	text := make([]rune, 0, size)
	for _, line := range lines {
		shown := line.Text
		if !raw {
			shown = showControlCharacters(shown)
		}
		for i := 0; i < len(shown); {
			r, n := rune(shown[i]), 1
			if r >= utf8.RuneSelf {
				r, n = utf8.DecodeRuneInString(shown[i:])
			}
			text = append(text, r)
			i += n
		}
		if line.Ending != "" {
			text = append(text, '\n')
		}
	}
	return text
}

// hasControlCharacters reports whether showControlCharacters would change the text. Text that is not valid
// UTF-8 is changed by it too.
func hasControlCharacters(text string) bool {
	for i := range len(text) {
		if c := text[i]; c < ' ' && c != '\t' || c == 0x7f || c >= utf8.RuneSelf {
			return !utf8.ValidString(text) || containsControl(text)
		}
	}
	return false
}

func containsControl(text string) bool {
	for _, r := range text {
		if r != '\t' && unicode.IsControl(r) {
			return true
		}
	}
	return false
}
