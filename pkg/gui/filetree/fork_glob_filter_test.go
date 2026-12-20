package filetree

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestGlobCombinedFilters(t *testing.T) {
	files := []*models.File{
		{Path: "a/one.go", HasStagedChanges: true},
		{Path: "b/one.txt", HasStagedChanges: true},
		{Path: "c/two.go", HasUnstagedChanges: true},
	}
	m := NewFileTreeViewModel(func() []*models.File { return files }, common.NewDummyCommon(), true)
	g, err := CompileGlob("*.go")
	assert.NoError(t, err)
	m.SetGlob(g)
	m.SetStatusFilter(DisplayStaged)
	assert.True(t, m.IsPathFiltered())
	assert.False(t, m.IsFiltering())
	assert.Equal(t, 1, m.MatchCount())
	assert.Equal(t, "a/one.go", m.GetRoot().GetLeaves()[0].File.Path)
	m.SetFilter("two", false)
	assert.Zero(t, m.Len(), "a root with no matches must not be selectable")
	m.ClearFilter()
	m.ToggleShowTree()
	assert.Equal(t, 1, m.MatchCount())
	m.SetStatusFilter(DisplayAll)
	assert.Equal(t, 2, m.MatchCount())
	m.SetGlob(nil)
	m.SetTree()
	assert.Equal(t, 3, m.MatchCount())
	assert.False(t, m.IsPathFiltered())
}

func TestGlobFullListing(t *testing.T) {
	m := newListingTestViewModel([]*models.CommitFile{
		{Path: "pkg/foo.go", ChangeStatus: "M"},
		{Path: "pkg/foo_test.go", ChangeStatus: "A"},
		{Path: "pkg/unchanged.go"},
		{Path: "other/main.go", ChangeStatus: "D"},
	})
	m.SetFullListing(true)
	g, err := CompileGlob("pkg/** !*_test.go")
	assert.NoError(t, err)
	m.SetGlob(g)
	m.SetTree()
	m.CollapseDirectoriesBelowRoot()
	assert.Equal(t, 2, m.MatchCount())
	// The lone directory is compressed into the root.
	assert.Equal(t, []string{"./pkg"}, listingNodePaths(m))
	changed := m.ChangedFilesUnder(m.GetRoot().Raw())
	if assert.Len(t, changed, 1) {
		assert.Equal(t, "pkg/foo.go", changed[0].Path)
	}
}
