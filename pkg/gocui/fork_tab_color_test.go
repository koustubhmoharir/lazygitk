package gocui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// assertTitleCell checks the colour and boldness of the first cell of text on the view's
// top edge.
func assertTitleCell(t *testing.T, v *View, text string, isTabColor, bold bool) {
	t.Helper()
	var row strings.Builder
	for x := range 80 {
		s, _, _ := Screen.Get(x, v.y0)
		row.WriteString(s)
	}
	before, _, found := strings.Cut(row.String(), text)
	if !assert.True(t, found, "%q not in %q", text, row.String()) {
		return
	}
	// The frame runes are multibyte, but take one column each.
	_, style, _ := Screen.Get(len([]rune(before)), v.y0)
	if isTabColor {
		assert.Equal(t, getTcellColor(ColorYellow, OutputNormal), style.GetForeground(), text)
	} else {
		assert.NotEqual(t, getTcellColor(ColorYellow, OutputNormal), style.GetForeground(), text)
	}
	assert.Equal(t, bold, style.HasBold(), text)
}

func TestActiveTabTitleColor(t *testing.T) {
	g := newTestGui(t)
	g.SelTabFgColor = ColorYellow | AttrBold
	current, _ := g.SetView("current", 0, 0, 79, 5, 0)
	current.Tabs = []string{"Files", "Worktrees"}
	other, _ := g.SetView("other", 0, 6, 79, 11, 0)
	other.Tabs = []string{"Local", "Remotes"}
	other.TabIndex = 1
	titled, _ := g.SetView("titled", 0, 12, 79, 17, 0)
	titled.Title = "Stash"
	popup, _ := g.SetView("popup", 0, 18, 79, 23, 0)
	popup.Title = "Menu"
	popup.IsPopup = true
	_, err := g.SetCurrentView("current")
	assert.NoError(t, err)
	assert.NoError(t, g.flush())

	assertTitleCell(t, current, "Files", true, true)
	assertTitleCell(t, current, "Worktrees", false, false)
	assertTitleCell(t, other, "Remotes", false, false)
	assertTitleCell(t, other, "Local", false, false)
	assertTitleCell(t, titled, "Stash", false, false)
	assertTitleCell(t, popup, "Menu", false, false)
}

func TestTitleColorOfAPaneWithoutTabs(t *testing.T) {
	g := newTestGui(t)
	g.SelTabFgColor = ColorYellow | AttrBold
	titled, _ := g.SetView("titled", 0, 0, 79, 5, 0)
	titled.Title = "Stash"
	titled.TitlePrefix = "[5]"
	single, _ := g.SetView("single", 0, 6, 79, 11, 0)
	single.Tabs = []string{"Status"}
	full, _ := g.SetView("full", 0, 12, 79, 17, 0)
	full.Title = "Command log"
	full.FullHeader = true
	popup, _ := g.SetView("popup", 0, 18, 79, 23, 0)
	popup.Title = "Confirm"
	popup.IsPopup = true

	for _, v := range []*View{titled, single, full} {
		_, err := g.SetCurrentView(v.Name())
		assert.NoError(t, err)
		assert.NoError(t, g.flush())

		assertTitleCell(t, titled, "Stash", v == titled, v == titled)
		assertTitleCell(t, single, "Status", v == single, v == single)
		assertTitleCell(t, full, "Command log", v == full, v == full)
		// The jump label keeps the frame's color.
		assertTitleCell(t, titled, "[5]", false, false)
	}

	_, err := g.SetCurrentView("popup")
	assert.NoError(t, err)
	assert.NoError(t, g.flush())
	assertTitleCell(t, popup, "Confirm", false, false)

	_, err = g.SetCurrentView("titled")
	assert.NoError(t, err)
	g.focused.Store(false)
	assert.NoError(t, g.flush())
	assertTitleCell(t, titled, "Stash", false, false)
	assertTitleCell(t, single, "Status", false, false)
}

func TestTitleColorInDiffHeaderWithoutTabs(t *testing.T) {
	g := newTestGui(t)
	g.SelTabFgColor = ColorYellow | AttrBold
	v, _ := g.SetView("diff", 0, 0, 79, 5, 0)
	v.HeaderPath = "dir/file.go"
	v.Title = "HEAD against Working"
	other, _ := g.SetView("other", 0, 6, 79, 11, 0)
	other.HeaderPath = "dir/other.go"
	other.Title = "Comparison"
	popup, _ := g.SetView("popup", 0, 12, 79, 17, 0)
	popup.HeaderPath = "dir/popup.go"
	popup.Title = "Popup title"
	popup.IsPopup = true
	_, err := g.SetCurrentView("diff")
	assert.NoError(t, err)
	assert.NoError(t, g.flush())

	assertTitleCell(t, v, "HEAD against Working", true, true)
	assertTitleCell(t, v, "dir/file.go", false, false)
	assertTitleCell(t, other, "Comparison", false, false)
	assertTitleCell(t, other, "dir/other.go", false, false)
	assertTitleCell(t, popup, "Popup title", false, false)

	g.focused.Store(false)
	assert.NoError(t, g.flush())
	assertTitleCell(t, v, "HEAD against Working", false, false)
}

func TestActiveTabTitleColorInDiffHeader(t *testing.T) {
	g := newTestGui(t)
	g.SelTabFgColor = ColorYellow | AttrBold
	v, _ := g.SetView("diff", 0, 0, 79, 5, 0)
	v.HeaderPath = "dir/file.go"
	v.Tabs = []string{"Unstaged", "Staged"}
	_, err := g.SetCurrentView("diff")
	assert.NoError(t, err)
	assert.NoError(t, g.flush())

	assertTitleCell(t, v, "Unstaged", true, true)
	assertTitleCell(t, v, "Staged", false, false)
}
