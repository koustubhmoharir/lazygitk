package git_commands

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func urlTestNoError(t *testing.T, err error) {
	t.Helper()
	if !assert.NoError(t, err) {
		t.FailNow()
	}
}

func remoteEditTest(t *testing.T) (string, *RemoteCommands) {
	t.Helper()
	root := initHistoricalRepo(t)
	writeTestFile(t, filepath.Join(root, "tracked"), []byte("one\n"), 0o644)
	gitTest(t, root, "add", "tracked")
	gitTest(t, root, "commit", "-qm", "one")
	gitTest(t, root, "remote", "add", "origin", "https://example.com/owner/repo.git")
	return root, NewRemoteCommands(branchSyncTestCommands(t, root).GitCommon)
}

func TestRemoteEditFetchURL(t *testing.T) {
	t.Run("replaces the URL, also one starting with a dash", func(t *testing.T) {
		root, commands := remoteEditTest(t)
		urlTestNoError(t, commands.SetFetchURL("origin", "-git@example.com:owner/repo.git"))
		assert.Equal(t, "-git@example.com:owner/repo.git", gitTest(t, root, "config", "--get", "remote.origin.url"))
	})

	t.Run("is refused for a remote with several URLs, which it leaves alone", func(t *testing.T) {
		root, commands := remoteEditTest(t)
		gitTest(t, root, "config", "--add", "remote.origin.url", "https://example.com/mirror.git")
		assert.Error(t, commands.SetFetchURL("origin", "git@example.com:owner/repo.git"))
		assert.Equal(t, "https://example.com/owner/repo.git\nhttps://example.com/mirror.git",
			gitTest(t, root, "config", "--get-all", "remote.origin.url"))
	})
}

func TestRemoteEditPushURL(t *testing.T) {
	t.Run("sets, replaces and removes the push URL", func(t *testing.T) {
		root, commands := remoteEditTest(t)
		urlTestNoError(t, commands.SetPushURL("origin", "git@example.com:owner/repo.git"))
		assert.Equal(t, "git@example.com:owner/repo.git", gitTest(t, root, "config", "--get-all", "remote.origin.pushurl"))
		assert.Equal(t, "https://example.com/owner/repo.git", gitTest(t, root, "config", "--get", "remote.origin.url"))

		urlTestNoError(t, commands.SetPushURL("origin", "-ssh-push"))
		assert.Equal(t, "-ssh-push", gitTest(t, root, "config", "--get-all", "remote.origin.pushurl"))

		urlTestNoError(t, commands.RemovePushURLs("origin"))
		_, err := gitTestRun(root, "config", "--get", "remote.origin.pushurl")
		assert.Error(t, err)
	})

	t.Run("is refused for a remote with several push URLs, which it leaves alone", func(t *testing.T) {
		root, commands := remoteEditTest(t)
		gitTest(t, root, "config", "--add", "remote.origin.pushurl", "one")
		gitTest(t, root, "config", "--add", "remote.origin.pushurl", "two")
		assert.Error(t, commands.SetPushURL("origin", "three"))
		assert.Equal(t, "one\ntwo", gitTest(t, root, "config", "--get-all", "remote.origin.pushurl"))
	})
}

func TestRemoteEditRename(t *testing.T) {
	root, commands := remoteEditTest(t)
	urlTestNoError(t, commands.RenameRemoteSafe("origin", "-upstream"))
	assert.Equal(t, "-upstream", gitTest(t, root, "remote"))
	assert.Equal(t, "https://example.com/owner/repo.git", gitTest(t, root, "config", "--get", "remote.-upstream.url"))
}
