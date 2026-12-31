package gocui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffHeaderKeepsActiveTabAndClickPosition(t *testing.T) {
	v := &View{x0: 0, x1: 38, TitlePrefix: "[0]", HeaderPath: "a/very/long/directory/file.go", Tabs: []string{"12345678 vs Work", "12345678 vs Stgd", "Stgd vs Work"}, TabIndex: 2}
	parts := v.diffHeaderLayout()
	var drawn strings.Builder
	for _, p := range parts {
		drawn.WriteString(p.text)
		if p.tab >= 0 {
			assert.Equal(t, p.tab, v.GetClickedTabIndex(p.start))
		}
	}
	assert.Contains(t, drawn.String(), "[0]")
	assert.Contains(t, drawn.String(), "file.go")
	assert.Contains(t, drawn.String(), "Stgd vs Work")
	assert.NotContains(t, drawn.String(), "12345678 vs Work")
}

func TestDiffHeaderAllTabsAreClickable(t *testing.T) {
	v := &View{x1: 100, HeaderPath: "file.go", Tabs: []string{"first", "second", "third"}, TabIndex: 1}
	seen := 0
	for _, p := range v.diffHeaderLayout() {
		if p.tab >= 0 {
			assert.Equal(t, p.tab, v.GetClickedTabIndex(p.start))
			seen++
		}
	}
	assert.Equal(t, 3, seen)
}

func TestDiffHeaderOfARenamedFile(t *testing.T) {
	drawn := func(width int) string {
		v := &View{x1: width, Title: "12345678 vs 87654321", HeaderPath: "dir/old.go → dir/new.go"}
		var text strings.Builder
		for _, part := range v.diffHeaderLayout() {
			text.WriteString(part.text)
		}
		return text.String()
	}
	assert.Equal(t, "dir/old.go → dir/new.go - 12345678 vs 87654321", drawn(80))
	// A narrow title keeps the name of the new file.
	assert.Equal(t, "…/new.go - 12345678 vs 87654321", drawn(40))
}
