package helpers

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

func TestCloneFolderName(t *testing.T) {
	scenarios := map[string]string{
		"https://github.com/jesseduffield/lazygit.git":  "lazygit",
		"https://github.com/jesseduffield/lazygit":      "lazygit",
		"https://github.com/jesseduffield/lazygit/":     "lazygit",
		"https://github.com/jesseduffield/lazygit.git/": "lazygit",
		"git@github.com:jesseduffield/lazygit.git":      "lazygit",
		"host:lazygit":             "lazygit",
		"/srv/repos/project/.git":  "project",
		"/srv/repos/project/.git/": "project",
		"../other/tool":            "tool",
		`C:\work\tool`:             "tool",
		".git":                     "",
		"/":                        "",
	}
	for url, want := range scenarios {
		assert.Equal(t, want, cloneFolderName(url), url)
	}
}

func TestResolveCloneURL(t *testing.T) {
	base := filepath.Join(string(filepath.Separator), "base", "dir")
	home := filepath.Join(string(filepath.Separator), "home", "user")
	assert.Equal(t, "https://example.com/repo.git", resolveCloneURL("https://example.com/repo.git", base, home))
	assert.Equal(t, "git@host:repo.git", resolveCloneURL("git@host:repo.git", base, home))
	assert.Equal(t, "host:repo", resolveCloneURL("host:repo", base, home))
	assert.Equal(t, "/srv/repo", resolveCloneURL("/srv/repo", base, home))
	assert.Equal(t, filepath.Join(home, "repo"), resolveCloneURL("~/repo", base, home))
	assert.Equal(t, filepath.Join(string(filepath.Separator), "base", "repo"), resolveCloneURL("../repo", base, home))
}

func TestDisplayRepoPath(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "user")
	assert.Equal(t, "~", displayRepoPath(home, home))
	assert.Equal(t, filepath.Join("~", "project"), displayRepoPath(filepath.Join(home, "project"), home))
	other := filepath.Join(string(filepath.Separator), "home", "user2", "project")
	assert.Equal(t, other, displayRepoPath(other, home), "a folder that only shares the prefix is not shortened")
	assert.Equal(t, other, displayRepoPath(other, ""))
}

func TestFolderIsEmpty(t *testing.T) {
	dir := t.TempDir()
	assert.True(t, folderIsEmpty(dir))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "file"), []byte("x"), 0o600))
	assert.False(t, folderIsEmpty(dir))
	assert.False(t, folderIsEmpty(filepath.Join(dir, "missing")), "a missing folder is not empty")
}

func TestMissingSubmodules(t *testing.T) {
	status := "-1111111 plain\n 2222222 done (heads/main)\n-3333333 with a space\n+4444444 moved (v1)"
	assert.Equal(t, []string{"plain", "with a space"}, missingSubmodules(status))
	assert.Empty(t, missingSubmodules(""))
}

func TestCloneFailureText(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	dir := t.TempDir()
	stopped := fmt.Errorf("stopped git clone: %w", oscommands.ErrCommandStopped)
	assert.Equal(t, stopped.Error(), cloneFailureText(tr, stopped, dir, ""), "an empty folder was there before the clone")
	assert.Equal(t, stopped.Error(), cloneFailureText(tr, stopped, filepath.Join(dir, "missing"), ""))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "left"), []byte("x"), 0o600))
	assert.Contains(t, cloneFailureText(tr, stopped, dir, ""), dir)
}
