package git_commands

import (
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

func submoduleURLTest(t *testing.T) (submoduleSyncRepos, *SubmoduleCommands, *models.SubmoduleConfig) {
	t.Helper()
	r := newSubmoduleSyncRepos(t)
	sub := &models.SubmoduleConfig{Name: "sub", Path: "sub", Url: r.bare}
	return r, NewSubmoduleCommands(branchSyncTestCommands(t, r.root).GitCommon), sub
}

func TestSubmoduleURLCloneURL(t *testing.T) {
	t.Run("reads the URL of an initialized submodule", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		url, ok, err := commands.CloneURL(sub)
		urlTestNoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, r.bare, url)
	})

	t.Run("reports an uninitialized submodule", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		gitTest(t, r.root, "config", "--remove-section", "submodule.sub")
		_, ok, err := commands.CloneURL(sub)
		urlTestNoError(t, err)
		assert.False(t, ok)
	})

	t.Run("sets the URL of this clone and leaves .gitmodules as it is", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		urlTestNoError(t, commands.SetCloneURL(sub, "-https://example.com/other.git"))
		url, ok, err := commands.CloneURL(sub)
		urlTestNoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, "-https://example.com/other.git", url)
		assert.Equal(t, r.bare, gitTest(t, r.root, "config", "--file", ".gitmodules", "submodule.sub.url"))
	})

	t.Run("reads the configuration of a nested submodule's parent", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		// The parent module's directory is relative to the process, as in the application.
		t.Chdir(r.root)
		r.addNested()
		inner := &models.SubmoduleConfig{Name: "inner", Path: "inner", ParentModule: sub}
		url, ok, err := commands.CloneURL(inner)
		urlTestNoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, filepath.Join(r.dir, "inner.git"), url)
	})
}

func TestSubmoduleURLCheckedOut(t *testing.T) {
	_, commands, sub := submoduleURLTest(t)
	assert.True(t, commands.CheckedOut(sub))
	assert.False(t, commands.CheckedOut(&models.SubmoduleConfig{Name: "missing", Path: "missing"}))
}

func TestSubmoduleURLSyncRemote(t *testing.T) {
	t.Run("uses origin for a detached submodule", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		gitTest(t, r.sub, "checkout", "-q", "--detach")
		remote, ok, err := commands.SyncRemote(sub)
		urlTestNoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, "origin", remote)
	})

	t.Run("uses the only remote when it is not named origin", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		gitTest(t, r.sub, "remote", "rename", "origin", "upstream")
		remote, ok, err := commands.SyncRemote(sub)
		urlTestNoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, "upstream", remote)
	})

	t.Run("uses the remote of the current branch", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		gitTest(t, r.sub, "remote", "add", "fork", r.bare)
		gitTest(t, r.sub, "checkout", "-q", "-B", "topic")
		gitTest(t, r.sub, "config", "branch.topic.remote", "fork")
		remote, ok, err := commands.SyncRemote(sub)
		urlTestNoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, "fork", remote)
	})

	t.Run("has no remote to choose among several others", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		gitTest(t, r.sub, "remote", "rename", "origin", "upstream")
		gitTest(t, r.sub, "remote", "add", "fork", r.bare)
		gitTest(t, r.sub, "checkout", "-q", "--detach")
		_, ok, err := commands.SyncRemote(sub)
		urlTestNoError(t, err)
		assert.False(t, ok)
	})

	t.Run("sets the URL of the chosen remote", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		gitTest(t, r.sub, "remote", "rename", "origin", "upstream")
		urlTestNoError(t, commands.SetSubmoduleRemoteURL(sub, "upstream", "-https://example.com/lib.git"))
		assert.Equal(t, "-https://example.com/lib.git", gitTest(t, r.sub, "config", "--get", "remote.upstream.url"))
	})

	t.Run("works for a nested submodule", func(t *testing.T) {
		r, commands, sub := submoduleURLTest(t)
		r.addNested()
		inner := &models.SubmoduleConfig{Name: "inner", Path: "inner", ParentModule: sub}
		assert.True(t, commands.CheckedOut(inner))
		remote, ok, err := commands.SyncRemote(inner)
		urlTestNoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, "origin", remote)
	})
}
