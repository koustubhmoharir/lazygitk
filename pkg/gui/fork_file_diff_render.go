package gui

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: renders the inline diff of one file as text for the diff view. The rows are laid out
// by filediff; this file colours and draws them, one line of text per row. Every row starts
// with an OSC 1717 record that states its line, in the form parseDiffLineMetadata reads, so
// that the view can tell which line of the file a row shows.

// resetStyle ends every colour and style the text has set.
const resetStyle = "\x1b[0m"

// clearToLineEnd fills the rest of a row with the background that is set, so that a changed
// line's tint runs the full width of the view (see gocui's trailing fill).
const clearToLineEnd = "\x1b[K"

// plainStyle colours nothing: text in it is written as it is.
var plainStyle = chroma.MustNewStyle("fork-plain", chroma.StyleEntries{})

// diffNotes are the notes the built-in view shows at the end of a row, as the interface's text
// gives them.
type diffNotes struct {
	// noFinalNewline marks the last line of a file that has no newline at its end.
	noFinalNewline string
	// carriageReturn marks a line that ends in a carriage return before its newline, where the
	// line it is paired with doesn't. The carriage return is otherwise invisible.
	carriageReturn string
}

// newFileDiff prepares the diff of two file contents for either layout: their lines, the blocks
// that differ between them, and what the rows are drawn from.
func newFileDiff(path, oldContent, newContent string, opts types.FileDiffOptions, appearance fileHighlightAppearance) (*inlineDiff, []filediff.Block) {
	var matcher filediff.Matcher = filediff.LineMatcher{IgnoreWhitespace: opts.IgnoreWhitespace}
	oldLines := filediff.SplitLines(oldContent)
	newLines := filediff.SplitLines(newContent)
	blocks := matcher.Match(oldLines, newLines)
	return newInlineDiff(path, oldLines, newLines, blocks, opts, appearance), blocks
}

// inlineDiff holds what the rows of one file's diff are drawn from.
type inlineDiff struct {
	path      string
	old, new  fileSide
	formatter chroma.Formatter
	// subduedStyle colours the text that is not the file's: line numbers, folds and notes.
	subduedStyle *chroma.Style
	// faintStyle colours the hatching of a side-by-side column that has no line.
	faintStyle *chroma.Style
	bgs        diffBackgrounds
	foldFormat string
	// oldWidth and newWidth are the widths of the line-number columns: the digits of the
	// largest number on each side.
	oldWidth, newWidth int
	// deletedAt is, for each old line, the new-file line that a record states for its
	// deletion (see deletionNewLine).
	deletedAt []int
	// escapes formats the tokens of the drawing from the escapes of their styles (see formatText).
	// It belongs to one goroutine. With none, each token is formatted directly.
	escapes *escapeMemo
	// columnWidth is the width of each column of a side-by-side row, and tabWidth the width a tab
	// stops at. wrapLines says whether a line too long for its column wraps, rather than being cut.
	scroll, maxScroll int
	columnWidth       int
	tabWidth          int
	wrapLines         bool
	// activeSide is the side the editing keys act on, when a side is shown as active (see
	// types.FileDiffOptions.ActiveSide).
	activeSide *filediff.Side
}

// newInlineDiff prepares the diff of the two sides, which are split into lines, and of the
// blocks that differ between them.
func newInlineDiff(path string, oldLines, newLines []filediff.Line, blocks []filediff.Block, opts types.FileDiffOptions, appearance fileHighlightAppearance) *inlineDiff {
	notes := diffNotes{noFinalNewline: opts.NoFinalNewlineNote, carriageReturn: opts.CarriageReturnNote}
	d := &inlineDiff{
		path:         path,
		old:          newPlainFileSide(oldLines, notes, appearance),
		new:          newPlainFileSide(newLines, notes, appearance),
		formatter:    forkFileHighlightFormatter(appearance.trueColor),
		subduedStyle: forkLineNumberStyle(appearance.lightBackground),
		faintStyle:   forkFaintStyle(appearance.lightBackground),
		bgs:          forkDiffBackgrounds(appearance),
		foldFormat:   opts.FoldFormat,
		oldWidth:     len(strconv.Itoa(len(oldLines))),
		newWidth:     len(strconv.Itoa(len(newLines))),
		deletedAt:    make([]int, len(oldLines)),
		tabWidth:     filediff.DisplayTabWidth(opts.TabWidth, oldLines, newLines),
		wrapLines:    opts.WrapLines,
		activeSide:   opts.ActiveSide,
	}
	for _, blk := range blocks {
		for i := blk.OldStart; i < blk.OldEnd; i++ {
			d.deletedAt[i] = deletionNewLine(blk, len(newLines))
		}
	}
	markPairedLines(blocks, &d.old, &d.new, notes)
	return d
}

// deletionNewLine returns the new-file line that a deletion in blk is stated at: the line that
// follows the deletion, as git numbers it in a diff with context lines (see parseFileSection).
// A new side without lines has no such line, and git states 0 there.
func deletionNewLine(blk filediff.Block, newLineCount int) int {
	if newLineCount == 0 {
		return 0
	}
	return blk.NewStart + 1
}

// drawRow returns the text of one inline row, which starts with its records.
func (d *inlineDiff) drawRow(row filediff.Row) string {
	switch row.Kind {
	case filediff.RowFold:
		return d.drawFold(row)
	case filediff.RowContext:
		return d.drawLine(d.rowRecords(row), row.Old+1, row.New+1, lineShown{side: &d.new, index: row.New, marker: " "})
	case filediff.RowChange:
		// Drawn below: a removed or an added line, as an inline row never holds both.
	}
	if row.New < 0 {
		return d.drawLine(d.rowRecords(row), row.Old+1, 0, lineShown{side: &d.old, index: row.Old, marker: "-", lineBg: d.bgs.removed, wordBg: d.bgs.removedWord})
	}
	return d.drawLine(d.rowRecords(row), 0, row.New+1, lineShown{side: &d.new, index: row.New, marker: "+", lineBg: d.bgs.added, wordBg: d.bgs.addedWord})
}

// rowRecords returns the records that state a row's lines, which are the lines' own identities: a
// context row's line, or a changed row's deletion first and then its addition, so that acting on the
// row acts on both.
func (d *inlineDiff) rowRecords(row filediff.Row) string {
	if row.Kind == filediff.RowContext {
		return d.record("c", row.New+1, 0)
	}
	records := ""
	if row.Old >= 0 {
		records += d.record("d", d.deletedAt[row.Old], row.Old+1)
	}
	if row.New >= 0 {
		records += d.record("a", row.New+1, 0)
	}
	return records
}

// drawFold returns the row that stands for the lines a fold hides. Its record is a hunk
// header for the first line after the hidden lines, as a unified diff states the start of a
// hunk. A fold at the end of the file has no line after it, and states the last line.
func (d *inlineDiff) drawFold(row filediff.Row) string {
	hidden := row.Hidden.OldEnd - row.Hidden.OldStart
	line := min(row.Hidden.NewEnd+1, len(d.new.lines))
	return d.record("h", line, 0) + d.subdued(fmt.Sprintf(d.foldFormat, hidden))
}

// lineShown is the line a row draws, and how it is drawn: its marker, and the backgrounds
// of the whole line and of its changed words. An unchanged line has no backgrounds.
type lineShown struct {
	side   *fileSide
	index  int
	marker string
	lineBg string
	wordBg string
}

// drawLine returns the row for one line, after its record. oldNumber and newNumber are the
// 1-based line numbers on each side, or 0 where the side has no line on the row.
func (d *inlineDiff) drawLine(record string, oldNumber, newNumber int, shown lineShown) string {
	var b strings.Builder
	b.WriteString(record)
	paint(&b, shown.lineBg, d.subdued(d.numbers(oldNumber, newNumber))+" "+shown.marker+" ")

	side := shown.side
	mark := side.marks[shown.index]
	for _, r := range expandTabs(splitRuns(side.tokens[shown.index], emphasised(mark.spans, len(side.shown[shown.index]))), d.tabWidth) {
		bg := shown.lineBg
		if r.emph {
			bg = shown.wordBg
		}
		paint(&b, bg, d.formatText(side.style, r.token))
	}
	if mark.note != "" {
		paint(&b, shown.lineBg, " "+d.subdued(mark.note))
	}
	b.WriteString(clearToLineEnd + resetStyle)
	return b.String()
}

// numbers returns the two line-number columns, each right-aligned to its side's width and
// blank where the side has no line.
func (d *inlineDiff) numbers(oldNumber, newNumber int) string {
	oldText, newText := "", ""
	if oldNumber > 0 {
		oldText = strconv.Itoa(oldNumber)
	}
	if newNumber > 0 {
		newText = strconv.Itoa(newNumber)
	}
	return fmt.Sprintf("%*s %*s", d.oldWidth, oldText, d.newWidth, newText)
}

// subdued returns text in the subdued colour the fork uses for line numbers.
func (d *inlineDiff) subdued(text string) string {
	return d.formatText(d.subduedStyle, chroma.Token{Type: chroma.LineNumbers, Value: text})
}

// record returns the OSC 1717 record that states a row's line: the version, the type of
// line, its new-file line, its old-file line (only for a deletion) and the path.
func (d *inlineDiff) record(kind string, newLine int, oldLine int) string {
	oldField := ""
	if oldLine > 0 {
		oldField = strconv.Itoa(oldLine)
	}
	return fmt.Sprintf("\x1b]1717;1;%s;%d;%s;%s\x07", kind, newLine, oldField, d.path)
}

// fileSide is one version of the file, ready to be drawn.
type fileSide struct {
	lines []filediff.Line
	// shown is each line's text with its control characters made visible.
	shown []string
	// tokens is each line's syntax tokens, which spell out the shown text, or plain text when
	// the file has no syntax that chroma can highlight.
	tokens [][]chroma.Token
	style  *chroma.Style
	// marks is what the diff shows about each line beyond its text.
	marks []lineMarks
}

// lineMarks is what the diff shows about one line beyond its text.
type lineMarks struct {
	// spans are the byte ranges of the words that changed within the line, or nil for the
	// whole line (see filediff.ChangedSpans).
	spans []filediff.Span
	// note is text shown at the end of the line's row, or "" for none.
	note string
}

// newFileSide prepares one version of the file, all of it highlighted.
func newFileSide(path string, lines []filediff.Line, notes diffNotes, appearance fileHighlightAppearance) fileSide {
	side := newPlainFileSide(lines, notes, appearance)
	side.highlight(lexers.Match(path), len(lines))
	return side
}

// newPlainFileSide prepares one version of the file, to be highlighted once it is known how much
// of it is shown.
func newPlainFileSide(lines []filediff.Line, notes diffNotes, appearance fileHighlightAppearance) fileSide {
	side := fileSide{
		lines: lines,
		shown: make([]string, len(lines)),
		marks: make([]lineMarks, len(lines)),
		style: forkFileHighlightStyle(appearance.lightBackground),
	}
	for i, line := range lines {
		side.shown[i] = showControlCharacters(line.Text)
		if line.Ending == "" {
			side.marks[i].note = notes.noFinalNewline
		}
	}
	return side
}

// highlight gives the first upTo lines their tokens. The file is highlighted from its start, so
// that a token which spans lines, such as a comment, is coloured correctly on every line of it.
// A file that can't be highlighted is shown as plain text. A side of which no line is shown is
// not highlighted. The lexer is the one for the file's path, or nil for none.
func (side *fileSide) highlight(lexer chroma.Lexer, upTo int) {
	side.tokens = make([][]chroma.Token, len(side.lines))
	if upTo == 0 {
		return
	}
	var text strings.Builder
	for i, line := range side.lines {
		text.WriteString(side.shown[i])
		// The carriage return of a CRLF ending is not part of the text, and the last line
		// may have no ending at all.
		if line.Ending != "" {
			text.WriteString("\n")
		}
	}

	var tokens [][]chroma.Token
	var err error
	if lexer != nil {
		tokens, err = tokeniseFirstLines(lexer, text.String(), len(side.lines), upTo)
	}
	if lexer == nil || err != nil {
		side.style = plainStyle
		for i, shown := range side.shown {
			side.tokens[i] = []chroma.Token{{Type: chroma.Text, Value: shown}}
		}
		return
	}
	side.tokens = tokens
}

// highlightShown highlights each side as far as the rows show it. Side by side, a row shows the
// line of each side; inline, a context row shows the new side's line alone.
func (d *inlineDiff) highlightShown(rows []filediff.Row, split bool) {
	oldUpTo, newUpTo := 0, 0
	for _, row := range rows {
		switch {
		case row.Kind == filediff.RowFold:
			continue
		case split:
			oldUpTo, newUpTo = max(oldUpTo, row.Old+1), max(newUpTo, row.New+1)
		case row.Kind == filediff.RowContext || row.New >= 0:
			newUpTo = max(newUpTo, row.New+1)
		default:
			oldUpTo = max(oldUpTo, row.Old+1)
		}
	}
	// Finding the lexer of a name takes milliseconds, so it is done once for the two sides.
	lexer := lexers.Match(d.path)
	// Lexing is most of the time it takes to draw a file, so the two sides are lexed at once.
	// Each writes only its own side, and chroma's lexers may be used by several goroutines.
	var wg sync.WaitGroup
	wg.Add(1)
	go utils.Safe(func() {
		defer wg.Done()
		d.old.highlight(lexer, oldUpTo)
	})
	d.new.highlight(lexer, newUpTo)
	wg.Wait()
}

// markPairedLines marks the lines of each block that pair up by position, as a side-by-side
// diff would pair them. A pair's changed words are found, and a pair whose lines differ only
// in their line ending is noted, so that the change is not invisible.
func markPairedLines(blocks []filediff.Block, old, new *fileSide, notes diffNotes) {
	forEachPair(blocks, func(o, n int) {
		old.marks[o].spans, new.marks[n].spans = filediff.ChangedSpans(old.shown[o], new.shown[n])
		if old.lines[o].Text == new.lines[n].Text && old.lines[o].Ending != new.lines[n].Ending {
			old.marks[o].note = endingNote(old.lines[o].Ending, old.marks[o].note, notes)
			new.marks[n].note = endingNote(new.lines[n].Ending, new.marks[n].note, notes)
		}
	})
}

// forEachPair calls fn with the old and new line of each pair that the blocks make: the k-th old line
// of a block is paired with its k-th new line, as a side-by-side diff pairs them. Both the read views
// and the editor mark their paired lines with it.
func forEachPair(blocks []filediff.Block, fn func(o, n int)) {
	for _, blk := range blocks {
		for k := range min(blk.OldEnd-blk.OldStart, blk.NewEnd-blk.NewStart) {
			fn(blk.OldStart+k, blk.NewStart+k)
		}
	}
}

// fileText returns the text that a file's lines are highlighted as: each line with its control
// characters in caret notation, and a line break after each line that has an ending. It is the text
// that the tokens of a side spell out, a token being a piece of it.
func fileText(lines []filediff.Line) string {
	var text strings.Builder
	for _, line := range lines {
		text.WriteString(showControlCharacters(line.Text))
		if line.Ending != "" {
			text.WriteString("\n")
		}
	}
	return text.String()
}

// endingNote returns the note for a line whose ending differs from its pair's. A CRLF ending
// is shown as a carriage return; a missing ending keeps the note it already has.
func endingNote(ending string, note string, notes diffNotes) string {
	if ending == "\r\n" {
		return notes.carriageReturn
	}
	return note
}

// showControlCharacters returns line with each control character, ESC included, in caret
// notation, so that it shows as text and not as a control sequence to the view. A tab is kept,
// since the view draws it.
func showControlCharacters(line string) string {
	var b strings.Builder
	for _, r := range line {
		switch {
		case r == '\t' || !unicode.IsControl(r):
			b.WriteRune(r)
		case r == 0x7f:
			b.WriteString("^?")
		case r < 0x20:
			b.WriteString("^" + string(r+'@'))
		default:
			fmt.Fprintf(&b, "<U+%04X>", r)
		}
	}
	return b.String()
}

// run is a part of a line's text: a token's text, or a piece of it, and whether it lies
// in a changed word.
type run struct {
	token chroma.Token
	emph  bool
	// subdued is set for text drawn in the subdued colour, such as a note, whatever its token.
	subdued bool
	// selected is set for text the editor has selected. It is drawn on the selection's background,
	// over any tint. The read views never select text.
	selected bool
}

// splitRuns cuts a line's tokens where the emphasis changes, so that each run is wholly in or
// wholly out of the changed words. emph has one flag for each byte of the line.
func splitRuns(tokens []chroma.Token, emph []bool) []run {
	var runs []run
	pos := 0
	for _, token := range tokens {
		for start := 0; start < len(token.Value); {
			end := start + 1
			for end < len(token.Value) && emph[pos+end] == emph[pos+start] {
				end++
			}
			runs = append(runs, run{token: chroma.Token{Type: token.Type, Value: token.Value[start:end]}, emph: emph[pos+start]})
			start = end
		}
		pos += len(token.Value)
	}
	return runs
}

// emphasised returns a flag for each byte of a line of n bytes, which is set in the spans.
func emphasised(spans []filediff.Span, n int) []bool {
	flags := make([]bool, n)
	for _, span := range spans {
		for i := span.Start; i < span.End; i++ {
			flags[i] = true
		}
	}
	return flags
}

// formatToken returns token as terminal text in style, with the reset that ends its colour.
func formatToken(formatter chroma.Formatter, style *chroma.Style, token chroma.Token) string {
	var buf strings.Builder
	// The formatter writes text that it can't colour as it is, so the only error it can give
	// is a failure of the writer, which a builder never has. The text is kept if it does.
	if err := formatter.Format(&buf, style, chroma.Literator(token)); err != nil {
		return token.Value
	}
	return buf.String()
}

// paint writes formatted text with the background bg behind it. Each reset in the text ends
// the background as well as the colours, so bg is set again after it: a background then
// survives the colour changes that chroma makes between tokens.
func paint(b *strings.Builder, bg string, formatted string) {
	b.WriteString(bg)
	b.WriteString(strings.ReplaceAll(formatted, resetStyle, resetStyle+bg))
}

// diffBackgrounds are the escape sequences that set the backgrounds of a diff's rows.
type diffBackgrounds struct {
	removed, removedWord string
	added, addedWord     string
}

// diffEntries256 are the entries of the 256-colour palette that stand for the tints. The
// palette has no entries like delta's dark greens and reds, so these are the nearest ones:
// dark entries on a dark background, pale ones on a light background.
type diffEntries256 struct {
	removed, removedWord int
	added, addedWord     int
}

var (
	// Dark: 52 is #5f0000, 88 is #870000, 22 is #005f00, 28 is #008700.
	darkDiffEntries256 = diffEntries256{removed: 52, removedWord: 88, added: 22, addedWord: 28}
	// Pale: 224 is #ffd7d7, 217 is #ffafaf, 194 is #d7ffd7, 157 is #afffaf.
	lightDiffEntries256 = diffEntries256{removed: 224, removedWord: 217, added: 194, addedWord: 157}
)

// forkDiffBackgrounds returns the backgrounds of the diff for an appearance: the palette's
// tints in true colour, and the nearest 256-colour entries otherwise.
func forkDiffBackgrounds(appearance fileHighlightAppearance) diffBackgrounds {
	if appearance.trueColor {
		tints := config.ForkPaletteDiffTints(appearance.lightBackground)
		return diffBackgrounds{
			removed:     trueColourBackground(tints.RemovedLine),
			removedWord: trueColourBackground(tints.RemovedWord),
			added:       trueColourBackground(tints.AddedLine),
			addedWord:   trueColourBackground(tints.AddedWord),
		}
	}
	entries := darkDiffEntries256
	if appearance.lightBackground {
		entries = lightDiffEntries256
	}
	return diffBackgrounds{
		removed:     indexedBackground(entries.removed),
		removedWord: indexedBackground(entries.removedWord),
		added:       indexedBackground(entries.added),
		addedWord:   indexedBackground(entries.addedWord),
	}
}

// trueColourBackground returns the escape sequence that sets a background to the colour hex.
func trueColourBackground(hex string) string {
	c := chroma.MustParseColour(hex)
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.Red(), c.Green(), c.Blue())
}

// indexedBackground returns the escape sequence that sets a background to an entry of the
// 256-colour palette.
func indexedBackground(entry int) string {
	return fmt.Sprintf("\x1b[48;5;%dm", entry)
}
