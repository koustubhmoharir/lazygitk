package helpers

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// gitTestUI supplies the real Git runner for the checks of a folder, and no open repository.
type gitTestUI struct {
	types.IGuiCommon
	os *oscommands.OSCommand
}

func (u gitTestUI) OS() *oscommands.OSCommand { return u.os }

// runTestGit runs git for the fixtures, without the variables that point it at another repository.
func runTestGit(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_DIR=") && !strings.HasPrefix(kv, "GIT_WORK_TREE=") {
			env = append(env, kv)
		}
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(string(out), err)
	}
}

func checkFolderHelper(t *testing.T) *ReposHelper {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	return &ReposHelper{c: &HelperCommon{IGuiCommon: gitTestUI{os: oscommands.NewDummyOSCommand()}}}
}

func TestCheckCreateFolder(t *testing.T) {
	helper := checkFolderHelper(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, "init", "--quiet", repo)
	bare := filepath.Join(root, "bare.git")
	runTestGit(t, "init", "--quiet", "--bare", bare)
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(root, "plain")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatal(err)
	}

	scenarios := []struct {
		name     string
		path     string
		verdict  folderVerdict
		reported string // the path that the check names, when it is not the folder itself
		top      string
	}{
		{name: "missing folder outside any repository", path: filepath.Join(plain, "new"), verdict: folderNew},
		{name: "empty folder outside any repository", path: plain, verdict: folderNew},
		{name: "a file", path: file, verdict: folderIsFile},
		{name: "a folder below a file", path: filepath.Join(file, "child"), verdict: folderIsFile, reported: file},
		{name: "the top folder of a repository", path: repo, verdict: folderIsRepo},
		{name: "a folder inside a repository", path: filepath.Join(repo, "sub"), verdict: folderInRepo, top: repo},
		{name: "a missing folder inside a repository", path: filepath.Join(repo, "sub", "new"), verdict: folderInRepo, top: repo},
		{name: "a bare repository", path: bare, verdict: folderInBare},
		{name: "a missing folder inside a bare repository", path: filepath.Join(bare, "new"), verdict: folderInBare},
		{name: "the .git folder", path: filepath.Join(repo, ".git"), verdict: folderInGitDir},
		{name: "a folder inside the .git folder", path: filepath.Join(repo, ".git", "new"), verdict: folderInGitDir},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			check := helper.checkCreateFolder(scenario.path)
			assert.Equal(t, scenario.verdict, check.verdict)
			want := scenario.path
			if scenario.reported != "" {
				want = scenario.reported
			}
			assert.Equal(t, want, check.path)
			if scenario.top != "" {
				assert.Equal(t, scenario.top, check.top)
			}
		})
	}
}

func TestCheckCreateFolderSymlinkToRepository(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	helper := checkFolderHelper(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, "init", "--quiet", repo)
	link := filepath.Join(root, "link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, folderIsRepo, helper.checkCreateFolder(link).verdict,
		"a link to the top folder of a repository is that repository")
}
