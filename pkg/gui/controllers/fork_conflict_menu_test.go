package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func conflictNode(path, status string) *filetree.FileNode {
	return &filetree.FileNode{Node: &filetree.Node[models.File]{File: &models.File{
		Path: path, ShortStatus: status, HasMergeConflicts: true,
		HasInlineMergeConflicts: status == "UU" || status == "AA",
	}}}
}

func plainNode(path string) *filetree.FileNode {
	return &filetree.FileNode{Node: &filetree.Node[models.File]{File: &models.File{Path: path, ShortStatus: " M"}}}
}

func commit(hash, branch, subject string) *mergegit.Version {
	return &mergegit.Version{Hash: hash, Branch: branch, Subject: subject}
}

// side has the blob, which is empty when the side has no version.
func side(blob string, c *mergegit.Version) mergegit.Side {
	return mergegit.Side{Blob: blob, Commit: c}
}

func TestOnlyConflictedFiles(t *testing.T) {
	tests := []struct {
		name          string
		nodes         []*filetree.FileNode
		wantConflicts int
		wantOnly      bool
	}{
		{"one conflicted file", []*filetree.FileNode{conflictNode("a", "UU")}, 1, true},
		{"several conflicted files", []*filetree.FileNode{conflictNode("a", "UU"), conflictNode("b", "DU")}, 2, true},
		{"no conflicted file", []*filetree.FileNode{plainNode("a")}, 0, false},
		{"mixed selection", []*filetree.FileNode{conflictNode("a", "UU"), plainNode("b")}, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conflicted, only := onlyConflictedFiles(tt.nodes)
			assert.Len(t, conflicted, tt.wantConflicts)
			assert.Equal(t, tt.wantOnly, only)
		})
	}
}

func TestConflictTakeLabel(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	main := commit("1a2b3c4d5e6f", "main", "Main change")
	topic := commit("9f8e7d6c5b4a", "topic", "Topic change")
	detached := commit("abcdef0123456789", "", "A commit subject")
	tests := []struct {
		name     string
		status   string
		files    int
		sides    []mergegit.FileSides
		incoming bool
		want     string
	}{
		{
			name: "both modified, current side", status: "UU", files: 1,
			sides: []mergegit.FileSides{{Current: side("b1", main), Incoming: side("b2", topic)}},
			want:  "Use the version of " + promptmark.Branch("main"),
		},
		{
			name: "both modified, incoming side", status: "UU", files: 1, incoming: true,
			sides: []mergegit.FileSides{{Current: side("b1", main), Incoming: side("b2", topic)}},
			want:  "Use the version of " + promptmark.Branch("topic"),
		},
		{
			name: "commit without branch is named by hash and subject", status: "UU", files: 1,
			sides: []mergegit.FileSides{{Current: side("b1", detached), Incoming: side("b2", topic)}},
			want:  "Use the version of " + promptmark.Hash("abcdef01 \"A commit subject\""),
		},
		{
			name: "side not identified", status: "UU", files: 1,
			sides: []mergegit.FileSides{{Current: side("b1", nil), Incoming: side("b2", topic)}},
			want:  "Use the current version",
		},
		{
			name: "deleted by the current side, DU", status: "DU", files: 1, incoming: false,
			sides: []mergegit.FileSides{{Current: side("", main), Incoming: side("b2", topic)}},
			want:  "Delete the file, as " + promptmark.Branch("main") + " did",
		},
		{
			name: "deleted by the incoming side, UD", status: "UD", files: 1, incoming: true,
			sides: []mergegit.FileSides{{Current: side("b1", main), Incoming: side("", topic)}},
			want:  "Delete the file, as " + promptmark.Branch("topic") + " did",
		},
		{
			name: "added only by the incoming side, UA: taking the incoming side keeps it", status: "UA", files: 1, incoming: true,
			sides: []mergegit.FileSides{{Current: side("", main), Incoming: side("b2", topic)}},
			want:  "Use the version of " + promptmark.Branch("topic"),
		},
		{
			name: "added only by the incoming side, UA: taking the current side deletes it", status: "UA", files: 1,
			sides: []mergegit.FileSides{{Current: side("", main), Incoming: side("b2", topic)}},
			want:  "Delete the file, which " + promptmark.Branch("main") + " does not have",
		},
		{
			name: "added only by the current side, AU: the incoming side does not have it", status: "AU", files: 1, incoming: true,
			sides: []mergegit.FileSides{{Current: side("b1", main), Incoming: side("", topic)}},
			want:  "Delete the file, which " + promptmark.Branch("topic") + " does not have",
		},
		{
			name: "added only by the current side, AU: taking the current side keeps it", status: "AU", files: 1,
			sides: []mergegit.FileSides{{Current: side("b1", main), Incoming: side("", topic)}},
			want:  "Use the version of " + promptmark.Branch("main"),
		},
		{
			name: "both deleted", status: "DD", files: 1,
			sides: []mergegit.FileSides{{Current: side("", main), Incoming: side("", topic)}},
			want:  "Delete the file",
		},
		{
			name: "several files, the side deleted one of them", status: "UD", files: 2, incoming: true,
			sides: []mergegit.FileSides{
				{Current: side("b1", main), Incoming: side("b2", topic)},
				{Current: side("b3", main), Incoming: side("", topic)},
			},
			want: "Use the version of " + promptmark.Branch("topic"),
		},
		{
			name: "several files with different sides names", status: "UU", files: 2,
			sides: []mergegit.FileSides{
				{Current: side("b1", main), Incoming: side("b2", topic)},
				{Current: side("b3", detached), Incoming: side("b4", topic)},
			},
			want: "Use the current version",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := make([]*models.File, tt.files)
			for i := range files {
				files[i] = &models.File{Path: "parser.go", ShortStatus: tt.status}
			}
			assert.Equal(t, tt.want, conflictTakeLabel(tr, files, tt.sides, tt.incoming))
		})
	}
}

func TestConflictMenuTitle(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "Resolve parser.go", conflictMenuTitle(tr, []*models.File{{Path: "parser.go"}}))
	assert.Equal(t, "Resolve 5 conflicted files", conflictMenuTitle(tr, []*models.File{{}, {}, {}, {}, {}}))
}

func TestConflictQuestionAndEditedPrompt(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	main := commit("1a2b3c4d5e6f", "main", "Main change")
	topic := commit("9f8e7d6c5b4a", "topic", "Topic change")
	one := &models.File{Path: "parser.go", ShortStatus: "UU"}
	sides := []mergegit.FileSides{{Current: side("b1", main), Incoming: side("b2", topic)}}
	assert.Equal(t,
		"Use the version of "+promptmark.Branch("main")+" for "+promptmark.Path("parser.go")+"? "+
			"The file has been edited since the conflict. "+promptmark.Warn("Those edits will be lost."),
		conflictEditedPrompt(tr, []*models.File{one}, sides, false, []*models.File{one}))

	deleted := []mergegit.FileSides{{Current: side("b1", main), Incoming: side("", topic)}}
	ud := &models.File{Path: "parser.go", ShortStatus: "UD"}
	assert.Equal(t,
		"Delete "+promptmark.Path("parser.go")+", as "+promptmark.Branch("topic")+" did? "+
			"The file has been edited since the conflict. "+promptmark.Warn("Those edits will be lost."),
		conflictEditedPrompt(tr, []*models.File{ud}, deleted, true, []*models.File{ud}))

	two := []*models.File{{Path: "a.go", ShortStatus: "UU"}, {Path: "b.go", ShortStatus: "UU"}}
	twoSides := []mergegit.FileSides{
		{Current: side("b1", main), Incoming: side("b2", topic)},
		{Current: side("b3", main), Incoming: side("b4", topic)},
	}
	assert.Equal(t,
		"Use the version of "+promptmark.Branch("main")+" for "+promptmark.Count("2 files")+"? "+
			"1 of them have been edited since the conflict. "+promptmark.Warn("Those edits will be lost.")+
			"\n\n- "+promptmark.Path("b.go"),
		conflictEditedPrompt(tr, two, twoSides, false, []*models.File{two[1]}))
}

func TestEditedFiles(t *testing.T) {
	files := []*models.File{{Path: "unedited"}, {Path: "edited"}, {Path: "equal-to-current"}, {Path: "auto-merge"}, {Path: "no-auto-merge"}, {Path: "absent"}}
	sides := []mergegit.FileSides{
		{Current: side("cur1", nil), Incoming: side("inc1", nil), HasAutoMerge: true, AutoMerge: "auto1"},
		{Current: side("cur2", nil), Incoming: side("inc2", nil), HasAutoMerge: true, AutoMerge: "auto2"},
		{Current: side("cur3", nil), Incoming: side("inc3", nil), HasAutoMerge: true, AutoMerge: "auto3"},
		{Current: side("cur4", nil), Incoming: side("inc4", nil), HasAutoMerge: true, AutoMerge: "auto4"},
		{Current: side("cur5", nil), Incoming: side("inc5", nil)},
		{Current: side("", nil), Incoming: side("inc6", nil), HasAutoMerge: true, AutoMerge: ""},
	}
	working := []string{"auto1", "other", "cur3", "auto4", "other", ""}
	edited := editedFiles(files, sides, working)
	paths := make([]string, len(edited))
	for i, f := range edited {
		paths[i] = f.Path
	}
	assert.Equal(t, []string{"edited", "no-auto-merge"}, paths)
}

func TestEditedFilesWithoutAutoMergeAndAbsentSide(t *testing.T) {
	// Without AUTO_MERGE a file equal to a side is unedited, and one that differs from both is edited.
	files := []*models.File{{Path: "same-as-incoming"}, {Path: "differs"}}
	sides := []mergegit.FileSides{
		{Current: side("cur1", nil), Incoming: side("inc1", nil)},
		{Current: side("cur2", nil), Incoming: side("", nil)},
	}
	edited := editedFiles(files, sides, []string{"inc1", "deleted-by-hand"})
	assert.Len(t, edited, 1)
	assert.Equal(t, "differs", edited[0].Path)
	// A file that a side lacks, and that is absent from the working tree, is unedited.
	assert.Empty(t, editedFiles(files[1:], sides[1:], []string{""}))
}

func TestSelectionFilesAreAlignedWithPaths(t *testing.T) {
	sides := []mergegit.FileSides{{Path: "b"}, {Path: "a"}}
	aligned, ok := alignSides([]string{"a", "b"}, sides)
	assert.True(t, ok)
	assert.Equal(t, "a", aligned[0].Path)
	_, ok = alignSides([]string{"a", "c"}, sides)
	assert.False(t, ok)
}
