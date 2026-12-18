package filediff

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
)

// The reference model below works on the whole content as one string, with the cursor and anchor as
// byte offsets into it. It has no lines and no Buffer, so it shares none of the editor's line
// handling; the editing rules are written out again here from the text.

// refCell is a character of the content: a grapheme cluster, or a byte that is not valid UTF-8.
type refCell struct {
	text       string
	start, end int
}

// refCells splits the content into its characters. A "\r\n" is one cell, since it is one line break.
func refCells(s string) []refCell {
	var cells []refCell
	for i := 0; i < len(s); {
		n := 1
		if r, size := utf8.DecodeRuneInString(s[i:]); !(r == utf8.RuneError && size == 1) {
			cluster, _, _, _ := uniseg.FirstGraphemeClusterInString(s[i:], -1)
			n = refValidPrefix(cluster)
		}
		cells = append(cells, refCell{text: s[i : i+n], start: i, end: i + n})
		i += n
	}
	return cells
}

// refValidPrefix returns the length of the cluster up to its first byte that is not valid UTF-8.
func refValidPrefix(cluster string) int {
	for i := 0; i < len(cluster); {
		r, size := utf8.DecodeRuneInString(cluster[i:])
		if i > 0 && r == utf8.RuneError && size == 1 {
			return i
		}
		i += size
	}
	return len(cluster)
}

// refIsBoundary reports whether off is the start or the end of a cell of s.
func refIsBoundary(s string, off int) bool {
	for _, c := range refCells(s) {
		if c.start == off || c.end == off {
			return true
		}
	}
	return off == 0 || off == len(s)
}

// refBreakEnding returns the ending of the line break that ends the line the position is in: the
// first "\n" at or after it, with "\r" before it for CRLF. Without a break, it is the common ending.
func refBreakEnding(s string, pos int) string {
	i := strings.IndexByte(s[pos:], '\n')
	if i < 0 {
		return refCommonEnding(s)
	}
	i += pos
	if i > pos && s[i-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

// refCommonEnding returns "\r\n" when more lines end that way than with "\n", and "\n" otherwise.
func refCommonEnding(s string) string {
	crlf := strings.Count(s, "\r\n")
	lf := strings.Count(s, "\n") - crlf
	if crlf > lf {
		return "\r\n"
	}
	return "\n"
}

// refNormalize gives every line break in text the ending nl.
func refNormalize(text string, nl string) string {
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
			b.WriteString(nl)
		case '\n':
			b.WriteString(nl)
		default:
			b.WriteByte(text[i])
		}
	}
	return b.String()
}

// refSnapForward moves an offset that is inside a cell to where a cursor goes: the end of the cell,
// except inside a CRLF, which is the start of the break, since the line ends before it.
func refSnapForward(s string, off int) int {
	for _, c := range refCells(s) {
		if c.start < off && off < c.end {
			if c.text == "\r\n" {
				return c.start
			}
			return c.end
		}
	}
	return off
}

// refLineStart returns the offset where the line of pos starts.
func refLineStart(s string, pos int) int {
	return strings.LastIndexByte(s[:pos], '\n') + 1
}

// refLineEnd returns the offset where the line of pos ends, before its line break.
func refLineEnd(s string, pos int) int {
	i := strings.IndexByte(s[pos:], '\n')
	if i < 0 {
		return len(s)
	}
	i += pos
	if i > pos && s[i-1] == '\r' {
		return i - 1
	}
	return i
}

// refWordCells returns the cells with a CRLF as "\n", for the word rules, and each cell's start.
func refWordCells(s string) (texts []string, starts []int) {
	for _, c := range refCells(s) {
		text := c.text
		if text == "\r\n" {
			text = "\n"
		}
		texts = append(texts, text)
		starts = append(starts, c.start)
	}
	return texts, append(starts, len(s))
}

func refIsSpace(text string) bool {
	return text == " " || text == "\t"
}

func refIsSeparator(text string) bool {
	return len(text) == 1 && strings.Contains("*?_+-.[]~=/&;!#$%^(){}<>", text)
}

// refWordLeft returns the offset of the word start before cur, as a prompt moves to it.
func refWordLeft(s string, cur int) int {
	texts, starts := refWordCells(s)
	i := 0
	for starts[i] != cur {
		i++
	}
	if i == 0 {
		return 0
	}
	if texts[i-1] == "\n" {
		return starts[i-1]
	}
	for i > 0 && refIsSpace(texts[i-1]) {
		i--
	}
	seps := false
	for i > 0 && refIsSeparator(texts[i-1]) {
		i--
		seps = true
	}
	if !seps {
		for i > 0 && texts[i-1] != "\n" && !refIsSpace(texts[i-1]) && !refIsSeparator(texts[i-1]) {
			i--
		}
	}
	return starts[i]
}

// refWordRight returns the offset of the word end after cur, as a prompt moves to it.
func refWordRight(s string, cur int) int {
	texts, starts := refWordCells(s)
	i := 0
	for starts[i] != cur {
		i++
	}
	if i == len(texts) {
		return cur
	}
	if texts[i] == "\n" {
		return starts[i+1]
	}
	for i < len(texts) && refIsSpace(texts[i]) {
		i++
	}
	seps := false
	for i < len(texts) && refIsSeparator(texts[i]) {
		i++
		seps = true
	}
	if !seps {
		for i < len(texts) && texts[i] != "\n" && !refIsSpace(texts[i]) && !refIsSeparator(texts[i]) {
			i++
		}
	}
	return starts[i]
}

// refModel is the reference: the content, and the cursor and anchor as offsets into it.
type refModel struct {
	s         string
	cur       int
	anchor    int
	hasAnchor bool
}

// selected returns the selected range in order, and whether there is one.
func (m *refModel) selected() (start int, end int, ok bool) {
	if !m.hasAnchor || m.anchor == m.cur {
		return m.cur, m.cur, false
	}
	return min(m.anchor, m.cur), max(m.anchor, m.cur), true
}

// replace replaces the text from start to end, and puts the cursor after the new text.
func (m *refModel) replace(start, end int, text string) {
	ins := refNormalize(text, refBreakEnding(m.s, start))
	m.s = m.s[:start] + ins + m.s[end:]
	m.cur = refSnapForward(m.s, start+len(ins))
	m.hasAnchor = false
}

// replaceSelection replaces the selection, or inserts at the cursor.
func (m *refModel) replaceSelection(text string) {
	start, end, _ := m.selected()
	m.replace(start, end, text)
}

// move moves the cursor to to; extending keeps the anchor, and not extending drops the selection.
func (m *refModel) move(to int, extend bool) {
	if extend && !m.hasAnchor {
		m.anchor, m.hasAnchor = m.cur, true
	}
	if !extend {
		m.hasAnchor = false
	}
	m.cur = to
}

// prevCell returns the offset of the cell before cur, or cur at the start.
func (m *refModel) prevCell() int {
	if m.cur == 0 {
		return 0
	}
	_, starts := refWordCells(m.s)
	for i := len(starts) - 2; i >= 0; i-- {
		if starts[i] < m.cur {
			return starts[i]
		}
	}
	return 0
}

// nextCell returns the offset of the cell after cur, or cur at the end.
func (m *refModel) nextCell() int {
	_, starts := refWordCells(m.s)
	for _, start := range starts {
		if start > m.cur {
			return start
		}
	}
	return m.cur
}

// firstNonBlank returns the offset of the first character of cur's line that is not a space or a
// tab, or the line's end when there is none.
func (m *refModel) firstNonBlank() int {
	end := refLineEnd(m.s, m.cur)
	for _, c := range refCells(m.s[refLineStart(m.s, m.cur):end]) {
		if !refIsSpace(c.text) {
			return refLineStart(m.s, m.cur) + c.start
		}
	}
	return end
}

// flat returns the offset in the content of a position of the editor, from its lines.
func flat(lines []Line, p Position) int {
	off := 0
	for i := range p.Line {
		off += len(lines[i].Text) + len(lines[i].Ending)
	}
	return off + p.Offset
}

// checkEditor checks the editor's text, cursor and selection against the reference, and that the
// cursor is on a valid position: a line of the document, and a boundary of its text.
func checkEditor(t *testing.T, e *TextEditor, m *refModel, step string) {
	t.Helper()
	if !assert.Equal(t, m.s, textOf(e), "%s: text", step) {
		t.FailNow()
	}
	checkPositions(t, e, step)
	lines := e.buffer.Document().Lines
	caret := e.Caret()
	if !assert.Equal(t, m.cur, flat(lines, caret.Cursor), "%s: cursor", step) {
		t.FailNow()
	}
	start, end, ok := caret.Range()
	mStart, mEnd, mOK := m.selected()
	if !assert.Equal(t, mOK, ok, "%s: selected", step) {
		t.FailNow()
	}
	if ok && !assert.Equal(t, []int{mStart, mEnd}, []int{flat(lines, start), flat(lines, end)}, "%s: selection", step) {
		t.FailNow()
	}
}

// checkPositions checks that the cursor and the anchor are valid: on a line of the document, at a
// boundary of its text.
func checkPositions(t *testing.T, e *TextEditor, step string) {
	t.Helper()
	lines := e.buffer.Document().Lines
	caret := e.Caret()
	positions := []Position{caret.Cursor}
	if caret.HasAnchor {
		positions = append(positions, caret.Anchor)
	}
	for _, p := range positions {
		if !assert.True(t, p.Line >= 0 && p.Line < LineCount(lines), "%s: line %d of %d", step, p.Line, LineCount(lines)) {
			t.FailNow()
		}
		text := lineAt(lines, p.Line).Text
		if !assert.True(t, p.Offset >= 0 && p.Offset <= len(text), "%s: offset %d in %q", step, p.Offset, text) {
			t.FailNow()
		}
		if !assert.True(t, refIsBoundary(text, p.Offset), "%s: offset %d is not a boundary in %q", step, p.Offset, text) {
			t.FailNow()
		}
	}
}

// randomPieces are the pieces that random text is made of: letters, spaces, wide characters, emoji,
// combining marks, a lone carriage return and a byte that is not valid UTF-8.
var randomPieces = []string{"a", "b", "x", " ", "  ", "\t", "é", "e\u0301", "中", "😀", "👨\u200d👩\u200d👧", "🇦🇸", "\xff", "\u0301", "foo.bar", "(", "\r"}

// randomBreaks are the line breaks that random text may have.
var randomBreaks = []string{"\n", "\r\n", "\r"}

// randomText returns n random pieces, with a line break after some of them.
func randomText(rng *rand.Rand, n int) string {
	var b strings.Builder
	for range n {
		b.WriteString(randomPieces[rng.IntN(len(randomPieces))])
		if rng.IntN(5) == 0 {
			b.WriteString(randomBreaks[rng.IntN(len(randomBreaks))])
		}
	}
	return b.String()
}

// randomContent returns the content of a file, with its own endings, and maybe without a final newline.
func randomContent(rng *rand.Rand) string {
	content := randomText(rng, 5+rng.IntN(30))
	if rng.IntN(2) == 0 {
		content += "\n"
	}
	return content
}

// randomEdit makes one random operation on the editor and on the model, and describes it.
func randomEdit(rng *rand.Rand, e *TextEditor, m *refModel, buffer *Buffer, saved *bool) string {
	extend := rng.IntN(3) == 0
	op := rng.IntN(26)
	// Deletions would empty a short text quickly, so a short text is mostly typed into.
	if len(m.s) < 300 && rng.IntN(2) == 0 {
		op = rng.IntN(8)
	}
	switch op {
	case 0, 1, 2, 3, 4, 5:
		text := randomText(rng, 1)
		e.Type(text)
		m.replaceSelection(text)
		return fmt.Sprintf("type %q", text)
	case 6:
		text := randomText(rng, 2+rng.IntN(8))
		e.Paste(text)
		m.replaceSelection(text)
		return fmt.Sprintf("paste %q", text)
	case 7:
		e.NewLine()
		start, end, _ := m.selected()
		indent := refIndent(m.s, start)
		m.replace(start, end, "\n"+indent)
		return "new line"
	case 8, 9, 10:
		e.Backspace()
		start, end, ok := m.selected()
		if !ok {
			start = m.prevCell()
		}
		m.replace(start, end, "")
		return "backspace"
	case 11, 12:
		e.Delete()
		start, end, ok := m.selected()
		if !ok {
			end = m.nextCell()
		}
		m.replace(start, end, "")
		return "delete"
	case 13:
		e.DeleteWordLeft()
		start, end, ok := m.selected()
		if !ok {
			start = refWordLeft(m.s, m.cur)
		}
		m.replace(start, end, "")
		return "delete word left"
	case 14:
		e.DeleteWordRight()
		start, end, ok := m.selected()
		if !ok {
			end = refWordRight(m.s, m.cur)
		}
		m.replace(start, end, "")
		return "delete word right"
	case 15:
		if _, _, ok := m.selected(); ok {
			e.Cut()
			m.replaceSelection("")
		}
		return "cut"
	case 16:
		e.MoveLeft(extend)
		start, _, ok := m.selected()
		if ok && !extend {
			m.move(start, false)
		} else {
			m.move(m.prevCell(), extend)
		}
		return fmt.Sprintf("left extend=%v", extend)
	case 17:
		e.MoveRight(extend)
		_, end, ok := m.selected()
		if ok && !extend {
			m.move(end, false)
		} else {
			m.move(m.nextCell(), extend)
		}
		return fmt.Sprintf("right extend=%v", extend)
	case 18:
		e.MoveWordLeft(extend)
		m.move(refWordLeft(m.s, m.cur), extend)
		return fmt.Sprintf("word left extend=%v", extend)
	case 19:
		e.MoveWordRight(extend)
		m.move(refWordRight(m.s, m.cur), extend)
		return fmt.Sprintf("word right extend=%v", extend)
	case 20:
		e.MoveLineStart(extend)
		first := m.firstNonBlank()
		target := first
		if m.cur == first {
			target = refLineStart(m.s, m.cur)
		}
		m.move(target, extend)
		return fmt.Sprintf("line start extend=%v", extend)
	case 21:
		e.MoveLineEnd(extend)
		m.move(refLineEnd(m.s, m.cur), extend)
		return fmt.Sprintf("line end extend=%v", extend)
	case 22:
		if rng.IntN(2) == 0 {
			e.MoveDocumentStart(extend)
			m.move(0, extend)
			return "document start"
		}
		e.MoveDocumentEnd(extend)
		m.move(len(m.s), extend)
		return "document end"
	case 23:
		e.SelectAll()
		m.anchor, m.hasAnchor, m.cur = 0, true, len(m.s)
		return "select all"
	case 24:
		// Up and down keep the column, which the model does not follow; the cursor is taken from the
		// editor once it is checked to be valid, and only the text is compared exactly.
		count := rng.IntN(5) - 2
		e.MoveLines(count, extend)
		m.syncCursor(e, extend)
		return fmt.Sprintf("lines %d extend=%v", count, extend)
	default:
		if rng.IntN(2) == 0 {
			buffer.MarkSaved()
			*saved = true
			return "save"
		}
		line := rng.IntN(LineCount(e.buffer.Document().Lines) + 1)
		offset := rng.IntN(8)
		e.MoveTo(Position{Line: line, Offset: offset}, extend)
		m.syncCursor(e, extend)
		return fmt.Sprintf("click %d:%d extend=%v", line, offset, extend)
	}
}

// syncCursor takes the editor's cursor and anchor into the model, for moves whose target is not
// modelled. The editor's positions are checked against the content before they are taken.
func (m *refModel) syncCursor(e *TextEditor, extend bool) {
	lines := e.buffer.Document().Lines
	caret := e.Caret()
	m.cur = flat(lines, caret.Cursor)
	m.hasAnchor = caret.HasAnchor && extend
	if m.hasAnchor {
		m.anchor = flat(lines, caret.Anchor)
	}
}

// refIndent returns the leading whitespace of the line of pos, up to pos.
func refIndent(s string, pos int) string {
	start := refLineStart(s, pos)
	indent := ""
	for i := start; i < pos && (s[i] == ' ' || s[i] == '\t'); i++ {
		indent += string(s[i])
	}
	return indent
}

// TestRandomEditsMatchTheReferenceModel makes thousands of random edits and moves, checking the text,
// cursor and selection against a model after each, then undoes everything and redoes everything.
func TestRandomEditsMatchTheReferenceModel(t *testing.T) {
	for _, seed := range []uint64{1, 2, 3} {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(seed, 0x7e47))
			content := randomContent(rng)
			buffer := NewBuffer(NewDocument(content))
			e := NewTextEditor(buffer, 4)
			m := &refModel{s: content}
			saved := false

			for i := range 1500 {
				step := fmt.Sprintf("op %d: %s", i, randomEdit(rng, e, m, buffer, &saved))
				checkEditor(t, e, m, step)
			}

			for e.Undo() {
				checkPositions(t, e, "undo")
			}
			assert.Equal(t, content, textOf(e), "undoing everything gives back the original bytes")
			if !saved {
				assert.False(t, buffer.Modified(), "undoing everything is unmodified")
			}

			for e.Redo() {
				checkPositions(t, e, "redo")
			}
			assert.Equal(t, m.s, textOf(e), "redoing everything gives back the final bytes")
		})
	}
}
