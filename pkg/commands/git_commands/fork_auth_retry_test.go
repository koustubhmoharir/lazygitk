package git_commands

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenericOAuthRetry(t *testing.T) {
	t.Setenv("GCM_PROVIDER", "")
	t.Setenv("GCM_INTERACTIVE", "")
	t.Setenv("GIT_TERMINAL_PROMPT", "")
	t.Setenv("GIT_CONFIG_GLOBAL", t.TempDir()+"/global")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root, _ := branchSyncTestRepo(t)
	sync := branchSyncTestCommands(t, root)
	const remoteURL = "https://example.invalid/web3/git/docs/project"
	const scope = "credential.https://example.invalid/web3."
	failure := errors.New("fatal: Authentication failed for '" + remoteURL + "/'\r\n")
	gitTest(t, root, "remote", "add", "cks", remoteURL)
	set := func(key, value string) { gitTest(t, root, "config", "--add", key, value) }
	set("credential.helper", "store")
	set(scope+"helper", "")
	set(scope+"helper", `/mnt/c/Program\ Files/Git/mingw64/bin/git-credential-manager.exe`)
	set("credential.https://elsewhere.invalid.helper", "cache")
	set(scope+"provider", "generic")
	set(scope+"oauthClientId", "gcm")
	set(scope+"oauthAuthorizeEndpoint", "/web3/authorize")
	set(scope+"oauthTokenEndpoint", "/web3/token")
	assert.False(t, sync.CanRetryGenericOAuth("cks", false, failure), "GCM would not receive the path")
	set(scope+"useHttpPath", "true")
	assert.True(t, sync.CanRetryGenericOAuth("cks", false, failure))
	assert.True(t, sync.CanRetryGenericOAuth("cks", true, failure))
	assert.True(t, sync.CanRetryGenericOAuth("cks", false, errors.New("remote: Access denied\r\n"+failure.Error())))
	t.Setenv("GCM_INTERACTIVE", "never")
	assert.False(t, sync.CanRetryGenericOAuth("cks", false, failure))
	t.Setenv("GCM_INTERACTIVE", "")
	for _, message := range []string{
		"fatal: unable to access '" + remoteURL + "': The requested URL returned error: 401",
		"remote: " + failure.Error(),
		"error: transfer failed\n" + failure.Error(),
		"fatal: Authentication failed for 'https://elsewhere.invalid/web3/'",
		"fatal: Authentication failed for 'https://user:secret@example.invalid/web3/git/docs/project/'",
	} {
		assert.False(t, sync.CanRetryGenericOAuth("cks", true, errors.New(message)))
	}
	set("remote.cks.pushurl", remoteURL)
	set("remote.cks.pushurl", remoteURL+"2")
	assert.False(t, sync.CanRetryGenericOAuth("cks", true, failure))
	assert.True(t, sync.CanRetryGenericOAuth("cks", false, failure))
	set(scope+"helper", "cache")
	assert.False(t, sync.CanRetryGenericOAuth("cks", false, failure))
	set(scope+"helper", "")
	set(scope+"helper", "manager")
	assert.True(t, sync.CanRetryGenericOAuth("cks", false, failure))
	set(scope+"provider", "github")
	assert.False(t, sync.CanRetryGenericOAuth("cks", false, failure))
}

func TestGCMHelper(t *testing.T) {
	for _, helper := range []string{"manager", "manager-core", `"C:\Program Files\Git\mingw64\bin\git-credential-manager.exe"`, "/usr/local/bin/git-credential-manager-core"} {
		assert.True(t, isGCMHelper(helper), helper)
	}
	for _, helper := range []string{"store", "!git-credential-manager", "!f() { code; }; f", "/usr/bin/git-credential-manager get", "/bin/my-git-credential-manager", "/usr/bin/env /bin/git-credential-manager"} {
		assert.False(t, isGCMHelper(helper), helper)
	}
}
