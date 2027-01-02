package helpers

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestInTheWayErrorWordsTheStartAndTheEnd(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	way := &git_commands.SubmoduleInTheWay{
		Path: "lib", Hash: "0123456789abcdef", Subject: "Add the file", IsFile: true, At: "lib",
	}
	err := InTheWayError(tr, tr.SubmoduleInTheWayUpdate, map[string]string{"path": "lib"}, way)
	assert.EqualError(t, err, "Can't update lib: 01234567 Add the file has a file at lib, so the submodule lib "+
		"would be overwritten, and Git can't restore its untracked and ignored files. Back up what you need and remove the submodule first.")
}

func TestInTheWayErrorNamesADirectoryAndTheSubmoduleAtTheEnd(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	// A nested submodule whose directory a directory of the commit would replace,
	// while its parent is discarded.
	way := &git_commands.SubmoduleInTheWay{Path: "sub/inner", Hash: "0123456789abcdef", At: "sub/inner"}
	err := InTheWayError(tr, tr.SubmoduleInTheWayDiscard, map[string]string{"path": "sub"}, way)
	assert.EqualError(t, err, "Can't discard the changes of sub: 01234567 has a directory at sub/inner, so the submodule "+
		"sub/inner would be overwritten, and Git can't restore its untracked and ignored files. Back up what you need and remove the submodule first.")
}

func TestInTheWayErrorNamesAFileAboveTheSubmodule(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	way := &git_commands.SubmoduleInTheWay{Path: "libs/new", Hash: "0123456789abcdef", IsFile: true, At: "libs"}
	err := InTheWayError(tr, tr.SubmoduleInTheWayReset, nil, way)
	assert.EqualError(t, err, "Can't reset: 01234567 has a file at libs, so the submodule libs/new "+
		"would be overwritten, and Git can't restore its untracked and ignored files. Back up what you need and remove the submodule first.")
}

func TestInTheWayErrorLeavesOtherErrorsAlone(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, assert.AnError, InTheWayError(tr, tr.SubmoduleInTheWayNuke, nil, assert.AnError))
	wrapped := errors.Join(errors.New("x"), &git_commands.SubmoduleInTheWay{Path: "a", Hash: "0123456789"})
	assert.Contains(t, InTheWayError(tr, tr.SubmoduleInTheWayNuke, nil, wrapped).Error(), "Can't discard all changes: 01234567 has a directory at ")
}

func TestLeftAloneLineWordsEachReason(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	head, recorded := "0123456789abcdef", "fedcba9876543210"
	for _, tc := range []struct {
		name string
		left git_commands.SubmoduleLeftAlone
		want string
	}{
		{
			name: "at another commit, ahead and behind",
			left: git_commands.SubmoduleLeftAlone{Path: "lib", Reason: git_commands.SubmoduleLeftAloneElsewhere, Head: head, Recorded: recorded, Counted: true, Ahead: 2, Behind: 1},
			want: "lib was not updated, because it was not at the recorded commit before. It is at 01234567 (2 ahead, 1 behind), and fedcba98 is recorded now.",
		},
		{
			name: "at another commit, only ahead",
			left: git_commands.SubmoduleLeftAlone{Path: "lib", Reason: git_commands.SubmoduleLeftAloneElsewhere, Head: head, Recorded: recorded, Counted: true, Ahead: 1},
			want: "lib was not updated, because it was not at the recorded commit before. It is at 01234567 (1 ahead), and fedcba98 is recorded now.",
		},
		{
			name: "at another commit, only behind",
			left: git_commands.SubmoduleLeftAlone{Path: "lib", Reason: git_commands.SubmoduleLeftAloneElsewhere, Head: head, Recorded: recorded, Counted: true, Behind: 3},
			want: "lib was not updated, because it was not at the recorded commit before. It is at 01234567 (3 behind), and fedcba98 is recorded now.",
		},
		{
			name: "at another commit, not counted",
			left: git_commands.SubmoduleLeftAlone{Path: "lib", Reason: git_commands.SubmoduleLeftAloneElsewhere, Head: head, Recorded: recorded},
			want: "lib was not updated, because it was not at the recorded commit before. It is at 01234567, and fedcba98 is recorded now.",
		},
		{
			name: "a submodule inside",
			left: git_commands.SubmoduleLeftAlone{Path: "lib", Reason: git_commands.SubmoduleLeftAloneInside, Inner: "lib/inner", Head: head, Recorded: recorded},
			want: "lib was not updated, because its submodule lib/inner was not at its recorded commit before. fedcba98 is recorded for lib now.",
		},
		{
			name: "kept by choice, with counts",
			left: git_commands.SubmoduleLeftAlone{Path: "lib", Reason: git_commands.SubmoduleLeftAloneKept, Head: head, Recorded: recorded, Counted: true, Ahead: 1, Behind: 1},
			want: "The changes in lib were kept. It is at 01234567 (1 ahead, 1 behind), and fedcba98 is recorded now.",
		},
		{
			name: "no reason known",
			left: git_commands.SubmoduleLeftAlone{Path: "lib", Reason: git_commands.SubmoduleLeftAloneUnknown, Recorded: recorded},
			want: "lib was not updated. fedcba98 is recorded now.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, leftAloneLine(tr, tc.left))
		})
	}
}

func TestSubmoduleFailureWordsARefusedUpdate(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	way := &git_commands.SubmoduleInTheWay{Path: "lib/inner", Hash: "0123456789abcdef", Subject: "Change", At: "lib/inner"}
	assert.Equal(t, "Can't update lib: 01234567 Change has a directory at lib/inner, so the submodule lib/inner "+
		"would be overwritten, and Git can't restore its untracked and ignored files. Back up what you need and remove the submodule first.",
		SubmoduleFailure(tr, "lib", way))
	assert.Equal(t, promptmark.Folder("lib")+": boom", SubmoduleFailure(tr, "lib", errors.New("boom")))
}
