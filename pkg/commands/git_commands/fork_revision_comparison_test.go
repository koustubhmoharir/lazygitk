package git_commands

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestComparisonFilesRenameAcrossScope(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "before", "unchanged\n", 0o644)
	left := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	gitTest(t, root, "mv", "before", "after")
	commitTestFile(t, root, "before-more", "other\n", 0o644)
	right := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	loader := NewCommitFileLoader(common.NewDummyCommon(), rootedTestBuilder{inner: oscommands.NewDummyOSCommand().Cmd, root: root})
	for _, scope := range []string{"before", "after"} {
		for _, single := range []bool{true, false} {
			files, err := loader.ComparisonFiles(RevisionComparison{Left: left, Right: right, Paths: []string{scope}, Single: single})
			if err != nil {
				t.Fatal(err)
			}
			if assert.Len(t, files, 1) {
				assert.Equal(t, "before", files[0].PreviousPath)
				assert.Equal(t, "after", files[0].Path)
			}
		}
	}
}

func TestRevisionComparisonLabel(t *testing.T) {
	const left = "0123456789abcdef0123456789abcdef01234567"
	const right = "89abcdef0123456789abcdef0123456789abcdef"
	for _, tc := range []struct {
		name string
		r    RevisionComparison
		want string
	}{
		{"commits show short hashes", RevisionComparison{Left: left, Right: right}, "01234567 vs 89abcdef"},
		{"working files", RevisionComparison{Left: left}, "01234567 vs Work"},
		{"index", RevisionComparison{Left: ComparisonIndex}, "Stgd vs Work"},
		{"a ref names its side", RevisionComparison{Left: left, Right: right, LeftRef: "refs/heads/feature", RightRef: "refs/remotes/origin/main"}, "feature vs origin/main"},
		{"one ref beside a hash", RevisionComparison{Left: right, Right: left, RightRef: "refs/tags/v1"}, "89abcdef vs v1"},
		{"a ref beside the working files", RevisionComparison{Left: left, LeftRef: "refs/heads/master"}, "master vs Work"},
		{"a caption replaces the sides", RevisionComparison{Left: left, Right: right, RightRef: "refs/heads/feature", Caption: "feature since it split from master"}, "feature since it split from master"},
	} {
		assert.Equal(t, tc.want, tc.r.Label(), tc.name)
	}
}
