package git_commands

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	const message = "fatal: Authentication failed for '" + remoteURL + "/'"
	gitTest(t, root, "remote", "add", "cks", remoteURL)
	set := func(key, value string) { gitTest(t, root, "config", "--add", key, value) }
	check := func(push bool, output string) (bool, string) {
		return sync.CanRetryGenericOAuth("cks", push, errors.New(output))
	}
	set("credential.helper", "store")
	set(scope+"helper", "")
	set(scope+"helper", `/mnt/c/Program\ Files/Git/mingw64/bin/git-credential-manager.exe`)
	set("credential.https://elsewhere.invalid.helper", "cache")
	set(scope+"provider", "generic")
	set(scope+"oauthClientId", "gcm")
	set(scope+"oauthAuthorizeEndpoint", "/web3/authorize")
	set(scope+"oauthTokenEndpoint", "/web3/token")
	// Git only sends the path to GCM when asked, so the settings for the host
	// are the ones that apply.
	ok, reason := check(false, message+"\r\n")
	assert.False(t, ok)
	assert.Equal(t, "credential.oauthClientId is not set for https://example.invalid", reason)
	set(scope+"useHttpPath", "true")

	// Git's message as a terminal shows it: redrawn, wrapped at 80 columns,
	// with titles and cursor moves around it. Whatever comes before it is
	// fine, and so is a title after it.
	for _, output := range []string{
		message + "\r\n",
		"\x1b[?25l\x1b[2J\x1b[m\x1b[H\x1b]0;C:\\Program Files\\Git\\mingw64\\bin\\git.exe\x07" + message + "\x1b[?25h\x1b[2;1H\x1b[K",
		"fatal: Authentication failed for 'https://example.invalid/web3/git/\r\ndocs/project/'\r\n",
		"fatal: Authentication failed for 'https://example.invalid/web3/git/\x1b[2;1Hdocs/project/'\x1b[K",
		"fatal: Authentication\x1b[5X failed for '" + remoteURL + "/'",
		"fatal: Authentication failed for '" + remoteURL + "'",
		"\x1b7" + message + "\x1b8\x1b]0;C:\\git.exe\x1b\\\r\n",
		message + "\x1b]0;C:\\git.exe\x07",
		"remote: Access denied\r\n" + message + "\r\n",
		"error: transfer failed\n" + message,
	} {
		ok, reason := check(false, output)
		assert.True(t, ok, "%q", output)
		assert.Empty(t, reason, "%q", output)
	}
	// Git writes its message only at the end, so text after it means that
	// the message was not the failure, and nothing is logged.
	for _, output := range []string{
		"fatal: unable to access '" + remoteURL + "': The requested URL returned error: 401",
		message + "\r\nerror: transfer failed",
		"fatal: Authentication failed for 'https://elsewhere.invalid/web3/'",
		"fatal: Authentication failed for 'https://user:secret@example.invalid/web3/git/docs/project/'",
		"fatal: Authentication failed for 'https://name@example.invalid/web3/git/docs/project/'",
	} {
		ok, reason := check(true, output)
		assert.False(t, ok, "%q", output)
		assert.Empty(t, reason, "%q", output)
	}
	ok, reason = check(true, message)
	assert.True(t, ok)
	assert.Empty(t, reason)

	// Pushes have their own URLs. Two push URLs make the retry unclear, so
	// it is skipped with a reason.
	set("remote.cks.pushurl", remoteURL)
	set("remote.cks.pushurl", remoteURL+"2")
	ok, reason = check(true, message)
	assert.False(t, ok)
	assert.Equal(t, "remote cks has more than one URL", reason)
	ok, reason = check(false, message)
	assert.True(t, ok, "fetch uses the remote URL, not the push URLs")
	assert.Empty(t, reason)
	gitTest(t, root, "config", "--unset-all", "remote.cks.pushurl")

	// A user name is not in Git's message. The settings are looked up with
	// it, as they are for the helper, while a password means GCM is not
	// asked and nothing about it may be logged.
	gitTest(t, root, "remote", "set-url", "cks", "https://name@example.invalid/web3/git/docs/project")
	ok, reason = check(false, message)
	assert.True(t, ok)
	assert.Empty(t, reason)
	gitTest(t, root, "remote", "set-url", "cks", "https://name:secret@example.invalid/web3/git/docs/project")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "the remote URL contains a password", reason)
	gitTest(t, root, "remote", "set-url", "cks", "http://example.invalid/web3/git/docs/project")
	ok, reason = check(false, "fatal: Authentication failed for 'http://example.invalid/web3/git/docs/project/'")
	assert.False(t, ok)
	assert.Equal(t, "the remote URL http://example.invalid/web3/git/docs/project is not https://", reason)
	gitTest(t, root, "remote", "set-url", "cks", remoteURL+"?x=1")
	ok, reason = check(false, "fatal: Authentication failed for '"+remoteURL+"?x=1/'")
	assert.False(t, ok)
	assert.Equal(t, "the remote URL "+remoteURL+"?x=1 has a query or fragment", reason)
	gitTest(t, root, "remote", "set-url", "cks", remoteURL)

	// Interaction is forbidden by the environment or by the settings.
	t.Setenv("GCM_INTERACTIVE", "never")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "GCM_INTERACTIVE forbids prompts", reason)
	t.Setenv("GCM_INTERACTIVE", "")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "GIT_TERMINAL_PROMPT forbids prompts", reason)
	t.Setenv("GIT_TERMINAL_PROMPT", "")
	set(scope+"interactive", "false")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "credential.interactive forbids prompts for "+remoteURL, reason)
	gitTest(t, root, "config", "--unset", scope+"interactive")

	// An unset provider and auto are accepted, as in GCM_PROVIDER. Another
	// provider is not.
	gitTest(t, root, "config", "--unset", scope+"provider")
	ok, reason = check(false, message)
	assert.True(t, ok, "unset provider")
	assert.Empty(t, reason)
	gitTest(t, root, "config", scope+"provider", "auto")
	ok, _ = check(false, message)
	assert.True(t, ok, "auto provider")
	t.Setenv("GCM_PROVIDER", "auto")
	ok, _ = check(false, message)
	assert.True(t, ok, "GCM_PROVIDER=auto")
	t.Setenv("GCM_PROVIDER", "github")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "GCM_PROVIDER is github, not generic or auto", reason)
	t.Setenv("GCM_PROVIDER", "")
	gitTest(t, root, "config", scope+"provider", "github")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "credential.provider is github for "+remoteURL, reason)
	t.Setenv("GCM_PROVIDER", "generic")
	ok, _ = check(false, message)
	assert.True(t, ok, "GCM_PROVIDER wins over credential.provider")
	t.Setenv("GCM_PROVIDER", "")
	gitTest(t, root, "config", scope+"provider", "generic")

	// Each OAuth setting that is missing is named.
	gitTest(t, root, "config", "--unset", scope+"oauthClientId")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "credential.oauthClientId is not set for "+remoteURL, reason)
	set(scope+"oauthClientId", "gcm")
	gitTest(t, root, "config", "--unset", scope+"oauthAuthorizeEndpoint")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "credential.oauthAuthorizeEndpoint is not set for "+remoteURL, reason)
	set(scope+"oauthAuthorizeEndpoint", "/web3/authorize")
	gitTest(t, root, "config", "--unset", scope+"oauthTokenEndpoint")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "credential.oauthTokenEndpoint is not set for "+remoteURL, reason)
	set(scope+"oauthTokenEndpoint", "/web3/token")

	// Every active helper must be GCM. The chain may name it more than once,
	// by its name and by its full path, but no other helper may be in it.
	ok, reason = check(false, message)
	assert.True(t, ok)
	assert.Empty(t, reason)
	set(scope+"helper", "manager")
	ok, reason = check(false, message)
	assert.True(t, ok, "two GCM helpers")
	assert.Empty(t, reason)
	set(scope+"helper", "cache")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "Git Credential Manager is not the only credential helper", reason)
	set(scope+"helper", "")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "no credential helper is set for "+remoteURL, reason)
	set(scope+"helper", "cache")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "credential.helper does not name Git Credential Manager for "+remoteURL, reason)
	set(scope+"helper", "")
	set(scope+"helper", "manager")
	ok, reason = check(false, message)
	assert.True(t, ok)
	assert.Empty(t, reason)

	// Without GCM as the provider, the retry is not made.
	set(scope+"provider", "github")
	ok, reason = check(false, message)
	assert.False(t, ok)
	assert.Equal(t, "credential.provider is github for "+remoteURL, reason)
}

func TestTerminalTextRemovesEscapesAndSpace(t *testing.T) {
	assert.Equal(t, "fatal:Authentication",
		terminalText("\x1b[1;31mfatal\x1b[0m: \x1b]0;title\x07Auth\x1b]8;;https://x\x1b\\\x1b7entication\r\n"))
}

// Runs a real fetch through the credential helper and a local HTTPS server
// that rejects the expired token. The helper gives the expired token until
// Git erases it, as GCM does after a rejection.
func TestGenericOAuthRetryFetch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake credential manager is a shell script")
	}
	t.Setenv("GCM_PROVIDER", "")
	t.Setenv("GCM_INTERACTIVE", "")
	t.Setenv("GIT_TERMINAL_PROMPT", "")
	t.Setenv("GIT_CONFIG_GLOBAL", t.TempDir()+"/global")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	state := t.TempDir()
	expired := filepath.Join(state, "expired")
	calls := filepath.Join(state, "calls")
	writeTestFile(t, expired, []byte("1"), 0o644)
	bin := t.TempDir()
	writeTestFile(t, filepath.Join(bin, "git-credential-manager"), []byte(fmt.Sprintf(`#!/bin/sh
echo "$1" >> '%[1]s'
cat >/dev/null
case $1 in
get)
  if [ -f '%[2]s' ]; then
    printf 'username=u\npassword=expired-token\n'
  else
    printf 'username=u\npassword=fresh-token\n'
  fi ;;
erase) rm -f '%[2]s' ;;
esac
`, calls, expired)), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	serverRoot := t.TempDir()
	source, _ := branchSyncTestRepo(t)
	gitTest(t, source, "clone", "--bare", "--quiet", source, filepath.Join(serverRoot, "repo.git"))
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	backend := &cgi.Handler{
		Path:       gitPath,
		Args:       []string{"http-backend"},
		Root:       "/",
		Env:        []string{"GIT_PROJECT_ROOT=" + serverRoot, "GIT_HTTP_EXPORT_ALL=1"},
		InheritEnv: []string{"PATH", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_NOSYSTEM"},
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Without the fresh token Git gets a challenge, which makes it ask
		// the helper.
		if _, password, ok := r.BasicAuth(); !ok || password != "fresh-token" {
			w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		backend.ServeHTTP(w, r)
	}))
	defer server.Close()

	root, _ := branchSyncTestRepo(t)
	gitTest(t, root, "remote", "add", "origin", server.URL+"/repo.git")
	gitTest(t, root, "config", "http.sslVerify", "false")
	gitTest(t, root, "config", "credential.helper", "manager")
	scope := "credential." + server.URL + "."
	gitTest(t, root, "config", scope+"provider", "generic")
	gitTest(t, root, "config", scope+"oauthClientId", "gcm")
	gitTest(t, root, "config", scope+"oauthAuthorizeEndpoint", "/authorize")
	gitTest(t, root, "config", scope+"oauthTokenEndpoint", "/token")

	sync := branchSyncTestCommands(t, root)
	failure := sync.FetchRemote(nil, "origin")
	if failure == nil {
		t.Fatal("the fetch with the expired token should fail")
	}
	ok, reason := sync.CanRetryGenericOAuth("origin", false, failure)
	assert.True(t, ok, reason)
	if err := sync.FetchRemote(nil, "origin"); err != nil {
		t.Fatalf("the retry with fresh credentials failed: %v", err)
	}
	branch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "rev-parse", "--verify", "refs/remotes/origin/"+branch)
	data, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "get\nerase\nget\nstore\n", string(data))
}

func TestGCMHelper(t *testing.T) {
	for _, helper := range []string{"manager", "manager-core", `"C:\Program Files\Git\mingw64\bin\git-credential-manager.exe"`, "/usr/local/bin/git-credential-manager-core"} {
		assert.True(t, isGCMHelper(helper), helper)
	}
	for _, helper := range []string{"store", "!git-credential-manager", "!f() { code; }; f", "/usr/bin/git-credential-manager get", "/bin/my-git-credential-manager", "/usr/bin/env /bin/git-credential-manager"} {
		assert.False(t, isGCMHelper(helper), helper)
	}
}
