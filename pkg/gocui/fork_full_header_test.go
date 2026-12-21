package gocui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFullHeaderDrawsTitleTabsAndContentToEdges(t *testing.T) {
	g := newTestGui(t)
	v, _ := g.SetView("full", -1, 0, 80, 24, 0)
	v.FullHeader = true
	v.TitlePrefix = "[1]"
	v.Tabs = []string{"Files", "Branches"}
	v.Subtitle = "subtitle"
	v.SetContent(strings.Repeat("x", 80) + "\n" + strings.Repeat("y", 80))
	if err := g.flush(); err != nil {
		t.Fatal(err)
	}
	row := func(y int) string {
		var b strings.Builder
		for x := 0; x < 80; x++ {
			s, _, _ := Screen.Get(x, y)
			b.WriteString(s)
		}
		return b.String()
	}
	assert.Contains(t, row(0), "Files - Branches")
	assert.Contains(t, row(0), "subtitle")
	assert.Equal(t, strings.Repeat("x", 80), row(1))
	assert.Equal(t, strings.Repeat("y", 80), row(2))
	// Hit testing receives the screen coordinate relative to the offscreen frame.
	assert.Equal(t, 0, v.GetClickedTabIndex(strings.Index(row(0), "Files")-v.x0))
	assert.Equal(t, 1, v.GetClickedTabIndex(strings.Index(row(0), "Branches")-v.x0))
}

func TestFullHeaderDiffFilenameAndTabClick(t *testing.T) {
	g := newTestGui(t)
	v, _ := g.SetView("full", -1, 0, 80, 24, 0)
	v.FullHeader = true
	v.HeaderPath = "dir/file.go"
	v.Tabs = []string{"one", "two"}
	if err := g.flush(); err != nil {
		t.Fatal(err)
	}
	for _, part := range v.diffHeaderLayout() {
		if part.tab >= 0 {
			x := v.x0 + part.start
			cell, _, _ := Screen.Get(x, 0)
			assert.Equal(t, string([]rune(part.text)[0]), cell)
			assert.Equal(t, part.tab, v.GetClickedTabIndex(x-v.x0))
		}
	}
	var row strings.Builder
	for x := 0; x < 80; x++ {
		s, _, _ := Screen.Get(x, 0)
		row.WriteString(s)
	}
	assert.Contains(t, row.String(), "dir/file.go")
}
