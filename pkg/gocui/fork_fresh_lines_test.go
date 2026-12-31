package gocui

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOverwriteOnlyLinesMatchesFullOverwrite(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	newView := func() *View { return NewView("name", 0, 0, 20, 12, OutputTrue) }
	view, full := newView(), newView()
	for step := range 200 {
		count := random.IntN(40)
		y := random.IntN(max(count, 1))
		var lines []string
		for i := range random.IntN(10) {
			if y+i < count {
				lines = append(lines, fmt.Sprintf("\x1b[41mline %d of step %d\x1b[0m", y+i, step))
			}
		}
		content := strings.Join(lines, "\n")
		if step%50 == 49 {
			view.SetContent("something else")
		}
		view.OverwriteOnlyLines(count, y, content)
		full.OverwriteLinesAndClearEverythingElse(count, y, content)
		view.refreshViewLinesIfNeeded()
		full.refreshViewLinesIfNeeded()

		assert.Equal(t, full.BufferLines(), view.BufferLines())
		if !assert.Len(t, view.viewLines, len(full.viewLines)) {
			return
		}
		for i := range full.viewLines {
			assert.Equal(t, full.viewLines[i].linesY, view.viewLines[i].linesY)
			assert.Equal(t, cells(full.viewLines[i].line).String(), cells(view.viewLines[i].line).String())
			assert.Equal(t, full.viewLines[i].trailingFillAttributes, view.viewLines[i].trailingFillAttributes)
			if i >= y && i < y+len(lines) {
				assert.Equal(t, full.lineWrapping(i), view.lineWrapping(i))
			}
		}
	}
}

func TestFreshLines(t *testing.T) {
	const red, green = "\x1b[31m", "\x1b[32m"
	view := NewView("name", 0, 0, 7, 4, OutputNormal)
	view.Wrap = true
	view.WriteString(red + "one two\n" + red + "three\n" + red + "four five\n" + red + "six\n")
	view.refreshViewLinesIfNeeded()

	var asked []int
	view.SetFreshLine(func(line int) (string, bool) {
		asked = append(asked, line)
		switch line {
		case 0:
			return green + "one two", true
		case 1:
			return green + "other text", true
		}
		return "", false
	})
	assert.True(t, view.NeedsRedraw())
	view.freshenLines(1, 3)

	// Only the lines shown are asked for, and a line whose text is not the same is left.
	assert.Equal(t, []int{0, 1, 2}, asked)
	assert.Equal(t, []string{"one", "two", "three", "four", "five", "six"}, view.ViewBufferLines())
	for y, want := range []Attribute{ColorGreen, ColorGreen, ColorRed, ColorRed, ColorRed, ColorRed} {
		assert.Equal(t, want, view.viewLines[y].line[0].fgColor, "view line %d", y)
	}

	view.SetContent("new")
	asked = nil
	view.refreshViewLinesIfNeeded()
	view.freshenLines(0, 3)
	assert.Empty(t, asked)

	// Set while other content is being rendered, it goes with that content.
	view.BeginOffscreenRender()
	view.SetFreshLine(func(int) (string, bool) { asked = append(asked, 1); return "", false })
	view.freshenLines(0, 3)
	assert.Empty(t, asked)
	view.WriteString("next")
	view.SwapInOffscreenRender()
	view.refreshViewLinesIfNeeded()
	view.freshenLines(0, 3)
	assert.Len(t, asked, 1)
}

// Whatever else writes to the view, OverwriteOnlyLines clears it.
func TestOverwriteOnlyLinesAfterAnotherWriter(t *testing.T) {
	other := NewView("other", 0, 0, 20, 12, OutputTrue)
	other.SetContent("d\ne\nf")
	for name, write := range map[string]func(*View){
		"SetContent":     func(v *View) { v.SetContent("d\ne\nf") },
		"OverwriteLines": func(v *View) { v.OverwriteLines(0, "d\ne\nf") },
		"Reset":          func(v *View) { v.Reset(); v.WriteString("d\ne\nf") },
		"CopyContent":    func(v *View) { v.CopyContent(other) },
		"a render off the screen": func(v *View) {
			v.BeginOffscreenRender()
			v.WriteString("d\ne\nf")
			v.SwapInOffscreenRender()
		},
	} {
		for _, drawn := range []bool{false, true} {
			view := NewView("name", 0, 0, 20, 12, OutputTrue)
			view.OverwriteOnlyLines(3, 0, "a")
			write(view)
			if drawn {
				view.refreshViewLinesIfNeeded()
			}
			view.OverwriteOnlyLines(3, 2, "new")
			assert.Equal(t, []string{"", "", "new"}, view.BufferLines(), name)
			assert.Equal(t, []string{"", "", "new"}, view.ViewBufferLines(), name)
		}
	}
}

// A fresh line fills the rest of each of its view lines as it would have if it had been written like that.
func TestFreshLinesFillTheirViewLines(t *testing.T) {
	const red, green, blue = "\x1b[41m", "\x1b[42m", "\x1b[44m"
	for _, tc := range []struct{ before, after string }{
		{red + "one two\x1b[K", green + "one two\x1b[K"},
		{red + "one two\x1b[K", green + "one " + blue + "two\x1b[K"},
		{red + "one two", green + "one two\x1b[K"},
		{red + "one two\x1b[K", green + "one two"},
	} {
		view, want := NewView("name", 0, 0, 7, 8, OutputNormal), NewView("name", 0, 0, 7, 8, OutputNormal)
		view.Wrap, want.Wrap = true, true
		view.WriteString(tc.before)
		view.refreshViewLinesIfNeeded()
		view.SetFreshLine(func(int) (string, bool) { return tc.after, true })
		view.freshenLines(0, 8)
		want.WriteString(tc.after)
		want.refreshViewLinesIfNeeded()
		assert.Len(t, view.viewLines, 2)
		assert.Equal(t, want.viewLines, view.viewLines)

		// It stays so when the view is laid out again.
		view.markViewLinesDirty()
		view.refreshViewLinesIfNeeded()
		assert.Equal(t, want.viewLines, view.viewLines)
	}
}
