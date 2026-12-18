package filediff

import "strings"

// Indent is the Tab key. A selection over several lines indents all of them but the empty ones, which
// would be left with trailing whitespace. Anything else replaces the selection, or goes in at the
// cursor, with one indent.
func (e *TextEditor) Indent() bool {
	lines := e.lines()
	start, end, selected := e.caret.Range()
	if selected && end.Line > start.Line {
		unit := indentUnit(lines)
		first, last := selectedLines(lines, start, end, selected)
		return e.rewriteLines(first, last, func(line Line) (Line, int) {
			if line.Text == "" {
				return line, 0
			}
			return Line{Text: unit + line.Text, Ending: line.Ending}, len(unit)
		})
	}
	return e.change(start, end, indentUnit(lines), changeOther, false)
}

// Unindent is Shift+Tab. It removes one indent from the line at the cursor, or from each selected line.
func (e *TextEditor) Unindent() bool {
	lines := e.lines()
	start, end, selected := e.caret.Range()
	first, last := selectedLines(lines, start, end, selected)
	step := spaceStep(lines)
	return e.rewriteLines(first, last, func(line Line) (Line, int) {
		removed := indentLength(line.Text, step)
		return Line{Text: line.Text[removed:], Ending: line.Ending}, -removed
	})
}

// selectedLines returns the first and last lines that an indent or unindent changes. A selection that
// ends at the start of a line leaves that line out, as an editor's selection of whole lines does. The
// empty line after the last line break is never changed, so the last line is the last stored one.
func selectedLines(lines []Line, start Position, end Position, selected bool) (first int, last int) {
	if !selected {
		return start.Line, start.Line
	}
	last = end.Line
	if end.Offset == 0 && last > start.Line {
		last--
	}
	return start.Line, min(last, len(lines)-1)
}

// rewriteLines changes the lines from first to last, one by one. rewrite gives each line's new text,
// and how many bytes it added at its start, negative for removed. The cursor and the anchor move with
// the text on their lines, and the change is one step.
func (e *TextEditor) rewriteLines(first int, last int, rewrite func(Line) (Line, int)) bool {
	lines := e.lines()
	if first > last {
		return false
	}
	removed := make([]Line, last-first+1)
	copy(removed, lines[first:last+1])
	added := make([]Line, len(removed))
	shifts := make([]int, len(removed))
	changed := false
	for i, line := range removed {
		added[i], shifts[i] = rewrite(line)
		changed = changed || shifts[i] != 0
	}
	if !changed {
		return false
	}
	shift := func(p Position) Position {
		if p.Line < first || p.Line > last {
			return p
		}
		i := p.Line - first
		offset := max(p.Offset+shifts[i], 0)
		return Position{Line: p.Line, Offset: snapForward(added[i].Text, offset)}
	}
	before := e.caret
	after := Caret{Cursor: shift(before.Cursor), HasAnchor: before.HasAnchor}
	if before.HasAnchor {
		after.Anchor = shift(before.Anchor)
	}
	exists := e.buffer.Document().Exists
	edit := Edit{
		Replacements: []Replacement{{Start: first, Removed: removed, Added: added}},
		ExistsBefore: exists,
		ExistsAfter:  exists,
	}
	e.buffer.ApplyEditing(edit, before, after, false)
	e.caret = after
	e.wantColumn = e.columnOf(after.Cursor)
	e.kind = changeOther
	return true
}

// indentLength returns how many bytes one indent takes from the start of the text: a tab, or else up
// to step spaces.
func indentLength(text string, step int) int {
	if strings.HasPrefix(text, "\t") {
		return 1
	}
	spaces := len(text) - len(strings.TrimLeft(text, " "))
	return min(spaces, step)
}

// indentUnit returns the text of one indent in the document. It is a tab when the document's indented
// lines mostly start with tabs, or when it has none, and otherwise the document's space step.
func indentUnit(lines []Line) string {
	tabs, spaces := 0, 0
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line.Text, "\t"):
			tabs++
		case strings.HasPrefix(line.Text, " "):
			spaces++
		}
	}
	if tabs >= spaces {
		return "\t"
	}
	return strings.Repeat(" ", spaceStep(lines))
}

// spaceStepDefault is the space step when the document's indentation shows none.
const spaceStepDefault = 4

// spaceStep returns the most common step of the document's indentation in spaces: how much more a
// line is indented than the line before it, when that is 2, 4 or 8. Ties go to the smaller step.
func spaceStep(lines []Line) int {
	steps := []int{2, 4, 8}
	counts := make([]int, len(steps))
	previous := 0
	for _, line := range lines {
		if strings.TrimLeft(line.Text, " \t") == "" {
			continue
		}
		indent := 0
		if !strings.HasPrefix(line.Text, "\t") {
			indent = len(line.Text) - len(strings.TrimLeft(line.Text, " "))
		}
		for i, step := range steps {
			if indent-previous == step {
				counts[i]++
			}
		}
		previous = indent
	}
	best := -1
	for i := range steps {
		if counts[i] > 0 && (best < 0 || counts[i] > counts[best]) {
			best = i
		}
	}
	if best < 0 {
		return spaceStepDefault
	}
	return steps[best]
}
