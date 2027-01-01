package patch

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToggleFiles(t *testing.T) {
	builder := newTestPatchBuilder(simpleDiff)
	files := []FileToToggle{{Path: "a"}, {Path: "b"}}

	toggle := builder.PrepareToggle(files)
	assert.NoError(t, builder.LoadDiffs(toggle))
	assert.Empty(t, builder.FilesInPatch(), "loading doesn't change the patch")

	// A file that is partly in the patch becomes whole, along with the others.
	assert.NoError(t, builder.AddFileLineRange("a", "", []int{6}))
	generation := builder.Generation()
	builder.ApplyToggle(toggle)
	assert.Len(t, builder.FilesInPatch(), 2)
	assert.Len(t, builder.IncludedLineIdentities("a"), 2)
	assert.Equal(t, generation+1, builder.Generation(), "the files are one change")

	// All are whole now, so they are removed, and the empty patch is given up. The diffs are
	// not loaded again.
	builder.loadFileDiff = func(string, string, bool, string, string) (string, error) {
		return "", errors.New("loaded again")
	}
	toggle = builder.PrepareToggle(files)
	assert.NoError(t, builder.LoadDiffs(toggle))
	builder.ApplyToggle(toggle)
	assert.False(t, builder.Active())
}

func TestToggleFilesOfAnotherPatch(t *testing.T) {
	builder := newTestPatchBuilder(simpleDiff)
	toggle := builder.PrepareToggle([]FileToToggle{{Path: "a"}})
	assert.NoError(t, builder.LoadDiffs(toggle))

	builder.Reset()
	builder.ApplyToggle(toggle)
	assert.False(t, builder.Active())

	builder.Start("other-from", "other-to", false, true)
	builder.ApplyToggle(toggle)
	assert.Empty(t, builder.FilesInPatch())
}
