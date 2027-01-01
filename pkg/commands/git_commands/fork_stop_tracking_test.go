package git_commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func stopTrackingTestCommands(t *testing.T, root string) *WorkingTreeCommands {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, rootedTestBuilder{inner: osCommand.Cmd, root: root}, osCommand, MockRepoPaths(root), nil)
	return NewWorkingTreeCommands(gitCommon, nil, nil)
}

// stopTrackingWrite writes a file of the repository, without staging it.
func stopTrackingWrite(t *testing.T, root, path, contents string) {
	t.Helper()
	writeTestFile(t, filepath.Join(root, path), []byte(contents), 0o644)
}

// stopTrackingStage writes a file and stages it.
func stopTrackingStage(t *testing.T, root, path, contents string) {
	t.Helper()
	stopTrackingWrite(t, root, path, contents)
	gitTest(t, root, "add", "--", path)
}

func TestStagedVersionsLostFindsStagedVersionsThatExistNowhereElse(t *testing.T) {
	root := initHistoricalRepo(t)
	for _, path := range []string{"kept.txt", "staged.txt", "lost.txt", "reverted.txt", "gone.txt", "sp ace*.txt", "deleted.txt"} {
		stopTrackingWrite(t, root, path, "base\n")
	}
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-qm", "base")

	stopTrackingStage(t, root, "staged.txt", "staged\n")
	stopTrackingStage(t, root, "lost.txt", "staged\n")
	stopTrackingWrite(t, root, "lost.txt", "disk\n")
	stopTrackingStage(t, root, "reverted.txt", "staged\n")
	stopTrackingWrite(t, root, "reverted.txt", "base\n")
	stopTrackingStage(t, root, "gone.txt", "staged\n")
	noErrorOrFail(t, os.Remove(filepath.Join(root, "gone.txt")))
	stopTrackingStage(t, root, "sp ace*.txt", "staged\n")
	stopTrackingWrite(t, root, "sp ace*.txt", "disk\n")
	noErrorOrFail(t, os.Remove(filepath.Join(root, "deleted.txt")))
	stopTrackingStage(t, root, "new.txt", "new\n")
	stopTrackingStage(t, root, "newmod.txt", "new\n")
	stopTrackingWrite(t, root, "newmod.txt", "changed\n")

	// A new modification time alone is no difference.
	old := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	noErrorOrFail(t, os.Chtimes(filepath.Join(root, "staged.txt"), old, old))

	commands := stopTrackingTestCommands(t, root)
	lost, err := commands.StagedVersionsLost([]string{"kept.txt", "staged.txt", "lost.txt", "reverted.txt", "gone.txt", "sp ace*.txt", "deleted.txt", "new.txt", "newmod.txt"})
	noErrorOrFail(t, err)
	assert.Equal(t, []string{"lost.txt", "reverted.txt", "gone.txt", "sp ace*.txt", "newmod.txt"}, lost)
}

func TestStagedVersionsLostWithoutHead(t *testing.T) {
	root := initHistoricalRepo(t)
	stopTrackingStage(t, root, "same.txt", "same\n")
	stopTrackingStage(t, root, "changed.txt", "staged\n")
	stopTrackingWrite(t, root, "changed.txt", "disk\n")

	commands := stopTrackingTestCommands(t, root)
	lost, err := commands.StagedVersionsLost([]string{"same.txt", "changed.txt"})
	noErrorOrFail(t, err)
	assert.Equal(t, []string{"changed.txt"}, lost)
}

func TestStopTrackingRemovesOnlyTheGivenLiteralPaths(t *testing.T) {
	root := initHistoricalRepo(t)
	for _, path := range []string{"a b*.txt", "a bc.txt", "keep.txt", "dir/x.txt", "dir/y.txt", "staged.txt"} {
		stopTrackingWrite(t, root, path, "base\n")
	}
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-qm", "base")
	// The staged version differs from both HEAD and the disk, so --force is needed.
	stopTrackingStage(t, root, "staged.txt", "staged\n")
	stopTrackingWrite(t, root, "staged.txt", "disk\n")

	commands := stopTrackingTestCommands(t, root)
	noErrorOrFail(t, commands.StopTracking([]string{"a b*.txt", "dir/x.txt", "staged.txt"}))

	assert.Equal(t, []string{"a bc.txt", "dir/y.txt", "keep.txt"}, strings.Split(gitTest(t, root, "ls-files"), "\n"))
	assert.Equal(t, "disk\n", readTestFile(t, root, "staged.txt"))
	assert.Equal(t, "base\n", readTestFile(t, root, "a b*.txt"))
	assert.Equal(t, "base\n", readTestFile(t, root, filepath.Join("dir", "x.txt")))
}

func TestStopTrackingLongListIsNotOnTheCommandLine(t *testing.T) {
	root := initHistoricalRepo(t)
	const count = 12000
	paths := make([]string, count)
	for i := range paths {
		paths[i] = fmt.Sprintf("long-%05d-%s.txt", i, strings.Repeat("x", 170))
		stopTrackingWrite(t, root, paths[i], "base\n")
	}
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-qm", "many")

	commands := stopTrackingTestCommands(t, root)
	noErrorOrFail(t, commands.StopTracking(paths))
	assert.Empty(t, gitTest(t, root, "ls-files"))
	assert.Equal(t, "base\n", readTestFile(t, root, paths[count-1]))
}
