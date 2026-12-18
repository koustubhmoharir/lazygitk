package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestBlameOfDiffRow(t *testing.T) {
	const head = "headhash"
	working := types.FileRevision{Source: types.FileInWorkingTree, Path: "a.go"}
	committed := types.FileRevision{Source: types.FileInHead, Path: "old.go"}
	index := types.FileRevision{Source: types.FileInIndex, Path: "a.go"}
	parent := types.FileRevision{Source: types.FileInCommit, Rev: "parentrev", Path: "a.go"}
	commit := types.FileRevision{Source: types.FileInCommit, Rev: "commitrev", Path: "a.go"}

	type scenario struct {
		name    string
		info    types.DiffLineInfo
		oldSide types.FileRevision
		newSide types.FileRevision
		want    blame.Version
		line    int
		ok      bool
	}
	scenarios := []scenario{
		{
			name:    "an added line of a working comparison is blamed in the working file",
			info:    types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 7},
			oldSide: committed, newSide: working,
			want: blame.Version{Kind: blame.KindWorking, Path: "a.go"}, line: 7, ok: true,
		},
		{
			name:    "a context row takes the new side",
			info:    types.DiffLineInfo{Type: types.DiffLineContext, NewLine: 3, OldLine: 2},
			oldSide: committed, newSide: working,
			want: blame.Version{Kind: blame.KindWorking, Path: "a.go"}, line: 3, ok: true,
		},
		{
			name:    "a removed line of a committed comparison is blamed in HEAD, at its old line",
			info:    types.DiffLineInfo{Type: types.DiffLineDeleted, NewLine: 4, OldLine: 5},
			oldSide: committed, newSide: working,
			want: blame.Version{Kind: blame.KindCommit, Commit: head, Path: "old.go"}, line: 5, ok: true,
		},
		{
			name:    "a removed line of a staged and working comparison is blamed in the index",
			info:    types.DiffLineInfo{Type: types.DiffLineDeleted, NewLine: 4, OldLine: 9},
			oldSide: index, newSide: working,
			want: blame.Version{Kind: blame.KindStaged, Path: "a.go"}, line: 9, ok: true,
		},
		{
			name:    "an added line of a committed and staged comparison is blamed in the index",
			info:    types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 2},
			oldSide: committed, newSide: index,
			want: blame.Version{Kind: blame.KindStaged, Path: "a.go"}, line: 2, ok: true,
		},
		{
			name:    "a removed line of a commit's diff is blamed in the parent",
			info:    types.DiffLineInfo{Type: types.DiffLineDeleted, NewLine: 1, OldLine: 6},
			oldSide: parent, newSide: commit,
			want: blame.Version{Kind: blame.KindCommit, Commit: "parentrev", Path: "a.go"}, line: 6, ok: true,
		},
		{
			name:    "an added line of a commit's diff is blamed in the commit",
			info:    types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 6},
			oldSide: parent, newSide: commit,
			want: blame.Version{Kind: blame.KindCommit, Commit: "commitrev", Path: "a.go"}, line: 6, ok: true,
		},
		{
			name:    "a removed line whose side has no file has no version",
			info:    types.DiffLineInfo{Type: types.DiffLineDeleted, OldLine: 1},
			oldSide: types.FileRevision{Source: types.FileAbsent}, newSide: working,
			ok: false,
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			version, line, ok := blameOfDiffRow(s.info, s.oldSide, s.newSide, head)
			assert.Equal(t, s.ok, ok)
			if s.ok {
				assert.Equal(t, s.want, version)
				assert.Equal(t, s.line, line)
			}
		})
	}
}

func TestBlameVersionOfCommittedSideWithoutHead(t *testing.T) {
	_, ok := blameVersionOf(types.FileRevision{Source: types.FileInHead, Path: "a.go"}, "")
	assert.False(t, ok, "a repository with no commit has no committed version to blame")
}
