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
